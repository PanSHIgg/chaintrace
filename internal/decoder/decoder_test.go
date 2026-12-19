package decoder

import (
	"math/big"
	"testing"
	"time"

	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
	"github.com/PanSHIgg/evm-sec-indexer/internal/rpcpool"
)

func TestDecodeBlockNativeAndERC20(t *testing.T) {
	blk := &model.RawBlock{
		Header: model.BlockHeader{
			ChainID:   8453,
			Number:    25000000,
			Hash:      "0xabc",
			Timestamp: time.Unix(1730000000, 0).UTC(),
		},
		Txs: []model.RawTx{
			{
				Hash:    "0xtx1",
				From:    "0x1111111111111111111111111111111111111111",
				To:      "0x2222222222222222222222222222222222222222",
				Value:   big.NewInt(1500000000000000000),
				Type:    0x7e, // OP Stack Deposit Tx
				TxIndex: 0,
			},
			{
				Hash:    "0xtx2",
				From:    "0x1111111111111111111111111111111111111111",
				To:      "0x3333333333333333333333333333333333333333",
				Value:   big.NewInt(0),
				Type:    2,
				TxIndex: 1,
			},
		},
		Logs: []model.RawLog{
			{
				Address:     "0x833589fcd6edb6e08f4c7c32d4f71b54bda02913", // Base USDC
				Topics:      []string{TopicTransfer, "0x000000000000000000000000aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "0x000000000000000000000000bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
				Data:        "0x00000000000000000000000000000000000000000000000000000000000f4240", // 1_000_000
				BlockNumber: 25000000,
				BlockHash:   "0xabc",
				TxHash:      "0xtx2",
				LogIndex:    5,
			},
		},
	}

	edges := DecodeBlock("base", blk, rpcpool.NewDialect("opstack"), model.StatusUnconfirmed)
	if len(edges) != 2 {
		t.Fatalf("expected 2 edges (1 native + 1 erc20), got %d", len(edges))
	}
	if edges[0].EdgeType != model.EdgeTypeNative || edges[0].AmountRaw != "1500000000000000000" || edges[0].TxType != 0x7e {
		t.Fatalf("unexpected native edge: %+v", edges[0])
	}
	if edges[1].EdgeType != model.EdgeTypeERC20 || edges[1].AmountRaw != "1000000" ||
		edges[1].From != "0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" ||
		edges[1].To != "0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb" {
		t.Fatalf("unexpected erc20 edge: %+v", edges[1])
	}
}
