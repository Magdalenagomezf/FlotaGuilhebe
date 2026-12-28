import type { HTMLAttributes } from "react";

export type ChipTone = "ok" | "warning" | "danger" | "neutral";

type ChipProps = HTMLAttributes<HTMLSpanElement> & { tone?: ChipTone };

const tones: Record<ChipTone, string> = {
  ok: "bg-brand-50 text-brand-700",
  warning: "bg-warning-50 text-warning-700",
  danger: "bg-danger-50 text-danger-700",
  neutral: "bg-track text-muted",
};

/** Small status pill, e.g. "Operativo", "En 4 días", "Vencida". */
export function Chip({ tone = "neutral", className = "", ...props }: ChipProps) {
  return (
    <span
      className={`inline-flex items-center rounded-full px-3 py-1 text-sm font-semibold whitespace-nowrap ${tones[tone]} ${className}`}
      {...props}
    />
  );
}
