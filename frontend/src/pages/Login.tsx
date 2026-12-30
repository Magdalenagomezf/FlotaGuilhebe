import { useState, type FormEvent } from "react";
import { login } from "../api/acceso";
import { ApiError } from "../api/cliente";
import { Logo } from "../components/layout/Logo";
import { Button } from "../components/ui/Button";
import { Card } from "../components/ui/Card";

type Problema = "password" | "espera" | "conexion";

const mensajes: Record<Problema, string> = {
  password: "Contraseña incorrecta. Probá de nuevo.",
  espera: "Demasiados intentos. Probá de nuevo en unos minutos.",
  conexion: "No pudimos conectar con la app. Probá de nuevo en un rato.",
};

function problemaDe(err: unknown): Problema {
  if (err instanceof ApiError && err.status === 401) return "password";
  if (err instanceof ApiError && err.status === 429) return "espera";
  return "conexion";
}

export default function Login({ onEntrar }: { onEntrar: () => void }) {
  const [password, setPassword] = useState("");
  const [enviando, setEnviando] = useState(false);
  const [problema, setProblema] = useState<Problema | null>(null);

  async function entrar(event: FormEvent) {
    event.preventDefault();
    setEnviando(true);
    setProblema(null);
    try {
      await login(password);
      onEntrar();
    } catch (err) {
      setProblema(problemaDe(err));
      setEnviando(false);
    }
  }

  return (
    <div className="grid min-h-dvh place-items-center p-5">
      <Card className="w-full max-w-sm lg:p-8">
        <Logo className="mb-8" />
        <h1 className="mb-6 text-3xl font-bold tracking-tight">Entrar</h1>
        <form onSubmit={entrar}>
          <label htmlFor="password" className="mb-2 block font-medium">
            Contraseña
          </label>
          <input
            id="password"
            type="password"
            autoComplete="current-password"
            autoFocus
            required
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            aria-invalid={problema === "password"}
            aria-describedby={problema ? "login-problema" : undefined}
            className="min-h-12 w-full rounded-2xl border border-line bg-surface px-4 text-base focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-600 aria-invalid:border-danger-600"
          />
          {problema && (
            <p id="login-problema" role="alert" className="mt-2 text-sm text-danger-700">
              {mensajes[problema]}
            </p>
          )}
          <Button type="submit" className="mt-6 w-full" disabled={enviando}>
            Entrar
          </Button>
        </form>
      </Card>
    </div>
  );
}
