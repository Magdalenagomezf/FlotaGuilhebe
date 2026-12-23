import { NavLink } from "react-router";
import { sections, type Section } from "./sections";

function Tab({ path, label, icon: Icon }: Section) {
  return (
    <NavLink
      to={path}
      end
      className={({ isActive }) =>
        `flex flex-1 flex-col items-center gap-1 py-2 text-sm font-medium ${isActive ? "text-brand-600" : "text-muted"}`
      }
    >
      <Icon aria-hidden className="size-6" strokeWidth={1.75} />
      {label}
    </NavLink>
  );
}

/** Phone navigation: floating bar with a round "Cargar" button in the middle. */
export function BottomNav() {
  const { inicio, flota, cargar, vencimientos } = sections;
  const CargarIcon = cargar.icon;
  return (
    <nav
      aria-label="Menú inferior"
      className="fixed inset-x-3 bottom-3 z-10 flex items-center rounded-full border border-line bg-surface px-2 py-1 shadow-lg lg:hidden"
      style={{ marginBottom: "env(safe-area-inset-bottom)" }}
    >
      <Tab {...inicio} />
      <Tab {...flota} />
      <NavLink
        to={cargar.path}
        aria-label={cargar.label}
        className={({ isActive }) =>
          `mx-2 grid size-16 shrink-0 place-items-center rounded-full bg-brand-600 text-white transition-colors hover:bg-brand-700 ${isActive ? "ring-4 ring-brand-50" : ""}`
        }
      >
        <CargarIcon aria-hidden className="size-8" strokeWidth={2} />
      </NavLink>
      <Tab {...vencimientos} />
    </nav>
  );
}
