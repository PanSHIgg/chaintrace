"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { FormEvent, Suspense, useCallback, useEffect, useMemo, useState } from "react";
import { ChainLogo } from "@/components/ChainLogo";
import { AssetLogo } from "@/components/AssetLogo";
import { CopyHash } from "@/components/CopyBadge";
import { TopNav } from "@/components/TopNav";
import {
  CHAIN_META,
  FlowGraphNode,
  FlowGraphResponse,
  FundFlowEdge,
  WatchedAddress,
  fetchFlowTrace,
  fetchWatchedAddresses,
  shortHash,
} from "@/lib/api";
import { categoryColor, describeAsset, resolveEntity } from "@/lib/entities";

function clipText(value: string, maxLength: number): string {
  return value.length > maxLength ? `${value.slice(0, maxLength - 1)}…` : value;
}

interface PositionedNode extends FlowGraphNode {
  x: number;
  y: number;
}

function FlowGraphSVG({
  graph,
  onSelectNode,
  selectedAddr,
}: {
  graph: FlowGraphResponse;
  onSelectNode: (addr: string) => void;
  selectedAddr: string | null;
}) {
  const { positioned, width, height, nodeMap, aggregatedEdges } = useMemo(() => {
    const byHop = new Map<number, FlowGraphNode[]>();
    for (const n of graph.nodes) {
      const list = byHop.get(n.hop) || [];
      if (list.length < 11) {
        list.push(n);
      }
      byHop.set(n.hop, list);
    }

    const hops = Array.from(byHop.keys()).sort((a, b) => a - b);
    const colWidth = 250;
    const rowHeight = 44;
    const padX = 100;
    const padY = 32;

    let maxRows = 1;
    for (const list of byHop.values()) {
      if (list.length > maxRows) maxRows = list.length;
    }

    const w = Math.max(820, hops.length * colWidth + padX * 2);
    const h = Math.max(320, maxRows * rowHeight + padY * 2);

    const pos: PositionedNode[] = [];
    const nMap = new Map<string, PositionedNode>();
    hops.forEach((hop, colIdx) => {
      const list = byHop.get(hop) || [];
      const totalH = (list.length - 1) * rowHeight;
      const startY = h / 2 - totalH / 2;
      list.forEach((n, rowIdx) => {
        const pn: PositionedNode = {
          ...n,
          x: padX + colIdx * colWidth,
          y: startY + rowIdx * rowHeight,
        };
        pos.push(pn);
        nMap.set(pn.address, pn);
      });
    });

    const aggMap = new Map<
      string,
      { from: string; to: string; count: number; sampleTx: string; edgeTypes: Set<string> }
    >();
    for (const e of graph.edges) {
      if (!nMap.has(e.from) || !nMap.has(e.to)) continue;
      const key = `${e.from}->${e.to}`;
      const existing = aggMap.get(key);
      if (existing) {
        existing.count++;
        existing.edgeTypes.add(e.edge_type);
      } else {
        aggMap.set(key, {
          from: e.from,
          to: e.to,
          count: 1,
          sampleTx: e.tx_hash,
          edgeTypes: new Set([e.edge_type]),
        });
      }
    }

    return {
      positioned: pos,
      width: w,
      height: h,
      nodeMap: nMap,
      aggregatedEdges: Array.from(aggMap.values()),
    };
  }, [graph]);

  return (
    <div className="overflow-auto rounded-lg border border-[#242429] bg-[#0c0c0f]">
      <svg width={width} height={height} className="block min-w-full">
        <defs>
          <marker
            id="arrow-default"
            viewBox="0 0 10 10"
            refX="9"
            refY="5"
            markerWidth="5.5"
            markerHeight="5.5"
            orient="auto-start-reverse"
          >
            <path d="M 0 1 L 10 5 L 0 9 z" fill="#52525b" />
          </marker>
          <marker
            id="arrow-highlight"
            viewBox="0 0 10 10"
            refX="9"
            refY="5"
            markerWidth="5.5"
            markerHeight="5.5"
            orient="auto-start-reverse"
          >
            <path d="M 0 1 L 10 5 L 0 9 z" fill="#60a5fa" />
          </marker>
        </defs>

        {aggregatedEdges.map((ae) => {
          const src = nodeMap.get(ae.from);
          const dst = nodeMap.get(ae.to);
          if (!src || !dst) return null;
          const highlighted = selectedAddr === ae.from || selectedAddr === ae.to;
          const x1 = src.x + 85;
          const y1 = src.y;
          const x2 = dst.x - 85;
          const y2 = dst.y;
          const mx = (x1 + x2) / 2;
          const d = `M ${x1} ${y1} C ${mx} ${y1}, ${mx} ${y2}, ${x2} ${y2}`;
          return (
            <g key={`${ae.from}-${ae.to}`}>
              <path
                d={d}
                fill="none"
                stroke={highlighted ? "#60a5fa" : "#3f3f46"}
                strokeWidth={highlighted ? 1.8 : Math.min(2.4, 1 + Math.log2(ae.count) * 0.45)}
                strokeOpacity={selectedAddr && !highlighted ? 0.2 : 0.85}
                markerEnd={highlighted ? "url(#arrow-highlight)" : "url(#arrow-default)"}
              />
              {ae.count > 1 && (
                <text
                  x={mx}
                  y={(y1 + y2) / 2 - 3}
                  textAnchor="middle"
                  className="fill-zinc-500 font-mono text-[9px]"
                >
                  ×{ae.count}
                </text>
              )}
            </g>
          );
        })}

        {positioned.map((n) => {
          const entity = resolveEntity(graph.chain_id, n.address, n.label);
          const isRoot = n.hop === 0;
          const isSelected = selectedAddr === n.address;
          const fill = isRoot ? "#18181b" : n.is_stop_node ? "#1c1917" : "#111114";
          const stroke = isSelected
            ? "#60a5fa"
            : isRoot
            ? "#e4e4e7"
            : n.is_stop_node
            ? "#d97706"
            : "#27272a";
          const iconColor = entity?.color || categoryColor(n.label?.category);
          const primaryLabel = entity ? clipText(entity.shortName, 16) : shortHash(n.address, 6, 4);
          const secondaryLabel = entity
            ? `${shortHash(n.address, 6, 4)}${n.is_stop_node ? " · Stop" : ""}`
            : isRoot
            ? "Root · Hop 0"
            : `Hop ${n.hop}`;
          return (
            <g
              key={n.address}
              transform={`translate(${n.x - 85}, ${n.y - 17})`}
              onClick={() => onSelectNode(n.address)}
              className="cursor-pointer"
            >
              <rect
                width={170}
                height={34}
                rx={5}
                fill={fill}
                stroke={stroke}
                strokeWidth={isSelected || isRoot ? 1.5 : 1}
              />
              <circle cx={14} cy={17} r={7} fill={iconColor} />
              <text x={14} y={20} textAnchor="middle" className="fill-white text-[6.5px] font-bold">
                {(entity?.symbol || entity?.shortName || "0x").slice(0, 2).toUpperCase()}
              </text>
              <text
                x={26}
                y={14}
                className="fill-zinc-100 font-mono text-[10.5px] font-medium"
              >
                {primaryLabel}
              </text>
              <text
                x={26}
                y={27}
                className={
                  n.is_stop_node
                    ? "fill-amber-400 text-[9.5px]"
                    : isRoot
                    ? "fill-zinc-300 text-[9.5px]"
                    : "fill-zinc-500 text-[9.5px]"
                }
              >
                {secondaryLabel}
              </text>
            </g>
          );
        })}
      </svg>
    </div>
  );
}

function FlowPageInner() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const chainId = Number(searchParams.get("chain_id")) || 1;
  const initialAddr = searchParams.get("address") || "";

  const [address, setAddress] = useState(initialAddr);
  const [direction, setDirection] = useState<"out" | "in" | "both">("out");
  const [maxHops, setMaxHops] = useState(2);
  const [hours, setHours] = useState(24);
  const [maxEdges, setMaxEdges] = useState(100);

  const [watched, setWatched] = useState<WatchedAddress[]>([]);
  const [graph, setGraph] = useState<FlowGraphResponse | null>(null);
  const [selectedAddr, setSelectedAddr] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchWatchedAddresses().then(setWatched).catch(() => {});
  }, []);

  const runTrace = useCallback(
    async (targetAddr: string) => {
      if (!targetAddr.trim()) return;
      setLoading(true);
      setError(null);
      setSelectedAddr(null);
      try {
        const res = await fetchFlowTrace({
          chain_id: chainId,
          address: targetAddr.trim(),
          direction,
          max_hops: maxHops,
          hours,
          max_edges: maxEdges,
        });
        setGraph(res);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Failed to trace fund flow");
      } finally {
        setLoading(false);
      }
    },
    [chainId, direction, maxHops, hours, maxEdges]
  );

  useEffect(() => {
    if (initialAddr) {
      setAddress(initialAddr);
      runTrace(initialAddr);
    }
  }, [initialAddr, runTrace]);

  function handleSubmit(e: FormEvent) {
    e.preventDefault();
    runTrace(address);
  }

  const meta = CHAIN_META[chainId] || { label: `Chain #${chainId}`, color: "#71717a", symbol: "ETH", layer: "EVM" };
  const visibleEdges: FundFlowEdge[] = useMemo(() => {
    if (!graph) return [];
    if (!selectedAddr) return graph.edges;
    return graph.edges.filter((e) => e.from === selectedAddr || e.to === selectedAddr);
  }, [graph, selectedAddr]);

  return (
    <div className="min-h-screen">
      <TopNav
        chainId={chainId}
        onSelectChain={(id) => router.push(`/flow?chain_id=${id}${address ? `&address=${address}` : ""}`)}
      />

      <main className="mx-auto max-w-[1400px] px-5 py-6">
        <div className="mb-4 flex items-center gap-2.5">
          <ChainLogo chainId={chainId} size={20} />
          <h1 className="text-lg font-semibold tracking-tight text-zinc-100">
            Fund Flow · {meta.label}
          </h1>
        </div>

        {/* Controls */}
        <form
          onSubmit={handleSubmit}
          className="mb-3.5 grid grid-cols-1 gap-2 rounded-lg border border-[#242429] bg-[#111114] p-3 md:grid-cols-12"
        >
          <input
            type="text"
            required
            value={address}
            onChange={(e) => setAddress(e.target.value)}
            placeholder="0x... root address"
            className="rounded-md border border-[#242429] bg-[#09090b] px-3 py-1.5 font-mono text-xs text-zinc-100 placeholder-zinc-500 focus:border-zinc-500 focus:outline-none md:col-span-5"
          />
          <select
            value={direction}
            onChange={(e) => setDirection(e.target.value as "out" | "in" | "both")}
            className="rounded-md border border-[#242429] bg-[#09090b] px-2.5 py-1.5 text-xs text-zinc-200 focus:border-zinc-500 focus:outline-none md:col-span-2"
          >
            <option value="out">Outbound</option>
            <option value="in">Inbound</option>
            <option value="both">Bidirectional</option>
          </select>
          <select
            value={maxHops}
            onChange={(e) => setMaxHops(Number(e.target.value))}
            className="rounded-md border border-[#242429] bg-[#09090b] px-2 py-1.5 text-xs text-zinc-200 focus:border-zinc-500 focus:outline-none md:col-span-1"
          >
            <option value={1}>1 hop</option>
            <option value={2}>2 hops</option>
            <option value={3}>3 hops</option>
            <option value={4}>4 hops</option>
          </select>
          <select
            value={hours}
            onChange={(e) => setHours(Number(e.target.value))}
            className="rounded-md border border-[#242429] bg-[#09090b] px-2 py-1.5 text-xs text-zinc-200 focus:border-zinc-500 focus:outline-none md:col-span-1"
          >
            <option value={1}>1h</option>
            <option value={24}>24h</option>
            <option value={168}>7d</option>
            <option value={720}>30d</option>
          </select>
          <select
            value={maxEdges}
            onChange={(e) => setMaxEdges(Number(e.target.value))}
            className="rounded-md border border-[#242429] bg-[#09090b] px-2 py-1.5 text-xs text-zinc-200 focus:border-zinc-500 focus:outline-none md:col-span-1"
          >
            <option value={50}>50 edges</option>
            <option value={100}>100 edges</option>
            <option value={300}>300 edges</option>
          </select>
          <button
            type="submit"
            disabled={loading}
            className="rounded-md bg-zinc-100 px-3.5 py-1.5 text-xs font-medium text-zinc-950 transition-colors hover:bg-white disabled:opacity-50 md:col-span-2"
          >
            {loading ? "Tracing..." : "Trace"}
          </button>
        </form>

        {/* Quick-fill from Watched */}
        {watched.length > 0 && (
          <div className="mb-4 flex flex-wrap items-center gap-1.5 text-xs">
            <span className="text-[11px] text-zinc-500">Watched:</span>
            {watched.slice(0, 6).map((w) => (
              <button
                key={`${w.chain_id}-${w.address}`}
                type="button"
                onClick={() => {
                  setAddress(w.address);
                  runTrace(w.address);
                }}
                className="rounded border border-[#242429] bg-[#111114] px-2 py-0.5 font-mono text-[11px] text-zinc-300 transition-colors hover:border-zinc-600 hover:text-zinc-100"
              >
                {w.label ? `${w.label} · ` : ""}
                {shortHash(w.address, 6, 4)}
              </button>
            ))}
          </div>
        )}

        {error && (
          <div className="mb-4 rounded-md border border-rose-500/30 bg-rose-950/30 px-3.5 py-2.5 text-xs text-rose-300">
            {error}
          </div>
        )}

        {graph && (
          <>
            <div className="mb-3 flex flex-wrap items-center justify-between gap-3 text-xs">
              <div className="flex flex-wrap items-center gap-3 text-[11px] text-zinc-400">
                <span>
                  Nodes <strong className="font-mono tabular-nums text-zinc-100">{graph.nodes.length}</strong>
                </span>
                <span>
                  Edges <strong className="font-mono tabular-nums text-zinc-100">{graph.edges.length}</strong>
                </span>
                {graph.truncated && (
                  <span className="rounded border border-amber-500/30 bg-amber-950/40 px-2 py-0.5 text-amber-400">
                    Truncated at {maxEdges} edges
                  </span>
                )}
              </div>

              {selectedAddr && (
                <div className="flex items-center gap-2 text-xs">
                  <span className="font-mono text-zinc-300">
                    Selected: {shortHash(selectedAddr)}
                  </span>
                  <button
                    type="button"
                    onClick={() => {
                      setAddress(selectedAddr);
                      runTrace(selectedAddr);
                    }}
                    className="rounded bg-zinc-100 px-2 py-0.5 text-[11px] font-medium text-zinc-950 hover:bg-white"
                  >
                    Retrace from node
                  </button>
                  <button
                    type="button"
                    onClick={() => setSelectedAddr(null)}
                    className="text-[11px] text-zinc-500 hover:text-zinc-200"
                  >
                    Clear
                  </button>
                </div>
              )}
            </div>

            <div className="mb-5">
              <FlowGraphSVG
                graph={graph}
                selectedAddr={selectedAddr}
                onSelectNode={(a) => setSelectedAddr(selectedAddr === a ? null : a)}
              />
            </div>

            <div className="overflow-hidden rounded-lg border border-[#242429] bg-[#111114]">
              <div className="border-b border-[#242429] bg-[#141418] px-4 py-2.5 text-[11px] font-medium text-zinc-400">
                Edges ({visibleEdges.length})
              </div>
              <div className="overflow-x-auto">
                <table className="w-full text-left text-xs">
                  <thead className="border-b border-[#242429] bg-[#141418] text-[11px] text-zinc-500">
                    <tr>
                      <th className="px-4 py-2.5 font-medium">Block</th>
                      <th className="px-4 py-2.5 font-medium">Tx Hash</th>
                      <th className="px-4 py-2.5 font-medium">Type</th>
                      <th className="px-4 py-2.5 font-medium">From</th>
                      <th className="px-4 py-2.5 font-medium">To</th>
                      <th className="px-4 py-2.5 text-right font-medium">Amount</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#1c1c21]">
                    {visibleEdges.length === 0 ? (
                      <tr>
                        <td colSpan={6} className="px-4 py-8 text-center text-zinc-500">
                          No transfers found in this window.
                        </td>
                      </tr>
                    ) : (
                      visibleEdges.map((e) => {
                        const asset = describeAsset(
                          e.chain_id,
                          e.token,
                          e.edge_type,
                          e.amount_raw,
                          CHAIN_META[e.chain_id]?.symbol || meta.symbol
                        );
                        return (
                          <tr key={`${e.tx_hash}-${e.edge_index}`} className="hover:bg-[#18181d]">
                            <td className="px-4 py-2 font-mono tabular-nums">
                              <Link
                                href={`/blocks/${e.block_number}?chain_id=${e.chain_id}`}
                                className="text-zinc-400 hover:text-zinc-100"
                              >
                                #{e.block_number}
                              </Link>
                            </td>
                            <td className="px-4 py-2 font-mono">
                              <Link
                                href={`/tx/${e.tx_hash}?chain_id=${e.chain_id}`}
                                className="text-blue-400 hover:text-blue-300 hover:underline"
                              >
                                {shortHash(e.tx_hash, 10, 6)}
                              </Link>
                            </td>
                            <td className="px-4 py-2">
                              <div className="flex items-center gap-1.5">
                                <AssetLogo chainId={e.chain_id} edgeType={e.edge_type} entity={asset.entity} size={15} />
                                <div>
                                  <div className="text-[11px] font-medium text-zinc-200">{asset.label}</div>
                                  <div className="text-[10px] text-zinc-500">{asset.action}</div>
                                </div>
                              </div>
                            </td>
                            <td className="px-4 py-2">
                              <CopyHash value={e.from} chainId={e.chain_id} />
                            </td>
                            <td className="px-4 py-2">
                              <CopyHash value={e.to} chainId={e.chain_id} />
                            </td>
                            <td className="px-4 py-2 text-right font-mono tabular-nums text-zinc-200">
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
          </>
        )}
      </main>
    </div>
  );
}

export default function FlowPage() {
  return (
    <Suspense fallback={<div className="p-8 text-xs text-zinc-500">Loading...</div>}>
      <FlowPageInner />
    </Suspense>
  );
}
