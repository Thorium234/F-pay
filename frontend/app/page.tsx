import { cookies } from "next/headers";
import { redirect } from "next/navigation";

export const dynamic = "force-dynamic";

export default async function HomePage() {
  const store = await cookies();
  if (store.get("fpay_access")?.value || store.get("fpay_refresh")?.value) {
    redirect("/notifications");
  }
  redirect("/login");
}
