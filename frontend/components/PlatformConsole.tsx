"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";

import { apiFetch, errorLines } from "@/lib/client";
import { formatDateTime } from "@/lib/format";
import type { MeResponse, Pagination, PlatformCompany, PlatformCompanyStatus } from "@/types/api";

const PAGE_SIZE = 10;

const STATUS_LABELS: Record<PlatformCompanyStatus, string> = {
  PENDING: "Pending approval",
  ACTIVE: "Active",
  SUSPENDED: "Suspended",
  INACTIVE: "Rejected / inactive",
};

const STATUS_OPTIONS: PlatformCompanyStatus[] = ["PENDING", "ACTIVE", "SUSPENDED", "INACTIVE"];

interface Feedback {
  tone: "success" | "error";
  title?: string;
  lines: string[];
}

export default function PlatformConsole() {
  const [me, setMe] = useState<MeResponse | null>(null);
  const [meLoading, setMeLoading] = useState(true);

  const [companies, setCompanies] = useState<PlatformCompany[]>([]);
  const [pagination, setPagination] = useState<Pagination | null>(null);
  const [page, setPage] = useState(1);
  const [statusFilter, setStatusFilter] = useState<"" | PlatformCompanyStatus>("PENDING");
  const [searchInput, setSearchInput] = useState("");
  const [query, setQuery] = useState("");
  const [loading, setLoading] = useState(true);
  const [listError, setListError] = useState<string | null>(null);
  const [refreshKey, setRefreshKey] = useState(0);
  const [actionId, setActionId] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<Feedback | null>(null);

  useEffect(() => {
    let active = true;
    apiFetch<MeResponse>("/api/auth/me").then((res) => {
      if (!active) {
        return;
      }
      if (res.success && res.data) {
        setMe(res.data);
      }
      setMeLoading(false);
    });
    return () => {
      active = false;
    };
  }, []);

  const loadCompanies = useCallback(async () => {
    if (!me?.is_platform_admin) {
      return;
    }
    setLoading(true);
    setListError(null);
    const params = new URLSearchParams();
    params.set("page", String(page));
    params.set("limit", String(PAGE_SIZE));
    if (statusFilter) {
      params.set("status", statusFilter);
    }
    if (query) {
      params.set("q", query);
    }
    const res = await apiFetch<PlatformCompany[]>(`/api/platform/companies?${params.toString()}`);
    if (!res.success || !res.data) {
      setListError(res.message ?? "Could not load companies.");
      setCompanies([]);
      setPagination(null);
      setLoading(false);
      return;
    }
    setCompanies(res.data);
    setPagination(res.pagination ?? null);
    setLoading(false);
  }, [me, page, statusFilter, query]);

  useEffect(() => {
    void loadCompanies();
  }, [loadCompanies, refreshKey]);

  function reload(resetPage = false) {
    if (resetPage) {
      setPage(1);
    }
    setRefreshKey((current) => current + 1);
  }

  async function decide(company: PlatformCompany, action: "approve" | "reject") {
    let body: Record<string, unknown> = {};
    if (action === "reject") {
      const reason = window.prompt(`Reason for rejecting ${company.name}:`);
      if (reason === null) {
        return;
      }
      body = { reason: reason.trim() };
    } else if (!window.confirm(`Approve ${company.name}? Its admin can then sign in.`)) {
      return;
    }
    setActionId(company.id);
    setFeedback(null);
    const res = await apiFetch<PlatformCompany>(`/api/platform/companies/${company.id}/${action}`, {
      method: "POST",
      body,
    });
    setActionId(null);
    if (!res.success || !res.data) {
      setFeedback({
        tone: "error",
        title: action === "approve" ? "Company was not approved." : "Company was not rejected.",
        lines: errorLines(res.message, res.error?.details),
      });
      return;
    }
    setFeedback({
      tone: "success",
      lines: [
        action === "approve"
          ? `${res.data.name} is approved. Its administrator can now sign in.`
          : `${res.data.name} is rejected.`,
      ],
    });
    reload();
  }

  function handleSearch(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setQuery(searchInput.trim());
    setPage(1);
    reload(true);
  }

  if (meLoading) {
    return (
      <section className="card">
        <div className="loading-block">Checking platform access…</div>
      </section>
    );
  }

  if (!me?.is_platform_admin) {
    return (
      <section className="card">
        <div className="alert alert-error" role="alert">
          <strong>Platform access required.</strong>
          <span>Sign in with a platform administrator account to approve companies.</span>
        </div>
      </section>
    );
  }

  const total = pagination?.total ?? companies.length;
  const totalPages = Math.max(1, pagination?.total_pages ?? 1);
  const startIndex = total === 0 ? 0 : (page - 1) * PAGE_SIZE + 1;
  const endIndex = total === 0 ? 0 : startIndex + companies.length - 1;

  return (
    <section className="card" aria-labelledby="platform-companies-title">
      <div className="card-head">
        <div>
          <h2 className="card-title" id="platform-companies-title">
            Companies
          </h2>
          <p className="card-desc">
            Review company registrations and approve them. A company cannot sign in until it is approved.
          </p>
        </div>
        <div className="toolbar-right">
          <label className="sr-only" htmlFor="platform-status-filter">
            Filter by status
          </label>
          <select
            id="platform-status-filter"
            className="select-inline"
            value={statusFilter}
            onChange={(event) => {
              setStatusFilter(event.target.value as "" | PlatformCompanyStatus);
              setPage(1);
            }}
          >
            <option value="">All statuses</option>
            {STATUS_OPTIONS.map((status) => (
              <option key={status} value={status}>
                {STATUS_LABELS[status]}
              </option>
            ))}
          </select>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={() => void loadCompanies()}
            disabled={loading}
          >
            {loading ? "Refreshing…" : "Refresh"}
          </button>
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

      <form className="farmer-search" onSubmit={handleSearch}>
        <label className="sr-only" htmlFor="platform-search-input">
          Search companies
        </label>
        <input
          id="platform-search-input"
          type="search"
          className="search-input"
          value={searchInput}
          onChange={(event) => setSearchInput(event.target.value)}
          placeholder="Search company name, number, email or county"
        />
        <button type="submit" className="btn btn-secondary">
          Search
        </button>
      </form>

      {listError ? (
        <div className="alert alert-error" role="alert">
          <strong>Could not load companies.</strong>
          <span>{listError}</span>
        </div>
      ) : null}

      {loading && companies.length === 0 ? (
        <div className="loading-block">Loading companies…</div>
      ) : companies.length === 0 && !listError ? (
        <div className="empty-state">
          <strong>No companies found</strong>
          Change the status filter or search text.
        </div>
      ) : companies.length > 0 ? (
        <>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th scope="col">Company</th>
                  <th scope="col">Contact</th>
                  <th scope="col">Admin</th>
                  <th scope="col">Submitted</th>
                  <th scope="col">Status</th>
                  <th scope="col">Action</th>
                </tr>
              </thead>
              <tbody>
                {companies.map((company) => (
                  <tr key={company.id}>
                    <td>
                      <strong>{company.name}</strong>
                      {company.registration_number ? (
                        <div className="cell-muted mono">{company.registration_number}</div>
                      ) : null}
                    </td>
                    <td>
                      {company.contact_person ?? "—"}
                      {company.email ? <div className="cell-muted">{company.email}</div> : null}
                      {company.phone ? <div className="cell-muted">{company.phone}</div> : null}
                      {company.county ? <div className="cell-muted">{company.county}</div> : null}
                    </td>
                    <td>
                      {company.admin_name ?? "—"}
                      {company.admin_email ? <div className="cell-muted">{company.admin_email}</div> : null}
                    </td>
                    <td className="cell-nowrap">{formatDateTime(company.created_at)}</td>
                    <td>
                      <span className={`badge badge-${company.status.toLowerCase()}`}>
                        {STATUS_LABELS[company.status] ?? company.status}
                      </span>
                      {company.rejection_reason ? (
                        <div className="failure-note">{company.rejection_reason}</div>
                      ) : null}
                    </td>
                    <td className="cell-nowrap">
                      {company.status === "PENDING" ? (
                        <div className="row-actions">
                          <button
                            type="button"
                            className="btn btn-primary btn-sm"
                            onClick={() => void decide(company, "approve")}
                            disabled={actionId === company.id}
                          >
                            {actionId === company.id ? "Saving…" : "Approve"}
                          </button>
                          <button
                            type="button"
                            className="btn btn-danger-ghost btn-sm"
                            onClick={() => void decide(company, "reject")}
                            disabled={actionId === company.id}
                          >
                            Reject
                          </button>
                        </div>
                      ) : (
                        <span className="cell-muted">—</span>
                      )}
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
                disabled={page <= 1 || loading}
              >
                Previous
              </button>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() => setPage((current) => Math.min(totalPages, current + 1))}
                disabled={page >= totalPages || loading}
              >
                Next
              </button>
            </div>
          </div>
        </>
      ) : null}
    </section>
  );
}
