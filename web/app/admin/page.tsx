"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";

type Company = { id: string; name: string; registration_number: string; status: string; country_code: string };

export default function AdminPage() {
  const router = useRouter();
  const [companies, setCompanies] = useState<Company[]>([]);
  const [company, setCompany] = useState({ name: "", registration_number: "", email: "", phone: "", address: "" });
  const [user, setUser] = useState({ company_id: "", full_name: "", email: "", password: "", role: "FARMER_REGISTRATION_OFFICER" });
  const [message, setMessage] = useState("");
  const [ready, setReady] = useState(false);

  useEffect(() => {
    (async () => {
      const res = await fetch("/api/me");
      if (!res.ok) {
        router.push("/login");
        return;
      }
      const me = await res.json();
      if (!me?.data?.is_platform_admin) {
        setMessage("Platform administrator access required.");
        return;
      }
      setReady(true);
      const coRes = await fetch("/api/companies");
      const coData = await coRes.json();
      if (coData.success) {
        const data = coData.data as Company[] | Company;
        setCompanies(Array.isArray(data) ? data : data ? [data] : []);
      }
    })();
  }, [router]);

  async function createCompany(e: React.FormEvent) {
    e.preventDefault();
    setMessage("");
    const res = await fetch("/api/admin/companies", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(company),
    });
    const data = await res.json();
    if (!res.ok || !data.success) {
      setMessage(data?.message ?? "Failed to create company.");
      return;
    }
    setCompany({ name: "", registration_number: "", email: "", phone: "", address: "" });
    router.refresh();
    window.location.reload();
  }

  async function createUser(e: React.FormEvent) {
    e.preventDefault();
    setMessage("");
    const res = await fetch("/api/admin/company-users", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(user),
    });
    const data = await res.json();
    if (!res.ok || !data.success) {
      setMessage(data?.message ?? "Failed to create company user.");
      return;
    }
    setUser({ ...user, full_name: "", email: "", password: "" });
    setMessage("Company user created.");
  }

  if (!ready) return <div className="card"><h1>Platform admin</h1>{message ? <p className="error">{message}</p> : <p>Loading...</p>}</div>;

  return (
    <>
      <div className="card"><h1>Platform administration</h1>{message && <p className="ok">{message}</p>}</div>
      <div className="card">
        <h2>Companies</h2>
        {companies.length === 0 ? <p>No companies yet.</p> : (
          <table><thead><tr><th>Name</th><th>Registration</th><th>Country</th><th>Status</th><th>ID</th></tr></thead>
            <tbody>{companies.map((co) => <tr key={co.id}><td>{co.name}</td><td>{co.registration_number}</td><td>{co.country_code}</td><td>{co.status}</td><td><code>{co.id}</code></td></tr>)}</tbody></table>
        )}
      </div>
      <div className="card">
        <h2>Register company</h2>
        <form onSubmit={createCompany}>
          <label>Name</label><input required value={company.name} onChange={(e) => setCompany({ ...company, name: e.target.value })} />
          <label>Registration number</label><input value={company.registration_number} onChange={(e) => setCompany({ ...company, registration_number: e.target.value })} />
          <label>Email</label><input type="email" value={company.email} onChange={(e) => setCompany({ ...company, email: e.target.value })} />
          <label>Phone</label><input value={company.phone} onChange={(e) => setCompany({ ...company, phone: e.target.value })} />
          <label>Address</label><input value={company.address} onChange={(e) => setCompany({ ...company, address: e.target.value })} />
          <button type="submit">Create company</button>
        </form>
      </div>
      <div className="card">
        <h2>Create company user</h2>
        <form onSubmit={createUser}>
          <label>Company ID</label><input required value={user.company_id} onChange={(e) => setUser({ ...user, company_id: e.target.value })} />
          <label>Full name</label><input required value={user.full_name} onChange={(e) => setUser({ ...user, full_name: e.target.value })} />
          <label>Email</label><input required type="email" value={user.email} onChange={(e) => setUser({ ...user, email: e.target.value })} />
          <label>Temporary password</label><input required type="password" value={user.password} onChange={(e) => setUser({ ...user, password: e.target.value })} />
          <label>Role</label>
          <select value={user.role} onChange={(e) => setUser({ ...user, role: e.target.value })}>
            <option value="FARMER_REGISTRATION_OFFICER">Farmer Registration Officer</option>
            <option value="COMPANY_ADMIN">Company Admin</option>
            <option value="FINANCE_MANAGER">Finance Manager</option>
            <option value="FINANCE_APPROVER">Finance Approver</option>
            <option value="DELIVERY_OFFICER">Delivery Officer</option>
            <option value="AUDITOR">Auditor</option>
          </select>
          <button type="submit">Create user</button>
        </form>
      </div>
    </>
  );
}
