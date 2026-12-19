-- ClickHouse OLAP Schema for Multi-EVM Fund Flow Tracing

CREATE DATABASE IF NOT EXISTS evm_sec;

-- Primary fund flow edges table ordered by (chain_id, from_addr, block_time) for fast outbound BFS
-- Uses ReplacingMergeTree(version) so reorgs append is_reverted=1 rows without expensive mutations
CREATE TABLE IF NOT EXISTS evm_sec.fund_edges
(
    chain_id        UInt64,
    block_number    UInt64,
    block_hash      String,
    block_time      DateTime,
    tx_hash         String,
    edge_index      UInt32,
    from_addr       String,
    to_addr         String,
    token_addr      String,       -- '0x0000000000000000000000000000000000000000' for native
    amount_raw      UInt256,
    edge_type       LowCardinality(String), -- native | erc20 | erc721 | erc1155 | bridge
    tx_type         UInt8,
    status          LowCardinality(String), -- unconfirmed | finalized
    is_reverted     UInt8 DEFAULT 0,
    version         UInt64
)
ENGINE = ReplacingMergeTree(version)
PARTITION BY (chain_id, toYYYYMM(block_time))
ORDER BY (chain_id, from_addr, block_time, block_number, tx_hash, edge_index);

-- Secondary table ordered by (chain_id, to_addr, block_time) for fast inbound BFS
CREATE TABLE IF NOT EXISTS evm_sec.fund_edges_by_to
(
    chain_id        UInt64,
    block_number    UInt64,
    block_hash      String,
    block_time      DateTime,
    tx_hash         String,
    edge_index      UInt32,
    from_addr       String,
    to_addr         String,
    token_addr      String,
    amount_raw      UInt256,
    edge_type       LowCardinality(String),
    tx_type         UInt8,
    status          LowCardinality(String),
    is_reverted     UInt8 DEFAULT 0,
    version         UInt64
)
ENGINE = ReplacingMergeTree(version)
PARTITION BY (chain_id, toYYYYMM(block_time))
ORDER BY (chain_id, to_addr, block_time, block_number, tx_hash, edge_index);

CREATE MATERIALIZED VIEW IF NOT EXISTS evm_sec.mv_fund_edges_by_to
TO evm_sec.fund_edges_by_to
AS
SELECT
    chain_id, block_number, block_hash, block_time, tx_hash, edge_index,
    from_addr, to_addr, token_addr, amount_raw, edge_type, tx_type, status, is_reverted, version
FROM evm_sec.fund_edges;

-- Cross-chain bridge linkage table (L1 <-> L2 fund flow stitching)
CREATE TABLE IF NOT EXISTS evm_sec.bridge_edges
(
    bridge_name     LowCardinality(String),
    src_chain_id    UInt64,
    dst_chain_id    UInt64,
    src_tx_hash     String,
    dst_tx_hash     String,
    sender          String,
    recipient       String,
    token_addr      String,
    amount_raw      UInt256,
    block_time      DateTime,
    version         UInt64
)
ENGINE = ReplacingMergeTree(version)
PARTITION BY toYYYYMM(block_time)
ORDER BY (src_chain_id, sender, block_time, src_tx_hash);
