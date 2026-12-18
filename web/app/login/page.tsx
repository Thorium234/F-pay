"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";

export default function LoginPage() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [companyId, setCompanyId] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setMessage("");
    try {
      const res = await fetch("/api/auth/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password, company_id: companyId || undefined }),
      });
      const data = await res.json();
      if (!res.ok) {
        setMessage(data?.message ?? "Login failed.");
        return;
      }
      router.push("/farmers");
      router.refresh();
    } catch {
      setMessage("Could not reach the server.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="card" style={{ maxWidth: 480 }}>
      <h1>Sign in</h1>
      <form onSubmit={submit}>
        <label>Email</label>
        <input value={email} onChange={(e) => setEmail(e.target.value)} type="email" required />
        <label>Password</label>
        <input value={password} onChange={(e) => setPassword(e.target.value)} type="password" required />
        <label>Company ID (if you belong to multiple companies)</label>
        <input value={companyId} onChange={(e) => setCompanyId(e.target.value)} placeholder="optional" />
        {message && <p className="error">{message}</p>}
        <button disabled={busy} type="submit">{busy ? "Signing in..." : "Sign in"}</button>
      </form>
    </div>
  );
}
