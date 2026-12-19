package rpcpool_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/PanSHIgg/evm-sec-indexer/internal/config"
	"github.com/PanSHIgg/evm-sec-indexer/internal/decoder"
	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
	"github.com/PanSHIgg/evm-sec-indexer/internal/rpcpool"
)

func TestLivePublicRPCsAllFourChains(t *testing.T) {
	if os.Getenv("LIVE_RPC") != "1" {
		t.Skip("set LIVE_RPC=1 to run live public RPC integration tests")
	}

	cfg, err := config.Load(filepath.Join("..", "..", "configs", "chains.yaml"))
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	for _, c := range cfg.Chains {
		c := c
		t.Run(c.Name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
			defer cancel()

			pool, err := rpcpool.NewPool(c)
			if err != nil {
				t.Fatalf("NewPool: %v", err)
			}

			latest, err := pool.BlockNumber(ctx)
			if err != nil {
				t.Fatalf("BlockNumber(%s): %v", c.Name, err)
			}
			if latest == 0 {
				t.Fatalf("expected non-zero latest block on %s", c.Name)
			}

			dialect := rpcpool.NewDialect(c.Dialect)
			finalized := dialect.ResolveFinalizedBlock(ctx, pool, latest, c.Finality)

			// Fetch 2 recent blocks (latest-2 .. latest-1) to avoid tip race across public nodes.
			target := latest - 2
			blk, err := pool.GetBlockByNumber(ctx, target, true)
			if err != nil {
				t.Fatalf("GetBlockByNumber(%s, %d): %v", c.Name, target, err)
			}
			if blk.Header.Hash == "" || blk.Header.ParentHash == "" {
				t.Fatalf("missing hashes on %s block %d", c.Name, target)
			}

			logs, err := pool.GetLogsAdaptive(ctx, target, target+1, decoder.TrackedTopics())
			if err != nil {
				t.Fatalf("GetLogsAdaptive(%s, %d..%d): %v", c.Name, target, target+1, err)
			}
			for _, lg := range logs {
				if lg.BlockNumber == target {
					blk.Logs = append(blk.Logs, lg)
				}
			}

			edges := decoder.DecodeBlock(c.Name, blk, dialect, model.StatusUnconfirmed)
			t.Logf("[%s | chain_id=%d | %s] latest=%d finalized=%d block=%d txs=%d logs=%d decoded_edges=%d adaptive_range=%d",
				c.Name, c.ChainID, c.Layer, latest, finalized, target, len(blk.Txs), len(blk.Logs), len(edges), pool.CurrentLogRange())

			if len(blk.Txs) == 0 && len(blk.Logs) == 0 {
				t.Logf("warning: block %d on %s had 0 txs and 0 logs", target, c.Name)
			}
		})
	}
}
