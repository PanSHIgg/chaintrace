"use client";

import Link from "next/link";
import { useParams, useSearchParams } from "next/navigation";
import { Suspense, useEffect, useState } from "react";
import { ChainLogo } from "@/components/ChainLogo";
import { CopyHash } from "@/components/CopyBadge";
import { AssetLogo } from "@/components/AssetLogo";
import { MethodBadge } from "@/components/MethodBadge";
import { TopNav } from "@/components/TopNav";
import {
  CHAIN_META,
  ExplorerTxResponse,
  fetchTxDetail,
  formatGwei,
  formatTxType,
  formatWei,
  shortHash,
  timeAgo,
} from "@/lib/api";
import { describeAsset } from "@/lib/entities";

type Tab = "transfers" | "logs" | "input";

function TxDetailInner() {
  const params = useParams<{ hash: string }>();
  const searchParams = useSearchParams();
  const chainId = Number(searchParams.get("chain_id")) || 1;
  const txHash = params.hash;

  const [data, setData] = useState<ExplorerTxResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [tab, setTab] = useState<Tab>("transfers");

  useEffect(() => {
    setLoading(true);
    setError(null);
    fetchTxDetail(chainId, txHash)
      .then(setData)
      .catch((err) => setError(err instanceof Error ? err.message : "Failed to load transaction"))
      .finally(() => setLoading(false));
  }, [chainId, txHash]);

  const meta = CHAIN_META[chainId] || { label: `Chain #${chainId}`, color: "#71717a", symbol: "ETH", layer: "EVM" };
  const tx = data?.tx;
  const gasPct =
    tx && tx.gas_limit > 0
      ? Math.min(100, Math.round((tx.gas_used / tx.gas_limit) * 100))
      : 0;

  return (
    <div className="min-h-screen">
      <TopNav chainId={chainId} />

      <main className="mx-auto max-w-[1400px] px-5 py-6">
        <div className="mb-4 flex flex-wrap items-center gap-2 text-xs text-zinc-500">
          <Link href={`/?chain_id=${chainId}`} className="inline-flex items-center gap-1.5 hover:text-zinc-200">
            <ChainLogo chainId={chainId} size={14} />
            <span>{meta.label}</span>
          </Link>
          <span>/</span>
          {tx?.block_number ? (
            <>
              <Link
                href={`/blocks/${tx.block_number}?chain_id=${chainId}`}
                className="font-mono hover:text-zinc-200"
              >
                #{tx.block_number.toLocaleString()}
              </Link>
              <span>/</span>
            </>
          ) : null}
          <span className="font-mono text-zinc-200">{shortHash(txHash, 10, 8)}</span>
        </div>

        {loading && (
          <div className="rounded-lg border border-[#242429] bg-[#111114] p-10 text-center text-xs text-zinc-500">
            Loading transaction...
          </div>
        )}

        {error && (
          <div className="rounded-md border border-rose-500/30 bg-rose-950/30 p-3.5 text-xs text-rose-300">
            {error}
          </div>
        )}

        {data && tx && (
          <>
            <div className="mb-5 rounded-lg border border-[#242429] bg-[#111114] p-4">
              <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                <div className="flex flex-wrap items-center gap-2.5">
                  {tx.status === "success" ? (
                    <span className="inline-flex items-center gap-1.5 rounded border border-emerald-500/30 bg-emerald-950/40 px-2 py-0.5 text-[11px] font-medium text-emerald-400">
                      <span className="h-1.5 w-1.5 rounded-full bg-emerald-400" />
                      Success
                    </span>
                  ) : tx.status === "reverted" ? (
                    <span className="inline-flex items-center gap-1.5 rounded border border-rose-500/30 bg-rose-950/40 px-2 py-0.5 text-[11px] font-medium text-rose-400">
                      <span className="h-1.5 w-1.5 rounded-full bg-rose-400" />
                      Reverted
                    </span>
                  ) : (
                    <span className="inline-flex items-center gap-1.5 rounded border border-amber-500/30 bg-amber-950/40 px-2 py-0.5 text-[11px] font-medium text-amber-400">
                      Pending
                    </span>
                  )}
                  <CopyHash value={tx.hash} full />
                </div>
                <div className="flex items-center gap-2 text-[11px] text-zinc-400">
                  <span className="rounded border border-[#242429] bg-[#09090b] px-2 py-0.5 font-mono">
                    {formatTxType(tx.tx_type)}
                  </span>
                  {tx.method_selector && <MethodBadge selector={tx.method_selector} />}
                </div>
              </div>

              <div className="grid grid-cols-1 gap-4 border-t border-[#1c1c21] pt-4 text-xs md:grid-cols-2">
                <div className="space-y-2.5">
                  <div className="flex justify-between gap-4">
                    <span className="text-zinc-500">Block</span>
                    <Link
                      href={`/blocks/${tx.block_number}?chain_id=${chainId}`}
                      className="font-mono text-blue-400 hover:underline"
                    >
                      #{tx.block_number.toLocaleString()} (Index {tx.tx_index})
                    </Link>
                  </div>
                  <div className="flex justify-between gap-4">
                    <span className="text-zinc-500">Timestamp</span>
                    <span className="font-mono text-zinc-200">
                      {data.block_time
                        ? `${timeAgo(data.block_time)} · ${new Date(data.block_time).toLocaleString()}`
                        : "—"}
                    </span>
                  </div>
                  <div className="flex justify-between gap-4">
                    <span className="text-zinc-500">From</span>
                    <CopyHash value={tx.from} label={data.labels?.[tx.from]} chainId={chainId} />
                  </div>
                  <div className="flex justify-between gap-4">
                    <span className="text-zinc-500">To</span>
                    <CopyHash value={tx.to || tx.contract_address} label={data.labels?.[tx.to]} chainId={chainId} />
                  </div>
                </div>

                <div className="space-y-2.5">
                  <div className="flex justify-between gap-4">
                    <span className="text-zinc-500">Value</span>
                    <span className="font-mono font-medium tabular-nums text-zinc-100">
                      {formatWei(tx.value_wei, 8)} {data.native_symbol}
                    </span>
                  </div>
                  <div className="flex justify-between gap-4">
                    <span className="text-zinc-500">Transaction Fee</span>
                    <span className="font-mono tabular-nums text-zinc-200">
                      {formatWei(tx.tx_fee_wei, 8)} {data.native_symbol}
                    </span>
                  </div>
                  <div className="flex justify-between gap-4">
                    <span className="text-zinc-500">Effective Gas Price</span>
                    <span className="font-mono tabular-nums text-zinc-200">
                      {formatGwei(tx.effective_gas_price)} Gwei
                    </span>
                  </div>
                  <div>
                    <div className="mb-1 flex justify-between gap-4">
                      <span className="text-zinc-500">Gas Usage</span>
                      <span className="font-mono tabular-nums text-zinc-200">
                        {tx.gas_used.toLocaleString()} / {tx.gas_limit.toLocaleString()} ({gasPct}%)
                      </span>
                    </div>
                    <div className="h-1 w-full overflow-hidden rounded-full bg-zinc-800">
                      <div
                        className="h-full rounded-full bg-zinc-300"
                        style={{ width: `${gasPct}%` }}
                      />
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div className="mb-4 flex items-center gap-1 border-b border-[#242429]">
              {(
                [
                  { id: "transfers", label: `Asset Transfers (${data.transfers?.length || 0})` },
                  { id: "logs", label: `Event Logs (${tx.logs?.length || 0})` },
                  { id: "input", label: "Input Data" },
                ] as { id: Tab; label: string }[]
              ).map((t) => (
                <button
                  key={t.id}
                  type="button"
                  onClick={() => setTab(t.id)}
                  className={`border-b-2 px-3.5 py-2 text-xs font-medium transition-colors ${
                    tab === t.id
                      ? "border-zinc-100 text-zinc-100"
                      : "border-transparent text-zinc-500 hover:text-zinc-300"
                  }`}
                >
                  {t.label}
                </button>
              ))}
            </div>

            {tab === "transfers" && (
              <div className="overflow-hidden rounded-lg border border-[#242429] bg-[#111114]">
                <div className="overflow-x-auto">
                  <table className="w-full text-left text-xs">
                    <thead className="border-b border-[#242429] bg-[#141418] text-[11px] text-zinc-500">
                      <tr>
                        <th className="px-4 py-2.5 font-medium">Type</th>
                        <th className="px-4 py-2.5 font-medium">From</th>
                        <th className="px-4 py-2.5 font-medium">To</th>
                        <th className="px-4 py-2.5 font-medium">Token</th>
                        <th className="px-4 py-2.5 text-right font-medium">Amount</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-[#1c1c21]">
                      {!data.transfers || data.transfers.length === 0 ? (
                        <tr>
                          <td colSpan={5} className="px-4 py-8 text-center text-zinc-500">
                            No decoded asset transfers.
                          </td>
                        </tr>
                      ) : (
                        data.transfers.map((tr) => {
                          const asset = describeAsset(
                            chainId,
                            tr.token,
                            tr.edge_type,
                            tr.amount_raw,
                            data.native_symbol
                          );
                          return (
                            <tr key={`${tr.tx_hash}-${tr.edge_index}`} className="hover:bg-[#18181d]">
                              <td className="px-4 py-2.5">
                                <span className="rounded border border-[#242429] bg-[#09090b] px-1.5 py-0.5 font-mono text-[10px] uppercase text-zinc-300">
                                  {asset.action}
                                </span>
                              </td>
                              <td className="px-4 py-2.5">
                                <CopyHash value={tr.from} label={data.labels?.[tr.from]} chainId={chainId} />
                              </td>
                              <td className="px-4 py-2.5">
                                <CopyHash value={tr.to} label={data.labels?.[tr.to]} chainId={chainId} />
                              </td>
                              <td className="px-4 py-2.5">
                                <div className="flex items-center gap-1.5">
                                  <AssetLogo chainId={chainId} edgeType={tr.edge_type} entity={asset.entity} size={15} />
                                  <span className="font-mono text-zinc-200">{asset.label}</span>
                                </div>
                              </td>
                              <td className="px-4 py-2.5 text-right font-mono tabular-nums text-zinc-200">
                                {asset.formattedAmount} <span className="text-zinc-500">{asset.label}</span>
                              </td>
                            </tr>
                          );
                        })
                      )}
                    </tbody>
                  </table>
                </div>
              </div>
            )}

            {tab === "logs" && (
              <div className="space-y-2.5">
                {!tx.logs || tx.logs.length === 0 ? (
                  <div className="rounded-lg border border-[#242429] bg-[#111114] p-8 text-center text-xs text-zinc-500">
                    No event logs.
                  </div>
                ) : (
                  tx.logs.map((lg) => (
                    <div
                      key={lg.LogIndex}
                      className="rounded-lg border border-[#242429] bg-[#111114] p-3.5 text-xs"
                    >
                      <div className="mb-2 flex items-center justify-between">
                        <span className="rounded border border-[#242429] bg-[#09090b] px-1.5 py-0.5 font-mono text-[11px] text-zinc-300">
                          Log #{lg.LogIndex}
                        </span>
                        <CopyHash value={lg.Address} chainId={chainId} full />
                      </div>
                      <div className="space-y-1 font-mono">
                        {lg.Topics.map((tp, idx) => (
                          <div key={idx} className="flex gap-2 break-all text-[11px]">
                            <span className="shrink-0 text-zinc-500">Topic[{idx}]</span>
                            <span className="text-zinc-300">{tp}</span>
                          </div>
                        ))}
                        <div className="flex gap-2 break-all text-[11px]">
                          <span className="shrink-0 text-zinc-500">Data</span>
                          <span className="text-zinc-400">{lg.Data || "0x"}</span>
                        </div>
                      </div>
                    </div>
                  ))
                )}
              </div>
            )}

            {tab === "input" && (
              <div className="rounded-lg border border-[#242429] bg-[#111114] p-4 text-xs">
                <div className="mb-2.5 flex items-center justify-between">
                  <span className="text-zinc-400">Raw Calldata</span>
                  {tx.method_selector && <MethodBadge selector={tx.method_selector} />}
                </div>
                <pre className="max-h-96 overflow-auto break-all whitespace-pre-wrap rounded-md border border-[#1c1c21] bg-[#09090b] p-3 font-mono text-[11px] text-zinc-300">
                  {tx.input || "0x"}
                </pre>
              </div>
            )}
          </>
        )}
      </main>
    </div>
  );
}

export default function TxDetailPage() {
  return (
    <Suspense fallback={<div className="p-8 text-xs text-zinc-500">Loading...</div>}>
      <TxDetailInner />
    </Suspense>
  );
}
