import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { act } from "react";
import { createMemoryRouter, RouterProvider } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { api } from "../api/cliente";
import { routes } from "../routes";

const PASSWORD = "camiones-2026";

/** Minimal in-memory version of the auth endpoints. */
let abierta: boolean;
/** When set, every request to this path fails with this status (0 = no network). */
let falla: { path: string; status: number } | null;

beforeEach(() => {
  abierta = false;
  falla = null;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string, init?: RequestInit) => {
      const path = url.replace("/api/v1", "");
      if (falla?.path === path) {
        if (falla.status === 0) throw new TypeError("Failed to fetch");
        return new Response(null, { status: falla.status });
      }
      if (path === "/auth/login") {
        abierta = JSON.parse(String(init?.body)).password === PASSWORD;
      } else if (path === "/auth/logout" && abierta) {
        abierta = false;
        return new Response(null, { status: 204 });
      }
      return new Response(null, { status: abierta ? 204 : 401 });
    }),
  );
});

function renderAt(path: string) {
  render(<RouterProvider router={createMemoryRouter(routes, { initialEntries: [path] })} />);
}

async function entrar(password: string) {
  await userEvent.type(await screen.findByLabelText("Contraseña"), password);
  await userEvent.click(screen.getByRole("button", { name: "Entrar" }));
}

describe("login", () => {
  it("shows only the login without a session", async () => {
    renderAt("/flota");
    expect(await screen.findByLabelText("Contraseña")).toHaveAttribute("type", "password");
    expect(screen.queryByRole("navigation")).not.toBeInTheDocument();
  });

  it("opens the requested page after the right password", async () => {
    renderAt("/flota");
    await entrar(PASSWORD);
    expect(await screen.findByRole("heading", { level: 1, name: "Flota" })).toBeInTheDocument();
    expect(screen.queryByLabelText("Contraseña")).not.toBeInTheDocument();
  });

  it("shows a message and stays out after a wrong password", async () => {
    renderAt("/");
    await entrar("otra");
    expect(await screen.findByRole("alert")).toHaveTextContent("Contraseña incorrecta");
    expect(screen.getByLabelText("Contraseña")).toBeInvalid();
    expect(screen.queryByRole("navigation")).not.toBeInTheDocument();
  });

  it("does not blame the password when the server fails", async () => {
    falla = { path: "/auth/login", status: 500 };
    renderAt("/");
    await entrar(PASSWORD);
    expect(await screen.findByRole("alert")).toHaveTextContent("No pudimos conectar");
  });

  it("asks to wait after too many attempts", async () => {
    falla = { path: "/auth/login", status: 429 };
    renderAt("/");
    await entrar("otra");
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Demasiados intentos. Probá de nuevo en unos minutos.",
    );
  });

  it("shows that it is loading and offers to retry when the check hangs", async () => {
    const limite = new AbortController();
    const timeout = vi.spyOn(AbortSignal, "timeout").mockReturnValue(limite.signal);
    vi.stubGlobal(
      "fetch",
      (_url: string, init?: RequestInit) =>
        new Promise((_resolve, reject) => {
          init?.signal?.addEventListener("abort", () => reject(init.signal?.reason));
        }),
    );
    renderAt("/");
    expect(await screen.findByRole("status")).toHaveTextContent("Cargando");
    act(() => limite.abort());
    expect(await screen.findByRole("button", { name: "Reintentar" })).toBeInTheDocument();
    expect(timeout).toHaveBeenCalledWith(10_000);
    timeout.mockRestore();
  });

  it("offers to retry when the session cannot be checked", async () => {
    abierta = true;
    falla = { path: "/auth/sesion", status: 0 };
    renderAt("/");
    const reintentar = await screen.findByRole("button", { name: "Reintentar" });
    falla = null;
    await userEvent.click(reintentar);
    expect(await screen.findByRole("main")).toBeInTheDocument();
  });

  it("goes back to the login when a later call returns 401", async () => {
    abierta = true;
    renderAt("/");
    await screen.findByRole("main");
    abierta = false;
    await act(async () => {
      await api("/camiones").catch(() => {});
    });
    expect(await screen.findByLabelText("Contraseña")).toBeInTheDocument();
  });
});

describe("logout", () => {
  it("closes the session from the app", async () => {
    abierta = true;
    renderAt("/");
    // One button in the computer sidebar and one on the phone home page.
    const [boton] = await screen.findAllByRole("button", { name: "Cerrar sesión" });
    await userEvent.click(boton);
    expect(await screen.findByLabelText("Contraseña")).toBeInTheDocument();
    expect(abierta).toBe(false);
  });

  it("stays in and says so when the server cannot close it", async () => {
    abierta = true;
    falla = { path: "/auth/logout", status: 0 };
    renderAt("/");
    const [boton] = await screen.findAllByRole("button", { name: "Cerrar sesión" });
    await userEvent.click(boton);
    expect(await screen.findByRole("alert")).toHaveTextContent("No pudimos cerrar la sesión");
    expect(screen.getByRole("main")).toBeInTheDocument();
  });
});
