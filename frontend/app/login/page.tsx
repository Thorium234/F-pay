import type { Metadata } from "next";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";

import LoginForm from "@/components/LoginForm";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Sign in · F-Pay",
};

export default async function LoginPage() {
  const store = await cookies();
  if (store.get("fpay_access")?.value || store.get("fpay_refresh")?.value) {
    redirect("/notifications");
  }
  return (
    <main className="login-page">
      <LoginForm />
    </main>
  );
}
