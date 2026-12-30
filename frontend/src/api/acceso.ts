import { api } from "./cliente";

/** How long to wait for the session check, in ms, before offering to retry. */
const ESPERA_SESION = 10_000;

/** Resolves when the session is open; rejects with a 401 ApiError when it is not. */
export async function consultarSesion(): Promise<void> {
  await api("/auth/sesion", { signal: AbortSignal.timeout(ESPERA_SESION) });
}

export async function login(password: string): Promise<void> {
  await api("/auth/login", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ password }),
  });
}

export async function logout(): Promise<void> {
  await api("/auth/logout", { method: "POST" });
}
