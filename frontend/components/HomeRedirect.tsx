"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";

import { apiFetch } from "@/lib/client";
import type { MeResponse } from "@/types/api";

// Sends a signed-in user to the right home: platform admins without a company
// go to the approval console; everyone else goes to the farmer console.
export default function HomeRedirect() {
  const router = useRouter();

  useEffect(() => {
    let active = true;
    apiFetch<MeResponse>("/api/auth/me").then((res) => {
      if (!active) {
        return;
      }
      if (res.success && res.data) {
        router.replace(res.data.is_platform_admin && !res.data.current_company ? "/platform" : "/farmers");
        return;
      }
      router.replace("/login");
    });
    return () => {
      active = false;
    };
  }, [router]);

  return (
    <main className="login-page">
      <p className="loading-text">Loading your account…</p>
    </main>
  );
}
