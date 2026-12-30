import type { RouteObject } from "react-router";
import { RequiereSesion } from "./acceso/RequiereSesion";
import { AppLayout } from "./components/layout/AppLayout";
import Cargar from "./pages/Cargar";
import Flota from "./pages/Flota";
import Inicio from "./pages/Inicio";
import NoEncontrada from "./pages/NoEncontrada";
import Vencimientos from "./pages/Vencimientos";

export const routes: RouteObject[] = [
  {
    element: <RequiereSesion />,
    children: [
      {
        element: <AppLayout />,
        children: [
          { index: true, element: <Inicio /> },
          { path: "flota", element: <Flota /> },
          { path: "cargar", element: <Cargar /> },
          { path: "vencimientos", element: <Vencimientos /> },
          { path: "*", element: <NoEncontrada /> },
        ],
      },
    ],
  },
];
