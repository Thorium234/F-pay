import { cookies } from "next/headers";
import { redirect } from "next/navigation";

import AppHeader from "@/components/AppHeader";

export const dynamic = "force-dynamic";

export default async function ConsoleLayout({ children }: { children: React.ReactNode }) {
  const store = await cookies();
  if (!store.get("fpay_access")?.value && !store.get("fpay_refresh")?.value) {
    redirect("/login");
  }
  return (
    <div className="app-shell">
      <AppHeader />
      <main className="page">{children}</main>
    </div>
  );
}
