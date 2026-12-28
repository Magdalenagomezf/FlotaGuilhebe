import { Outlet } from "react-router";
import { BottomNav } from "./BottomNav";
import { Sidebar } from "./Sidebar";

/** Shell shared by every screen: sidebar on computers, bottom bar on phones. */
export function AppLayout() {
  return (
    <div className="mx-auto flex min-h-dvh max-w-7xl gap-6 p-5 pb-32 lg:p-6">
      <Sidebar />
      <main className="min-w-0 flex-1">
        <Outlet />
      </main>
      <BottomNav />
    </div>
  );
}
