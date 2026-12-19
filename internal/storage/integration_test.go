package storage_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/PanSHIgg/evm-sec-indexer/internal/config"
	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
	"github.com/PanSHIgg/evm-sec-indexer/internal/storage"
)

func TestClickHouseReorgRevertAndMinIOParquet(t *testing.T) {
	if os.Getenv("LIVE_E2E") != "1" {
		t.Skip("set LIVE_E2E=1 to run live ClickHouse + MinIO integration tests")
	}
	ctx := context.Background()

	// 1. Test ClickHouse InsertEdges + RevertBlocks (ReplacingMergeTree soft-revert)
	ch, err := storage.NewClickHouse(ctx, config.ClickHouseConfig{
		Addr:     "localhost:9000",
		Database: "evm_sec",
		Username: "indexer",
		Password: "indexer_dev_password",
	})
	if err != nil {
		t.Fatalf("NewClickHouse: %v", err)
	}
	defer ch.Close()

	const testChainID uint64 = 999999
	const testBlock uint64 = 123456
	now := time.Now().UTC().Truncate(time.Second)

	edges := []model.FundFlowEdge{
		{
			ChainID:     testChainID,
			BlockNumber: testBlock,
			BlockHash:   "0xdeadbeef",
			BlockTime:   now,
			TxHash:      "0xtx_reorg_1",
			EdgeIndex:   0,
			From:        "0x1111111111111111111111111111111111111111",
			To:          "0x2222222222222222222222222222222222222222",
			Token:       model.NativeTokenAddress,
			AmountRaw:   "1000000000000000000",
			EdgeType:    model.EdgeTypeNative,
			Status:      model.StatusUnconfirmed,
			IsReverted:  0,
			Version:     uint64(time.Now().UnixMicro()),
		},
	}
	if err := ch.InsertEdges(ctx, edges); err != nil {
		t.Fatalf("InsertEdges: %v", err)
	}

	outBefore, err := ch.QueryNeighbors(ctx, storage.NeighborQuery{
		ChainID:   testChainID,
		Addresses: []string{"0x1111111111111111111111111111111111111111"},
		Direction: "out",
		Since:     now.Add(-time.Minute),
		Until:     now.Add(time.Minute),
		Limit:     10,
	})
	if err != nil || len(outBefore) == 0 {
		t.Fatalf("expected outbound edge before revert, got len=%d err=%v", len(outBefore), err)
	}

	time.Sleep(10 * time.Millisecond)
	if err := ch.RevertBlocks(ctx, testChainID, testBlock, testBlock); err != nil {
		t.Fatalf("RevertBlocks: %v", err)
	}

	outAfter, err := ch.QueryNeighbors(ctx, storage.NeighborQuery{
		ChainID:   testChainID,
		Addresses: []string{"0x1111111111111111111111111111111111111111"},
		Direction: "out",
		Since:     now.Add(-time.Minute),
		Until:     now.Add(time.Minute),
		Limit:     10,
	})
	if err != nil {
		t.Fatalf("QueryNeighbors out after revert: %v", err)
	}
	inAfter, err := ch.QueryNeighbors(ctx, storage.NeighborQuery{
		ChainID:   testChainID,
		Addresses: []string{"0x2222222222222222222222222222222222222222"},
		Direction: "in",
		Since:     now.Add(-time.Minute),
		Until:     now.Add(time.Minute),
		Limit:     10,
	})
	if err != nil {
		t.Fatalf("QueryNeighbors in after revert: %v", err)
	}
	if len(outAfter) != 0 || len(inAfter) != 0 {
		t.Fatalf("expected 0 active edges after reorg revert, got out=%d in=%d", len(outAfter), len(inAfter))
	}
	t.Logf("ClickHouse Reorg soft-revert verified: before=%d -> after(out=%d, in=%d)", len(outBefore), len(outAfter), len(inAfter))

	// 2. Test MinIO Parquet Archiver flush
	archiver, err := storage.NewParquetArchiver(ctx, config.MinIOConfig{
		Enabled:            true,
		Endpoint:           "localhost:9002",
		AccessKey:          "indexer",
		SecretKey:          "indexer_dev_password",
		Bucket:             "evm-raw-archive",
		UseSSL:             false,
		ArchiveBlockWindow: 1,
	})
	if err != nil {
		t.Fatalf("NewParquetArchiver: %v", err)
	}
	blk := &model.RawBlock{
		Header: model.BlockHeader{
			ChainID:   testChainID,
			Number:    testBlock,
			Hash:      "0xdeadbeef",
			Timestamp: now,
		},
		Logs: []model.RawLog{
			{
				Address:     "0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
				Topics:      []string{"0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"},
				Data:        "0x01",
				BlockNumber: testBlock,
				BlockHash:   "0xdeadbeef",
				TxHash:      "0xtx_reorg_1",
				LogIndex:    0,
			},
		},
	}
	archivedTo, flushed, err := archiver.AppendFinalizedBlock(ctx, blk)
	if err != nil || !flushed || archivedTo != testBlock {
		t.Fatalf("Parquet archive failed: archivedTo=%d flushed=%v err=%v", archivedTo, flushed, err)
	}
	t.Logf("MinIO Zstd Parquet archival verified for chain_id=%d block=%d", testChainID, archivedTo)
}
