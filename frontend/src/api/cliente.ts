/** Error answered by the API, with its HTTP status. */
export class ApiError extends Error {
  readonly status: number;

  constructor(status: number) {
    super(`API error ${status}`);
    this.name = "ApiError";
    this.status = status;
  }
}

type Listener = () => void;
const sinSesionListeners = new Set<Listener>();

/** Calls listener whenever the API answers 401. Returns the unsubscribe function. */
export function onSinSesion(listener: Listener): () => void {
  sinSesionListeners.add(listener);
  return () => {
    sinSesionListeners.delete(listener);
  };
}

/** Tells the app that the session is no longer open. */
export function avisarSinSesion() {
  sinSesionListeners.forEach((listener) => listener());
}

/** Calls the API under /api/v1 and throws ApiError unless it answers 2xx. */
export async function api(path: string, init?: RequestInit): Promise<Response> {
  const res = await fetch(`/api/v1${path}`, init);
  if (res.status === 401) avisarSinSesion();
  if (!res.ok) throw new ApiError(res.status);
  return res;
}
