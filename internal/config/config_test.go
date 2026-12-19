package config

import (
	"path/filepath"
	"testing"
)

func TestLoadDefaultChainsConfig(t *testing.T) {
	cfg, err := Load(filepath.Join("..", "..", "configs", "chains.yaml"))
	if err != nil {
		t.Fatalf("Load chains.yaml failed: %v", err)
	}
	if len(cfg.Chains) != 4 {
		t.Fatalf("expected 4 chains (ETH, BSC, Arbitrum, Base), got %d", len(cfg.Chains))
	}
	expected := map[uint64]string{
		1:     "ethereum",
		56:    "bsc",
		42161: "arbitrum",
		8453:  "base",
	}
	for _, c := range cfg.Chains {
		if expected[c.ChainID] != c.Name {
			t.Fatalf("unexpected chain entry: id=%d name=%s", c.ChainID, c.Name)
		}
		if len(c.RPCEndpoints) < 3 {
			t.Fatalf("chain %s should have at least 3 public RPC endpoints", c.Name)
		}
	}
}
