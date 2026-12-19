package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/PanSHIgg/evm-sec-indexer/internal/api"
	"github.com/PanSHIgg/evm-sec-indexer/internal/bus"
	"github.com/PanSHIgg/evm-sec-indexer/internal/chain"
	"github.com/PanSHIgg/evm-sec-indexer/internal/config"
	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
	"github.com/PanSHIgg/evm-sec-indexer/internal/monitor"
	"github.com/PanSHIgg/evm-sec-indexer/internal/rpcpool"
	"github.com/PanSHIgg/evm-sec-indexer/internal/storage"
)

func main() {
	cfgPath := flag.String("config", "configs/chains.yaml", "path to YAML config")
	role := flag.String("role", "all", "comma-separated roles: all | syncer,sink,monitor,api")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		logger.Error("load config failed", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	roles := parseRoles(*role)

	pg, err := storage.NewPostgres(ctx, cfg.Postgres)
	if err != nil {
		logger.Error("init postgres failed", "err", err)
		os.Exit(1)
	}
	defer pg.Close()

	ch, err := storage.NewClickHouse(ctx, cfg.ClickHouse)
	if err != nil {
		logger.Error("init clickhouse failed", "err", err)
		os.Exit(1)
	}
	defer ch.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer rdb.Close()

	var enabledChains []config.ChainConfig
	var chainIDs []uint64
	pools := make(map[uint64]*rpcpool.Pool)
	for _, c := range cfg.Chains {
		if c.Enabled {
			enabledChains = append(enabledChains, c)
			chainIDs = append(chainIDs, c.ChainID)
			p, err := rpcpool.NewPool(c)
			if err != nil {
				logger.Error("create rpc pool failed", "chain", c.Name, "err", err)
				os.Exit(1)
			}
			pools[c.ChainID] = p
		}
	}

	eventBus, err := bus.New(ctx, cfg.Kafka, chainIDs, logger)
	if err != nil {
		logger.Error("init kafka/redpanda bus failed", "err", err)
		os.Exit(1)
	}
	defer eventBus.Close()

	archiver, err := storage.NewParquetArchiver(ctx, cfg.MinIO)
	if err != nil {
		logger.Warn("init minio parquet archiver failed, continuing without cold archive", "err", err)
	}

	monEngine := monitor.NewEngine(cfg, pg, rdb, logger)
	if roles["monitor"] || roles["api"] {
		if err := monEngine.ReloadWatched(ctx); err != nil {
			logger.Warn("initial load watched addresses failed", "err", err)
		}
	}

	var wg sync.WaitGroup

	// Role 1: Per-chain Syncer Supervisors (ETH, BSC, Arbitrum, Base)
	if roles["syncer"] {
		for _, chainCfg := range enabledChains {
			sup, err := chain.NewSupervisor(chainCfg, pools[chainCfg.ChainID], pg, eventBus, archiver, logger)
			if err != nil {
				logger.Error("create chain supervisor failed", "chain", chainCfg.Name, "err", err)
				os.Exit(1)
			}
			wg.Add(1)
			go func(s *chain.Supervisor) {
				defer wg.Done()
				s.Run(ctx)
			}(sup)
		}
	}

	// Role 2: ClickHouse Sink (consumes Redpanda edge + reorg topics)
	if roles["sink"] {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := eventBus.ConsumeLoop(
				ctx,
				cfg.Kafka.ConsumerGroup+"-clickhouse-sink",
				chainIDs,
				func(c context.Context, edges []model.FundFlowEdge) error {
					return ch.InsertEdges(c, edges)
				},
				func(c context.Context, ev model.ReorgEvent) error {
					logger.Warn("clickhouse reverting reorged blocks", "chain_id", ev.ChainID, "from", ev.RevertedFrom, "to", ev.RevertedTo)
					return ch.RevertBlocks(c, ev.ChainID, ev.RevertedFrom, ev.RevertedTo)
				},
			)
			if err != nil && !errors.Is(err, context.Canceled) {
				logger.Error("clickhouse sink exited", "err", err)
			}
		}()
	}

	// Role 3: Real-time Account Security Monitor
	if roles["monitor"] {
		wg.Add(1)
		go func() {
			defer wg.Done()
			monEngine.SubscribeReloads(ctx)
		}()

		wg.Add(1)
		go func() {
			defer wg.Done()
			err := eventBus.ConsumeLoop(
				ctx,
				cfg.Kafka.ConsumerGroup+"-monitor",
				chainIDs,
				monEngine.ProcessEdges,
				nil,
			)
			if err != nil && !errors.Is(err, context.Canceled) {
				logger.Error("monitor consumer exited", "err", err)
			}
		}()
	}

	// Role 4: HTTP API + Prometheus Metrics
	var httpServer *http.Server
	if roles["api"] {
		srv := api.NewServer(pg, ch, monEngine, enabledChains, pools, logger)
		httpServer = &http.Server{
			Addr:              cfg.Server.HTTPAddr,
			Handler:           srv.Handler(),
			ReadHeaderTimeout: 10 * time.Second,
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			logger.Info("http api server listening", "addr", cfg.Server.HTTPAddr)
			if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				logger.Error("http server error", "err", err)
			}
		}()
	}

	<-ctx.Done()
	logger.Info("shutdown signal received, draining components...")
	if httpServer != nil {
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		_ = httpServer.Shutdown(shutCtx)
		cancel()
	}
	wg.Wait()
	logger.Info("evm-sec-indexer exited cleanly")
}

func parseRoles(raw string) map[string]bool {
	out := map[string]bool{}
	for _, p := range strings.Split(strings.ToLower(raw), ",") {
		p = strings.TrimSpace(p)
		if p == "all" {
			return map[string]bool{"syncer": true, "sink": true, "monitor": true, "api": true}
		}
		if p != "" {
			out[p] = true
		}
	}
	return out
}
