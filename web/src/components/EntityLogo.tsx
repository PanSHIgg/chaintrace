"use client";

import { useState } from "react";
import { ResolvedEntity } from "@/lib/entities";

export function EntityLogo({
  entity,
  size = 16,
  className = "",
}: {
  entity?: ResolvedEntity;
  size?: number;
  className?: string;
}) {
  const [imageFailed, setImageFailed] = useState(false);

  if (!entity) return null;

  if (entity.logoUrl && !imageFailed) {
    return (
      <span
        style={{ width: size, height: size, backgroundColor: entity.color }}
        className={`inline-flex shrink-0 items-center justify-center overflow-hidden rounded-full ${className}`}
        title={entity.name}
      >
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img
          src={entity.logoUrl}
          alt=""
          width={size}
          height={size}
          className="h-full w-full object-cover"
          onError={() => setImageFailed(true)}
          loading="lazy"
        />
      </span>
    );
  }

  const text = (entity.symbol || entity.shortName || entity.name).slice(0, 2).toUpperCase();
  return (
    <span
      style={{
        width: size,
        height: size,
        backgroundColor: entity.color,
        fontSize: Math.max(7, Math.floor(size * 0.42)),
      }}
      className={`inline-flex shrink-0 items-center justify-center rounded-full font-bold text-white ${className}`}
      title={entity.name}
    >
      {text}
    </span>
  );
}
