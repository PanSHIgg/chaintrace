package rpcpool

import (
	"context"
	"encoding/json"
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
