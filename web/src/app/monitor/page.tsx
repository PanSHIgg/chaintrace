"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { FormEvent, Suspense, useCallback, useEffect, useState } from "react";
import { ChainLogo } from "@/components/ChainLogo";
import { AssetLogo } from "@/components/AssetLogo";
import { CopyHash } from "@/components/CopyBadge";
import { TopNav } from "@/components/TopNav";
import {
  CHAIN_META,
  SecurityAlert,
  WatchedAddress,
  deleteWatchedAddress,
  fetchAlerts,
  fetchWatchedAddresses,
  shortHash,
  timeAgo,
  upsertWatchedAddress,
} from "@/lib/api";
import { describeAsset } from "@/lib/entities";

function riskBadgeClass(risk: string): string {
  switch (risk) {
    case "critical":
      return "border-rose-500/30 bg-rose-950/50 text-rose-400";
    case "high":
      return "border-orange-500/30 bg-orange-950/50 text-orange-400";
    case "medium":
      return "border-amber-500/30 bg-amber-950/50 text-amber-400";
    default:
      return "border-zinc-700 bg-zinc-900 text-zinc-400";
  }
}

function MonitorPageInner() {
  const searchParams = useSearchParams();
  const chainId = Number(searchParams.get("chain_id")) || 1;

  const [watched, setWatched] = useState<WatchedAddress[]>([]);
  const [alerts, setAlerts] = useState<SecurityAlert[]>([]);
  const [filterAddr, setFilterAddr] = useState("");
  const [autoRefresh, setAutoRefresh] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [formAddr, setFormAddr] = useState("");
  const [formChain, setFormChain] = useState<number>(chainId);
  const [formLabel, setFormLabel] = useState("");
  const [formRisk, setFormRisk] = useState("high");
  const [saving, setSaving] = useState(false);

  const loadAll = useCallback(async () => {
    try {
      const [wList, aList] = await Promise.all([
        fetchWatchedAddresses(),
        fetchAlerts(filterAddr, 80),
      ]);
      setWatched(wList);
      setAlerts(aList);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load monitor data");
    }
  }, [filterAddr]);

  useEffect(() => {
    loadAll();
  }, [loadAll]);

  useEffect(() => {
    if (!autoRefresh) return;
    const t = setInterval(loadAll, 5000);
    return () => clearInterval(t);
  }, [autoRefresh, loadAll]);

  async function handleAdd(e: FormEvent) {
    e.preventDefault();
    if (!formAddr.trim()) return;
    setSaving(true);
    try {
      await upsertWatchedAddress({
        chain_id: formChain,
        address: formAddr.trim(),
        label: formLabel.trim() || "Watched Account",
        risk_level: formRisk,
        webhook_url: "",
      });
      setFormAddr("");
      setFormLabel("");
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to add address");
    } finally {
      setSaving(false);
    }
  }

  async function handleRemove(cid: number, addr: string) {
    try {
      await deleteWatchedAddress(cid, addr);
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to remove address");
    }
  }

  return (
    <div className="min-h-screen">
      <TopNav chainId={chainId} />

      <main className="mx-auto max-w-[1400px] px-5 py-6">
        <div className="mb-5 flex flex-wrap items-center justify-between gap-4">
          <h1 className="text-lg font-semibold tracking-tight text-zinc-100">
            Account Monitor & Alerts
          </h1>

          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={() => setAutoRefresh((v) => !v)}
              className={`flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs font-medium transition-colors ${
                autoRefresh
                  ? "border-[#242429] bg-[#111114] text-zinc-200"
                  : "border-[#242429] bg-transparent text-zinc-500"
              }`}
            >
              <span
                className={`h-1.5 w-1.5 rounded-full ${
                  autoRefresh ? "bg-emerald-500" : "bg-zinc-600"
                }`}
              />
              {autoRefresh ? "Live (5s)" : "Paused"}
            </button>
            <button
              type="button"
              onClick={loadAll}
              className="rounded-md border border-[#242429] bg-[#111114] px-2.5 py-1 text-xs font-medium text-zinc-300 transition-colors hover:border-zinc-600 hover:text-zinc-100"
            >
              Refresh
            </button>
          </div>
        </div>

        {error && (
          <div className="mb-4 rounded-md border border-rose-500/30 bg-rose-950/30 px-3.5 py-2.5 text-xs text-rose-300">
            {error}
          </div>
        )}

        {/* Add Watched Address Bar */}
        <form
          onSubmit={handleAdd}
          className="mb-5 grid grid-cols-1 gap-2.5 rounded-lg border border-[#242429] bg-[#111114] p-3 md:grid-cols-12"
        >
          <input
            type="text"
            required
            value={formAddr}
            onChange={(e) => setFormAddr(e.target.value)}
            placeholder="0x... address to watch"
            className="rounded-md border border-[#242429] bg-[#09090b] px-3 py-1.5 font-mono text-xs text-zinc-100 placeholder-zinc-500 focus:border-zinc-500 focus:outline-none md:col-span-4"
          />
          <select
            value={formChain}
            onChange={(e) => setFormChain(Number(e.target.value))}
            className="rounded-md border border-[#242429] bg-[#09090b] px-2.5 py-1.5 text-xs text-zinc-200 focus:border-zinc-500 focus:outline-none md:col-span-2"
          >
            <option value={0}>All Chains</option>
            <option value={1}>Ethereum</option>
            <option value={56}>BNB Chain</option>
            <option value={42161}>Arbitrum One</option>
            <option value={8453}>Base</option>
          </select>
          <input
            type="text"
            value={formLabel}
            onChange={(e) => setFormLabel(e.target.value)}
            placeholder="Label (e.g. Treasury)"
            className="rounded-md border border-[#242429] bg-[#09090b] px-3 py-1.5 text-xs text-zinc-100 placeholder-zinc-500 focus:border-zinc-500 focus:outline-none md:col-span-2"
          />
          <select
            value={formRisk}
            onChange={(e) => setFormRisk(e.target.value)}
            className="rounded-md border border-[#242429] bg-[#09090b] px-2.5 py-1.5 text-xs text-zinc-200 focus:border-zinc-500 focus:outline-none md:col-span-2"
          >
            <option value="critical">Critical</option>
            <option value="high">High</option>
            <option value="medium">Medium</option>
            <option value="low">Low</option>
          </select>
          <button
            type="submit"
            disabled={saving}
            className="rounded-md bg-zinc-100 px-3.5 py-1.5 text-xs font-medium text-zinc-950 transition-colors hover:bg-white disabled:opacity-50 md:col-span-2"
          >
            {saving ? "Adding..." : "Add Address"}
          </button>
        </form>

        <div className="grid grid-cols-1 gap-5 lg:grid-cols-12">
          {/* Left: Watched Addresses */}
          <section className="overflow-hidden rounded-lg border border-[#242429] bg-[#111114] lg:col-span-4">
            <div className="flex items-center justify-between border-b border-[#242429] bg-[#141418] px-4 py-2.5">
              <h2 className="text-[11px] font-medium text-zinc-400">
                Watched Addresses ({watched.length})
              </h2>
              {filterAddr && (
                <button
                  type="button"
                  onClick={() => setFilterAddr("")}
                  className="text-[11px] text-blue-400 hover:underline"
                >
                  Clear filter
                </button>
              )}
            </div>
            <div className="divide-y divide-[#1c1c21]">
              {watched.length === 0 ? (
                <div className="p-6 text-center text-xs text-zinc-500">
                  No watched addresses.
                </div>
              ) : (
                watched.map((w) => {
                  const meta = w.chain_id === 0 ? null : CHAIN_META[w.chain_id];
                  const activeFilter = filterAddr === w.address;
                  return (
                    <div
                      key={`${w.chain_id}-${w.address}`}
                      className={`p-3.5 transition-colors ${activeFilter ? "bg-[#18181d]" : "hover:bg-[#15151a]"}`}
                    >
                      <div className="mb-1.5 flex items-center justify-between gap-2">
                        <span className="text-xs font-medium text-zinc-100">
                          {w.label || "Unnamed"}
                        </span>
                        <div className="flex items-center gap-1.5">
                          <span className="inline-flex items-center gap-1 rounded border border-[#242429] bg-[#09090b] px-1.5 py-0.5 text-[10px] text-zinc-400">
                            {w.chain_id !== 0 && <ChainLogo chainId={w.chain_id} size={11} />}
                            {meta ? meta.label : "All"}
                          </span>
                          <span
                            className={`rounded border px-1.5 py-0.5 text-[10px] font-medium uppercase ${riskBadgeClass(
                              w.risk_level
                            )}`}
                          >
                            {w.risk_level}
                          </span>
                        </div>
                      </div>
                      <div className="mb-2">
                        <CopyHash value={w.address} chainId={w.chain_id || chainId} />
                      </div>
                      <div className="flex items-center gap-3 text-[11px]">
                        <button
                          type="button"
                          onClick={() => setFilterAddr(activeFilter ? "" : w.address)}
                          className="text-zinc-400 transition-colors hover:text-zinc-100"
                        >
                          {activeFilter ? "Show all" : "Filter alerts"}
                        </button>
                        <Link
                          href={`/flow?chain_id=${w.chain_id || chainId}&address=${w.address}`}
                          className="text-blue-400 transition-colors hover:text-blue-300"
                        >
                          Trace flow →
                        </Link>
                        <button
                          type="button"
                          onClick={() => handleRemove(w.chain_id, w.address)}
                          className="ml-auto text-zinc-500 transition-colors hover:text-rose-400"
                        >
                          Remove
                        </button>
                      </div>
                    </div>
                  );
                })
              )}
            </div>
          </section>

          {/* Right: Live Security Alerts */}
          <section className="overflow-hidden rounded-lg border border-[#242429] bg-[#111114] lg:col-span-8">
            <div className="flex items-center justify-between border-b border-[#242429] bg-[#141418] px-4 py-2.5">
              <h2 className="text-[11px] font-medium text-zinc-400">
                Alerts ({alerts.length})
              </h2>
              {filterAddr && (
                <span className="font-mono text-[11px] text-zinc-400">
                  Filter: {shortHash(filterAddr)}
                </span>
              )}
            </div>
            <div className="overflow-x-auto">
              <table className="w-full text-left text-xs">
                <thead className="border-b border-[#242429] bg-[#141418] text-[11px] text-zinc-500">
                  <tr>
                    <th className="px-4 py-2.5 font-medium">Severity</th>
                    <th className="px-4 py-2.5 font-medium">Chain</th>
                    <th className="px-4 py-2.5 font-medium">Dir</th>
                    <th className="px-4 py-2.5 font-medium">Matched / Counterparty</th>
                    <th className="px-4 py-2.5 font-medium">Asset</th>
                    <th className="px-4 py-2.5 font-medium">Amount</th>
                    <th className="px-4 py-2.5 text-right font-medium">Tx / Age</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[#1c1c21]">
                  {alerts.length === 0 ? (
                    <tr>
                      <td colSpan={7} className="px-4 py-10 text-center text-zinc-500">
                        No alerts yet.
                      </td>
                    </tr>
                  ) : (
                    alerts.map((a) => {
                      const cm = CHAIN_META[a.chain_id];
                      const asset = describeAsset(
                        a.chain_id,
                        a.token_address,
                        a.edge_type,
                        a.amount_raw,
                        cm?.symbol || "ETH"
                      );
                      return (
                        <tr key={a.id} className="transition-colors hover:bg-[#18181d]">
                          <td className="px-4 py-2.5">
                            <span
                              className={`rounded border px-1.5 py-0.5 text-[10px] font-medium uppercase ${riskBadgeClass(
                                a.risk_level
                              )}`}
                            >
                              {a.risk_level}
                            </span>
                          </td>
                          <td className="px-4 py-2.5 whitespace-nowrap text-zinc-300">
                            <span className="inline-flex items-center gap-1.5">
                              <ChainLogo chainId={a.chain_id} size={14} />
                              <span>{cm?.label || a.chain_id}</span>
                            </span>
                          </td>
                          <td className="px-4 py-2.5">
                            <span
                              className={`font-mono text-[11px] font-medium uppercase ${
                                a.direction === "out" ? "text-rose-400" : "text-emerald-400"
                              }`}
                            >
                              {a.direction}
                            </span>
                          </td>
                          <td className="px-4 py-2.5">
                            <div className="flex flex-col gap-0.5">
                              <CopyHash value={a.matched_address} chainId={a.chain_id} />
                              <span className="font-mono text-[10px] text-zinc-500">
                                ↔ <CopyHash value={a.counterparty} chainId={a.chain_id} />
                              </span>
                            </div>
                          </td>
                          <td className="px-4 py-2.5">
                            <div className="flex items-center gap-1.5">
                              <AssetLogo chainId={a.chain_id} edgeType={a.edge_type} entity={asset.entity} size={15} />
                              <div>
                                <div className="font-medium text-zinc-200">{asset.label}</div>
                                <div className="text-[10px] text-zinc-500">{asset.action}</div>
                              </div>
                            </div>
                          </td>
                          <td className="px-4 py-2.5 font-mono tabular-nums">
                            <div className="text-zinc-200">{asset.formattedAmount}</div>
                            <div className="text-[10px] uppercase text-zinc-500">
                              {a.edge_type}
                            </div>
                          </td>
                          <td className="px-4 py-2.5 text-right">
                            <Link
                              href={`/tx/${a.tx_hash}?chain_id=${a.chain_id}`}
                              className="block font-mono text-blue-400 hover:text-blue-300 hover:underline"
                            >
                              {shortHash(a.tx_hash, 8, 6)}
                            </Link>
                            <span className="text-[10px] tabular-nums text-zinc-500">
                              {timeAgo(a.block_time)}
                            </span>
                          </td>
                        </tr>
                      );
                    })
                  )}
                </tbody>
              </table>
            </div>
          </section>
        </div>
      </main>
    </div>
  );
}

export default function MonitorPage() {
  return (
    <Suspense fallback={<div className="p-8 text-xs text-zinc-500">Loading...</div>}>
      <MonitorPageInner />
    </Suspense>
  );
}
