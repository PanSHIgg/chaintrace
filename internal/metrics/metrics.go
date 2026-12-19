package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	HeadLagBlocks = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "evm_indexer_head_lag_blocks",
		Help: "Number of blocks behind chain tip.",
	}, []string{"chain"})

	IndexedHeadBlock = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "evm_indexer_head_block",
		Help: "Latest indexed block number per chain.",
	}, []string{"chain"})

	FinalizedBlock = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "evm_indexer_finalized_block",
		Help: "Latest finalized block number per chain.",
	}, []string{"chain"})

	ReorgTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "evm_indexer_reorg_total",
		Help: "Total number of chain reorganizations detected.",
	}, []string{"chain"})

	EdgesDecodedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "evm_indexer_edges_decoded_total",
		Help: "Total number of fund flow edges decoded.",
	}, []string{"chain", "edge_type"})

	AlertsTriggeredTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "evm_indexer_alerts_triggered_total",
		Help: "Total number of security alerts triggered.",
	}, []string{"chain", "risk_level"})

	RPCRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "evm_indexer_rpc_requests_total",
		Help: "Total RPC calls by chain, method, and status.",
	}, []string{"chain", "method", "status"})

	RPCLatencySeconds = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "evm_indexer_rpc_latency_seconds",
		Help:    "RPC request latency in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"chain", "method"})

	AdaptiveLogRange = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "evm_indexer_adaptive_log_range",
		Help: "Current adaptive eth_getLogs block range per chain.",
	}, []string{"chain"})
)
