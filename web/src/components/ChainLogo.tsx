"use client";

export function ChainLogo({
  chainId,
  size = 16,
  className = "",
}: {
  chainId: number;
  size?: number;
  className?: string;
}) {
  switch (chainId) {
    // Ethereum official diamond mark
    case 1:
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 32 32"
          fill="none"
          className={`shrink-0 ${className}`}
          aria-label="Ethereum"
        >
          <circle cx="16" cy="16" r="16" fill="#627EEA" />
          <path d="M16.498 4v8.87l7.497 3.35L16.498 4z" fill="#fff" fillOpacity="0.602" />
          <path d="M16.498 4L9 16.22l7.498-3.35V4z" fill="#fff" />
          <path d="M16.498 21.968v6.027L24 17.616l-7.502 4.352z" fill="#fff" fillOpacity="0.602" />
          <path d="M16.498 27.995v-6.028L9 17.616l7.498 10.379z" fill="#fff" />
          <path d="M16.498 20.573l7.497-4.353-7.497-3.348v7.701z" fill="#fff" fillOpacity="0.2" />
          <path d="M9 16.22l7.498 4.353v-7.701L9 16.22z" fill="#fff" fillOpacity="0.602" />
        </svg>
      );

    // BNB Chain official mark
    case 56:
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 32 32"
          fill="none"
          className={`shrink-0 ${className}`}
          aria-label="BNB Chain"
        >
          <circle cx="16" cy="16" r="16" fill="#F0B90B" />
          <path
            d="M12.116 14.404L16 10.52l3.886 3.886 2.26-2.26L16 6l-6.144 6.144 2.26 2.26zM6 16l2.26-2.26L10.52 16l-2.26 2.26L6 16zm6.116 1.596L16 21.48l3.886-3.886 2.26 2.259L16 26l-6.144-6.144-.003-.003 2.263-2.257zM21.48 16l2.26-2.26L26 16l-2.26 2.26L21.48 16zm-3.188-.002h.002V16L16 18.294l-2.291-2.29-.004-.004.004-.003.401-.402.195-.195L16 13.706l2.293 2.293z"
            fill="#fff"
          />
        </svg>
      );

    // Arbitrum One official mark
    case 42161:
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 32 32"
          fill="none"
          className={`shrink-0 ${className}`}
          aria-label="Arbitrum One"
        >
          <path
            d="M16 1.5L28.5 8.75V23.25L16 30.5L3.5 23.25V8.75L16 1.5Z"
            fill="#213147"
            stroke="#96BEDC"
            strokeWidth="2"
          />
          <path
            d="M15.6 9.5L10.2 21.5H13.1L15.6 15.6L18.5 22.8L20.9 21.4L15.6 9.5Z"
            fill="#FFFFFF"
          />
          <path
            d="M19.8 14.3L17.9 18.5L20.8 25.1L23.2 23.7L19.8 14.3Z"
            fill="#12AAFF"
          />
          <path
            d="M22.2 12.2L20.5 15.9L23.7 23.3L25.6 22.1L22.2 12.2Z"
            fill="#12AAFF"
          />
        </svg>
      );

    // Base official mark
    case 8453:
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 32 32"
          fill="none"
          className={`shrink-0 ${className}`}
          aria-label="Base"
        >
          <circle cx="16" cy="16" r="16" fill="#0052FF" />
          <path
            d="M15.96 25.5C21.22 25.5 25.5 21.25 25.5 16C25.5 10.75 21.22 6.5 15.96 6.5C10.97 6.5 6.88 10.33 6.5 15.2H18.9V16.8H6.5C6.88 21.67 10.97 25.5 15.96 25.5Z"
            fill="#FFFFFF"
          />
        </svg>
      );

    default:
      return (
        <span
          style={{ width: size, height: size }}
          className={`inline-flex shrink-0 items-center justify-center rounded-full bg-zinc-700 text-[9px] font-semibold text-zinc-200 ${className}`}
        >
          {chainId}
        </span>
      );
  }
}
