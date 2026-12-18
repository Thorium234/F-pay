"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";

type Envelope<T> = { success: boolean; message?: string; data?: T };
type Farmer = { id: string; farmer_number: string; first_name: string; last_name: string; status: string };
type Crop = { id: string; name: string; unit_of_measure: string; enabled_for_company?: boolean };
type Location = { id: string; name: string; location_code: string };
type Delivery = {
  id: string;
  delivery_number: string;
  farmer_number: string;
  farmer_name: string;
  crop_name: string;
  location_name: string;
  delivery_date: string;
  gross_quantity: string;
  rejected_quantity: string;
  net_quantity: string;
  unit_of_measure: string;
  status: string;
};
type RatePlan = { id: string; name: string; crop_name: string; currency: string; status: string };
type RateVersion = {
  id: string;
  version_number: number;
  rate_per_unit_minor: number;
  unit_of_measure: string;
  effective_from: string;
  effective_to: string;
  status: string;
};
type Period = { id: string; name: string; period_start: string; period_end: string; status: string };
type Calculation = {
  id: string;
  payment_period_id: string;
  company_farmer_id: string;
  farmer_number: string;
  farmer_name: string;
  version_number: number;
  total_quantity: string;
  gross_amount_minor: number;
  total_deductions_minor: number;
  net_amount_minor: number;
  currency: string;
  status: string;
};
type CalculationItem = { id: string; item_type: string; description: string; quantity: string; rate_minor: number | null; amount_minor: number };
type DeductionAccount = { id: string; reference: string; deduction_name: string; outstanding_amount_minor: number; currency: string; status: string };
type Statement = {
  calculation: Calculation;
  items: CalculationItem[];
  period: Period;
  deliveries: Delivery[];
  deduction_accounts: DeductionAccount[];
};

async function api<T>(path: string, init: RequestInit = {}): Promise<Envelope<T>> {
  const headers = new Headers(init.headers);
  if (init.body && !headers.has("Content-Type")) headers.set("Content-Type", "application/json");
  const res = await fetch(`/api/operations${path}`, { ...init, headers, cache: "no-store" });
  return (await res.json()) as Envelope<T>;
}

function money(minor: number, currency = "KES"): string {
  return new Intl.NumberFormat("en-KE", { style: "currency", currency }).format(minor / 100);
}

function today(): string {
  return new Date().toISOString().slice(0, 10);
}

export default function OperationsPage() {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [farmers, setFarmers] = useState<Farmer[]>([]);
  const [crops, setCrops] = useState<Crop[]>([]);
  const [locations, setLocations] = useState<Location[]>([]);
  const [deliveries, setDeliveries] = useState<Delivery[]>([]);
  const [plans, setPlans] = useState<RatePlan[]>([]);
  const [versions, setVersions] = useState<RateVersion[]>([]);
  const [periods, setPeriods] = useState<Period[]>([]);
  const [calculations, setCalculations] = useState<Calculation[]>([]);
  const [statement, setStatement] = useState<Statement | null>(null);

  const [deliveryForm, setDeliveryForm] = useState({
    company_farmer_id: "", crop_id: "", location_id: "", delivery_number: "",
    delivery_date: today(), gross_quantity: "", rejected_quantity: "0", unit_of_measure: "KG",
  });
  const [planForm, setPlanForm] = useState({ crop_id: "", name: "", rate_per_unit_minor: "", effective_from: today() });
  const [periodForm, setPeriodForm] = useState({ name: "", period_start: today(), period_end: today() });
  const [activePlanId, setActivePlanId] = useState("");
  const [activePeriodId, setActivePeriodId] = useState("");

  const reload = useCallback(async () => {
    const [farmerRes, cropRes, locationRes, deliveryRes, planRes, periodRes] = await Promise.all([
      api<Farmer[]>("/farmers"), api<Crop[]>("/crops"), api<Location[]>("/locations"),
      api<Delivery[]>("/deliveries"), api<RatePlan[]>("/payment-rate-plans"), api<Period[]>("/payment-periods"),
    ]);
    const f = farmerRes.data ?? [];
    const c = cropRes.data ?? [];
    const l = locationRes.data ?? [];
    const p = planRes.data ?? [];
    const pe = periodRes.data ?? [];
    setFarmers(f);
    setCrops(c);
    setLocations(l);
    setDeliveries(deliveryRes.data ?? []);
    setPlans(p);
    setPeriods(pe);
    setDeliveryForm((prev) => ({
      ...prev,
      company_farmer_id: prev.company_farmer_id || f[0]?.id || "",
      crop_id: prev.crop_id || c.find((x) => x.enabled_for_company)?.id || c[0]?.id || "",
      location_id: prev.location_id || l[0]?.id || "",
    }));
    setPlanForm((prev) => ({ ...prev, crop_id: prev.crop_id || c.find((x) => x.enabled_for_company)?.id || c[0]?.id || "" }));
    setActivePlanId((prev) => prev || p[0]?.id || "");
    setActivePeriodId((prev) => prev || pe[0]?.id || "");
  }, []);

  useEffect(() => { void reload(); }, [reload]);

  useEffect(() => {
    if (!activePlanId) { setVersions([]); return; }
    void api<RateVersion[]>(`/payment-rate-plans/${activePlanId}/versions`).then((r) => setVersions(r.data ?? []));
  }, [activePlanId]);

  useEffect(() => {
    if (!activePeriodId) { setCalculations([]); return; }
    void api<Calculation[]>(`/payment-periods/${activePeriodId}/calculations`).then((r) => setCalculations(r.data ?? []));
  }, [activePeriodId]);

  async function act(path: string, method: string, body?: unknown) {
    setBusy(true);
    setMessage("");
    const res = await api<unknown>(path, { method, body: body === undefined ? undefined : JSON.stringify(body) });
    if (!res.success) setMessage(res.message ?? "Operation failed.");
    else setMessage(res.message ?? "Saved.");
    await reload();
    setBusy(false);
  }

  async function createDelivery(e: FormEvent) {
    e.preventDefault();
    await act("/deliveries", "POST", deliveryForm);
  }

  async function createRatePlan(e: FormEvent) {
    e.preventDefault();
    const res = await api<{ id: string }>("/payment-rate-plans", { method: "POST", body: JSON.stringify({ crop_id: planForm.crop_id, name: planForm.name }) });
    if (!res.success) { setMessage(res.message ?? "Failed to create rate plan."); return; }
    const planId = res.data?.id;
    if (planId) {
      const versionRes = await api<unknown>(`/payment-rate-plans/${planId}/versions`, {
        method: "POST",
        body: JSON.stringify({
          rate_per_unit_minor: Math.round(Number(planForm.rate_per_unit_minor) * 100),
          unit_of_measure: crops.find((c) => c.id === planForm.crop_id)?.unit_of_measure ?? "KG",
          effective_from: planForm.effective_from,
        }),
      });
      if (!versionRes.success) { setMessage(versionRes.message ?? "Rate version failed."); await reload(); return; }
      setActivePlanId(planId);
    }
    setPlanForm({ ...planForm, name: "", rate_per_unit_minor: "" });
    setMessage("Rate plan and draft version created. Approve the version before calculating.");
    await reload();
  }

  async function createPeriod(e: FormEvent) {
    e.preventDefault();
    const res = await api<{ id: string }>("/payment-periods", { method: "POST", body: JSON.stringify(periodForm) });
    if (!res.success) { setMessage(res.message ?? "Failed to create period."); return; }
    setActivePeriodId(res.data?.id ?? "");
    setPeriodForm({ name: "", period_start: today(), period_end: today() });
    setMessage("Payment period created.");
    await reload();
  }

  async function loadStatement(calc: Calculation) {
    setMessage("");
    const res = await api<Statement>(`/farmers/${calc.company_farmer_id}/statement?period_id=${calc.payment_period_id}`);
    if (!res.success) { setMessage(res.message ?? "Failed to load statement."); return; }
    setStatement(res.data ?? null);
  }

  return (
    <>
      <div className="card">
        <h1>Agricultural operations</h1>
        <p>Capture deliveries, approve rates, close periods and calculate farmer earnings.</p>
        {message && <p className={message.toLowerCase().includes("fail") || message.toLowerCase().includes("no ") ? "error" : "ok"}>{message}</p>}
      </div>

      <div className="card">
        <h2>Record delivery</h2>
        <form onSubmit={createDelivery}>
          <label>Delivery number</label>
          <input required value={deliveryForm.delivery_number} onChange={(e) => setDeliveryForm({ ...deliveryForm, delivery_number: e.target.value })} />
          <label>Date</label>
          <input required type="date" value={deliveryForm.delivery_date} onChange={(e) => setDeliveryForm({ ...deliveryForm, delivery_date: new Date(`${e.target.value}T09:00:00Z`).toISOString() })} />
          <label>Farmer</label>
          <select required value={deliveryForm.company_farmer_id} onChange={(e) => setDeliveryForm({ ...deliveryForm, company_farmer_id: e.target.value })}>
            {farmers.map((f) => <option key={f.id} value={f.id}>{f.farmer_number} — {f.first_name} {f.last_name}</option>)}
          </select>
          <label>Crop</label>
          <select required value={deliveryForm.crop_id} onChange={(e) => setDeliveryForm({ ...deliveryForm, crop_id: e.target.value })}>
            {crops.filter((c) => c.enabled_for_company).map((c) => <option key={c.id} value={c.id}>{c.name} ({c.unit_of_measure})</option>)}
          </select>
          <label>Collection location</label>
          <select required value={deliveryForm.location_id} onChange={(e) => setDeliveryForm({ ...deliveryForm, location_id: e.target.value })}>
            {locations.map((l) => <option key={l.id} value={l.id}>{l.name} ({l.location_code})</option>)}
          </select>
          <label>Gross quantity</label>
          <input required value={deliveryForm.gross_quantity} onChange={(e) => setDeliveryForm({ ...deliveryForm, gross_quantity: e.target.value })} />
          <label>Rejected quantity</label>
          <input required value={deliveryForm.rejected_quantity} onChange={(e) => setDeliveryForm({ ...deliveryForm, rejected_quantity: e.target.value })} />
          <label>Unit</label>
          <input required value={deliveryForm.unit_of_measure} onChange={(e) => setDeliveryForm({ ...deliveryForm, unit_of_measure: e.target.value.toUpperCase() })} />
          <button type="submit" disabled={busy}>Record delivery</button>
        </form>
      </div>

      <div className="card">
        <h2>Deliveries</h2>
        {deliveries.length === 0 ? <p>No deliveries yet.</p> : (
          <table>
            <thead><tr><th>Number</th><th>Farmer</th><th>Crop</th><th>Net</th><th>Date</th><th>Status</th><th></th></tr></thead>
            <tbody>
              {deliveries.map((d) => (
                <tr key={d.id}>
                  <td>{d.delivery_number}</td><td>{d.farmer_number}</td><td>{d.crop_name}</td>
                  <td>{d.net_quantity} {d.unit_of_measure}</td><td>{d.delivery_date.slice(0, 10)}</td><td>{d.status}</td>
                  <td>{d.status === "SUBMITTED" && <button disabled={busy} onClick={() => void act(`/deliveries/${d.id}/verify`, "POST", { comments: "Verified in operations UI." })}>Verify</button>}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      <div className="card">
        <h2>Rate plan and version</h2>
        <form onSubmit={createRatePlan}>
          <label>Crop</label>
          <select required value={planForm.crop_id} onChange={(e) => setPlanForm({ ...planForm, crop_id: e.target.value })}>
            {crops.filter((c) => c.enabled_for_company).map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
          <label>Plan name</label>
          <input required value={planForm.name} onChange={(e) => setPlanForm({ ...planForm, name: e.target.value })} />
          <label>Rate per unit (currency units)</label>
          <input required type="number" min="0.01" step="0.01" value={planForm.rate_per_unit_minor} onChange={(e) => setPlanForm({ ...planForm, rate_per_unit_minor: e.target.value })} />
          <label>Effective from</label>
          <input required type="date" value={planForm.effective_from} onChange={(e) => setPlanForm({ ...planForm, effective_from: e.target.value })} />
          <button type="submit" disabled={busy}>Create plan and draft version</button>
        </form>
        <label>Active plan</label>
        <select value={activePlanId} onChange={(e) => setActivePlanId(e.target.value)}>
          {plans.map((p) => <option key={p.id} value={p.id}>{p.name} — {p.crop_name} ({p.status})</option>)}
        </select>
        <h3>Versions</h3>
        {versions.length === 0 ? <p>No versions.</p> : (
          <table>
            <thead><tr><th>Version</th><th>Rate</th><th>Unit</th><th>From</th><th>Status</th><th></th></tr></thead>
            <tbody>
              {versions.map((v) => (
                <tr key={v.id}>
                  <td>{v.version_number}</td><td>{money(v.rate_per_unit_minor)}</td><td>{v.unit_of_measure}</td>
                  <td>{v.effective_from.slice(0, 10)}</td><td>{v.status}</td>
                  <td>{v.status === "DRAFT" && <button disabled={busy} onClick={() => void act(`/payment-rate-versions/${v.id}/approve`, "POST", {})}>Approve</button>}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      <div className="card">
        <h2>Payment period</h2>
        <form onSubmit={createPeriod}>
          <label>Name</label>
          <input required value={periodForm.name} onChange={(e) => setPeriodForm({ ...periodForm, name: e.target.value })} />
          <label>Start</label>
          <input required type="date" value={periodForm.period_start} onChange={(e) => setPeriodForm({ ...periodForm, period_start: e.target.value })} />
          <label>End</label>
          <input required type="date" value={periodForm.period_end} onChange={(e) => setPeriodForm({ ...periodForm, period_end: e.target.value })} />
          <button type="submit" disabled={busy}>Create period</button>
        </form>
        <label>Active period</label>
        <select value={activePeriodId} onChange={(e) => setActivePeriodId(e.target.value)}>
          {periods.map((p) => <option key={p.id} value={p.id}>{p.name} ({p.status})</option>)}
        </select>
        <p>
          <button disabled={busy || !activePeriodId} onClick={() => void act(`/payment-periods/${activePeriodId}/open`, "POST", {})}>Open</button>{" "}
          <button disabled={busy || !activePeriodId} onClick={() => void act(`/payment-periods/${activePeriodId}/close`, "POST", {})}>Close</button>{" "}
          <button disabled={busy || !activePeriodId || !activePlanId} onClick={() => void act(`/payment-periods/${activePeriodId}/calculations`, "POST", { rate_plan_id: activePlanId })}>Calculate earnings</button>
        </p>
        <h3>Calculations</h3>
        {calculations.length === 0 ? <p>No calculations for this period.</p> : (
          <table>
            <thead><tr><th>Farmer</th><th>Quantity</th><th>Gross</th><th>Deductions</th><th>Net</th><th>Version</th><th></th></tr></thead>
            <tbody>
              {calculations.map((c) => (
                <tr key={c.id}>
                  <td>{c.farmer_number} — {c.farmer_name}</td><td>{c.total_quantity}</td>
                  <td>{money(c.gross_amount_minor, c.currency)}</td><td>{money(c.total_deductions_minor, c.currency)}</td>
                  <td>{money(c.net_amount_minor, c.currency)}</td><td>v{c.version_number}</td>
                  <td><button disabled={busy} onClick={() => void loadStatement(c)}>Statement</button></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {statement && (
        <div className="card">
          <h2>Reproducible farmer statement</h2>
          <p>{statement.calculation.farmer_number} — {statement.calculation.farmer_name}, {statement.period.name}</p>
          <table>
            <thead><tr><th>Component</th><th>Quantity</th><th>Rate</th><th>Amount</th></tr></thead>
            <tbody>
              {statement.items.map((i) => (
                <tr key={i.id}>
                  <td>{i.item_type}: {i.description}</td><td>{i.quantity || "—"}</td>
                  <td>{i.rate_minor === null ? "—" : money(i.rate_minor, statement.calculation.currency)}</td>
                  <td>{money(i.amount_minor, statement.calculation.currency)}</td>
                </tr>
              ))}
            </tbody>
          </table>
          <p><strong>Net payable:</strong> {money(statement.calculation.net_amount_minor, statement.calculation.currency)}</p>
          <p><strong>Source deliveries:</strong> {statement.deliveries.length}; <strong>Deduction accounts:</strong> {statement.deduction_accounts.length}</p>
        </div>
      )}
    </>
  );
}
