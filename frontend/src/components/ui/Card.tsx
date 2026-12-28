import type { HTMLAttributes } from "react";

type CardProps = HTMLAttributes<HTMLDivElement> & {
  /** "highlight" is the solid green card used for the most urgent figure. */
  tone?: "default" | "highlight";
};

export function Card({ tone = "default", className = "", ...props }: CardProps) {
  const tones = {
    default: "bg-surface border border-line text-ink",
    highlight: "bg-brand-600 text-white",
  };
  return <div className={`rounded-card p-5 ${tones[tone]} ${className}`} {...props} />;
}
