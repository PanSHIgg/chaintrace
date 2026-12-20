package rpcpool

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/PanSHIgg/evm-sec-indexer/internal/config"
)

func TestPoolCircuitBreakerFailover(t *testing.T) {
	var badCalls atomic.Int32
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		badCalls.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer badSrv.Close()

	goodSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"result":  "0x10",
		})
	}))
	defer goodSrv.Close()

	pool, err := NewPool(config.ChainConfig{
		ChainID: 1,
		Name:    "test-eth",
		Sync:    config.SyncConfig{MinLogRange: 1, MaxLogRange: 10},
		RPCEndpoints: []config.RPCConfig{
			{URL: badSrv.URL, QPS: 50, Weight: 10},
			{URL: goodSrv.URL, QPS: 50, Weight: 10},
		},
	})
	if err != nil {
		t.Fatalf("NewPool failed: %v", err)
	}

	num, err := pool.BlockNumber(context.Background())
	if err != nil {
		t.Fatalf("BlockNumber failed: %v", err)
	}
	if num != 16 {
		t.Fatalf("expected block 16, got %d", num)
	}
}

func TestGetBlockByNumberSupportsHashAndFullTransactions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Params []any `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		fullTxs, _ := req.Params[1].(bool)

		var transactions any
		if fullTxs {
			transactions = []map[string]any{
				{
					"hash":             "0x3333",
					"from":             "0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
					"to":               "0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
					"value":            "0x2a",
					"type":             "0x2",
					"input":            "0xabcdef",
					"transactionIndex": "0x0",
				},
			}
		} else {
			transactions = []string{"0x3333"}
		}

		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"result": map[string]any{
				"number":       "0x64",
				"hash":         "0x1111",
				"parentHash":   "0x2222",
				"timestamp":    "0x65",
				"transactions": transactions,
			},
		})
	}))
	defer srv.Close()

	pool, err := NewPool(config.ChainConfig{
		ChainID: 1,
		Name:    "test-eth",
		Sync:    config.SyncConfig{MinLogRange: 1, MaxLogRange: 10},
		RPCEndpoints: []config.RPCConfig{
			{URL: srv.URL, QPS: 100, Weight: 10},
		},
	})
	if err != nil {
		t.Fatalf("NewPool failed: %v", err)
	}

	headerOnly, err := pool.GetBlockByNumber(context.Background(), 100, false)
	if err != nil {
		t.Fatalf("GetBlockByNumber header-only failed: %v", err)
	}
	if headerOnly.Header.Number != 100 || headerOnly.Header.Hash != "0x1111" {
		t.Fatalf("unexpected header-only block: %+v", headerOnly.Header)
	}
	if len(headerOnly.Txs) != 0 {
		t.Fatalf("expected no decoded transactions in header-only mode, got %d", len(headerOnly.Txs))
	}

	full, err := pool.GetBlockByNumber(context.Background(), 100, true)
	if err != nil {
		t.Fatalf("GetBlockByNumber full transactions failed: %v", err)
	}
	if len(full.Txs) != 1 {
		t.Fatalf("expected one decoded transaction, got %d", len(full.Txs))
	}
	if full.Txs[0].Hash != "0x3333" || full.Txs[0].Value.Cmp(big.NewInt(42)) != 0 || full.Txs[0].Type != 2 {
		t.Fatalf("unexpected decoded transaction: %+v", full.Txs[0])
	}
}

func TestPoolAdaptiveGetLogsRange(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Params []map[string]any `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		from, _ := ParseHexUint64(req.Params[0]["fromBlock"].(string))
		to, _ := ParseHexUint64(req.Params[0]["toBlock"].(string))
		if to-from+1 > 2 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"error":   map[string]any{"code": -32005, "message": "query returned more than 10000 results"},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"result": []map[string]any{
				{
					"address":          "0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
					"topics":           []string{"0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"},
					"data":             "0x01",
					"blockNumber":      FormatHexUint64(from),
					"blockHash":        "0x1111",
					"transactionHash":  "0x2222",
					"transactionIndex": "0x0",
					"logIndex":         "0x0",
				},
			},
		})
	}))
	defer srv.Close()

	pool, err := NewPool(config.ChainConfig{
		ChainID: 8453,
		Name:    "test-base",
		Sync:    config.SyncConfig{MinLogRange: 1, MaxLogRange: 8},
		RPCEndpoints: []config.RPCConfig{
			{URL: srv.URL, QPS: 100, Weight: 10},
		},
	})
	if err != nil {
		t.Fatalf("NewPool failed: %v", err)
	}

	logs, err := pool.GetLogsAdaptive(context.Background(), 100, 105, nil)
	if err != nil {
		t.Fatalf("GetLogsAdaptive failed: %v", err)
	}
	if len(logs) != 3 {
		t.Fatalf("expected 3 logs across 3 halved chunks (100-101, 102-103, 104-105), got %d", len(logs))
	}
	if pool.CurrentLogRange() > 2 {
		t.Fatalf("expected adaptive range to shrink to <=2, got %d", pool.CurrentLogRange())
	}
}
