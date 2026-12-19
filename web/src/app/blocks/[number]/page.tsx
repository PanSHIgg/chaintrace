"use client";

import Link from "next/link";
import { useParams, useRouter, useSearchParams } from "next/navigation";
import { Suspense, useEffect, useState } from "react";
import { ChainLogo } from "@/components/ChainLogo";
import { CopyHash } from "@/components/CopyBadge";
import { TopNav } from "@/components/TopNav";
import {
  CHAIN_META,
  ExplorerBlockDetail,
  fetchBlockDetail,
  formatTxType,
  formatWei,
  shortHash,
  timeAgo,
} from "@/lib/api";

function BlockDetailInner() {
  const params = useParams<{ number: string }>();
  const searchParams = useSearchParams();
  const router = useRouter();
  const chainId = Number(searchParams.get("chain_id")) || 1;
  const blockNumber = params.number;

  const [block, setBlock] = useState<ExplorerBlockDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    setLoading(true);
    setError(null);
    fetchBlockDetail(chainId, blockNumber)
      .then(setBlock)
      .catch((err) => setError(err instanceof Error ? err.message : "Failed to load block"))
      .finally(() => setLoading(false));
  }, [chainId, blockNumber]);

  const meta = CHAIN_META[chainId] || { label: `Chain #${chainId}`, color: "#71717a", symbol: "ETH", layer: "EVM" };

  return (
    <div className="min-h-screen">
      <TopNav chainId={chainId} />

      <main className="mx-auto max-w-[1400px] px-5 py-6">
        <div className="mb-4 flex items-center gap-2 text-xs text-zinc-500">
          <Link href={`/?chain_id=${chainId}`} className="inline-flex items-center gap-1.5 hover:text-zinc-200">
            <ChainLogo chainId={chainId} size={14} />
            <span>{meta.label} Blocks</span>
          </Link>
          <span>/</span>
          <span className="font-mono text-zinc-200">#{blockNumber}</span>
        </div>

        {loading && (
          <div className="rounded-lg border border-[#242429] bg-[#111114] p-10 text-center text-xs text-zinc-500">
            Fetching block #{blockNumber}...
          </div>
        )}

        {error && (
          <div className="rounded-md border border-rose-500/30 bg-rose-950/30 p-3.5 text-xs text-rose-300">
            {error}
          </div>
        )}

        {block && (
          <>
            <div className="mb-5 rounded-lg border border-[#242429] bg-[#111114] p-4">
              <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-3">
                  <h1 className="font-mono text-lg font-semibold tabular-nums text-zinc-100">
                    Block #{block.number.toLocaleString()}
                  </h1>
                  <span className="rounded border border-[#242429] bg-[#09090b] px-2 py-0.5 font-mono text-[11px] text-zinc-400">
                    {block.tx_count} txs
                  </span>
                  <span className="rounded border border-[#242429] bg-[#09090b] px-2 py-0.5 font-mono text-[11px] text-zinc-400">
                    {block.edge_count} edges
                  </span>
                </div>
                <div className="flex items-center gap-1.5 text-xs">
                  <Link
                    href={`/blocks/${block.number - 1}?chain_id=${chainId}`}
                    className="rounded-md border border-[#242429] bg-[#09090b] px-2.5 py-1 text-zinc-300 hover:border-zinc-600 hover:text-zinc-100"
                  >
                    ← Prev
                  </Link>
                  <Link
                    href={`/blocks/${block.number + 1}?chain_id=${chainId}`}
                    className="rounded-md border border-[#242429] bg-[#09090b] px-2.5 py-1 text-zinc-300 hover:border-zinc-600 hover:text-zinc-100"
                  >
                    Next →
                  </Link>
                </div>
              </div>

              <div className="grid grid-cols-1 gap-3 border-t border-[#1c1c21] pt-3.5 text-xs sm:grid-cols-3">
                <div>
                  <div className="text-[11px] text-zinc-500">Timestamp</div>
                  <div className="mt-0.5 font-mono text-zinc-200">
                    {timeAgo(block.timestamp)} · {new Date(block.timestamp).toLocaleString()}
                  </div>
                </div>
                <div>
                  <div className="text-[11px] text-zinc-500">Block Hash</div>
                  <div className="mt-0.5">
                    <CopyHash value={block.hash} />
                  </div>
                </div>
                <div>
                  <div className="text-[11px] text-zinc-500">Parent Hash</div>
                  <div className="mt-0.5">
                    <CopyHash value={block.parent_hash} />
                  </div>
                </div>
              </div>
            </div>

            <div className="overflow-hidden rounded-lg border border-[#242429] bg-[#111114]">
              <div className="border-b border-[#242429] bg-[#141418] px-4 py-2.5 text-[11px] font-medium text-zinc-400">
                Transactions ({block.transactions.length})
              </div>
              <div className="overflow-x-auto">
                <table className="w-full text-left text-xs">
                  <thead className="border-b border-[#242429] bg-[#141418] text-[11px] text-zinc-500">
                    <tr>
                      <th className="px-4 py-2.5 font-medium">#</th>
                      <th className="px-4 py-2.5 font-medium">Tx Hash</th>
                      <th className="px-4 py-2.5 font-medium">Method</th>
                      <th className="px-4 py-2.5 font-medium">From</th>
                      <th className="px-4 py-2.5 font-medium">To</th>
                      <th className="px-4 py-2.5 text-right font-medium">Value ({block.native_symbol})</th>
                      <th className="px-4 py-2.5 text-right font-medium">Transfers</th>
                      <th className="px-4 py-2.5 text-right font-medium">Type</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#1c1c21]">
                    {block.transactions.length === 0 ? (
                      <tr>
                        <td colSpan={8} className="px-4 py-8 text-center text-zinc-500">
                          No transactions in this block.
                        </td>
                      </tr>
                    ) : (
                      block.transactions.map((tx) => (
                        <tr
                          key={tx.hash}
                          onClick={() => router.push(`/tx/${tx.hash}?chain_id=${chainId}`)}
                          className="cursor-pointer transition-colors hover:bg-[#18181d]"
                        >
                          <td className="px-4 py-2.5 font-mono tabular-nums text-zinc-500">
                            {tx.tx_index}
                          </td>
                          <td className="px-4 py-2.5 font-mono text-blue-400">
                            <Link
                              href={`/tx/${tx.hash}?chain_id=${chainId}`}
                              onClick={(e) => e.stopPropagation()}
                              className="hover:text-blue-300 hover:underline"
                            >
                              {shortHash(tx.hash, 10, 6)}
                            </Link>
                          </td>
                          <td className="px-4 py-2.5">
                            {tx.method_selector ? (
                              <span className="rounded border border-[#242429] bg-[#09090b] px-1.5 py-0.5 font-mono text-[11px] text-zinc-300">
                                {tx.method_selector}
                              </span>
                            ) : (
                              <span className="rounded border border-[#242429] bg-[#09090b] px-1.5 py-0.5 text-[11px] text-zinc-400">
                                Transfer
                              </span>
                            )}
                          </td>
                          <td className="px-4 py-2.5">
                            <CopyHash value={tx.from} label={block.labels?.[tx.from]} />
                          </td>
                          <td className="px-4 py-2.5">
                            <CopyHash value={tx.to} label={block.labels?.[tx.to]} />
                          </td>
                          <td className="px-4 py-2.5 text-right font-mono tabular-nums text-zinc-200">
                            {formatWei(tx.value_wei)}
                          </td>
                          <td className="px-4 py-2.5 text-right font-mono tabular-nums">
                            {tx.transfer_count > 0 ? (
                              <span className="text-zinc-200">{tx.transfer_count}</span>
                            ) : (
                              <span className="text-zinc-600">0</span>
                            )}
                          </td>
                          <td className="px-4 py-2.5 text-right text-[11px] text-zinc-500">
                            {formatTxType(tx.tx_type)}
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>
          </>
        )}
      </main>
    </div>
  );
}

export default function BlockDetailPage() {
  return (
    <Suspense fallback={<div className="p-8 text-xs text-zinc-500">Loading...</div>}>
      <BlockDetailInner />
    </Suspense>
  );
}
