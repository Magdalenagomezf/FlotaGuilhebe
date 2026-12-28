import { CalendarDays, House, Plus, Truck, type LucideIcon } from "lucide-react";

export type Section = { path: string; label: string; icon: LucideIcon };

/** The four app sections shared by the bottom bar (phone) and the sidebar (computer). */
export const sections = {
  inicio: { path: "/", label: "Inicio", icon: House },
  flota: { path: "/flota", label: "Flota", icon: Truck },
  cargar: { path: "/cargar", label: "Cargar", icon: Plus },
  vencimientos: { path: "/vencimientos", label: "Vencimientos", icon: CalendarDays },
} satisfies Record<string, Section>;
