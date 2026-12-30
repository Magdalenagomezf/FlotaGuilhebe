import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createMemoryRouter, RouterProvider } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { routes } from "./routes";

async function renderAt(path: string) {
  const router = createMemoryRouter(routes, { initialEntries: [path] });
  render(<RouterProvider router={router} />);
  await screen.findByRole("main");
}

beforeEach(() => {
  // Every API call succeeds, so the session is open.
  vi.stubGlobal("fetch", vi.fn(async () => new Response(null, { status: 204 })));
});

const sections = [
  { name: "Inicio", path: "/", title: "Buen día" },
  { name: "Flota", path: "/flota", title: "Flota" },
  { name: "Cargar", path: "/cargar", title: "Cargar" },
  { name: "Vencimientos", path: "/vencimientos", title: "Vencimientos" },
];

describe("app navigation", () => {
  it.each(["Menú inferior", "Menú lateral"])("%s links to every section", async (label) => {
    await renderAt("/");
    const nav = screen.getByRole("navigation", { name: label });
    for (const { name, path } of sections) {
      expect(within(nav).getByRole("link", { name: new RegExp(name, "i") })).toHaveAttribute("href", path);
    }
  });

  it.each(sections)("$path shows the $name page and marks it active", async ({ name, path, title }) => {
    await renderAt(path);
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent(title);
    const bottom = screen.getByRole("navigation", { name: "Menú inferior" });
    expect(within(bottom).getByRole("link", { name: new RegExp(name, "i") })).toHaveAttribute("aria-current", "page");
  });

  it("moves between sections from the menu", async () => {
    await renderAt("/");
    const bottom = screen.getByRole("navigation", { name: "Menú inferior" });
    await userEvent.click(within(bottom).getByRole("link", { name: /flota/i }));
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("Flota");
  });

  it("shows a not-found page for unknown paths", async () => {
    await renderAt("/no-existe");
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("No encontramos esta página");
    expect(screen.getByRole("link", { name: /volver al inicio/i })).toHaveAttribute("href", "/");
  });
});
