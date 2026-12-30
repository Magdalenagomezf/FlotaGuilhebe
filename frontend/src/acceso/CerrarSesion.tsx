import { LogOut } from "lucide-react";
import { useState } from "react";
import { logout } from "../api/acceso";
import { ApiError, avisarSinSesion } from "../api/cliente";
import { Button } from "../components/ui/Button";

/** Button that closes the session on this device. */
export function CerrarSesion({ className = "" }: { className?: string }) {
  const [cerrando, setCerrando] = useState(false);
  const [fallo, setFallo] = useState(false);

  async function cerrar() {
    setCerrando(true);
    setFallo(false);
    try {
      await logout();
      avisarSinSesion();
    } catch (err) {
      // On a 401 the session was already closed and the login is showing.
      if (err instanceof ApiError && err.status === 401) return;
      setFallo(true);
      setCerrando(false);
    }
  }

  return (
    <div className={className}>
      <Button variant="outline" className="w-full" disabled={cerrando} onClick={cerrar}>
        <LogOut aria-hidden className="size-5" strokeWidth={1.75} />
        Cerrar sesión
      </Button>
      {fallo && (
        <p role="alert" className="mt-2 text-sm text-danger-700">
          No pudimos cerrar la sesión. Probá de nuevo.
        </p>
      )}
    </div>
  );
}
