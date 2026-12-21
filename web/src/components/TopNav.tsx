"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { FormEvent, useEffect, useRef, useState } from "react";
import { ChainLogo } from "@/components/ChainLogo";
import { CHAIN_META } from "@/lib/api";

const CHAIN_ORDER = [1, 56, 42161, 8453];

export function TopNav({
  chainId,
  onSelectChain,
}: {
  chainId: number;
  onSelectChain?: (id: number) => void;
}) {
  const router = useRouter();
  const pathname = usePathname();
  const [query, setQuery] = useState("");
  const [chainMenuOpen, setChainMenuOpen] = useState(false);
  const chainMenuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    function closeOnOutsideClick(event: MouseEvent) {
      if (!chainMenuRef.current?.contains(event.target as Node)) {
        setChainMenuOpen(false);
      }
    }
    document.addEventListener("mousedown", closeOnOutsideClick);
    return () => document.removeEventListener("mousedown", closeOnOutsideClick);
  }, []);

  function handleSearch(e: FormEvent) {
    e.preventDefault();
    const q = query.trim();
    if (!q) return;
    if (q.startsWith("0x") && q.length === 66) {
      router.push(`/tx/${q}?chain_id=${chainId}`);
      return;
    }
    if (q.startsWith("0x") && q.length === 42) {
      router.push(`/flow?chain_id=${chainId}&address=${q}`);
      return;
    }
    if (/^\d+$/.test(q)) {
      router.push(`/blocks/${q}?chain_id=${chainId}`);
      return;
    }
  }

  function switchChain(id: number) {
    if (onSelectChain) {
      onSelectChain(id);
    } else if (pathname.startsWith("/monitor")) {
      router.push(`/monitor?chain_id=${id}`);
    } else if (pathname.startsWith("/flow")) {
      router.push(`/flow?chain_id=${id}`);
    } else {
      router.push(`/?chain_id=${id}`);
    }
  }

  function selectChain(id: number) {
    setChainMenuOpen(false);
    switchChain(id);
  }

  const navTabs = [
    {
      href: `/?chain_id=${chainId}`,
      label: "Blocks",
      active: pathname === "/" || pathname.startsWith("/blocks") || pathname.startsWith("/tx"),
    },
    {
      href: `/monitor?chain_id=${chainId}`,
      label: "Monitor",
      active: pathname.startsWith("/monitor"),
    },
    {
      href: `/flow?chain_id=${chainId}`,
      label: "Fund Flow",
      active: pathname.startsWith("/flow"),
    },
  ];

  return (
    <header className="sticky top-0 z-30 border-b border-[#242429] bg-[#09090b]/95 backdrop-blur-sm">
      <div className="mx-auto flex max-w-[1400px] flex-wrap items-center justify-between gap-3 px-5 py-2.5">
        <div className="flex flex-wrap items-center gap-5">
          {/* Minimalist monochrome brand */}
          <Link
            href={`/?chain_id=${chainId}`}
            className="flex items-center gap-2 text-[13px] font-semibold tracking-tight text-zinc-100"
          >
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" className="text-zinc-100">
              <rect x="3" y="3" width="8" height="8" rx="1.5" stroke="currentColor" strokeWidth="1.8" />
              <rect x="13" y="13" width="8" height="8" rx="1.5" stroke="currentColor" strokeWidth="1.8" />
              <path d="M11 7h4a2 2 0 0 1 2 2v4" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
            </svg>
            <span>ChainTrace</span>
          </Link>

          {/* Primary Navigation */}
          <nav className="flex items-center gap-1">
            {navTabs.map((t) => (
              <Link
                key={t.label}
                href={t.href}
                className={`rounded-md px-2.5 py-1 text-xs font-medium transition-colors ${
                  t.active
                    ? "bg-zinc-800/90 text-zinc-100"
                    : "text-zinc-400 hover:bg-zinc-900 hover:text-zinc-200"
                }`}
              >
                {t.label}
              </Link>
            ))}
          </nav>

          {/* Divider */}
          <div className="hidden h-4 w-px bg-[#242429] sm:block" />

          {/* Chain Switcher Dropdown */}
          <div ref={chainMenuRef} className="relative">
            <button
              type="button"
              onClick={() => setChainMenuOpen((open) => !open)}
              aria-haspopup="listbox"
              aria-expanded={chainMenuOpen}
              className="flex items-center gap-2 rounded-md border border-[#242429] bg-[#111114] px-2.5 py-1.5 text-xs font-medium text-zinc-200 transition-colors hover:border-zinc-600 hover:bg-zinc-900"
            >
              <ChainLogo chainId={chainId} size={15} />
              <span>{CHAIN_META[chainId]?.label || `Chain #${chainId}`}</span>
              <svg
                width="10"
                height="10"
                viewBox="0 0 12 12"
                fill="none"
                className={`text-zinc-500 transition-transform ${chainMenuOpen ? "rotate-180" : ""}`}
              >
                <path d="M3 4.5L6 7.5L9 4.5" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
              </svg>
            </button>

            {chainMenuOpen && (
              <div
                role="listbox"
                className="absolute left-0 top-full z-40 mt-1.5 w-48 overflow-hidden rounded-lg border border-[#242429] bg-[#111114] py-1 shadow-xl shadow-black/40"
              >
                {CHAIN_ORDER.map((id) => {
                  const meta = CHAIN_META[id];
                  const active = id === chainId;
                  return (
                    <button
                      key={id}
                      type="button"
                      role="option"
                      aria-selected={active}
                      onClick={() => selectChain(id)}
                      className={`flex w-full items-center gap-2.5 px-3 py-2 text-left text-xs transition-colors ${
                        active ? "bg-zinc-800 text-zinc-100" : "text-zinc-300 hover:bg-zinc-900"
                      }`}
                    >
                      <ChainLogo chainId={id} size={17} />
                      <span className="min-w-0 flex-1">
                        <span className="block font-medium">{meta.label}</span>
                        <span className="block font-mono text-[10px] text-zinc-500">
                          #{id} · {meta.layer}
                        </span>
                      </span>
                      {active && <span className="text-emerald-400">✓</span>}
                    </button>
                  );
                })}
              </div>
            )}
          </div>
        </div>

        {/* Search Input */}
        <form onSubmit={handleSearch} className="flex w-full max-w-xs items-center gap-1.5 sm:w-64">
          <div className="relative flex-1">
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Block, tx hash, or 0x address"
              className="w-full rounded-md border border-[#242429] bg-[#111114] px-2.5 py-1.5 font-mono text-xs text-zinc-100 placeholder-zinc-500 transition-colors focus:border-zinc-500 focus:outline-none"
            />
          </div>
          <button
            type="submit"
            className="shrink-0 rounded-md border border-[#242429] bg-zinc-900 px-2.5 py-1.5 text-xs font-medium text-zinc-200 transition-colors hover:border-zinc-600 hover:bg-zinc-800"
          >
            Go
          </button>
        </form>
      </div>
    </header>
  );
}
