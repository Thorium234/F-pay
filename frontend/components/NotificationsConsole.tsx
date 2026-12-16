"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";

import StatusBadge from "@/components/StatusBadge";
import { apiFetch, errorLines } from "@/lib/client";
import { STATUS_LABELS, STATUS_OPTIONS, formatDateTime, isPendingStatus } from "@/lib/format";
import type {
  NotificationRecord,
  NotificationStatus,
  NotificationTemplate,
  Pagination,
} from "@/types/api";

const PAGE_SIZE = 10;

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

export default function NotificationsConsole() {
  // Notifications list
  const [notifications, setNotifications] = useState<NotificationRecord[]>([]);
  const [pagination, setPagination] = useState<Pagination | null>(null);
  const [page, setPage] = useState(1);
  const [statusFilter, setStatusFilter] = useState<"" | NotificationStatus>("");
  const [listLoading, setListLoading] = useState(true);
  const [listError, setListError] = useState<string | null>(null);
  const [retryingId, setRetryingId] = useState<string | null>(null);
  const [retryFeedback, setRetryFeedback] = useState<Feedback | null>(null);

  // Templates
  const [templates, setTemplates] = useState<NotificationTemplate[]>([]);
  const [templatesLoading, setTemplatesLoading] = useState(true);
  const [templatesError, setTemplatesError] = useState<string | null>(null);
  const [templateFeedback, setTemplateFeedback] = useState<Feedback | null>(null);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editMessage, setEditMessage] = useState("");
  const [editActive, setEditActive] = useState(true);
  const [editSaving, setEditSaving] = useState(false);
  const [editErrors, setEditErrors] = useState<string[]>([]);
  const [togglingId, setTogglingId] = useState<string | null>(null);

  // Create template form
  const [newCode, setNewCode] = useState("");
  const [newMessage, setNewMessage] = useState("");
  const [newActive, setNewActive] = useState(true);
  const [creating, setCreating] = useState(false);
  const [createErrors, setCreateErrors] = useState<string[]>([]);

  // Test SMS form
  const [recipient, setRecipient] = useState("");
  const [templateCode, setTemplateCode] = useState("");
  const [variablesText, setVariablesText] = useState("{}");
  const [sendingTest, setSendingTest] = useState(false);
  const [testFeedback, setTestFeedback] = useState<Feedback | null>(null);

  const loadNotifications = useCallback(
    async (silent = false) => {
      if (!silent) {
        setListLoading(true);
      }
      setListError(null);
      const params = new URLSearchParams();
      params.set("page", String(page));
      params.set("limit", String(PAGE_SIZE));
      if (statusFilter) {
        params.set("status", statusFilter);
      }
      const res = await apiFetch<NotificationRecord[]>(`/api/notifications?${params.toString()}`);
      if (!res.success || !res.data) {
        setListError(res.message ?? "Could not load notifications.");
        if (!silent) {
          setNotifications([]);
          setPagination(null);
        }
        setListLoading(false);
        return;
      }
      setNotifications(res.data);
      setPagination(res.pagination ?? null);
      setListLoading(false);
    },
    [page, statusFilter],
  );

  const loadTemplates = useCallback(async () => {
    setTemplatesLoading(true);
    setTemplatesError(null);
    const res = await apiFetch<NotificationTemplate[]>("/api/notification-templates?page=1&limit=100");
    if (!res.success || !res.data) {
      setTemplatesError(res.message ?? "Could not load templates.");
      setTemplatesLoading(false);
      return;
    }
    const list = res.data;
    setTemplates(list);
    setTemplateCode((current) => {
      if (current && list.some((t) => t.template_code === current && t.is_active)) {
        return current;
      }
      return list.find((t) => t.is_active)?.template_code ?? "";
    });
    setTemplatesLoading(false);
  }, []);

  useEffect(() => {
    void loadNotifications();
  }, [loadNotifications]);

  useEffect(() => {
    void loadTemplates();
  }, [loadTemplates]);

  // Poll while any listed notification is still waiting or being sent.
  const hasPending = notifications.some((n) => isPendingStatus(n.status));
  useEffect(() => {
    if (!hasPending) {
      return;
    }
    const timer = window.setInterval(() => {
      void loadNotifications(true);
    }, 2500);
    return () => window.clearInterval(timer);
  }, [hasPending, loadNotifications]);

  const activeTemplates = templates.filter((t) => t.is_active);

  async function handleSendTest(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setTestFeedback(null);
    const details: Record<string, string> = {};
    const phone = recipient.trim();
    if (!phone) {
      details.recipient = "Recipient phone number is required.";
    }
    if (!templateCode) {
      details.template_code = "Select an active template.";
    }
    let variables: Record<string, string> = {};
    const rawVars = variablesText.trim();
    if (rawVars !== "") {
      try {
        const parsed: unknown = JSON.parse(rawVars);
        if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
          details.variables = 'Variables must be a JSON object of text values, for example {"amount":"KES 100"}.';
        } else {
          for (const [key, value] of Object.entries(parsed as Record<string, unknown>)) {
            if (typeof value !== "string") {
              details.variables = "Every variable value must be a string.";
              break;
            }
            variables[key] = value;
          }
        }
      } catch {
        details.variables = 'Variables must be valid JSON, for example {"amount":"KES 100"}.';
      }
    }
    if (Object.keys(details).length > 0) {
      setTestFeedback({ tone: "error", title: "Check the form.", lines: errorLines("Validation failed.", details) });
      return;
    }

    setSendingTest(true);
    const res = await apiFetch<NotificationRecord>("/api/notifications/test", {
      method: "POST",
      body: { recipient: phone, template_code: templateCode, variables },
    });
    setSendingTest(false);
    if (!res.success || !res.data) {
      setTestFeedback({
        tone: "error",
        title: "Test SMS was not queued.",
        lines: errorLines(res.message, res.error?.details),
      });
      return;
    }
    setTestFeedback({
      tone: "success",
      lines: [
        `Test SMS queued for ${res.data.recipient_masked}. It is sent by the background worker in a few seconds; the status below updates automatically.`,
      ],
    });
    setStatusFilter("");
    setPage(1);
    void loadNotifications(true);
  }

  async function handleRetry(id: string) {
    setRetryingId(id);
    setRetryFeedback(null);
    const res = await apiFetch<NotificationRecord>(`/api/notifications/${id}/retry`, { method: "POST" });
    setRetryingId(null);
    if (!res.success) {
      setRetryFeedback({
        tone: "error",
        title: "Retry failed.",
        lines: errorLines(res.message, res.error?.details),
      });
      return;
    }
    setRetryFeedback({ tone: "success", lines: ["Notification queued for another attempt."] });
    void loadNotifications(true);
  }

  function startEdit(template: NotificationTemplate) {
    setEditingId(template.id);
    setEditMessage(template.message_template);
    setEditActive(template.is_active);
    setEditErrors([]);
    setTemplateFeedback(null);
  }

  function cancelEdit() {
    setEditingId(null);
    setEditErrors([]);
  }

  async function handleSaveEdit(template: NotificationTemplate) {
    setEditSaving(true);
    setEditErrors([]);
    const res = await apiFetch<NotificationTemplate>(`/api/notification-templates/${template.id}`, {
      method: "PATCH",
      body: { message_template: editMessage, is_active: editActive },
    });
    setEditSaving(false);
    if (!res.success || !res.data) {
      setEditErrors(errorLines(res.message ?? "Template was not saved.", res.error?.details));
      return;
    }
    setEditingId(null);
    setTemplateFeedback({
      tone: "success",
      lines: [`Template ${res.data.template_code} saved (version ${res.data.version}).`],
    });
    void loadTemplates();
  }

  async function handleToggleActive(template: NotificationTemplate) {
    setTogglingId(template.id);
    setTemplateFeedback(null);
    const res = await apiFetch<NotificationTemplate>(`/api/notification-templates/${template.id}`, {
      method: "PATCH",
      body: { is_active: !template.is_active },
    });
    setTogglingId(null);
    if (!res.success || !res.data) {
      setTemplateFeedback({
        tone: "error",
        title: "Template was not updated.",
        lines: errorLines(res.message, res.error?.details),
      });
      return;
    }
    setTemplateFeedback({
      tone: "success",
      lines: [
        `Template ${res.data.template_code} is now ${res.data.is_active ? "active" : "inactive"} (version ${res.data.version}).`,
      ],
    });
    void loadTemplates();
  }

  async function handleCreateTemplate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setCreateErrors([]);
    setTemplateFeedback(null);
    setCreating(true);
    const res = await apiFetch<NotificationTemplate>("/api/notification-templates", {
      method: "POST",
      body: {
        template_code: newCode.trim().toUpperCase(),
        message_template: newMessage,
        is_active: newActive,
      },
    });
    setCreating(false);
    if (!res.success || !res.data) {
      setCreateErrors(errorLines(res.message ?? "Template was not created.", res.error?.details));
      return;
    }
    setTemplateFeedback({
      tone: "success",
      lines: [`Template ${res.data.template_code} created (version ${res.data.version}).`],
    });
    setNewCode("");
    setNewMessage("");
    setNewActive(true);
    void loadTemplates();
  }

  const total = pagination?.total ?? notifications.length;
  const totalPages = Math.max(1, pagination?.total_pages ?? 1);
  const startIndex = total === 0 ? 0 : (page - 1) * PAGE_SIZE + 1;
  const endIndex = total === 0 ? 0 : startIndex + notifications.length - 1;

  return (
    <>
      <section className="card" aria-labelledby="send-test-title">
        <div className="card-head">
          <div>
            <h2 className="card-title" id="send-test-title">
              Send a test SMS
            </h2>
            <p className="card-desc">
              Queues an SMS from an active company template. The background worker sends it and records the
              provider result.
            </p>
          </div>
        </div>
        {testFeedback ? <FeedbackBox feedback={testFeedback} /> : null}
        <form className="form-grid" onSubmit={handleSendTest} noValidate>
          <div className="field">
            <label htmlFor="test-recipient">Recipient phone</label>
            <input
              id="test-recipient"
              type="text"
              inputMode="tel"
              value={recipient}
              onChange={(event) => setRecipient(event.target.value)}
              placeholder="+254700000000"
              autoComplete="off"
              required
            />
            <span className="hint">International format with country code.</span>
          </div>
          <div className="field">
            <label htmlFor="test-template">Template</label>
            <select
              id="test-template"
              value={templateCode}
              onChange={(event) => setTemplateCode(event.target.value)}
              disabled={activeTemplates.length === 0}
              required
            >
              {activeTemplates.length === 0 ? (
                <option value="">No active templates</option>
              ) : (
                activeTemplates.map((template) => (
                  <option key={template.id} value={template.template_code}>
                    {template.template_code}
                  </option>
                ))
              )}
            </select>
            <span className="hint">
              {templatesLoading
                ? "Loading templates…"
                : activeTemplates.length === 0
                  ? "Create or activate a template below first."
                  : "Only active templates can be queued."}
            </span>
          </div>
          <div className="field">
            <label htmlFor="test-variables">Variables (JSON, optional)</label>
            <textarea
              id="test-variables"
              className="mono"
              rows={2}
              value={variablesText}
              onChange={(event) => setVariablesText(event.target.value)}
              placeholder='{"amount": "KES 47,000", "reference": "PAY-2026-001"}'
              spellCheck={false}
            />
            <span className="hint">Values for the {"{{placeholder}}"} names in the template.</span>
          </div>
          <div className="field">
            <button
              type="submit"
              className="btn btn-primary"
              disabled={sendingTest || activeTemplates.length === 0}
            >
              {sendingTest ? "Queueing…" : "Queue test SMS"}
            </button>
          </div>
        </form>
      </section>

      <section className="card" aria-labelledby="notifications-title">
        <div className="card-head">
          <div>
            <h2 className="card-title" id="notifications-title">
              Notifications
            </h2>
            <p className="card-desc">
              SMS records for this company. Phone numbers are masked. “Sent” means the provider accepted the
              message; it does not confirm the farmer received it.
            </p>
          </div>
          <div className="toolbar-right">
            <label className="sr-only" htmlFor="status-filter">
              Filter by status
            </label>
            <select
              id="status-filter"
              className="select-inline"
              value={statusFilter}
              onChange={(event) => {
                setStatusFilter(event.target.value as "" | NotificationStatus);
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
              onClick={() => void loadNotifications()}
              disabled={listLoading}
            >
              {listLoading ? "Refreshing…" : "Refresh"}
            </button>
          </div>
        </div>

        {retryFeedback ? <FeedbackBox feedback={retryFeedback} /> : null}
        {listError ? (
          <div className="alert alert-error" role="alert">
            <strong>Could not load notifications.</strong>
            <span>{listError}</span>
          </div>
        ) : null}

        {listLoading && notifications.length === 0 ? (
          <div className="loading-block">Loading notifications…</div>
        ) : notifications.length === 0 && !listError ? (
          <div className="empty-state">
            <strong>No notifications yet</strong>
            Queue a test SMS above, or change the status filter to see older records.
          </div>
        ) : notifications.length > 0 ? (
          <>
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th scope="col">Recipient</th>
                    <th scope="col">Template</th>
                    <th scope="col">Message</th>
                    <th scope="col">Status</th>
                    <th scope="col">Attempts</th>
                    <th scope="col">Created</th>
                    <th scope="col">Provider ref</th>
                    <th scope="col">Action</th>
                  </tr>
                </thead>
                <tbody>
                  {notifications.map((item) => (
                    <tr key={item.id}>
                      <td className="mono cell-nowrap">{item.recipient_masked}</td>
                      <td className="cell-nowrap">
                        {item.template_code ?? "—"}
                        {item.template_version ? (
                          <div className="cell-muted">v{item.template_version}</div>
                        ) : null}
                      </td>
                      <td className="cell-message">{item.message}</td>
                      <td>
                        <StatusBadge status={item.status} />
                        {item.failure_reason ? <div className="failure-note">{item.failure_reason}</div> : null}
                      </td>
                      <td className="cell-nowrap">
                        {item.attempt_count}/{item.max_attempts}
                      </td>
                      <td className="cell-nowrap">{formatDateTime(item.created_at)}</td>
                      <td className="mono cell-ref" title={item.provider_reference ?? undefined}>
                        {item.provider_reference ?? "—"}
                        {item.sent_at ? (
                          <div className="cell-muted">{formatDateTime(item.sent_at)}</div>
                        ) : null}
                      </td>
                      <td className="cell-nowrap">
                        {item.status === "FAILED" || item.status === "DEAD_LETTER" ? (
                          <button
                            type="button"
                            className="btn btn-danger-ghost btn-sm"
                            onClick={() => void handleRetry(item.id)}
                            disabled={retryingId === item.id}
                          >
                            {retryingId === item.id ? "Queueing…" : "Retry"}
                          </button>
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

      <section className="card" aria-labelledby="templates-title">
        <div className="card-head">
          <div>
            <h2 className="card-title" id="templates-title">
              SMS templates
            </h2>
            <p className="card-desc">
              Versioned message templates for this company. Editing a template never changes SMS that are
              already queued.
            </p>
          </div>
        </div>

        {templateFeedback ? <FeedbackBox feedback={templateFeedback} /> : null}
        {templatesError ? (
          <div className="alert alert-error" role="alert">
            <strong>Could not load templates.</strong>
            <span>{templatesError}</span>
          </div>
        ) : null}

        {templatesLoading && templates.length === 0 ? (
          <div className="loading-block">Loading templates…</div>
        ) : templates.length === 0 && !templatesError ? (
          <div className="empty-state">
            <strong>No templates yet</strong>
            Create a template below to start sending SMS.
          </div>
        ) : (
          <div className="template-list">
            {templates.map((template) => {
              const isEditing = editingId === template.id;
              return (
                <article className="template-item" key={template.id}>
                  <div className="template-item-head">
                    <span className="code-chip">{template.template_code}</span>
                    <span className="template-version">v{template.version}</span>
                    <span className={`badge ${template.is_active ? "badge-active" : "badge-inactive"}`}>
                      {template.is_active ? "Active" : "Inactive"}
                    </span>
                    <div className="template-actions">
                      {isEditing ? null : (
                        <button
                          type="button"
                          className="btn btn-secondary btn-sm"
                          onClick={() => startEdit(template)}
                          disabled={editingId !== null}
                        >
                          Edit
                        </button>
                      )}
                      <button
                        type="button"
                        className="btn btn-secondary btn-sm"
                        onClick={() => void handleToggleActive(template)}
                        disabled={togglingId === template.id || isEditing}
                      >
                        {togglingId === template.id
                          ? "Saving…"
                          : template.is_active
                            ? "Deactivate"
                            : "Activate"}
                      </button>
                    </div>
                  </div>

                  {isEditing ? (
                    <div className="template-edit">
                      {editErrors.length > 0 ? (
                        <div className="alert alert-error" role="alert">
                          <ul>
                            {editErrors.map((line, index) => (
                              <li key={index}>{line}</li>
                            ))}
                          </ul>
                        </div>
                      ) : null}
                      <div className="field">
                        <label htmlFor={`edit-message-${template.id}`}>Message template</label>
                        <textarea
                          id={`edit-message-${template.id}`}
                          rows={3}
                          value={editMessage}
                          onChange={(event) => setEditMessage(event.target.value)}
                        />
                        <span className="hint">Use {"{{variable_name}}"} for placeholder values.</span>
                      </div>
                      <label className="inline-check">
                        <input
                          type="checkbox"
                          checked={editActive}
                          onChange={(event) => setEditActive(event.target.checked)}
                        />
                        Active (available for sending)
                      </label>
                      <div className="template-edit-actions">
                        <button
                          type="button"
                          className="btn btn-primary btn-sm"
                          onClick={() => void handleSaveEdit(template)}
                          disabled={editSaving}
                        >
                          {editSaving ? "Saving…" : "Save changes"}
                        </button>
                        <button
                          type="button"
                          className="btn btn-secondary btn-sm"
                          onClick={cancelEdit}
                          disabled={editSaving}
                        >
                          Cancel
                        </button>
                      </div>
                    </div>
                  ) : (
                    <p className="template-message">{template.message_template}</p>
                  )}
                </article>
              );
            })}
          </div>
        )}

        <div className="create-box">
          <h3>New template</h3>
          {createErrors.length > 0 ? (
            <div className="alert alert-error" role="alert">
              <ul>
                {createErrors.map((line, index) => (
                  <li key={index}>{line}</li>
                ))}
              </ul>
            </div>
          ) : null}
          <form onSubmit={handleCreateTemplate} noValidate>
            <div className="create-grid">
              <div className="field">
                <label htmlFor="new-template-code">Template code</label>
                <input
                  id="new-template-code"
                  type="text"
                  className="mono"
                  value={newCode}
                  onChange={(event) => setNewCode(event.target.value.toUpperCase())}
                  placeholder="PAYMENT_COMPLETED"
                  autoComplete="off"
                  required
                />
                <span className="hint">Uppercase letters, digits and underscores.</span>
              </div>
              <div className="field">
                <label htmlFor="new-template-message">Message template</label>
                <textarea
                  id="new-template-message"
                  rows={3}
                  value={newMessage}
                  onChange={(event) => setNewMessage(event.target.value)}
                  placeholder="F-Pay: Payment of {{amount}} was completed. Reference: {{reference}}."
                  required
                />
                <span className="hint">
                  Up to 1000 characters. Use {"{{variable_name}}"} placeholders. Do not include bank account
                  numbers or other sensitive details.
                </span>
              </div>
            </div>
            <div className="create-footer">
              <label className="inline-check">
                <input
                  type="checkbox"
                  checked={newActive}
                  onChange={(event) => setNewActive(event.target.checked)}
                />
                Active (available for sending)
              </label>
              <button type="submit" className="btn btn-primary" disabled={creating}>
                {creating ? "Creating…" : "Create template"}
              </button>
            </div>
          </form>
        </div>
      </section>
    </>
  );
}
