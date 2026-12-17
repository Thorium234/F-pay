"use client";

import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";

import FarmerBankAccounts from "@/components/FarmerBankAccounts";
import { apiFetch, errorLines } from "@/lib/client";
import { formatDateTime } from "@/lib/format";
import type { DuplicateCheckResult, FarmerRecord, FarmerStatus, Pagination } from "@/types/api";

const PAGE_SIZE = 10;

const FARMER_STATUS_LABELS: Record<FarmerStatus, string> = {
  ACTIVE: "Active",
  INACTIVE: "Inactive",
  SUSPENDED: "Suspended",
  PENDING_VERIFICATION: "Pending verification",
};

const FARMER_STATUS_OPTIONS: FarmerStatus[] = ["ACTIVE", "INACTIVE", "SUSPENDED", "PENDING_VERIFICATION"];

interface Feedback {
  tone: "success" | "error";
  title?: string;
  lines: string[];
}

function FeedbackBox({ feedback }: { feedback: Feedback }) {
  const isError = feedback.tone === "error";
  return (
    <div className={`alert ${isError ? "alert-error" : "alert-success"}`} role={isError ? "alert" : "status"}>
      {feedback.title ? <strong>{feedback.title}</strong> : null}
      {feedback.lines.length === 1 && !feedback.title ? (
        <span>{feedback.lines[0]}</span>
      ) : (
        <ul>
          {feedback.lines.map((line, index) => (
            <li key={index}>{line}</li>
          ))}
        </ul>
      )}
    </div>
  );
}

function FarmerStatusBadge({ status }: { status: FarmerStatus }) {
  return (
    <span className={`badge badge-${status.toLowerCase()}`}>{FARMER_STATUS_LABELS[status] ?? status}</span>
  );
}

export default function FarmersConsole() {
  // Farmer list
  const [farmers, setFarmers] = useState<FarmerRecord[]>([]);
  const [pagination, setPagination] = useState<Pagination | null>(null);
  const [page, setPage] = useState(1);
  const [searchInput, setSearchInput] = useState("");
  const [appliedQuery, setAppliedQuery] = useState("");
  const [statusFilter, setStatusFilter] = useState<"" | FarmerStatus>("");
  const [listLoading, setListLoading] = useState(true);
  const [listError, setListError] = useState<string | null>(null);
  const [refreshKey, setRefreshKey] = useState(0);

  // Register form
  const [firstName, setFirstName] = useState("");
  const [middleName, setMiddleName] = useState("");
  const [lastName, setLastName] = useState("");
  const [farmerNumber, setFarmerNumber] = useState("");
  const [primaryPhone, setPrimaryPhone] = useState("");
  const [secondaryPhone, setSecondaryPhone] = useState("");
  const [dateOfBirth, setDateOfBirth] = useState("");
  const [gender, setGender] = useState("");
  const [creating, setCreating] = useState(false);
  const [registerErrors, setRegisterErrors] = useState<string[]>([]);
  const [registerFeedback, setRegisterFeedback] = useState<Feedback | null>(null);
  const [checkingDuplicate, setCheckingDuplicate] = useState(false);
  const [duplicateResult, setDuplicateResult] = useState<DuplicateCheckResult | null>(null);
  const [duplicateError, setDuplicateError] = useState<string | null>(null);

  // Selected farmer / edit form
  const [editing, setEditing] = useState<FarmerRecord | null>(null);
  const [editFirstName, setEditFirstName] = useState("");
  const [editMiddleName, setEditMiddleName] = useState("");
  const [editLastName, setEditLastName] = useState("");
  const [editPrimaryPhone, setEditPrimaryPhone] = useState("");
  const [editSecondaryPhone, setEditSecondaryPhone] = useState("");
  const [editDateOfBirth, setEditDateOfBirth] = useState("");
  const [editGender, setEditGender] = useState("");
  const [editReason, setEditReason] = useState("");
  const [savingEdit, setSavingEdit] = useState(false);
  const [editErrors, setEditErrors] = useState<string[]>([]);
  const [editFeedback, setEditFeedback] = useState<Feedback | null>(null);
  const [deactivating, setDeactivating] = useState(false);
  const editPanelRef = useRef<HTMLDivElement>(null);

  const loadFarmers = useCallback(async () => {
    setListLoading(true);
    setListError(null);
    const params = new URLSearchParams();
    params.set("page", String(page));
    params.set("limit", String(PAGE_SIZE));
    if (appliedQuery) {
      params.set("q", appliedQuery);
    }
    if (statusFilter) {
      params.set("status", statusFilter);
    }
    const res = await apiFetch<FarmerRecord[]>(`/api/farmers?${params.toString()}`);
    if (!res.success || !res.data) {
      setListError(res.message ?? "Could not load farmers.");
      setFarmers([]);
      setPagination(null);
      setListLoading(false);
      return;
    }
    setFarmers(res.data);
    setPagination(res.pagination ?? null);
    setListLoading(false);
  }, [page, appliedQuery, statusFilter]);

  useEffect(() => {
    void loadFarmers();
  }, [loadFarmers, refreshKey]);

  useEffect(() => {
    if (editing) {
      editPanelRef.current?.scrollIntoView({ behavior: "smooth", block: "start" });
    }
  }, [editing]);

  function reload(resetPage = false) {
    if (resetPage) {
      setPage(1);
    }
    setRefreshKey((current) => current + 1);
  }

  async function handleCheckDuplicate() {
    setDuplicateError(null);
    setDuplicateResult(null);
    const phone = primaryPhone.trim();
    if (!phone) {
      setDuplicateError("Enter a primary phone number first.");
      return;
    }
    setCheckingDuplicate(true);
    const res = await apiFetch<DuplicateCheckResult>("/api/farmers/check-duplicate", {
      method: "POST",
      body: { primary_phone: phone },
    });
    setCheckingDuplicate(false);
    if (!res.success || !res.data) {
      setDuplicateError(errorLines(res.message ?? "Could not check for duplicates.", res.error?.details).join(" "));
      return;
    }
    setDuplicateResult(res.data);
  }

  async function handleRegister(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setRegisterErrors([]);
    setRegisterFeedback(null);
    const localErrors: string[] = [];
    if (!farmerNumber.trim()) localErrors.push("Farmer number is required.");
    if (!firstName.trim()) localErrors.push("First name is required.");
    if (!lastName.trim()) localErrors.push("Last name is required.");
    if (localErrors.length > 0) {
      setRegisterErrors(localErrors);
      return;
    }
    setCreating(true);
    const res = await apiFetch<FarmerRecord>("/api/farmers", {
      method: "POST",
      body: {
        first_name: firstName.trim(),
        middle_name: middleName.trim(),
        last_name: lastName.trim(),
        farmer_number: farmerNumber.trim(),
        primary_phone: primaryPhone.trim(),
        secondary_phone: secondaryPhone.trim(),
        date_of_birth: dateOfBirth.trim(),
        gender: gender.trim(),
      },
    });
    setCreating(false);
    if (!res.success || !res.data) {
      setRegisterErrors(errorLines(res.message ?? "Farmer was not registered.", res.error?.details));
      return;
    }
    setRegisterFeedback({
      tone: "success",
      lines: [`Farmer ${res.data.full_name} registered with number ${res.data.farmer_number}.`],
    });
    setFirstName("");
    setMiddleName("");
    setLastName("");
    setFarmerNumber("");
    setPrimaryPhone("");
    setSecondaryPhone("");
    setDateOfBirth("");
    setGender("");
    setDuplicateResult(null);
    setDuplicateError(null);
    setStatusFilter("");
    setAppliedQuery("");
    setSearchInput("");
    reload(true);
  }

  function startEdit(farmer: FarmerRecord) {
    setEditing(farmer);
    setEditFirstName(farmer.first_name);
    setEditMiddleName(farmer.middle_name ?? "");
    setEditLastName(farmer.last_name);
    setEditPrimaryPhone(farmer.primary_phone ?? "");
    setEditSecondaryPhone(farmer.secondary_phone ?? "");
    setEditDateOfBirth(farmer.date_of_birth ?? "");
    setEditGender(farmer.gender ?? "");
    setEditReason("");
    setEditErrors([]);
    setEditFeedback(null);
  }

  function closeEdit() {
    setEditing(null);
    setEditErrors([]);
    setEditFeedback(null);
  }

  async function handleSaveEdit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!editing) return;
    setEditErrors([]);
    setEditFeedback(null);
    if (!editReason.trim()) {
      setEditErrors(["A reason is required to change farmer details."]);
      return;
    }
    setSavingEdit(true);
    const res = await apiFetch<FarmerRecord>(`/api/farmers/${editing.company_farmer_id}`, {
      method: "PATCH",
      body: {
        first_name: editFirstName.trim(),
        middle_name: editMiddleName.trim(),
        last_name: editLastName.trim(),
        primary_phone: editPrimaryPhone.trim(),
        secondary_phone: editSecondaryPhone.trim(),
        date_of_birth: editDateOfBirth.trim(),
        gender: editGender.trim(),
        reason: editReason.trim(),
      },
    });
    setSavingEdit(false);
    if (!res.success || !res.data) {
      setEditErrors(errorLines(res.message ?? "Farmer was not updated.", res.error?.details));
      return;
    }
    setEditing(res.data);
    setEditReason("");
    setEditFeedback({ tone: "success", lines: [`Farmer ${res.data.farmer_number} updated.`] });
    reload();
  }

  async function handleDeactivate() {
    if (!editing) return;
    if (!window.confirm(`Deactivate ${editing.full_name} (${editing.farmer_number})?`)) {
      return;
    }
    setEditErrors([]);
    setEditFeedback(null);
    setDeactivating(true);
    const res = await apiFetch<FarmerRecord>(`/api/farmers/${editing.company_farmer_id}/deactivate`, {
      method: "POST",
      body: { reason: editReason.trim() },
    });
    setDeactivating(false);
    if (!res.success || !res.data) {
      setEditErrors(errorLines(res.message ?? "Farmer was not deactivated.", res.error?.details));
      return;
    }
    setEditing(res.data);
    setEditFeedback({ tone: "success", lines: [`Farmer ${res.data.farmer_number} is now inactive.`] });
    reload();
  }

  function handleSearch(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setAppliedQuery(searchInput.trim());
    setPage(1);
    reload();
  }

  const total = pagination?.total ?? farmers.length;
  const totalPages = Math.max(1, pagination?.total_pages ?? 1);
  const startIndex = total === 0 ? 0 : (page - 1) * PAGE_SIZE + 1;
  const endIndex = total === 0 ? 0 : startIndex + farmers.length - 1;
  const editIsActive = editing !== null && editing.status !== "INACTIVE";

  return (
    <>
      <section className="card" aria-labelledby="register-farmer-title">
        <div className="card-head">
          <div>
            <h2 className="card-title" id="register-farmer-title">
              Register a farmer
            </h2>
            <p className="card-desc">
              Creates a farmer record for this company. Farmer numbers are unique inside the company. Check the
              phone number before registering to review possible duplicates.
            </p>
          </div>
        </div>
        {registerFeedback ? <FeedbackBox feedback={registerFeedback} /> : null}
        {registerErrors.length > 0 ? (
          <div className="alert alert-error" role="alert">
            <strong>Farmer was not registered.</strong>
            <ul>
              {registerErrors.map((line, index) => (
                <li key={index}>{line}</li>
              ))}
            </ul>
          </div>
        ) : null}
        <form onSubmit={handleRegister} noValidate>
          <div className="farmers-form-grid">
            <div className="field">
              <label htmlFor="farmer-number">Farmer number</label>
              <input
                id="farmer-number"
                type="text"
                className="mono"
                value={farmerNumber}
                onChange={(event) => setFarmerNumber(event.target.value)}
                placeholder="FARM-001"
                autoComplete="off"
                required
              />
            </div>
            <div className="field">
              <label htmlFor="farmer-first-name">First name</label>
              <input
                id="farmer-first-name"
                type="text"
                value={firstName}
                onChange={(event) => setFirstName(event.target.value)}
                placeholder="John"
                autoComplete="off"
                required
              />
            </div>
            <div className="field">
              <label htmlFor="farmer-middle-name">Middle name</label>
              <input
                id="farmer-middle-name"
                type="text"
                value={middleName}
                onChange={(event) => setMiddleName(event.target.value)}
                placeholder="Optional"
                autoComplete="off"
              />
            </div>
            <div className="field">
              <label htmlFor="farmer-last-name">Last name</label>
              <input
                id="farmer-last-name"
                type="text"
                value={lastName}
                onChange={(event) => setLastName(event.target.value)}
                placeholder="Kamau"
                autoComplete="off"
                required
              />
            </div>
            <div className="field">
              <label htmlFor="farmer-primary-phone">Primary phone</label>
              <input
                id="farmer-primary-phone"
                type="text"
                inputMode="tel"
                value={primaryPhone}
                onChange={(event) => {
                  setPrimaryPhone(event.target.value);
                  setDuplicateResult(null);
                  setDuplicateError(null);
                }}
                placeholder="+254700000000"
                autoComplete="off"
              />
              <span className="hint">International format with country code.</span>
            </div>
            <div className="field">
              <label htmlFor="farmer-secondary-phone">Secondary phone</label>
              <input
                id="farmer-secondary-phone"
                type="text"
                inputMode="tel"
                value={secondaryPhone}
                onChange={(event) => setSecondaryPhone(event.target.value)}
                placeholder="Optional"
                autoComplete="off"
              />
            </div>
            <div className="field">
              <label htmlFor="farmer-dob">Date of birth</label>
              <input
                id="farmer-dob"
                type="date"
                value={dateOfBirth}
                onChange={(event) => setDateOfBirth(event.target.value)}
              />
            </div>
            <div className="field">
              <label htmlFor="farmer-gender">Gender</label>
              <input
                id="farmer-gender"
                type="text"
                value={gender}
                onChange={(event) => setGender(event.target.value)}
                placeholder="Optional"
                autoComplete="off"
              />
            </div>
          </div>
          <div className="farmers-form-footer">
            <div className="toolbar-left">
              <button
                type="button"
                className="btn btn-secondary"
                onClick={() => void handleCheckDuplicate()}
                disabled={checkingDuplicate || creating}
              >
                {checkingDuplicate ? "Checking…" : "Check duplicate phone"}
              </button>
              {duplicateError ? (
                <span className="inline-error" role="alert">
                  {duplicateError}
                </span>
              ) : null}
              {duplicateResult ? (
                <span
                  className={duplicateResult.has_duplicate ? "inline-warning" : "inline-muted"}
                  role="status"
                >
                  {duplicateResult.has_duplicate
                    ? `Possible duplicate in this company: ${duplicateResult.matches
                        .map((match) => `${match.full_name} (${match.farmer_number})`)
                        .join(", ")}. Fix the number or review the existing record.`
                    : "No farmer in this company uses this primary phone."}
                </span>
              ) : null}
            </div>
            <button type="submit" className="btn btn-primary" disabled={creating}>
              {creating ? "Registering…" : "Register farmer"}
            </button>
          </div>
        </form>
      </section>

      {editing ? (
        <section className="card" aria-labelledby="edit-farmer-title" ref={editPanelRef}>
          <div className="card-head">
            <div>
              <h2 className="card-title" id="edit-farmer-title">
                Farmer {editing.farmer_number}
              </h2>
              <p className="card-desc">
                {editing.full_name} · registered {editing.registration_date} · status{" "}
                {FARMER_STATUS_LABELS[editing.status] ?? editing.status}
              </p>
            </div>
            <button type="button" className="btn btn-secondary btn-sm" onClick={closeEdit}>
              Close
            </button>
          </div>
          {editFeedback ? <FeedbackBox feedback={editFeedback} /> : null}
          {editErrors.length > 0 ? (
            <div className="alert alert-error" role="alert">
              <strong>The change was not saved.</strong>
              <ul>
                {editErrors.map((line, index) => (
                  <li key={index}>{line}</li>
                ))}
              </ul>
            </div>
          ) : null}
          <form onSubmit={handleSaveEdit} noValidate>
            <div className="farmers-form-grid">
              <div className="field">
                <label htmlFor="edit-first-name">First name</label>
                <input
                  id="edit-first-name"
                  type="text"
                  value={editFirstName}
                  onChange={(event) => setEditFirstName(event.target.value)}
                  disabled={!editIsActive}
                />
              </div>
              <div className="field">
                <label htmlFor="edit-middle-name">Middle name</label>
                <input
                  id="edit-middle-name"
                  type="text"
                  value={editMiddleName}
                  onChange={(event) => setEditMiddleName(event.target.value)}
                  disabled={!editIsActive}
                />
              </div>
              <div className="field">
                <label htmlFor="edit-last-name">Last name</label>
                <input
                  id="edit-last-name"
                  type="text"
                  value={editLastName}
                  onChange={(event) => setEditLastName(event.target.value)}
                  disabled={!editIsActive}
                />
              </div>
              <div className="field">
                <label htmlFor="edit-gender">Gender</label>
                <input
                  id="edit-gender"
                  type="text"
                  value={editGender}
                  onChange={(event) => setEditGender(event.target.value)}
                  disabled={!editIsActive}
                />
              </div>
              <div className="field">
                <label htmlFor="edit-primary-phone">Primary phone</label>
                <input
                  id="edit-primary-phone"
                  type="text"
                  inputMode="tel"
                  value={editPrimaryPhone}
                  onChange={(event) => setEditPrimaryPhone(event.target.value)}
                  disabled={!editIsActive}
                />
              </div>
              <div className="field">
                <label htmlFor="edit-secondary-phone">Secondary phone</label>
                <input
                  id="edit-secondary-phone"
                  type="text"
                  inputMode="tel"
                  value={editSecondaryPhone}
                  onChange={(event) => setEditSecondaryPhone(event.target.value)}
                  disabled={!editIsActive}
                />
              </div>
              <div className="field">
                <label htmlFor="edit-dob">Date of birth</label>
                <input
                  id="edit-dob"
                  type="date"
                  value={editDateOfBirth}
                  onChange={(event) => setEditDateOfBirth(event.target.value)}
                  disabled={!editIsActive}
                />
              </div>
              <div className="field">
                <label htmlFor="edit-reason">Reason for change</label>
                <input
                  id="edit-reason"
                  type="text"
                  value={editReason}
                  onChange={(event) => setEditReason(event.target.value)}
                  placeholder="Required for updates; optional for deactivation"
                  autoComplete="off"
                />
                <span className="hint">Recorded in the audit trail.</span>
              </div>
            </div>
            <div className="farmers-form-footer">
              <span className="cell-muted">Last updated {formatDateTime(editing.updated_at)}</span>
              <div className="toolbar-right">
                {editIsActive ? (
                  <>
                    <button
                      type="button"
                      className="btn btn-danger-ghost"
                      onClick={() => void handleDeactivate()}
                      disabled={deactivating || savingEdit}
                    >
                      {deactivating ? "Deactivating…" : "Deactivate farmer"}
                    </button>
                    <button type="submit" className="btn btn-primary" disabled={savingEdit || deactivating}>
                      {savingEdit ? "Saving…" : "Save changes"}
                    </button>
                  </>
                ) : (
                  <span className="badge badge-inactive">Inactive</span>
                )}
              </div>
            </div>
          </form>
          <FarmerBankAccounts
            key={editing.company_farmer_id}
            companyFarmerId={editing.company_farmer_id}
          />
        </section>
      ) : null}

      <section className="card" aria-labelledby="farmers-title">
        <div className="card-head">
          <div>
            <h2 className="card-title" id="farmers-title">
              Farmers
            </h2>
            <p className="card-desc">Farmer records for this company only. Other companies cannot see them.</p>
          </div>
          <div className="toolbar-right">
            <label className="sr-only" htmlFor="farmer-status-filter">
              Filter by status
            </label>
            <select
              id="farmer-status-filter"
              className="select-inline"
              value={statusFilter}
              onChange={(event) => {
                setStatusFilter(event.target.value as "" | FarmerStatus);
                setPage(1);
              }}
            >
              <option value="">All statuses</option>
              {FARMER_STATUS_OPTIONS.map((status) => (
                <option key={status} value={status}>
                  {FARMER_STATUS_LABELS[status]}
                </option>
              ))}
            </select>
            <button type="button" className="btn btn-secondary btn-sm" onClick={() => void loadFarmers()} disabled={listLoading}>
              {listLoading ? "Refreshing…" : "Refresh"}
            </button>
          </div>
        </div>

        <form className="farmer-search" onSubmit={handleSearch}>
          <label className="sr-only" htmlFor="farmer-search-input">
            Search farmers
          </label>
          <input
            id="farmer-search-input"
            type="search"
            className="search-input"
            value={searchInput}
            onChange={(event) => setSearchInput(event.target.value)}
            placeholder="Search name, farmer number or phone"
          />
          <button type="submit" className="btn btn-secondary">
            Search
          </button>
        </form>

        {listError ? (
          <div className="alert alert-error" role="alert">
            <strong>Could not load farmers.</strong>
            <span>{listError}</span>
          </div>
        ) : null}

        {listLoading && farmers.length === 0 ? (
          <div className="loading-block">Loading farmers…</div>
        ) : farmers.length === 0 && !listError ? (
          <div className="empty-state">
            <strong>No farmers found</strong>
            Register a farmer above, or change the search and status filter.
          </div>
        ) : farmers.length > 0 ? (
          <>
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th scope="col">Farmer number</th>
                    <th scope="col">Name</th>
                    <th scope="col">Primary phone</th>
                    <th scope="col">Status</th>
                    <th scope="col">Registered</th>
                    <th scope="col">Action</th>
                  </tr>
                </thead>
                <tbody>
                  {farmers.map((farmer) => (
                    <tr key={farmer.company_farmer_id}>
                      <td className="mono cell-nowrap">{farmer.farmer_number}</td>
                      <td>{farmer.full_name}</td>
                      <td className="mono cell-nowrap">{farmer.primary_phone ?? "—"}</td>
                      <td>
                        <FarmerStatusBadge status={farmer.status} />
                      </td>
                      <td className="cell-nowrap">{farmer.registration_date}</td>
                      <td className="cell-nowrap">
                        <button
                          type="button"
                          className="btn btn-secondary btn-sm"
                          onClick={() => startEdit(farmer)}
                        >
                          View / edit
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <div className="pagination">
              <span>
                Showing {startIndex}–{endIndex} of {total} · Page {page} of {totalPages}
              </span>
              <div className="pagination-actions">
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={() => setPage((current) => Math.max(1, current - 1))}
                  disabled={page <= 1 || listLoading}
                >
                  Previous
                </button>
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={() => setPage((current) => Math.min(totalPages, current + 1))}
                  disabled={page >= totalPages || listLoading}
                >
                  Next
                </button>
              </div>
            </div>
          </>
        ) : null}
      </section>
    </>
  );
}
