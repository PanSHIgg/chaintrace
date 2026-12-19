# ChainTrace

**Multi-EVM Blockchain Security Indexer, Real-Time Account Monitor & Fund Flow Tracer.**

ChainTrace indexes multiple L1/L2 EVM networks over public RPC pools, normalizes Native / ERC-20 / ERC-721 / ERC-1155 transfers into unified fund-flow edges, monitors watched accounts in real time, and provides a Tenderly-style web explorer for block inspection, transaction analysis, security alerts, and N-hop fund-flow tracing.

---

## Screenshots

### Multi-Chain Block Explorer
Switch between **Ethereum**, **BNB Chain**, **Arbitrum One**, and **Base**, inspect live head/finalized heights, and drill into any block.

![Block Explorer](docs/screenshots/blocks.png)

### Block Transactions & Transaction Detail
Inspect block transactions with 4-byte method selectors, decoded transfer counts, EIP-1559 / L2 transaction types, execution status, gas usage, asset transfers, raw event logs, and raw calldata.

![Block Transactions](docs/screenshots/block-detail.png)

![Transaction Detail](docs/screenshots/tx-detail.png)

### Real-Time Account Monitor & Security Alerts
Manage watched accounts (per-chain or all-chains) with instant hot-reload via Redis Pub/Sub and view live inbound/outbound security alerts.

![Account Monitor](docs/screenshots/monitor.png)

### N-Hop Fund Flow Tracer
Run controlled outbound, inbound, or bidirectional BFS traces over ClickHouse dual-indexed edge tables with automatic stop-node pruning (CEX / DEX / Mixer) and interactive SVG graph visualization.

![Fund Flow Tracer](docs/screenshots/flow.png)

---

## Architecture

```text
[ Public RPC Pools: Ethereum (1) / BNB Chain (56) / Arbitrum (42161) / Base (8453) ]
                                        │
                          ┌─────────────▼─────────────┐
                          │  Go Syncer (Per-Chain)    │  Rate limit, circuit breaker,
                          │  & Reorg State Machine    │  adaptive getLogs + receipts fallback
                          └─────────────┬─────────────┘
                                        │
                   ┌────────────────────┼────────────────────┐
                   ▼                    ▼                    ▼
            [ PostgreSQL ]      [ Redpanda / Kafka ]    [ MinIO / S3 ]
            Checkpoints,         evm.edges.<cid>        Finalized raw logs
            Canonical Blocks,    evm.reorg.<cid>        (Zstd Parquet archive)
            Watched & Alerts            │
                         ┌──────────────┴──────────────┐
                         ▼                             ▼
                  [ Go Monitor ]              [ ClickHouse Sink ]
                  Redis Pub/Sub hot-reload    fund_edges (by from_addr)
                  Webhook & alert storage     fund_edges_by_to (MV by to_addr)
                         │                             │
                         └──────────────┬──────────────┘
                                        ▼
                                 [ Go REST API ]  (:8080)
                                        │
                                        ▼
                              [ Next.js Explorer ] (:3001)
```

### Tech Stack

| Component | Role |
| :--- | :--- |
| **Go (`cmd/indexer`)** | Modular monolith supporting `--role=all \| syncer \| sink \| monitor \| api` |
| **PostgreSQL 16** | Chain checkpoints, canonical block window (Reorg rollback), watched addresses, entity labels, alerts |
| **ClickHouse 24.8** | `ReplacingMergeTree` fund-flow edges + materialized view for fast outbound/inbound N-hop BFS |
| **Redpanda (Kafka API)** | Per-chain event streaming (`evm.edges.<chain_id>`, `evm.reorg.<chain_id>`) |
| **Redis 7** | Pub/Sub hot-reload for watched address changes |
| **MinIO (S3)** | Cold archival of finalized raw logs in Zstd-compressed Parquet |
| **Next.js 15 + Tailwind CSS** | Multi-chain block/tx explorer, account monitor UI, and interactive SVG fund-flow tracer |
| **Prometheus + Grafana** | Indexer lag, RPC 429/error rate, reorg depth, ingest throughput, alert metrics |

### Supported Chains (Default Config)

| Network | Chain ID | Layer | Native Asset | Config |
| :--- | :--- | :--- | :--- | :--- |
| **Ethereum** | `1` | L1 | ETH | `configs/chains.yaml` |
| **BNB Chain** | `56` | L1 | BNB | `configs/chains.yaml` |
| **Arbitrum One** | `42161` | L2 | ETH | `configs/chains.yaml` |
| **Base** | `8453` | L2 | ETH | `configs/chains.yaml` |

---

## Project Structure

```text
evm-sec-indexer/
├── cmd/indexer/               # Go entrypoint (--role, --config, --http-addr)
├── configs/chains.yaml        # Multi-chain public RPC pools, finality & batch settings
├── internal/
│   ├── rpcpool/               # Rate limiter, circuit breaker, adaptive getLogs, receipts fallback
│   ├── chain/                 # Per-chain supervisor, live syncer, Reorg parent-hash rollback
│   ├── decoder/               # Native + ERC-20 / ERC-721 / ERC-1155 -> FundFlowEdge
│   ├── bus/                   # Redpanda / Kafka producer & consumer
│   ├── storage/               # PostgreSQL, ClickHouse, MinIO Parquet archiver
│   ├── monitor/               # Real-time account matcher & Redis hot-reload
│   ├── api/                   # Explorer, Monitor, Alerts, and N-hop Flow Trace HTTP APIs
│   └── metrics/               # Prometheus instrumentation
├── migrations/
│   ├── postgres/001_init.sql  # PG schema & seed entity labels (stop nodes)
│   └── clickhouse/001_init.sql# ClickHouse fund_edges + reverse MV + bridge table
├── deploy/prometheus/         # Prometheus scrape config
├── web/                       # Next.js 15 frontend explorer (:3001)
├── docs/screenshots/          # UI screenshots
├── docker-compose.yml         # Full local infrastructure stack
└── Makefile                   # Common build, test, and run shortcuts
```

---

## Quick Start

### Prerequisites

- **Go** `1.22+`
- **Node.js** `20+` and **pnpm** `9+`
- **Docker** & **Docker Compose** (for PostgreSQL, ClickHouse, Redpanda, Redis, MinIO, Prometheus, Grafana)

### 1. Start Infrastructure

```bash
docker compose up -d
```

This starts all backing services and automatically applies PostgreSQL & ClickHouse schema migrations from `migrations/`:

| Service | Default Address |
| :--- | :--- |
| PostgreSQL | `localhost:5432` |
| ClickHouse | `localhost:9000` (Native) / `localhost:8123` (HTTP) |
| Redpanda (Kafka) | `localhost:19092` (Console: `http://localhost:8081`) |
| Redis | `localhost:6379` |
| MinIO | `localhost:9001` (API) / `http://localhost:9002` (Console) |
| Prometheus / Grafana | `http://localhost:9090` / `http://localhost:3000` |

### 2. Run the Go Indexer & API

```bash
go build -o bin/indexer ./cmd/indexer
./bin/indexer --config configs/chains.yaml --role all --http-addr :8080
```

Or run roles independently in production:

```bash
./bin/indexer --role syncer   # Multi-chain RPC sync + Reorg + Parquet archive
./bin/indexer --role sink     # Kafka -> ClickHouse batch writer
./bin/indexer --role monitor  # Real-time watched account matcher & alert engine
./bin/indexer --role api      # HTTP REST API & Prometheus /metrics (:8080)
```

### 3. Start the Next.js Explorer

```bash
cd web
pnpm install
pnpm build
pnpm start
```

Open **http://localhost:3001** in your browser. By default `web/next.config.ts` proxies `/api/*` requests to `http://127.0.0.1:8080/api/*` (configurable via `API_INTERNAL_URL`).

---

## REST API Overview

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/healthz` | Service health check |
| `GET` | `/metrics` | Prometheus metrics |
| `GET` | `/api/v1/explorer/chains` | Configured chains with live head/finalized block heights |
| `GET` | `/api/v1/explorer/blocks?chain_id=1&limit=30` | Recent indexed blocks with active tx and fund-edge counts |
| `GET` | `/api/v1/explorer/blocks/{number}?chain_id=1` | Block metadata and full transaction list |
| `GET` | `/api/v1/explorer/tx/{hash}?chain_id=1` | Transaction receipt, decoded transfers, raw logs, and calldata |
| `GET` | `/api/v1/watched` | List watched addresses |
| `POST` | `/api/v1/watched` | Add or update a watched address (triggers Redis hot-reload) |
| `DELETE` | `/api/v1/watched?chain_id=1&address=0x...` | Remove a watched address |
| `GET` | `/api/v1/alerts?address=&limit=50` | Query triggered security alerts |
| `GET` | `/api/v1/flow/trace?chain_id=1&address=0x...&direction=out&max_hops=2&hours=24&max_edges=100` | Execute N-hop BFS fund-flow trace |

---

## Testing

```bash
# Unit tests (config, RPC pool, decoder)
go test -race ./...

# Live public RPC integration tests across ETH, BSC, Arbitrum, and Base
LIVE_RPC=1 go test -v -race ./internal/rpcpool/...

# Storage integration tests (ClickHouse Reorg rollback + MinIO Parquet archive)
LIVE_E2E=1 go test -v -race ./internal/storage/...
```
