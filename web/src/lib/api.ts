export interface ExplorerChainInfo {
  chain_id: number;
  name: string;
  layer: string;
  native_symbol: string;
  head_block: number;
  finalized_block: number;
  head_hash: string;
  updated_at: string;
}

export interface ExplorerBlockSummary {
  chain_id: number;
  number: number;
  hash: string;
  parent_hash: string;
  timestamp: string;
  is_finalized: boolean;
  edge_count: number;
  tx_count: number;
}

export interface AddressLabel {
  chain_id: number;
  address: string;
  entity_name: string;
  category: string;
  is_stop_node: boolean;
}

export interface ExplorerTxSummary {
  hash: string;
  tx_index: number;
  from: string;
  to: string;
  value_wei: string;
  tx_type: number;
  method_selector: string;
  transfer_count: number;
}

export interface ExplorerBlockDetail {
  chain_id: number;
  chain_name: string;
  native_symbol: string;
  number: number;
  hash: string;
  parent_hash: string;
  timestamp: string;
  tx_count: number;
  edge_count: number;
  transactions: ExplorerTxSummary[];
  labels: Record<string, AddressLabel>;
}

export interface RawLog {
  Address: string;
  Topics: string[];
  Data: string;
  BlockNumber: number;
  BlockHash: string;
  TxHash: string;
  TxIndex: number;
  LogIndex: number;
}

export interface TxDetail {
  hash: string;
  block_number: number;
  block_hash: string;
  tx_index: number;
  from: string;
  to: string;
  contract_address?: string;
  value_wei: string;
  nonce: number;
  gas_limit: number;
  gas_used: number;
  gas_price_wei: string;
  effective_gas_price: string;
  tx_fee_wei: string;
  tx_type: number;
  status: "success" | "reverted" | "pending";
  method_selector: string;
  input: string;
  logs: RawLog[];
}

export interface FundFlowEdge {
  chain_id: number;
  block_number: number;
  tx_hash: string;
  edge_index: number;
  from: string;
  to: string;
  token: string;
  amount_raw: string;
  edge_type: string;
  tx_type: number;
  status: string;
}

export interface ExplorerTxResponse {
  chain_id: number;
  chain_name: string;
  native_symbol: string;
  block_time: string | null;
  tx: TxDetail;
  transfers: FundFlowEdge[];
  labels: Record<string, AddressLabel>;
}

export const CHAIN_META: Record<
  number,
  { label: string; color: string; symbol: string; layer: string }
> = {
  1: { label: "Ethereum", color: "#627eea", symbol: "ETH", layer: "L1" },
  56: { label: "BNB Chain", color: "#f3ba2f", symbol: "BNB", layer: "L1" },
  42161: { label: "Arbitrum One", color: "#28a0f0", symbol: "ETH", layer: "L2" },
  8453: { label: "Base", color: "#0052ff", symbol: "ETH", layer: "L2" },
};

export function shortHash(h?: string, head = 8, tail = 6): string {
  if (!h) return "-";
  if (h.length <= head + tail + 2) return h;
  return `${h.slice(0, head)}…${h.slice(-tail)}`;
}

export function formatWei(weiStr?: string, decimals = 6): string {
  if (!weiStr || weiStr === "0") return "0";
  try {
    const v = BigInt(weiStr);
    if (v === 0n) return "0";
    const base = 10n ** 18n;
    const whole = v / base;
    const frac = v % base;
    if (frac === 0n) return whole.toString();
    const fracStr = frac.toString().padStart(18, "0").slice(0, decimals).replace(/0+$/, "");
    if (!fracStr) return whole > 0n ? whole.toString() : "<0.000001";
    return `${whole.toString()}.${fracStr}`;
  } catch {
    return weiStr;
  }
}

export function formatGwei(weiStr?: string): string {
  if (!weiStr || weiStr === "0") return "0";
  try {
    const v = BigInt(weiStr);
    const whole = v / 1000000000n;
    const frac = (v % 1000000000n).toString().padStart(9, "0").slice(0, 3).replace(/0+$/, "");
    return frac ? `${whole}.${frac}` : whole.toString();
  } catch {
    return weiStr;
  }
}

export function formatTxType(t: number): string {
  switch (t) {
    case 0:
      return "Legacy (0x0)";
    case 1:
      return "EIP-2930 (0x1)";
    case 2:
      return "EIP-1559 (0x2)";
    case 3:
      return "Blob (0x3)";
    case 0x7e:
      return "OP Deposit (0x7e)";
    case 0x64:
      return "Arb Deposit (0x64)";
    case 0x6a:
      return "Arb Internal (0x6a)";
    default:
      return `Type 0x${t.toString(16)}`;
  }
}

export function timeAgo(iso?: string | null): string {
  if (!iso) return "-";
  const diffSec = Math.max(0, Math.floor((Date.now() - new Date(iso).getTime()) / 1000));
  if (diffSec < 60) return `${diffSec}s ago`;
  if (diffSec < 3600) return `${Math.floor(diffSec / 60)}m ago`;
  if (diffSec < 86400) return `${Math.floor(diffSec / 3600)}h ago`;
  return `${Math.floor(diffSec / 86400)}d ago`;
}

export async function fetchExplorerChains(): Promise<ExplorerChainInfo[]> {
  const res = await fetch("/api/v1/explorer/chains", { cache: "no-store" });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  const data = await res.json();
  return data.chains || [];
}

export async function fetchExplorerBlocks(chainId: number, limit = 30): Promise<ExplorerBlockSummary[]> {
  const res = await fetch(`/api/v1/explorer/blocks?chain_id=${chainId}&limit=${limit}`, { cache: "no-store" });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  const data = await res.json();
  return data.blocks || [];
}

export async function fetchBlockDetail(chainId: number, blockNumber: string): Promise<ExplorerBlockDetail> {
  const res = await fetch(`/api/v1/explorer/blocks/${blockNumber}?chain_id=${chainId}`, { cache: "no-store" });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}

export async function fetchTxDetail(chainId: number, txHash: string): Promise<ExplorerTxResponse> {
  const res = await fetch(`/api/v1/explorer/tx/${txHash}?chain_id=${chainId}`, { cache: "no-store" });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}

export interface WatchedAddress {
  id: number;
  chain_id: number;
  address: string;
  label: string;
  risk_level: string;
  min_alert_amount: string;
  webhook_url: string;
  enabled: boolean;
  updated_at: string;
}

export interface SecurityAlert {
  id: number;
  chain_id: number;
  block_number: number;
  block_time: string;
  tx_hash: string;
  edge_index: number;
  matched_address: string;
  direction: string;
  counterparty: string;
  token_address: string;
  amount_raw: string;
  edge_type: string;
  rule_name: string;
  risk_level: string;
  created_at: string;
}

export interface FlowGraphNode {
  address: string;
  hop: number;
  label?: AddressLabel;
  is_stop_node: boolean;
}

export interface FlowGraphResponse {
  chain_id: number;
  root: string;
  direction: string;
  max_hops: number;
  nodes: FlowGraphNode[];
  edges: FundFlowEdge[];
  truncated: boolean;
}

export async function fetchWatchedAddresses(): Promise<WatchedAddress[]> {
  const res = await fetch("/api/v1/watched", { cache: "no-store" });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  const data = await res.json();
  return data.watched || [];
}

export async function upsertWatchedAddress(payload: {
  chain_id: number;
  address: string;
  label: string;
  risk_level: string;
  min_alert_amount?: string;
  webhook_url?: string;
}): Promise<WatchedAddress> {
  const res = await fetch("/api/v1/watched", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw new Error(err.error || `HTTP ${res.status}`);
  }
  return res.json();
}

export async function deleteWatchedAddress(chainId: number, address: string): Promise<void> {
  const res = await fetch(
    `/api/v1/watched?chain_id=${chainId}&address=${encodeURIComponent(address)}`,
    { method: "DELETE" }
  );
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
}

export async function fetchAlerts(address = "", limit = 50): Promise<SecurityAlert[]> {
  const qs = new URLSearchParams({ limit: String(limit) });
  if (address.trim()) qs.set("address", address.trim());
  const res = await fetch(`/api/v1/alerts?${qs.toString()}`, { cache: "no-store" });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  const data = await res.json();
  return data.alerts || [];
}

export async function fetchFlowTrace(params: {
  chain_id: number;
  address: string;
  direction: "out" | "in" | "both";
  max_hops: number;
  hours: number;
  max_edges: number;
}): Promise<FlowGraphResponse> {
  const qs = new URLSearchParams({
    chain_id: String(params.chain_id),
    address: params.address.trim(),
    direction: params.direction,
    max_hops: String(params.max_hops),
    hours: String(params.hours),
    max_edges: String(params.max_edges),
  });
  const res = await fetch(`/api/v1/flow/trace?${qs.toString()}`, { cache: "no-store" });
  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw new Error(err.error || `HTTP ${res.status}`);
  }
  return res.json();
}
