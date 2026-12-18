"use client";

import { useCallback, useEffect, useState } from "react";

type Farmer = {
  id: string;
  farmer_number: string;
  first_name: string;
  last_name: string;
  phone: string;
  status: string;
  preferred_payment_method: string;
  bank_name?: string;
  mobile_money_number?: string;
};

export default function FarmersPage() {
  const [farmers, setFarmers] = useState<Farmer[]>([]);
  const [message, setMessage] = useState("");
  const [loading, setLoading] = useState(true);
  const [form, setForm] = useState({
    first_name: "", last_name: "", phone: "", farmer_number: "",
    national_id: "", preferred_payment_method: "BANK", bank_name: "", bank_account_number: "",
  });

  const load = useCallback(async () => {
    setLoading(true);
    setMessage("");
    const res = await fetch("/api/farmers");
    const data = await res.json();
    if (res.ok && data.success) {
      setFarmers((data.data ?? []) as Farmer[]);
    } else {
      setMessage(data?.message ?? "Failed to load farmers.");
    }
    setLoading(false);
  }, []);

  useEffect(() => { void load(); }, [load]);

  async function createFarmer(e: React.FormEvent) {
    e.preventDefault();
    setMessage("");
    const res = await fetch("/api/farmers", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(form),
    });
    const data = await res.json();
    if (!res.ok || !data.success) {
      setMessage(data?.message ?? "Failed to register farmer.");
      return;
    }
    setForm({ first_name: "", last_name: "", phone: "", farmer_number: "", national_id: "", preferred_payment_method: "BANK", bank_name: "", bank_account_number: "" });
    await load();
  }

  return (
    <>
      <div className="card">
        <h1>Farmers</h1>
        {message && <p className="error">{message}</p>}
      </div>
      <div className="card">
        <h2>Register farmer</h2>
        <form onSubmit={createFarmer}>
          <label>First name</label><input required value={form.first_name} onChange={(e) => setForm({ ...form, first_name: e.target.value })} />
          <label>Last name</label><input required value={form.last_name} onChange={(e) => setForm({ ...form, last_name: e.target.value })} />
          <label>Phone</label><input required value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} />
          <label>Farmer number</label><input required value={form.farmer_number} onChange={(e) => setForm({ ...form, farmer_number: e.target.value })} />
          <label>National ID (optional)</label><input value={form.national_id} onChange={(e) => setForm({ ...form, national_id: e.target.value })} />
          <label>Payment method</label>
          <select value={form.preferred_payment_method} onChange={(e) => setForm({ ...form, preferred_payment_method: e.target.value })}>
            <option value="BANK">Bank</option><option value="MOBILE_MONEY">Mobile money</option>
          </select>
          <label>Bank name</label><input value={form.bank_name} onChange={(e) => setForm({ ...form, bank_name: e.target.value })} />
          <label>Bank account number</label><input value={form.bank_account_number} onChange={(e) => setForm({ ...form, bank_account_number: e.target.value })} />
          <button type="submit">Register</button>
        </form>
      </div>
      <div className="card">
        <h2>Registered farmers</h2>
        {loading ? <p>Loading...</p> : farmers.length === 0 ? <p>No farmers found.</p> : (
          <table><thead><tr><th>Number</th><th>Name</th><th>Phone</th><th>Status</th><th>Method</th></tr></thead>
            <tbody>{farmers.map((f) => <tr key={f.id}><td>{f.farmer_number}</td><td>{f.first_name} {f.last_name}</td><td>{f.phone}</td><td>{f.status}</td><td>{f.preferred_payment_method}</td></tr>)}</tbody>
          </table>
        )}
      </div>
    </>
  );
}
