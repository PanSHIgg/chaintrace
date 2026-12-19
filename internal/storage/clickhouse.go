package storage

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	"github.com/PanSHIgg/evm-sec-indexer/internal/config"
	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
)

type ClickHouse struct {
	conn driver.Conn
	db   string
}

func NewClickHouse(ctx context.Context, cfg config.ClickHouseConfig) (*ClickHouse, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{cfg.Addr},
		Auth: clickhouse.Auth{
			Database: cfg.Database,
			Username: cfg.Username,
			Password: cfg.Password,
		},
		Settings: clickhouse.Settings{
			"max_execution_time": 30,
		},
		DialTimeout: 10 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("open clickhouse: %w", err)
	}
	if err := conn.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping clickhouse: %w", err)
	}
	return &ClickHouse{conn: conn, db: cfg.Database}, nil
}

func (c *ClickHouse) Close() error {
	return c.conn.Close()
}

// InsertEdges writes a batch of normalized fund-flow edges into ClickHouse.
// The materialized view automatically populates fund_edges_by_to for reverse lookups.
func (c *ClickHouse) InsertEdges(ctx context.Context, edges []model.FundFlowEdge) error {
	if len(edges) == 0 {
		return nil
	}
	batch, err := c.conn.PrepareBatch(ctx, `
		INSERT INTO fund_edges (
			chain_id, block_number, block_hash, block_time, tx_hash, edge_index,
			from_addr, to_addr, token_addr, amount_raw, edge_type, tx_type,
			status, is_reverted, version
		)
	`)
	if err != nil {
		return err
	}
	for _, e := range edges {
		amt, ok := new(big.Int).SetString(e.AmountRaw, 10)
		if !ok || amt.Sign() < 0 {
			amt = big.NewInt(0)
		}
		if err := batch.Append(
			e.ChainID,
			e.BlockNumber,
			e.BlockHash,
			e.BlockTime.UTC(),
			e.TxHash,
			e.EdgeIndex,
			e.From,
			e.To,
			e.Token,
			amt,
			string(e.EdgeType),
			e.TxType,
			string(e.Status),
			e.IsReverted,
			e.Version,
		); err != nil {
			return err
		}
	}
	return batch.Send()
}

// RevertBlocks appends soft-reverted versions of all edges in [fromBlock, toBlock]
// so ReplacingMergeTree hides reorged data without expensive ClickHouse DELETE mutations.
func (c *ClickHouse) RevertBlocks(ctx context.Context, chainID, fromBlock, toBlock uint64) error {
	version := uint64(time.Now().UnixMicro())
	// Note: avoid aliasing `toUInt8(1) AS is_reverted` because ClickHouse resolves SELECT aliases inside WHERE.
	query := fmt.Sprintf(`
		INSERT INTO fund_edges
		SELECT
			chain_id, block_number, block_hash, block_time, tx_hash, edge_index,
			from_addr, to_addr, token_addr, amount_raw, edge_type, tx_type,
			status, toUInt8(1), toUInt64(%d)
		FROM fund_edges FINAL
		WHERE chain_id = %d AND block_number >= %d AND block_number <= %d AND is_reverted = 0
	`, version, chainID, fromBlock, toBlock)
	return c.conn.Exec(ctx, query)
}

type NeighborQuery struct {
	ChainID   uint64
	Addresses []string
	Direction string // "out" | "in"
	Since     time.Time
	Until     time.Time
	Limit     int
}

// QueryNeighbors fetches outbound (fund_edges) or inbound (fund_edges_by_to) edges for a frontier of addresses.
func (c *ClickHouse) QueryNeighbors(ctx context.Context, q NeighborQuery) ([]model.FundFlowEdge, error) {
	if len(q.Addresses) == 0 {
		return nil, nil
	}
	if q.Limit <= 0 || q.Limit > 2000 {
		q.Limit = 200
	}
	table := "fund_edges"
	col := "from_addr"
	if q.Direction == "in" {
		table = "fund_edges_by_to"
		col = "to_addr"
	}

	query := fmt.Sprintf(`
		SELECT
			chain_id, block_number, block_hash, block_time, tx_hash, edge_index,
			from_addr, to_addr, token_addr, toString(amount_raw), edge_type, tx_type, status
		FROM %s FINAL
		WHERE chain_id = $1
		  AND %s IN ($2)
		  AND block_time >= $3
		  AND block_time <= $4
		  AND is_reverted = 0
		ORDER BY block_time DESC
		LIMIT $5
	`, table, col)

	rows, err := c.conn.Query(ctx, query, q.ChainID, q.Addresses, q.Since.UTC(), q.Until.UTC(), q.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var edges []model.FundFlowEdge
	for rows.Next() {
		var (
			e        model.FundFlowEdge
			edgeType string
			status   string
		)
		if err := rows.Scan(
			&e.ChainID, &e.BlockNumber, &e.BlockHash, &e.BlockTime, &e.TxHash, &e.EdgeIndex,
			&e.From, &e.To, &e.Token, &e.AmountRaw, &edgeType, &e.TxType, &status,
		); err != nil {
			return nil, err
		}
		e.EdgeType = model.EdgeType(edgeType)
		e.Status = model.EdgeStatus(status)
		edges = append(edges, e)
	}
	return edges, rows.Err()
}

type BlockEdgeStats struct {
	EdgeCount uint64 `json:"edge_count"`
	TxCount   uint64 `json:"tx_count"`
}

func (c *ClickHouse) GetBlockEdgeStats(ctx context.Context, chainID uint64, blockNumbers []uint64) (map[uint64]BlockEdgeStats, error) {
	res := make(map[uint64]BlockEdgeStats)
	if len(blockNumbers) == 0 {
		return res, nil
	}
	rows, err := c.conn.Query(ctx, `
		SELECT block_number, count() AS edge_cnt, countDistinct(tx_hash) AS tx_cnt
		FROM fund_edges FINAL
		WHERE chain_id = $1 AND block_number IN ($2) AND is_reverted = 0
		GROUP BY block_number
	`, chainID, blockNumbers)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var bn, ec, tc uint64
		if err := rows.Scan(&bn, &ec, &tc); err != nil {
			return nil, err
		}
		res[bn] = BlockEdgeStats{EdgeCount: ec, TxCount: tc}
	}
	return res, rows.Err()
}

func (c *ClickHouse) GetEdgesByBlock(ctx context.Context, chainID, blockNumber uint64) ([]model.FundFlowEdge, error) {
	rows, err := c.conn.Query(ctx, `
		SELECT
			chain_id, block_number, block_hash, block_time, tx_hash, edge_index,
			from_addr, to_addr, token_addr, toString(amount_raw), edge_type, tx_type, status
		FROM fund_edges FINAL
		WHERE chain_id = $1 AND block_number = $2 AND is_reverted = 0
		ORDER BY edge_index ASC
		LIMIT 2000
	`, chainID, blockNumber)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEdges(rows)
}

func (c *ClickHouse) GetEdgesByTx(ctx context.Context, chainID uint64, txHash string) ([]model.FundFlowEdge, error) {
	rows, err := c.conn.Query(ctx, `
		SELECT
			chain_id, block_number, block_hash, block_time, tx_hash, edge_index,
			from_addr, to_addr, token_addr, toString(amount_raw), edge_type, tx_type, status
		FROM fund_edges FINAL
		WHERE chain_id = $1 AND tx_hash = $2 AND is_reverted = 0
		ORDER BY edge_index ASC
		LIMIT 500
	`, chainID, txHash)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEdges(rows)
}

func scanEdges(rows driver.Rows) ([]model.FundFlowEdge, error) {
	var edges []model.FundFlowEdge
	for rows.Next() {
		var (
			e        model.FundFlowEdge
			edgeType string
			status   string
		)
		if err := rows.Scan(
			&e.ChainID, &e.BlockNumber, &e.BlockHash, &e.BlockTime, &e.TxHash, &e.EdgeIndex,
			&e.From, &e.To, &e.Token, &e.AmountRaw, &edgeType, &e.TxType, &status,
		); err != nil {
			return nil, err
		}
		e.EdgeType = model.EdgeType(edgeType)
		e.Status = model.EdgeStatus(status)
		edges = append(edges, e)
	}
	return edges, rows.Err()
}
