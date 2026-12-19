package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PanSHIgg/evm-sec-indexer/internal/config"
	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(ctx context.Context, cfg config.PostgresConfig) (*Postgres, error) {
	pcfg, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("parse pg dsn: %w", err)
	}
	if cfg.MaxConns > 0 {
		pcfg.MaxConns = cfg.MaxConns
	}
	pool, err := pgxpool.NewWithConfig(ctx, pcfg)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() {
	p.pool.Close()
}

func (p *Postgres) GetCheckpoint(ctx context.Context, chainID uint64) (*model.Checkpoint, error) {
	var cp model.Checkpoint
	err := p.pool.QueryRow(ctx, `
		SELECT chain_id, chain_name, head_block, finalized_block, archived_block, head_hash, updated_at
		FROM chain_checkpoints WHERE chain_id = $1
	`, chainID).Scan(&cp.ChainID, &cp.ChainName, &cp.HeadBlock, &cp.FinalizedBlock, &cp.ArchivedBlock, &cp.HeadHash, &cp.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &cp, nil
}

func (p *Postgres) ListCheckpoints(ctx context.Context) ([]model.Checkpoint, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT chain_id, chain_name, head_block, finalized_block, archived_block, head_hash, updated_at
		FROM chain_checkpoints ORDER BY chain_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Checkpoint
	for rows.Next() {
		var cp model.Checkpoint
		if err := rows.Scan(&cp.ChainID, &cp.ChainName, &cp.HeadBlock, &cp.FinalizedBlock, &cp.ArchivedBlock, &cp.HeadHash, &cp.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, cp)
	}
	return out, rows.Err()
}

func (p *Postgres) GetCanonicalBlock(ctx context.Context, chainID, blockNumber uint64) (*model.BlockHeader, error) {
	var h model.BlockHeader
	err := p.pool.QueryRow(ctx, `
		SELECT chain_id, block_number, block_hash, parent_hash, block_time, is_finalized
		FROM canonical_blocks WHERE chain_id = $1 AND block_number = $2
	`, chainID, blockNumber).Scan(&h.ChainID, &h.Number, &h.Hash, &h.ParentHash, &h.Timestamp, &h.IsFinalized)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &h, nil
}

func (p *Postgres) ListRecentBlocks(ctx context.Context, chainID uint64, limit int) ([]model.BlockHeader, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := p.pool.Query(ctx, `
		SELECT chain_id, block_number, block_hash, parent_hash, block_time, is_finalized
		FROM canonical_blocks
		WHERE chain_id = $1
		ORDER BY block_number DESC
		LIMIT $2
	`, chainID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.BlockHeader
	for rows.Next() {
		var h model.BlockHeader
		if err := rows.Scan(&h.ChainID, &h.Number, &h.Hash, &h.ParentHash, &h.Timestamp, &h.IsFinalized); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// SaveBlockAndCheckpoint atomically records a canonical block header, advances the chain checkpoint,
// and prunes old canonical_blocks outside maxReorgDepth.
func (p *Postgres) SaveBlockAndCheckpoint(
	ctx context.Context,
	chainName string,
	header model.BlockHeader,
	finalizedBlock uint64,
	maxReorgDepth uint64,
) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO canonical_blocks (chain_id, block_number, block_hash, parent_hash, block_time, is_finalized)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (chain_id, block_number) DO UPDATE SET
			block_hash = EXCLUDED.block_hash,
			parent_hash = EXCLUDED.parent_hash,
			block_time = EXCLUDED.block_time,
			is_finalized = EXCLUDED.is_finalized
	`, header.ChainID, header.Number, header.Hash, header.ParentHash, header.Timestamp, header.Number <= finalizedBlock)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO chain_checkpoints (chain_id, chain_name, head_block, finalized_block, head_hash, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (chain_id) DO UPDATE SET
			chain_name = EXCLUDED.chain_name,
			head_block = EXCLUDED.head_block,
			finalized_block = GREATEST(chain_checkpoints.finalized_block, EXCLUDED.finalized_block),
			head_hash = EXCLUDED.head_hash,
			updated_at = NOW()
	`, header.ChainID, chainName, header.Number, finalizedBlock, header.Hash)
	if err != nil {
		return err
	}

	if maxReorgDepth > 0 && header.Number > maxReorgDepth*2 {
		pruneBefore := header.Number - maxReorgDepth*2
		_, err = tx.Exec(ctx, `
			DELETE FROM canonical_blocks WHERE chain_id = $1 AND block_number < $2
		`, header.ChainID, pruneBefore)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// RollbackToForkPoint removes canonical blocks strictly above forkPoint and rewinds the checkpoint.
func (p *Postgres) RollbackToForkPoint(ctx context.Context, chainID, forkPoint uint64, forkHash string) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		DELETE FROM canonical_blocks WHERE chain_id = $1 AND block_number > $2
	`, chainID, forkPoint); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE chain_checkpoints
		SET head_block = $2, head_hash = $3, updated_at = NOW()
		WHERE chain_id = $1
	`, chainID, forkPoint, forkHash); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (p *Postgres) UpdateArchivedBlock(ctx context.Context, chainID, archivedBlock uint64) error {
	_, err := p.pool.Exec(ctx, `
		UPDATE chain_checkpoints SET archived_block = GREATEST(archived_block, $2), updated_at = NOW()
		WHERE chain_id = $1
	`, chainID, archivedBlock)
	return err
}

func (p *Postgres) ListWatchedAddresses(ctx context.Context) ([]model.WatchedAddress, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, chain_id, address, label, risk_level, min_alert_amount, webhook_url, enabled, updated_at
		FROM watched_addresses WHERE enabled = TRUE ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.WatchedAddress
	for rows.Next() {
		var w model.WatchedAddress
		if err := rows.Scan(&w.ID, &w.ChainID, &w.Address, &w.Label, &w.RiskLevel, &w.MinAlertAmount, &w.WebhookURL, &w.Enabled, &w.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (p *Postgres) UpsertWatchedAddress(ctx context.Context, w model.WatchedAddress) (*model.WatchedAddress, error) {
	w.Address = model.NormalizeAddr(w.Address)
	if w.RiskLevel == "" {
		w.RiskLevel = "medium"
	}
	if w.MinAlertAmount == "" {
		w.MinAlertAmount = "0"
	}
	err := p.pool.QueryRow(ctx, `
		INSERT INTO watched_addresses (chain_id, address, label, risk_level, min_alert_amount, webhook_url, enabled, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, TRUE, NOW())
		ON CONFLICT (chain_id, address) DO UPDATE SET
			label = EXCLUDED.label,
			risk_level = EXCLUDED.risk_level,
			min_alert_amount = EXCLUDED.min_alert_amount,
			webhook_url = EXCLUDED.webhook_url,
			enabled = TRUE,
			updated_at = NOW()
		RETURNING id, updated_at
	`, w.ChainID, w.Address, w.Label, w.RiskLevel, w.MinAlertAmount, w.WebhookURL).Scan(&w.ID, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	w.Enabled = true
	return &w, nil
}

func (p *Postgres) DeleteWatchedAddress(ctx context.Context, chainID uint64, address string) error {
	_, err := p.pool.Exec(ctx, `
		UPDATE watched_addresses SET enabled = FALSE, updated_at = NOW()
		WHERE chain_id = $1 AND address = $2
	`, chainID, model.NormalizeAddr(address))
	return err
}

func (p *Postgres) SaveAlert(ctx context.Context, a model.SecurityAlert) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO security_alerts (
			chain_id, block_number, block_time, tx_hash, edge_index,
			matched_address, direction, counterparty, token_address, amount_raw,
			edge_type, rule_name, risk_level
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		ON CONFLICT (chain_id, tx_hash, edge_index, matched_address, rule_name) DO NOTHING
	`, a.ChainID, a.BlockNumber, a.BlockTime, a.TxHash, a.EdgeIndex,
		a.MatchedAddress, a.Direction, a.Counterparty, a.TokenAddress, a.AmountRaw,
		a.EdgeType, a.RuleName, a.RiskLevel)
	return err
}

func (p *Postgres) ListRecentAlerts(ctx context.Context, address string, limit int) ([]model.SecurityAlert, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	var (
		rows pgx.Rows
		err  error
	)
	if address != "" {
		rows, err = p.pool.Query(ctx, `
			SELECT id, chain_id, block_number, block_time, tx_hash, edge_index,
			       matched_address, direction, counterparty, token_address, amount_raw,
			       edge_type, rule_name, risk_level, created_at
			FROM security_alerts WHERE matched_address = $1
			ORDER BY created_at DESC LIMIT $2
		`, model.NormalizeAddr(address), limit)
	} else {
		rows, err = p.pool.Query(ctx, `
			SELECT id, chain_id, block_number, block_time, tx_hash, edge_index,
			       matched_address, direction, counterparty, token_address, amount_raw,
			       edge_type, rule_name, risk_level, created_at
			FROM security_alerts ORDER BY created_at DESC LIMIT $1
		`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.SecurityAlert
	for rows.Next() {
		var a model.SecurityAlert
		if err := rows.Scan(
			&a.ID, &a.ChainID, &a.BlockNumber, &a.BlockTime, &a.TxHash, &a.EdgeIndex,
			&a.MatchedAddress, &a.Direction, &a.Counterparty, &a.TokenAddress, &a.AmountRaw,
			&a.EdgeType, &a.RuleName, &a.RiskLevel, &a.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (p *Postgres) GetLabelsMap(ctx context.Context, chainID uint64, addresses []string) (map[string]model.AddressLabel, error) {
	res := make(map[string]model.AddressLabel)
	if len(addresses) == 0 {
		return res, nil
	}
	norm := make([]string, len(addresses))
	for i, a := range addresses {
		norm[i] = model.NormalizeAddr(a)
	}
	rows, err := p.pool.Query(ctx, `
		SELECT chain_id, address, entity_name, category, is_stop_node
		FROM address_labels
		WHERE (chain_id = $1 OR chain_id = 0) AND address = ANY($2)
		ORDER BY chain_id ASC
	`, chainID, norm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var lbl model.AddressLabel
		if err := rows.Scan(&lbl.ChainID, &lbl.Address, &lbl.EntityName, &lbl.Category, &lbl.IsStopNode); err != nil {
			return nil, err
		}
		res[lbl.Address] = lbl
	}
	return res, rows.Err()
}
