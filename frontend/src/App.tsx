import { useEffect, useState } from "react";

type ApiState = "checking" | "ok" | "down";

// Placeholder screen: confirms the frontend can reach the API through the proxy.
export default function App() {
  const [api, setApi] = useState<ApiState>("checking");

  useEffect(() => {
    fetch("/api/v1/salud")
      .then((res) => setApi(res.ok ? "ok" : "down"))
      .catch(() => setApi("down"));
  }, []);

  const label = { checking: "Checking API…", ok: "API online", down: "API offline" }[api];

  return (
    <main className="min-h-screen grid place-items-center bg-slate-50 p-6">
      <div className="text-center">
        <h1 className="text-2xl font-semibold text-slate-900">Flota Guilhebe</h1>
        <p className="mt-2 text-slate-600">{label}</p>
      </div>
    </main>
  );
}
