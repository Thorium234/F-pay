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

  const [editingId, setEditingId] = useState<string | null>(null);
  const [editBankName, setEditBankName] = useState("");
  const [editBankCode, setEditBankCode] = useState("");
  const [editAccountName, setEditAccountName] = useState("");
  const [editAccountNumber, setEditAccountNumber] = useState("");
  const [editBranchName, setEditBranchName] = useState("");
  const [editReason, setEditReason] = useState("");
  const [editErrors, setEditErrors] = useState<string[]>([]);
  const [editSaving, setEditSaving] = useState(false);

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

  function openEdit(account: BankAccount) {
    setEditingId(account.id);
    setEditBankName(account.bank_name);
    setEditBankCode(account.bank_code ?? "");
    setEditAccountName(account.account_name);
    setEditAccountNumber("");
    setEditBranchName(account.branch_name ?? "");
    setEditReason("");
    setEditErrors([]);
    setFeedback(null);
  }

  function closeEdit() {
    setEditingId(null);
    setEditErrors([]);
  }

  async function handleEdit(event: FormEvent<HTMLFormElement>, account: BankAccount) {
    event.preventDefault();
    setEditErrors([]);
    setFeedback(null);
    const local: string[] = [];
    const newNumber = editAccountNumber.trim();
    if (!editBankName.trim()) local.push("Bank name is required.");
    if (!editAccountName.trim()) local.push("Account name is required.");
    if (newNumber !== "" && !/^[0-9]{4,20}$/.test(newNumber)) {
      local.push("Account number must be 4 to 20 digits.");
    }
    if (newNumber === "" && editBankName.trim() === account.bank_name && editAccountName.trim() === account.account_name && editBankCode.trim() === (account.bank_code ?? "") && editBranchName.trim() === (account.branch_name ?? "")) {
      local.push("Change at least one field before saving. Leave the account number blank to keep the current number.");
    }
    if (!editReason.trim()) {
      local.push("A reason is required to change bank account details.");
    }
    if (local.length > 0) {
      setEditErrors(local);
      return;
    }
    setEditSaving(true);
    const body: Record<string, unknown> = {
      bank_name: editBankName.trim(),
      bank_code: editBankCode.trim(),
      account_name: editAccountName.trim(),
      branch_name: editBranchName.trim(),
      reason: editReason.trim(),
    };
    if (newNumber !== "") {
      body.account_number = newNumber;
    }
    const res = await apiFetch<BankAccount>(`${base}/${encodeURIComponent(account.id)}`, {
      method: "PATCH",
      body,
    });
    setEditSaving(false);
    if (!res.success || !res.data) {
      setEditErrors(errorLines(res.message ?? "Bank account was not updated.", res.error?.details));
      return;
    }
    setEditingId(null);
    setFeedback({
      tone: "success",
      lines: [
        res.data.verification_status === "PENDING" && account.verification_status === "VERIFIED"
          ? `Bank account ${res.data.account_number_masked} updated. The account number changed, so verification is pending again.`
          : `Bank account ${res.data.account_number_masked} updated.`,
      ],
    });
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
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={() => openEdit(account)}
                  disabled={actionId !== null || editSaving}
                  aria-expanded={editingId === account.id}
                >
                  {editingId === account.id ? "Close edit" : "Edit"}
                </button>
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
              {editingId === account.id ? (
                <form className="bank-edit" onSubmit={(event) => void handleEdit(event, account)} noValidate>
                  <h4>Edit bank account</h4>
                  <p className="card-desc">
                    Fix a wrong account number, account name or bank details. A reason is required and saved in
                    the audit log. The account number is never shown; leave it blank to keep the current
                    number ({account.account_number_masked}).
                  </p>
                  {editErrors.length > 0 ? (
                    <div className="alert alert-error" role="alert">
                      <strong>Bank account was not updated.</strong>
                      <ul>
                        {editErrors.map((line, index) => (
                          <li key={index}>{line}</li>
                        ))}
                      </ul>
                    </div>
                  ) : null}
                  <div className="farmers-form-grid">
                    <div className="field">
                      <label htmlFor={`edit-bank-name-${account.id}`}>Bank name</label>
                      <input
                        id={`edit-bank-name-${account.id}`}
                        type="text"
                        value={editBankName}
                        onChange={(event) => setEditBankName(event.target.value)}
                        autoComplete="off"
                        required
                        disabled={editSaving}
                      />
                    </div>
                    <div className="field">
                      <label htmlFor={`edit-account-name-${account.id}`}>Account name</label>
                      <input
                        id={`edit-account-name-${account.id}`}
                        type="text"
                        value={editAccountName}
                        onChange={(event) => setEditAccountName(event.target.value)}
                        autoComplete="off"
                        required
                        disabled={editSaving}
                      />
                    </div>
                    <div className="field">
                      <label htmlFor={`edit-account-number-${account.id}`}>New account number</label>
                      <input
                        id={`edit-account-number-${account.id}`}
                        type="text"
                        inputMode="numeric"
                        value={editAccountNumber}
                        onChange={(event) => setEditAccountNumber(event.target.value)}
                        placeholder={`Leave blank to keep ${account.account_number_masked}`}
                        autoComplete="off"
                        disabled={editSaving}
                      />
                      <span className="hint">
                        4 to 20 digits. A new number needs verification again.
                      </span>
                    </div>
                    <div className="field">
                      <label htmlFor={`edit-bank-code-${account.id}`}>Bank code</label>
                      <input
                        id={`edit-bank-code-${account.id}`}
                        type="text"
                        value={editBankCode}
                        onChange={(event) => setEditBankCode(event.target.value)}
                        placeholder="Optional"
                        autoComplete="off"
                        disabled={editSaving}
                      />
                    </div>
                    <div className="field">
                      <label htmlFor={`edit-branch-${account.id}`}>Branch</label>
                      <input
                        id={`edit-branch-${account.id}`}
                        type="text"
                        value={editBranchName}
                        onChange={(event) => setEditBranchName(event.target.value)}
                        placeholder="Optional"
                        autoComplete="off"
                        disabled={editSaving}
                      />
                    </div>
                    <div className="field field-wide">
                      <label htmlFor={`edit-reason-${account.id}`}>Reason for this change</label>
                      <input
                        id={`edit-reason-${account.id}`}
                        type="text"
                        value={editReason}
                        onChange={(event) => setEditReason(event.target.value)}
                        placeholder="Example: wrong account number on the farmer form"
                        autoComplete="off"
                        required
                        disabled={editSaving}
                      />
                      <span className="hint">Required. Saved in the audit log.</span>
                    </div>
                  </div>
                  <div className="create-footer">
                    <button
                      type="button"
                      className="btn btn-secondary"
                      onClick={closeEdit}
                      disabled={editSaving}
                    >
                      Cancel
                    </button>
                    <button type="submit" className="btn btn-primary" disabled={editSaving}>
                      {editSaving ? "Saving…" : "Save changes"}
                    </button>
                  </div>
                </form>
              ) : null}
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
