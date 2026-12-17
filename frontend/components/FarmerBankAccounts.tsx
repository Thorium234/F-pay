"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";

import { apiFetch, errorLines } from "@/lib/client";
import { formatDateTime } from "@/lib/format";
import type { BankAccount } from "@/types/api";

interface Feedback {
  tone: "success" | "error";
  title?: string;
  lines: string[];
}

export default function FarmerBankAccounts({ companyFarmerId }: { companyFarmerId: string }) {
  const [accounts, setAccounts] = useState<BankAccount[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<Feedback | null>(null);

  const [bankName, setBankName] = useState("");
  const [bankCode, setBankCode] = useState("");
  const [accountName, setAccountName] = useState("");
  const [accountNumber, setAccountNumber] = useState("");
  const [branchName, setBranchName] = useState("");
  const [isPrimary, setIsPrimary] = useState(false);
  const [saving, setSaving] = useState(false);
  const [formErrors, setFormErrors] = useState<string[]>([]);
  const [actionId, setActionId] = useState<string | null>(null);

  const base = `/api/farmers/${encodeURIComponent(companyFarmerId)}/bank-accounts`;

  const loadAccounts = useCallback(async () => {
    setLoading(true);
    setError(null);
    const res = await apiFetch<BankAccount[]>(base);
    if (!res.success || !res.data) {
      setError(res.message ?? "Could not load bank accounts.");
      setAccounts([]);
      setLoading(false);
      return;
    }
    setAccounts(res.data);
    setLoading(false);
  }, [base]);

  useEffect(() => {
    void loadAccounts();
  }, [loadAccounts]);

  async function handleAdd(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setFormErrors([]);
    setFeedback(null);
    const local: string[] = [];
    if (!bankName.trim()) local.push("Bank name is required.");
    if (!accountName.trim()) local.push("Account name is required.");
    if (!/^[0-9]{4,20}$/.test(accountNumber.trim())) {
      local.push("Account number must be 4 to 20 digits.");
    }
    if (local.length > 0) {
      setFormErrors(local);
      return;
    }
    setSaving(true);
    const res = await apiFetch<BankAccount>(base, {
      method: "POST",
      body: {
        bank_name: bankName.trim(),
        bank_code: bankCode.trim(),
        account_name: accountName.trim(),
        account_number: accountNumber.trim(),
        branch_name: branchName.trim(),
        is_primary: isPrimary,
      },
    });
    setSaving(false);
    if (!res.success || !res.data) {
      setFormErrors(errorLines(res.message ?? "Bank account was not added.", res.error?.details));
      return;
    }
    setFeedback({
      tone: "success",
      lines: [`Bank account ${res.data.account_number_masked} added as ${res.data.is_primary ? "primary" : "secondary"}.`],
    });
    setBankName("");
    setBankCode("");
    setAccountName("");
    setAccountNumber("");
    setBranchName("");
    setIsPrimary(false);
    void loadAccounts();
  }

  async function handleAction(account: BankAccount, action: "verify" | "set-primary") {
    setActionId(`${action}:${account.id}`);
    setFeedback(null);
    const res = await apiFetch<BankAccount>(`${base}/${encodeURIComponent(account.id)}/${action}`, {
      method: "POST",
    });
    setActionId(null);
    if (!res.success || !res.data) {
      setFeedback({
        tone: "error",
        title: action === "verify" ? "Account was not verified." : "Primary account was not changed.",
        lines: errorLines(res.message, res.error?.details),
      });
      return;
    }
    setFeedback({
      tone: "success",
      lines: [
        action === "verify"
          ? `Account ${res.data.account_number_masked} marked as verified.`
          : `Account ${res.data.account_number_masked} is now the primary account.`,
      ],
    });
    void loadAccounts();
  }

  return (
    <div className="bank-section">
      <div className="card-head">
        <div>
          <h3>Bank accounts</h3>
          <p className="card-desc">
            Payment destinations for this farmer. Account numbers are encrypted at rest and only the last 4
            digits are shown. Changes are audited.
          </p>
        </div>
      </div>

      {feedback ? (
        <div
          className={`alert ${feedback.tone === "error" ? "alert-error" : "alert-success"}`}
          role={feedback.tone === "error" ? "alert" : "status"}
        >
          {feedback.title ? <strong>{feedback.title}</strong> : null}
          <ul>
            {feedback.lines.map((line, index) => (
              <li key={index}>{line}</li>
            ))}
          </ul>
        </div>
      ) : null}

      {error ? (
        <div className="alert alert-error" role="alert">
          <strong>Could not load bank accounts.</strong>
          <span>{error}</span>
        </div>
      ) : null}

      {loading && accounts.length === 0 ? (
        <div className="loading-block">Loading bank accounts…</div>
      ) : accounts.length === 0 && !error ? (
        <div className="empty-state">
          <strong>No bank accounts yet</strong>
          Add a bank account below so this farmer can receive payments.
        </div>
      ) : (
        <div className="bank-list">
          {accounts.map((account) => (
            <article className="bank-item" key={account.id}>
              <div>
                <div className="bank-title">
                  <strong>{account.bank_name}</strong>
                  {account.is_primary ? <span className="badge badge-active">Primary</span> : null}
                  <span
                    className={`badge ${account.verification_status === "VERIFIED" ? "badge-sent" : "badge-queued"}`}
                  >
                    {account.verification_status === "VERIFIED" ? "Verified" : "Pending verification"}
                  </span>
                </div>
                <div className="bank-meta">
                  {account.account_name} · <span className="mono">{account.account_number_masked}</span>
                  {account.bank_code ? ` · Bank code ${account.bank_code}` : ""}
                  {account.branch_name ? ` · ${account.branch_name}` : ""}
                </div>
                <div className="bank-meta">
                  Added {formatDateTime(account.created_at)}
                  {account.verified_at ? ` · Verified ${formatDateTime(account.verified_at)}` : ""}
                </div>
              </div>
              <div className="bank-actions">
                {account.verification_status !== "VERIFIED" ? (
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    onClick={() => void handleAction(account, "verify")}
                    disabled={actionId !== null}
                  >
                    {actionId === `verify:${account.id}` ? "Verifying…" : "Mark verified"}
                  </button>
                ) : null}
                {!account.is_primary ? (
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    onClick={() => void handleAction(account, "set-primary")}
                    disabled={actionId !== null}
                  >
                    {actionId === `set-primary:${account.id}` ? "Saving…" : "Set primary"}
                  </button>
                ) : null}
              </div>
            </article>
          ))}
        </div>
      )}

      <div className="create-box">
        <h3>Add bank account</h3>
        {formErrors.length > 0 ? (
          <div className="alert alert-error" role="alert">
            <ul>
              {formErrors.map((line, index) => (
                <li key={index}>{line}</li>
              ))}
            </ul>
          </div>
        ) : null}
        <form onSubmit={handleAdd} noValidate>
          <div className="farmers-form-grid">
            <div className="field">
              <label htmlFor={`bank-name-${companyFarmerId}`}>Bank name</label>
              <input
                id={`bank-name-${companyFarmerId}`}
                type="text"
                value={bankName}
                onChange={(event) => setBankName(event.target.value)}
                placeholder="Equity Bank"
                autoComplete="off"
                required
              />
            </div>
            <div className="field">
              <label htmlFor={`bank-account-name-${companyFarmerId}`}>Account name</label>
              <input
                id={`bank-account-name-${companyFarmerId}`}
                type="text"
                value={accountName}
                onChange={(event) => setAccountName(event.target.value)}
                placeholder="Farmer full name"
                autoComplete="off"
                required
              />
            </div>
            <div className="field">
              <label htmlFor={`bank-account-number-${companyFarmerId}`}>Account number</label>
              <input
                id={`bank-account-number-${companyFarmerId}`}
                type="text"
                inputMode="numeric"
                value={accountNumber}
                onChange={(event) => setAccountNumber(event.target.value)}
                placeholder="0123456789"
                autoComplete="off"
                required
              />
              <span className="hint">4 to 20 digits. Stored encrypted; only the last 4 digits are shown.</span>
            </div>
            <div className="field">
              <label htmlFor={`bank-code-${companyFarmerId}`}>Bank code</label>
              <input
                id={`bank-code-${companyFarmerId}`}
                type="text"
                value={bankCode}
                onChange={(event) => setBankCode(event.target.value)}
                placeholder="Optional"
                autoComplete="off"
              />
            </div>
            <div className="field">
              <label htmlFor={`bank-branch-${companyFarmerId}`}>Branch</label>
              <input
                id={`bank-branch-${companyFarmerId}`}
                type="text"
                value={branchName}
                onChange={(event) => setBranchName(event.target.value)}
                placeholder="Optional"
                autoComplete="off"
              />
            </div>
          </div>
          <div className="create-footer">
            <label className="inline-check">
              <input
                type="checkbox"
                checked={isPrimary}
                onChange={(event) => setIsPrimary(event.target.checked)}
              />
              Make this the primary account
            </label>
            <button type="submit" className="btn btn-primary" disabled={saving}>
              {saving ? "Adding…" : "Add bank account"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
