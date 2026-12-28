import type { ReactNode } from "react";

/** Big page title with an optional subtitle, as in the prototypes. */
export function PageHeader({ title, subtitle }: { title: string; subtitle?: ReactNode }) {
  return (
    <header className="mb-6">
      <h1 className="text-4xl font-bold tracking-tight lg:text-5xl">{title}</h1>
      {subtitle && <p className="mt-2 text-lg text-muted">{subtitle}</p>}
    </header>
  );
}
