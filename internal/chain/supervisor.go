package chain

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/PanSHIgg/evm-sec-indexer/internal/bus"
	"github.com/PanSHIgg/evm-sec-indexer/internal/config"
	"github.com/PanSHIgg/evm-sec-indexer/internal/decoder"
	"github.com/PanSHIgg/evm-sec-indexer/internal/metrics"
	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
	"github.com/PanSHIgg/evm-sec-indexer/internal/rpcpool"
	"github.com/PanSHIgg/evm-sec-indexer/internal/storage"
)

// Supervisor owns the isolated sync lifecycle for a single EVM chain.
type Supervisor struct {
	cfg      config.ChainConfig
	pool     *rpcpool.Pool
	dialect  rpcpool.Dialect
	pg       *storage.Postgres
	bus      *bus.Bus
	archiver *storage.ParquetArchiver
	logger   *slog.Logger
}

func NewSupervisor(
	cfg config.ChainConfig,
	pool *rpcpool.Pool,
	pg *storage.Postgres,
	eventBus *bus.Bus,
	archiver *storage.ParquetArchiver,
	logger *slog.Logger,
) (*Supervisor, error) {
	if pool == nil {
		var err error
		pool, err = rpcpool.NewPool(cfg)
		if err != nil {
			return nil, err
		}
	}
	return &Supervisor{
		cfg:      cfg,
		pool:     pool,
		dialect:  rpcpool.NewDialect(cfg.Dialect),
		pg:       pg,
		bus:      eventBus,
		archiver: archiver,
		logger:   logger.With("chain", cfg.Name, "chain_id", cfg.ChainID, "layer", cfg.Layer),
	}, nil
}

// Run loops forever with panic isolation and exponential backoff so one chain cannot crash others.
func (s *Supervisor) Run(ctx context.Context) {
	backoff := 2 * time.Second
	for {
		if ctx.Err() != nil {
			s.logger.Info("chain supervisor stopped")
			return
		}
		err := s.runOnceSafe(ctx)
		if ctx.Err() != nil {
			return
		}
		s.logger.Error("chain syncer exited with error, restarting", "err", err, "backoff", backoff)
		select {
		case <-time.After(backoff):
		case <-ctx.Done():
			return
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
}

func (s *Supervisor) runOnceSafe(ctx context.Context) (retErr error) {
	defer func() {
		if r := recover(); r != nil {
			retErr = fmt.Errorf("panic recovered in chain %s: %v", s.cfg.Name, r)
		}
	}()
	return s.syncLoop(ctx)
}

func (s *Supervisor) syncLoop(ctx context.Context) error {
	nextBlock, lastHash, err := s.resolveStartPoint(ctx)
	if err != nil {
		return err
	}
	s.logger.Info("starting chain sync", "next_block", nextBlock, "dialect", s.dialect.Name())

	pollInterval := time.Duration(s.cfg.Sync.PollIntervalMs) * time.Millisecond
	if pollInterval <= 0 {
		pollInterval = 3 * time.Second
	}

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		latest, err := s.pool.BlockNumber(ctx)
		if err != nil {
			s.logger.Warn("fetch latest block number failed", "err", err)
			if !sleepCtx(ctx, pollInterval) {
				return ctx.Err()
			}
			continue
		}

		if nextBlock > latest {
			metrics.HeadLagBlocks.WithLabelValues(s.cfg.Name).Set(0)
			if !sleepCtx(ctx, pollInterval) {
				return ctx.Err()
			}
			continue
		}

		finalized := s.dialect.ResolveFinalizedBlock(ctx, s.pool, latest, s.cfg.Finality)
		metrics.FinalizedBlock.WithLabelValues(s.cfg.Name).Set(float64(finalized))

		batchEnd := nextBlock + s.cfg.Sync.MaxBatchBlocks - 1
		if batchEnd > latest {
			batchEnd = latest
		}

		// Fetch logs once for the whole batch using adaptive range splitting.
		logs, err := s.pool.GetLogsAdaptive(ctx, nextBlock, batchEnd, decoder.TrackedTopics())
		if err != nil {
			s.logger.Warn("adaptive getLogs failed", "from", nextBlock, "to", batchEnd, "err", err)
			if !sleepCtx(ctx, pollInterval) {
				return ctx.Err()
			}
			continue
		}
		logsByBlock := make(map[uint64][]model.RawLog)
		for _, lg := range logs {
			logsByBlock[lg.BlockNumber] = append(logsByBlock[lg.BlockNumber], lg)
		}

		for bn := nextBlock; bn <= batchEnd; bn++ {
			blk, err := s.pool.GetBlockByNumber(ctx, bn, s.cfg.Sync.FetchNativeTxs)
			if err != nil {
				s.logger.Warn("fetch block failed", "block", bn, "err", err)
				break
			}
			blk.Logs = logsByBlock[bn]

			// Reorg detection: verify parent_hash against our local canonical head.
			if lastHash != "" && blk.Header.ParentHash != lastHash {
				forkPoint, forkHash, rerr := s.handleReorg(ctx, bn-1, lastHash, blk.Header.ParentHash)
				if rerr != nil {
					return fmt.Errorf("handle reorg at block %d: %w", bn, rerr)
				}
				nextBlock = forkPoint + 1
				lastHash = forkHash
				break
			}

			status := model.StatusUnconfirmed
			if bn <= finalized {
				status = model.StatusFinalized
			}

			edges := decoder.DecodeBlock(s.cfg.Name, blk, s.dialect, status)
			if err := s.bus.PublishEdges(ctx, s.cfg.ChainID, edges); err != nil {
				return fmt.Errorf("publish edges block %d: %w", bn, err)
			}
			if err := s.pg.SaveBlockAndCheckpoint(ctx, s.cfg.Name, blk.Header, finalized, s.cfg.Finality.MaxReorgDepth); err != nil {
				return fmt.Errorf("save checkpoint block %d: %w", bn, err)
			}

			if status == model.StatusFinalized && s.archiver != nil {
				if archivedTo, flushed, aerr := s.archiver.AppendFinalizedBlock(ctx, blk); aerr != nil {
					s.logger.Warn("parquet archive failed", "block", bn, "err", aerr)
				} else if flushed {
					_ = s.pg.UpdateArchivedBlock(ctx, s.cfg.ChainID, archivedTo)
				}
			}

			lastHash = blk.Header.Hash
			nextBlock = bn + 1
			metrics.IndexedHeadBlock.WithLabelValues(s.cfg.Name).Set(float64(bn))
			metrics.HeadLagBlocks.WithLabelValues(s.cfg.Name).Set(float64(latest - bn))
		}
	}
}

func (s *Supervisor) resolveStartPoint(ctx context.Context) (uint64, string, error) {
	cp, err := s.pg.GetCheckpoint(ctx, s.cfg.ChainID)
	if err != nil {
		return 0, "", err
	}
	if cp != nil && cp.HeadBlock > 0 {
		return cp.HeadBlock + 1, cp.HeadHash, nil
	}
	if s.cfg.StartBlock > 0 {
		return s.cfg.StartBlock, "", nil
	}
	latest, err := s.pool.BlockNumber(ctx)
	if err != nil {
		return 0, "", fmt.Errorf("fetch initial latest block: %w", err)
	}
	start := latest
	if latest > s.cfg.LookbackBlocks {
		start = latest - s.cfg.LookbackBlocks
	}
	return start, "", nil
}

// handleReorg walks backwards from oldHead to find the common ancestor with the chain's new canonical fork,
// rolls back PostgreSQL canonical_blocks/checkpoint, and emits a ReorgEvent to Kafka for ClickHouse revert.
func (s *Supervisor) handleReorg(ctx context.Context, oldHead uint64, oldHeadHash, newParentHash string) (uint64, string, error) {
	metrics.ReorgTotal.WithLabelValues(s.cfg.Name).Inc()
	s.logger.Warn("reorg detected", "old_head", oldHead, "old_hash", oldHeadHash, "new_parent", newParentHash)

	maxDepth := s.cfg.Finality.MaxReorgDepth
	if maxDepth == 0 {
		maxDepth = 64
	}

	var (
		forkPoint uint64
		forkHash  string
	)
	for depth := uint64(1); depth <= maxDepth && oldHead >= depth; depth++ {
		candidate := oldHead - depth
		localBlk, err := s.pg.GetCanonicalBlock(ctx, s.cfg.ChainID, candidate)
		if err != nil {
			return 0, "", err
		}
		if localBlk == nil {
			break
		}
		remoteBlk, err := s.pool.GetBlockByNumber(ctx, candidate, false)
		if err != nil {
			return 0, "", err
		}
		if remoteBlk.Header.Hash == localBlk.Hash {
			forkPoint = candidate
			forkHash = localBlk.Hash
			break
		}
	}

	if forkPoint == 0 {
		if oldHead > maxDepth {
			forkPoint = oldHead - maxDepth
		}
	}

	if err := s.pg.RollbackToForkPoint(ctx, s.cfg.ChainID, forkPoint, forkHash); err != nil {
		return 0, "", err
	}

	ev := model.ReorgEvent{
		ChainID:       s.cfg.ChainID,
		ForkPoint:     forkPoint,
		RevertedFrom:  forkPoint + 1,
		RevertedTo:    oldHead,
		OldHeadHash:   oldHeadHash,
		NewParentHash: newParentHash,
		OccurredAt:    time.Now().UTC(),
	}
	if err := s.bus.PublishReorg(ctx, ev); err != nil {
		return 0, "", err
	}
	s.logger.Warn("reorg rolled back", "fork_point", forkPoint, "reverted_to", oldHead)
	return forkPoint, forkHash, nil
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}
