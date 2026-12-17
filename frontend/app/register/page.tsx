import type { Metadata } from "next";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";

import RegisterForm from "@/components/RegisterForm";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Register company · F-Pay",
};

export default async function RegisterPage() {
  const store = await cookies();
  if (store.get("fpay_access")?.value || store.get("fpay_refresh")?.value) {
    redirect("/");
  }
  return (
    <main className="login-page">
      <RegisterForm />
    </main>
  );
}
