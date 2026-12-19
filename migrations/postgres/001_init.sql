-- PostgreSQL OLTP Schema for Multi-EVM Security Indexer

CREATE TABLE IF NOT EXISTS chain_checkpoints (
    chain_id            BIGINT PRIMARY KEY,
    chain_name          TEXT NOT NULL,
    head_block          BIGINT NOT NULL DEFAULT 0,
    finalized_block     BIGINT NOT NULL DEFAULT 0,
    archived_block      BIGINT NOT NULL DEFAULT 0,
    head_hash           TEXT NOT NULL DEFAULT '',
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS canonical_blocks (
    chain_id            BIGINT NOT NULL,
    block_number        BIGINT NOT NULL,
    block_hash          TEXT NOT NULL,
    parent_hash         TEXT NOT NULL,
    block_time          TIMESTAMPTZ NOT NULL,
    is_finalized        BOOLEAN NOT NULL DEFAULT FALSE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (chain_id, block_number)
);

CREATE INDEX IF NOT EXISTS idx_canonical_blocks_hash
    ON canonical_blocks (chain_id, block_hash);

-- Watched accounts for real-time security monitoring
CREATE TABLE IF NOT EXISTS watched_addresses (
    id                  BIGSERIAL PRIMARY KEY,
    chain_id            BIGINT NOT NULL DEFAULT 0, -- 0 means all chains
    address             TEXT NOT NULL,
    label               TEXT NOT NULL DEFAULT '',
    risk_level          TEXT NOT NULL DEFAULT 'medium', -- low | medium | high | critical
    min_alert_amount    TEXT NOT NULL DEFAULT '0',
    webhook_url         TEXT NOT NULL DEFAULT '',
    enabled             BOOLEAN NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (chain_id, address)
);

CREATE INDEX IF NOT EXISTS idx_watched_addresses_addr
    ON watched_addresses (address) WHERE enabled = TRUE;

-- Entity labels and stop nodes (CEX hot wallets, DEX routers, mixers) for BFS pruning
CREATE TABLE IF NOT EXISTS address_labels (
    chain_id            BIGINT NOT NULL DEFAULT 0, -- 0 means applies to all chains
    address             TEXT NOT NULL,
    entity_name         TEXT NOT NULL,
    category            TEXT NOT NULL, -- cex | dex | bridge | mixer | hacker | protocol | contract
    is_stop_node        BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (chain_id, address)
);

-- Security alerts triggered by real-time monitor
CREATE TABLE IF NOT EXISTS security_alerts (
    id                  BIGSERIAL PRIMARY KEY,
    chain_id            BIGINT NOT NULL,
    block_number        BIGINT NOT NULL,
    block_time          TIMESTAMPTZ NOT NULL,
    tx_hash             TEXT NOT NULL,
    edge_index          INT NOT NULL,
    matched_address     TEXT NOT NULL,
    direction           TEXT NOT NULL, -- in | out
    counterparty        TEXT NOT NULL,
    token_address       TEXT NOT NULL,
    amount_raw          TEXT NOT NULL,
    edge_type           TEXT NOT NULL,
    rule_name           TEXT NOT NULL,
    risk_level          TEXT NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (chain_id, tx_hash, edge_index, matched_address, rule_name)
);

CREATE INDEX IF NOT EXISTS idx_security_alerts_time
    ON security_alerts (created_at DESC);

CREATE INDEX IF NOT EXISTS idx_security_alerts_addr
    ON security_alerts (matched_address, created_at DESC);

-- Seed common stop-node labels (DEX routers, mixers, bridges) for BFS pruning
INSERT INTO address_labels (chain_id, address, entity_name, category, is_stop_node) VALUES
    (1, '0x7a250d5630b4cf539739df2c5dacb4c659f2488d', 'Uniswap V2 Router', 'dex', TRUE),
    (1, '0x68b3465833fb72a70ecdf485e0e4c7bd8665fc45', 'Uniswap V3 Router 2', 'dex', TRUE),
    (1, '0xd90e2f925da726b50c4ed8d0fb90ad053324f31b', 'Tornado Cash Router', 'mixer', TRUE),
    (1, '0x28c6c06298d514db089934071355e5743bf21d60', 'Binance Hot Wallet 14', 'cex', TRUE),
    (56, '0x10ed43c718714eb63d5aa57b78b54704e256024e', 'PancakeSwap V2 Router', 'dex', TRUE),
    (42161, '0x8315177ab297ba92a06054ce80a67ed4dbd7ed3a', 'Arbitrum Bridge', 'bridge', TRUE),
    (8453, '0x49048044d57e1c92a77f79988d21fa8faf74e97e', 'Base Portal Bridge', 'bridge', TRUE)
ON CONFLICT DO NOTHING;
