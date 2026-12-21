"use client";

import { useState } from "react";
import { AddressLabel, shortHash } from "@/lib/api";
import { EntityLogo } from "@/components/EntityLogo";
import { resolveEntity } from "@/lib/entities";

export function CopyHash({
  value,
  full = false,
  label,
  chainId,
}: {
  value?: string;
  full?: boolean;
  label?: AddressLabel;
  chainId?: number;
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

  const entity = chainId !== undefined ? resolveEntity(chainId, value, label) : undefined;

  return (
    <span className="inline-flex max-w-full items-center gap-1.5">
      {entity && <EntityLogo entity={entity} size={14} />}
      {entity && (
        <span className="max-w-[132px] truncate rounded border border-zinc-700 bg-zinc-800/80 px-1.5 py-0.5 text-[10px] font-medium text-zinc-200">
          {entity.shortName}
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
