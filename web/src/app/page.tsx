"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useCallback, useEffect, useState } from "react";
import { ChainLogo } from "@/components/ChainLogo";
import { TopNav } from "@/components/TopNav";
import {
  CHAIN_META,
  ExplorerBlockSummary,
  ExplorerChainInfo,
  fetchExplorerBlocks,
  fetchExplorerChains,
  shortHash,
  timeAgo,
} from "@/lib/api";

function ExplorerHomeInner() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const chainId = Number(searchParams.get("chain_id")) || 1;

  const [chains, setChains] = useState<ExplorerChainInfo[]>([]);
  const [blocks, setBlocks] = useState<ExplorerBlockSummary[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [autoRefresh, setAutoRefresh] = useState(true);

  const loadData = useCallback(async () => {
    try {
      const [cList, bList] = await Promise.all([
        fetchExplorerChains(),
        fetchExplorerBlocks(chainId, 30),
      ]);
      setChains(cList);
      setBlocks(bList);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load blocks");
    } finally {
      setLoading(false);
    }
  }, [chainId]);

  useEffect(() => {
    setLoading(true);
    loadData();
  }, [loadData]);

  useEffect(() => {
    if (!autoRefresh) return;
    const timer = setInterval(loadData, 5000);
    return () => clearInterval(timer);
  }, [autoRefresh, loadData]);

  const currentChain = chains.find((c) => c.chain_id === chainId);
  const meta = CHAIN_META[chainId] || {
    label: `Chain #${chainId}`,
    color: "#71717a",
    symbol: "ETH",
    layer: "EVM",
  };

  function handleSwitchChain(nextId: number) {
    router.push(`/?chain_id=${nextId}`);
  }

  return (
    <div className="min-h-screen">
      <TopNav chainId={chainId} onSelectChain={handleSwitchChain} />

      <main className="mx-auto max-w-[1400px] px-5 py-6">
        {/* Header Bar */}
        <div className="mb-5 flex flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-2.5">
            <ChainLogo chainId={chainId} size={22} />
            <h1 className="text-lg font-semibold tracking-tight text-zinc-100">
              {meta.label} Blocks
            </h1>
            <span className="rounded border border-[#242429] bg-[#111114] px-1.5 py-0.5 font-mono text-[11px] text-zinc-400">
              #{chainId} · {meta.layer}
            </span>
          </div>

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
              onClick={loadData}
              className="rounded-md border border-[#242429] bg-[#111114] px-2.5 py-1 text-xs font-medium text-zinc-300 transition-colors hover:border-zinc-600 hover:text-zinc-100"
            >
              Refresh
            </button>
          </div>
        </div>

        {/* Compact Metrics Strip */}
        <div className="mb-5 grid grid-cols-1 divide-y divide-[#242429] rounded-lg border border-[#242429] bg-[#111114] sm:grid-cols-3 sm:divide-x sm:divide-y-0">
          <div className="px-4 py-3">
            <div className="text-[11px] font-medium text-zinc-500">Head Block</div>
            <div className="mt-0.5 font-mono text-base font-semibold tabular-nums text-zinc-100">
              {currentChain?.head_block ? `#${currentChain.head_block.toLocaleString()}` : "Syncing..."}
            </div>
          </div>
          <div className="px-4 py-3">
            <div className="text-[11px] font-medium text-zinc-500">Finalized</div>
            <div className="mt-0.5 font-mono text-base font-semibold tabular-nums text-zinc-100">
              {currentChain?.finalized_block ? `#${currentChain.finalized_block.toLocaleString()}` : "—"}
            </div>
          </div>
          <div className="px-4 py-3">
            <div className="text-[11px] font-medium text-zinc-500">Window · Native Asset</div>
            <div className="mt-0.5 font-mono text-base font-semibold tabular-nums text-zinc-100">
              {blocks.length} blocks <span className="text-xs font-normal text-zinc-500">/ {meta.symbol}</span>
            </div>
          </div>
        </div>

        {error && (
          <div className="mb-4 rounded-md border border-rose-500/30 bg-rose-950/30 px-3.5 py-2.5 text-xs text-rose-300">
            {error}
          </div>
        )}

        {/* Block Table */}
        <div className="overflow-hidden rounded-lg border border-[#242429] bg-[#111114]">
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="border-b border-[#242429] bg-[#141418] text-[11px] font-medium text-zinc-500">
                <tr>
                  <th className="px-4 py-2.5 font-medium">Block</th>
                  <th className="px-4 py-2.5 font-medium">Status</th>
                  <th className="px-4 py-2.5 font-medium">Age</th>
                  <th className="px-4 py-2.5 font-medium">Block Hash</th>
                  <th className="px-4 py-2.5 text-right font-medium">Active Txs</th>
                  <th className="px-4 py-2.5 text-right font-medium">Fund Edges</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[#1c1c21]">
                {loading && blocks.length === 0 ? (
                  <tr>
                    <td colSpan={6} className="px-4 py-10 text-center text-zinc-500">
                      Loading {meta.label} blocks...
                    </td>
                  </tr>
                ) : blocks.length === 0 ? (
                  <tr>
                    <td colSpan={6} className="px-4 py-10 text-center text-zinc-500">
                      No indexed blocks yet.
                    </td>
                  </tr>
                ) : (
                  blocks.map((blk) => (
                    <tr
                      key={blk.number}
                      onClick={() => router.push(`/blocks/${blk.number}?chain_id=${chainId}`)}
                      className="cursor-pointer transition-colors hover:bg-[#18181d]"
                    >
                      <td className="px-4 py-2.5 font-mono font-medium tabular-nums text-blue-400">
                        <Link
                          href={`/blocks/${blk.number}?chain_id=${chainId}`}
                          onClick={(e) => e.stopPropagation()}
                          className="hover:text-blue-300 hover:underline"
                        >
                          {blk.number.toLocaleString()}
                        </Link>
                      </td>
                      <td className="px-4 py-2.5">
                        {blk.is_finalized ? (
                          <span className="inline-flex items-center gap-1.5 text-[11px] text-emerald-400">
                            <span className="h-1.5 w-1.5 rounded-full bg-emerald-400" />
                            Finalized
                          </span>
                        ) : (
                          <span className="inline-flex items-center gap-1.5 text-[11px] text-zinc-400">
                            <span className="h-1.5 w-1.5 rounded-full bg-amber-400/80" />
                            Latest
                          </span>
                        )}
                      </td>
                      <td className="px-4 py-2.5 tabular-nums text-zinc-400" title={blk.timestamp}>
                        {timeAgo(blk.timestamp)}
                      </td>
                      <td className="px-4 py-2.5 font-mono text-zinc-300">
                        {shortHash(blk.hash, 12, 8)}
                      </td>
                      <td className="px-4 py-2.5 text-right font-mono tabular-nums text-zinc-200">
                        {blk.tx_count}
                      </td>
                      <td className="px-4 py-2.5 text-right font-mono tabular-nums text-zinc-400">
                        {blk.edge_count}
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </div>
      </main>
    </div>
  );
}

export default function HomePage() {
  return (
    <Suspense fallback={<div className="p-8 text-xs text-zinc-500">Loading...</div>}>
      <ExplorerHomeInner />
    </Suspense>
  );
}
