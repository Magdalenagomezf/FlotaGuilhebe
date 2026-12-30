import { NavLink } from "react-router";
import { CerrarSesion } from "../../acceso/CerrarSesion";
import { Logo } from "./Logo";
import { sections } from "./sections";

/** Computer navigation: card on the left with the same sections. */
export function Sidebar() {
  const { inicio, flota, vencimientos, cargar } = sections;
  const CargarIcon = cargar.icon;
  return (
    <aside className="hidden w-60 shrink-0 lg:block">
      <nav
        aria-label="Menú lateral"
        className="sticky top-6 flex flex-col gap-1 rounded-card border border-line bg-surface p-4"
      >
        <Logo className="mb-5 px-1" />
        {[inicio, flota, vencimientos].map(({ path, label, icon: Icon }) => (
          <NavLink
            key={path}
            to={path}
            end
            className={({ isActive }) =>
              `flex items-center gap-3 rounded-2xl px-4 py-3 font-medium ${isActive ? "bg-brand-50 text-brand-700" : "text-ink hover:bg-sand"}`
            }
          >
            <Icon aria-hidden className="size-5" strokeWidth={1.75} />
            {label}
          </NavLink>
        ))}
        <NavLink
          to={cargar.path}
          className="mt-4 flex items-center justify-center gap-2 rounded-2xl bg-brand-600 px-4 py-3 font-semibold text-white hover:bg-brand-700"
        >
          <CargarIcon aria-hidden className="size-5" strokeWidth={2} />
          Cargar trabajo
        </NavLink>
        <CerrarSesion className="mt-4 border-t border-line pt-4" />
      </nav>
    </aside>
  );
}
