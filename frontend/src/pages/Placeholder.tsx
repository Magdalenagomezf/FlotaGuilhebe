import type { ReactNode } from "react";
import { Card } from "../components/ui/Card";
import { PageHeader } from "../components/layout/PageHeader";

/** Temporary page body until the section's user stories are built. */
export function Placeholder({ title, subtitle, children }: { title: string; subtitle: string; children: ReactNode }) {
  return (
    <>
      <PageHeader title={title} subtitle={subtitle} />
      <Card className="text-muted">{children}</Card>
    </>
  );
}
