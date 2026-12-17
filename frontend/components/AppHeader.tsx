"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";

import { apiFetch } from "@/lib/client";
import { formatRole } from "@/lib/format";
import type { MeResponse } from "@/types/api";

const NAV_ITEMS = [
  { href: "/farmers", label: "Farmers" },
  { href: "/company", label: "Company setup" },
  { href: "/notifications", label: "SMS notifications" },
];

export default function AppHeader() {
  const pathname = usePathname();
  const [me, setMe] = useState<MeResponse | null>(null);
  const [signingOut, setSigningOut] = useState(false);

  useEffect(() => {
    let active = true;
    apiFetch<MeResponse>("/api/auth/me").then((res) => {
      if (active && res.success && res.data) {
        setMe(res.data);
      }
    });
    return () => {
      active = false;
    };
  }, []);

  async function handleSignOut() {
    setSigningOut(true);
    await apiFetch("/api/auth/logout", { method: "POST" });
    window.location.assign("/login");
  }

  const meta = me?.current_company
    ? `${me.current_company.name}${me.role ? ` · ${formatRole(me.role)}` : ""}`
    : me?.user.email ?? "";
  const navItems = me?.is_platform_admin
    ? [...NAV_ITEMS, { href: "/platform", label: "Platform" }]
    : NAV_ITEMS;

  return (
    <header className="topbar">
      <div className="topbar-inner">
        <Link href="/farmers" className="brand">
          <span className="brand-mark" aria-hidden="true">
            F
          </span>
          <span className="brand-text">
            F-Pay
            <small className="brand-sub">Farmer payments</small>
          </span>
        </Link>
        <nav className="nav-links" aria-label="Main">
          {navItems.map((item) => {
            const active = pathname === item.href || pathname.startsWith(`${item.href}/`);
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`nav-link${active ? " nav-link-active" : ""}`}
              >
                {item.label}
              </Link>
            );
          })}
        </nav>
        <div className="user-area">
          {me ? (
            <>
              <div className="user-meta">
                <strong>{me.user.full_name}</strong>
                <span>{meta}</span>
              </div>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={handleSignOut}
                disabled={signingOut}
              >
                {signingOut ? "Signing out…" : "Sign out"}
              </button>
            </>
          ) : (
            <span className="loading-text">Loading account…</span>
          )}
        </div>
      </div>
    </header>
  );
}
