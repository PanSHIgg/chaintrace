"use client";

import { useState } from "react";
import { AddressLabel, shortHash } from "@/lib/api";

export function CopyHash({
  value,
  full = false,
  label,
}: {
  value?: string;
  full?: boolean;
  label?: AddressLabel;
}) {
  const [copied, setCopied] = useState(false);

  if (!value) {
    return <span className="font-mono text-xs text-zinc-500">Contract Creation</span>;
  }

  function copy() {
    if (!value) return;
    navigator.clipboard?.writeText(value);
    setCopied(true);
    setTimeout(() => setCopied(false), 1200);
  }

  return (
    <span className="inline-flex items-center gap-1.5">
      {label && (
        <span className="rounded border border-zinc-700 bg-zinc-800/80 px-1.5 py-0.5 text-[10px] font-medium text-zinc-200">
          {label.entity_name}
        </span>
      )}
      <button
        type="button"
        onClick={(e) => {
          e.stopPropagation();
          copy();
        }}
        title={value}
        className="font-mono text-xs text-zinc-300 transition-colors hover:text-zinc-100"
      >
        {full ? value : shortHash(value)}
      </button>
      {copied && <span className="text-[10px] text-emerald-400">Copied</span>}
    </span>
  );
}
