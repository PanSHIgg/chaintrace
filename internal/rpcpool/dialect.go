package rpcpool

import (
	"context"
	"strings"

	"github.com/PanSHIgg/evm-sec-indexer/internal/config"
)

// Dialect abstracts L1/L2 chain-specific differences (finality resolution, tx-type handling).
type Dialect interface {
	Name() string
	ResolveFinalizedBlock(ctx context.Context, pool *Pool, latest uint64, cfg config.FinalityConfig) uint64
	IsSystemTx(txType uint8) bool
}

func NewDialect(name string) Dialect {
	switch strings.ToLower(name) {
	case "opstack":
		return &opStackDialect{}
	case "arbitrum":
		return &arbitrumDialect{}
	case "bsc":
		return &bscDialect{}
	default:
		return &ethereumDialect{}
	}
}

type ethereumDialect struct{}

func (d *ethereumDialect) Name() string           { return "ethereum" }
func (d *ethereumDialect) IsSystemTx(_ uint8) bool { return false }
func (d *ethereumDialect) ResolveFinalizedBlock(ctx context.Context, pool *Pool, latest uint64, cfg config.FinalityConfig) uint64 {
	return resolveFinalityCommon(ctx, pool, latest, cfg)
}

type bscDialect struct{}

func (d *bscDialect) Name() string           { return "bsc" }
func (d *bscDialect) IsSystemTx(_ uint8) bool { return false }
func (d *bscDialect) ResolveFinalizedBlock(ctx context.Context, pool *Pool, latest uint64, cfg config.FinalityConfig) uint64 {
	return resolveFinalityCommon(ctx, pool, latest, cfg)
}

type arbitrumDialect struct{}

func (d *arbitrumDialect) Name() string { return "arbitrum" }

// Arbitrum internal/system tx types: 0x6a (InternalTx), 0x64 (Deposit), 0x65 (Unsigned), 0x66 (Contract), 0x68 (Retryable).
func (d *arbitrumDialect) IsSystemTx(txType uint8) bool {
	return txType == 0x6a
}
func (d *arbitrumDialect) ResolveFinalizedBlock(ctx context.Context, pool *Pool, latest uint64, cfg config.FinalityConfig) uint64 {
	return resolveFinalityCommon(ctx, pool, latest, cfg)
}

type opStackDialect struct{}

func (d *opStackDialect) Name() string { return "opstack" }

// OP Stack (Base/Optimism) 0x7E is L1->L2 Deposit Tx; keep value transfers, skip zero-value L1 info system txs.
func (d *opStackDialect) IsSystemTx(txType uint8) bool {
	return txType == 0x7e
}
func (d *opStackDialect) ResolveFinalizedBlock(ctx context.Context, pool *Pool, latest uint64, cfg config.FinalityConfig) uint64 {
	return resolveFinalityCommon(ctx, pool, latest, cfg)
}

func resolveFinalityCommon(ctx context.Context, pool *Pool, latest uint64, cfg config.FinalityConfig) uint64 {
	switch cfg.Mode {
	case "finalized_tag":
		if num, err := pool.BlockNumberByTag(ctx, "finalized"); err == nil && num <= latest {
			return num
		}
	case "safe_tag":
		if num, err := pool.BlockNumberByTag(ctx, "safe"); err == nil && num <= latest {
			return num
		}
	}
	if latest > cfg.Confirmations {
		return latest - cfg.Confirmations
	}
	return 0
}
