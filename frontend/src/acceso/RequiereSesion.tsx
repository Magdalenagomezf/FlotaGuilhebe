import { useCallback, useEffect, useState } from "react";
import { Outlet } from "react-router";
import { consultarSesion } from "../api/acceso";
import { ApiError, onSinSesion } from "../api/cliente";
import { Button } from "../components/ui/Button";
import Login from "../pages/Login";

type Estado = "consultando" | "abierta" | "cerrada" | "sin-conexion";

/**
 * Shows the app only while the session is open, and the login otherwise. The
 * URL does not change, so logging in lands on the page that was requested.
 */
export function RequiereSesion() {
  const [estado, setEstado] = useState<Estado>("consultando");

  const consultar = useCallback(() => {
    setEstado("consultando");
    consultarSesion().then(
      () => setEstado("abierta"),
      (err) => setEstado(err instanceof ApiError && err.status === 401 ? "cerrada" : "sin-conexion"),
    );
  }, []);

  useEffect(() => {
    consultar();
    return onSinSesion(() => setEstado("cerrada"));
  }, [consultar]);

  switch (estado) {
    case "consultando":
      return (
        <div className="grid min-h-dvh place-content-center p-5">
          <p role="status" className="animate-late text-lg text-muted">
            Cargando…
          </p>
        </div>
      );
    case "abierta":
      return <Outlet />;
    case "cerrada":
      return <Login onEntrar={() => setEstado("abierta")} />;
    case "sin-conexion":
      return (
        <div className="grid min-h-dvh place-content-center justify-items-center gap-4 p-5 text-center">
          <p className="text-lg text-muted">No pudimos conectar con la app. Revisá tu conexión a internet.</p>
          <Button onClick={consultar}>Reintentar</Button>
        </div>
      );
  }
}
