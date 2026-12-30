import { CerrarSesion } from "../acceso/CerrarSesion";
import { Placeholder } from "./Placeholder";

export default function Inicio() {
  return (
    <>
      <Placeholder title="Buen día" subtitle="Lo que necesita atención en la flota">
        Acá vas a ver lo vencido, lo que vence pronto y los service cercanos.
      </Placeholder>
      {/* Computers have this button in the sidebar. */}
      <CerrarSesion className="mt-6 lg:hidden" />
    </>
  );
}
