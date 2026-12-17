"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";

import { apiFetch, errorLines } from "@/lib/client";
import type { Company, LoginResponse } from "@/types/api";

export default function LoginForm() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [selecting, setSelecting] = useState<string | null>(null);
  const [errors, setErrors] = useState<string[]>([]);
  const [companies, setCompanies] = useState<Company[] | null>(null);
  const [userName, setUserName] = useState("");

  function goToConsole(destination: "/farmers" | "/platform" = "/farmers") {
    router.replace(destination);
    router.refresh();
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setErrors([]);
    const details: Record<string, string> = {};
    if (!email.trim()) {
      details.email = "Email is required.";
    }
    if (!password) {
      details.password = "Password is required.";
    }
    if (Object.keys(details).length > 0) {
      setErrors(errorLines("Validation failed.", details));
      return;
    }
    setLoading(true);
    const res = await apiFetch<LoginResponse>("/api/auth/login", {
      method: "POST",
      body: { email: email.trim(), password },
    });
    setLoading(false);
    if (!res.success || !res.data) {
      setErrors(errorLines(res.message ?? "Login failed.", res.error?.details));
      return;
    }
    if (res.data.current_company) {
      goToConsole("/farmers");
      return;
    }
    if (res.data.is_platform_admin && res.data.companies.length === 0) {
      goToConsole("/platform");
      return;
    }
    setUserName(res.data.user.full_name);
    setCompanies(res.data.companies);
  }

  async function handleSelectCompany(companyId: string) {
    setErrors([]);
    setSelecting(companyId);
    const res = await apiFetch<{ company: Company }>("/api/auth/select-company", {
      method: "POST",
      body: { company_id: companyId },
    });
    setSelecting(null);
    if (!res.success) {
      setErrors(errorLines(res.message ?? "Could not select the company.", res.error?.details));
      return;
    }
    goToConsole();
  }

  async function handleStartOver() {
    setSelecting("reset");
    await apiFetch("/api/auth/logout", { method: "POST" });
    setSelecting(null);
    setCompanies(null);
    setPassword("");
    setErrors([]);
  }

  return (
    <div className="login-card">
      <div className="login-brand">
        <span className="brand-mark" aria-hidden="true">
          F
        </span>
        <h1>F-Pay</h1>
      </div>

      {companies ? (
        <>
          <p className="login-sub">
            Welcome, {userName}. Choose the company you want to work in.
          </p>
          {errors.length > 0 && (
            <div className="alert alert-error" role="alert">
              <ul>
                {errors.map((line, index) => (
                  <li key={index}>{line}</li>
                ))}
              </ul>
            </div>
          )}
          <div className="company-picker">
            {companies.map((company) => (
              <button
                key={company.id}
                type="button"
                className="company-option"
                onClick={() => handleSelectCompany(company.id)}
                disabled={selecting !== null}
              >
                {selecting === company.id ? `Opening ${company.name}…` : company.name}
              </button>
            ))}
          </div>
          <p className="login-footnote">
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={handleStartOver}
              disabled={selecting !== null}
            >
              Sign in with another account
            </button>
          </p>
        </>
      ) : (
        <>
          <p className="login-sub">Sign in to the farmer payments console.</p>
          {errors.length > 0 && (
            <div className="alert alert-error" role="alert">
              <ul>
                {errors.map((line, index) => (
                  <li key={index}>{line}</li>
                ))}
              </ul>
            </div>
          )}
          <form className="login-form" onSubmit={handleSubmit} noValidate>
            <div className="field">
              <label htmlFor="login-email">Email</label>
              <input
                id="login-email"
                name="email"
                type="email"
                autoComplete="username"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                placeholder="admin@company.co.ke"
                required
              />
            </div>
            <div className="field">
              <label htmlFor="login-password">Password</label>
              <input
                id="login-password"
                name="password"
                type="password"
                autoComplete="current-password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                required
              />
            </div>
            <button type="submit" className="btn btn-primary" disabled={loading}>
              {loading ? "Signing in…" : "Sign in"}
            </button>
          </form>
          <p className="login-footnote">
            New company? <Link href="/register">Register your company</Link>. It can sign in after the platform
            administrator approves it.
          </p>
          <p className="login-footnote">Contact your company administrator if you need access.</p>
        </>
      )}
    </div>
  );
}
