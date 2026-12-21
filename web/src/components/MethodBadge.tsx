import { lookupMethod } from "@/lib/entities";

function methodClass(group?: string): string {
  switch (group) {
    case "token":
      return "border-sky-500/30 bg-sky-950/40 text-sky-300";
    case "dex":
      return "border-pink-500/30 bg-pink-950/40 text-pink-300";
    case "lending":
      return "border-purple-500/30 bg-purple-950/40 text-purple-300";
    case "utility":
      return "border-amber-500/30 bg-amber-950/40 text-amber-300";
    default:
      return "border-[#242429] bg-[#09090b] text-zinc-300";
  }
}

export function MethodBadge({ selector }: { selector?: string }) {
  const method = lookupMethod(selector);
  const label = method?.name || (selector ? selector : "Transfer");
  return (
    <span
      title={method ? `${method.name} · ${selector}` : selector || "Native transfer"}
      className={`inline-flex max-w-[170px] truncate rounded border px-1.5 py-0.5 font-mono text-[11px] ${methodClass(method?.group)}`}
    >
      {label}
    </span>
  );
}
