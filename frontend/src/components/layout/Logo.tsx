import { Truck } from "lucide-react";

export function Logo({ className = "" }: { className?: string }) {
  return (
    <div className={`flex items-center gap-3 ${className}`}>
      <span className="grid size-11 shrink-0 place-items-center rounded-2xl bg-brand-600 text-white">
        <Truck aria-hidden className="size-6" strokeWidth={1.75} />
      </span>
      <span className="leading-tight">
        <span className="block font-display font-bold text-ink">Guilhebe</span>
        <span className="block text-sm text-muted">Mantenimiento de flota</span>
      </span>
    </div>
  );
}
