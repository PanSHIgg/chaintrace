package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/parquet-go/parquet-go"

	"github.com/PanSHIgg/evm-sec-indexer/internal/config"
	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
)

type ArchivedLogRow struct {
	ChainID     uint64 `parquet:"chain_id"`
	BlockNumber uint64 `parquet:"block_number"`
	BlockHash   string `parquet:"block_hash"`
	BlockTime   int64  `parquet:"block_time"`
	TxHash      string `parquet:"tx_hash"`
	LogIndex    uint32 `parquet:"log_index"`
	Address     string `parquet:"address"`
	Topic0      string `parquet:"topic0"`
	TopicsJSON  string `parquet:"topics_json"`
	Data        string `parquet:"data"`
}

// ParquetArchiver batches finalized raw logs and writes compressed Parquet files to MinIO/S3.
type ParquetArchiver struct {
	enabled     bool
	client      *minio.Client
	bucket      string
	blockWindow uint64

	mu      sync.Mutex
	buffers map[uint64][]ArchivedLogRow
	minBlk  map[uint64]uint64
	maxBlk  map[uint64]uint64
}

func NewParquetArchiver(ctx context.Context, cfg config.MinIOConfig) (*ParquetArchiver, error) {
	if !cfg.Enabled {
		return &ParquetArchiver{enabled: false}, nil
	}
	cl, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("init minio client: %w", err)
	}
	exists, err := cl.BucketExists(ctx, cfg.Bucket)
	if err == nil && !exists {
		_ = cl.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{})
	}
	return &ParquetArchiver{
		enabled:     true,
		client:      cl,
		bucket:      cfg.Bucket,
		blockWindow: cfg.ArchiveBlockWindow,
		buffers:     make(map[uint64][]ArchivedLogRow),
		minBlk:      make(map[uint64]uint64),
		maxBlk:      make(map[uint64]uint64),
	}, nil
}

// AppendFinalizedBlock buffers logs from a finalized block and flushes a Parquet object
// once the configured blockWindow is reached.
func (a *ParquetArchiver) AppendFinalizedBlock(ctx context.Context, block *model.RawBlock) (uint64, bool, error) {
	if !a.enabled || block == nil {
		return 0, false, nil
	}
	cid := block.Header.ChainID
	bn := block.Header.Number

	rows := make([]ArchivedLogRow, 0, len(block.Logs))
	for _, lg := range block.Logs {
		topic0 := ""
		if len(lg.Topics) > 0 {
			topic0 = lg.Topics[0]
		}
		topicsJSON, _ := json.Marshal(lg.Topics)
		rows = append(rows, ArchivedLogRow{
			ChainID:     cid,
			BlockNumber: bn,
			BlockHash:   block.Header.Hash,
			BlockTime:   block.Header.Timestamp.Unix(),
			TxHash:      lg.TxHash,
			LogIndex:    lg.LogIndex,
			Address:     lg.Address,
			Topic0:      topic0,
			TopicsJSON:  string(topicsJSON),
			Data:        lg.Data,
		})
	}

	a.mu.Lock()
	if _, ok := a.minBlk[cid]; !ok {
		a.minBlk[cid] = bn
	}
	a.maxBlk[cid] = bn
	a.buffers[cid] = append(a.buffers[cid], rows...)

	shouldFlush := a.maxBlk[cid]-a.minBlk[cid]+1 >= a.blockWindow
	if !shouldFlush {
		a.mu.Unlock()
		return 0, false, nil
	}
	flushRows := a.buffers[cid]
	fromBlk := a.minBlk[cid]
	toBlk := a.maxBlk[cid]
	delete(a.buffers, cid)
	delete(a.minBlk, cid)
	delete(a.maxBlk, cid)
	a.mu.Unlock()

	if len(flushRows) == 0 {
		return toBlk, true, nil
	}
	if err := a.writeParquet(ctx, cid, fromBlk, toBlk, flushRows); err != nil {
		return 0, false, err
	}
	return toBlk, true, nil
}

func (a *ParquetArchiver) writeParquet(ctx context.Context, chainID, fromBlk, toBlk uint64, rows []ArchivedLogRow) error {
	var buf bytes.Buffer
	writer := parquet.NewGenericWriter[ArchivedLogRow](&buf, parquet.Compression(&parquet.Zstd))
	if _, err := writer.Write(rows); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	objectKey := fmt.Sprintf("chain_id=%d/logs/block_%012d_%012d.parquet", chainID, fromBlk, toBlk)
	_, err := a.client.PutObject(ctx, a.bucket, objectKey, bytes.NewReader(buf.Bytes()), int64(buf.Len()), minio.PutObjectOptions{
		ContentType: "application/octet-stream",
	})
	if err != nil {
		return fmt.Errorf("put parquet %s: %w", objectKey, err)
	}
	return nil
}
