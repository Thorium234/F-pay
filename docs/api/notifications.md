# Implemented API: Authentication and SMS Notifications

**Status:** Authentication, company context, SMS notification templates and the SMS notification outbox. Company registration and platform approval are in `docs/api/platform.md`; farmer management and bank accounts are in `docs/api/farmers.md`.
**Backend:** Go (`backend/`)
**BFF + frontend:** Next.js App Router (`frontend/`). BFF route handlers live in `frontend/app/api/`.

Everything below matches the code in `backend/internal/auth`, `backend/internal/notifications` and `frontend/app/api`. For the complete list of BFF routes, see `frontend/README.md`.

---

## 1. Base URLs

| Component | Development URL |
|---|---|
| Go API | `http://localhost:8080/api/v1` |
| Health / readiness | `http://localhost:8080/health`, `http://localhost:8080/ready` |
| Next.js + BFF | `http://localhost:3000`, BFF under `http://localhost:3000/api` |

The browser never calls the Go API directly. It calls the BFF, which forwards requests to Go. The BFF is the single client-facing mediator for web, SMS client views/actions and the future React Native app; the Go API remains authoritative and owns the SMS outbox, worker and provider adapter. See `docs/architecture/0001-bff-single-mediator.md`.

---

## 2. Browser session contract (BFF)

- `fpay_access` — HttpOnly cookie, path `/`, short-lived access token.
- `fpay_refresh` — HttpOnly cookie, path `/api`, rotated on every refresh.
- `fpay_csrf` — readable cookie, paired with the `X-CSRF-Token` header on every BFF `POST`/`PATCH`.
- Tokens are never returned to browser JavaScript.
- When Go returns `401`, the BFF tries `/auth/refresh` once and retries the request. If refresh fails, cookies are cleared and the BFF returns `401 SESSION_EXPIRED`.
- CSRF: double-submit cookie + header. When `Origin` is sent, the BFF also requires a same-origin signal (`Sec-Fetch-Site: same-origin`, a matching host, or a configured `BFF_ALLOWED_ORIGINS`).
- Auth BFF routes in this slice: `POST /api/auth/login`, `POST /api/auth/register-company`, `POST /api/auth/select-company`, `POST /api/auth/logout`, `GET /api/auth/me`, `GET /api/auth/csrf`. Registration rules are in `docs/api/platform.md`.
- SMS BFF routes in this slice: `GET /api/notifications`, `GET /api/notifications/{id}`, `POST /api/notifications/test`, `POST /api/notifications/{id}/retry`, `GET|POST /api/notification-templates`, `PATCH /api/notification-templates/{id}`.

---

## 3. Go API: authentication

All responses use the standard envelope from `API_SPEC.md` §5.

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| POST | `/auth/login` | Public (rate limited) | Verify email + password, return user, companies, `is_platform_admin` and tokens |
| POST | `/auth/register-company` | Public (rate limited) | Create a `PENDING` company and its `COMPANY_ADMIN` user; see `docs/api/platform.md` |
| POST | `/auth/refresh` | Refresh token in body | Rotate refresh token and issue a new token pair |
| POST | `/auth/logout` | Refresh token in body | Revoke a refresh token |
| POST | `/auth/select-company` | Access token | Issue a company-scoped session after membership check |
| GET | `/auth/me` | Access token | Current user, companies, current company and role |
| GET | `/auth/me/permissions` | Company-scoped token | Role and permissions for the current company |

Notes:

- Access tokens are HS256 JWTs with `sub`, `company_id` (after company selection), `iss`, `aud`, `exp`. `JWT_SECRET` must be at least 32 characters.
- Refresh tokens are random opaque values, stored only as SHA-256 hashes. Rotation marks the old token revoked. Reuse of a revoked token revokes the whole token family for that user.
- Company membership and role are loaded from the database on every authenticated request. A role or membership change applies immediately.
- Login rate limit is in-memory per process (`LOGIN_RATE_LIMIT_PER_MIN`, default 10). The company registration endpoint uses the same limiter with a separate bucket per client IP. Limits are not shared across instances.
- Login returns `is_platform_admin`. A user with no active company gets `403 COMPANY_PENDING_APPROVAL` when their company is `PENDING`, or `403 NO_ACTIVE_COMPANY` when the company is rejected, suspended or missing. A platform administrator can sign in without a company.
- `select-company` accepts an optional `refresh_token` so the BFF can retire the previous refresh token in the same step.

---

## 4. Go API: SMS notifications

All endpoints below require a valid access token with a company context and the listed permission.

| Permission | Roles |
|---|---|
| `notifications.view` | `COMPANY_ADMIN`, `FINANCE_MANAGER`, `FINANCE_APPROVER`, `AUDITOR` |
| `notifications.manage` | `COMPANY_ADMIN`, `FINANCE_MANAGER` |

### 4.1 Endpoints

| Method | Endpoint | Permission | Success |
|---|---|---|---|
| GET | `/notifications` | `notifications.view` | `200` paginated list |
| GET | `/notifications/{id}` | `notifications.view` | `200` |
| POST | `/notifications/test` | `notifications.manage` | `202` queued |
| POST | `/notifications/{id}/retry` | `notifications.manage` | `200` requeued |
| GET | `/notification-templates` | `notifications.view` | `200` paginated list |
| POST | `/notification-templates` | `notifications.manage` | `201` created |
| PATCH | `/notification-templates/{id}` | `notifications.manage` | `200` updated |

List endpoints support `?page=1&limit=20` (limit 1–100, default 20). `/notifications` also supports `?status=` with one of the statuses below.

### 4.2 Send test SMS

```http
POST /api/v1/notifications/test
```

```json
{
  "recipient": "+254700000001",
  "template_code": "PAYMENT_COMPLETED",
  "variables": {
    "amount": "KES 47,000",
    "reference": "PAY-2026-001"
  }
}
```

- `recipient` must be E.164 (`+` and 8–15 digits).
- Template must exist for the authenticated company and be active.
- Every `{{variable}}` in the template needs a value in `variables`. Missing variables return `422 TEMPLATE_VARIABLES_MISSING`.
- The message is rendered when the notification is queued. Later template edits do not change queued messages.
- Response is `202 Accepted`. The notification is stored as `QUEUED`; the background worker sends it.

### 4.3 Notification object

```json
{
  "id": "uuid",
  "template_code": "PAYMENT_COMPLETED",
  "template_version": 1,
  "channel": "SMS",
  "recipient_masked": "+2547******01",
  "message": "F-Pay: Payment of KES 47,000 was completed. Reference: PAY-2026-001.",
  "status": "SENT",
  "attempt_count": 1,
  "max_attempts": 3,
  "failure_reason": null,
  "provider_reference": "log-<notification-id>",
  "next_attempt_at": "2026-12-16T23:39:08Z",
  "sent_at": "2026-12-16T23:39:09Z",
  "delivered_at": null,
  "created_at": "2026-12-16T23:39:08Z",
  "updated_at": "2026-12-16T23:39:09Z"
}
```

- API responses never return the raw recipient. Only `recipient_masked` is exposed.
- `SENT` means the provider accepted the message. It does not prove the farmer received it. `DELIVERED` is reserved for a verified delivery receipt.

### 4.4 Statuses

| Status | Meaning |
|---|---|
| `QUEUED` | Stored, waiting for the worker |
| `PROCESSING` | Claimed by the worker and being sent |
| `SENT` | Provider accepted the message |
| `DELIVERED` | Delivery receipt confirmed (reserved) |
| `FAILED` | Permanent provider failure |
| `DEAD_LETTER` | Retries exhausted or worker interrupted; needs manual review |

Retry is allowed only from `FAILED` or `DEAD_LETTER`. Other statuses return `409 NOTIFICATION_NOT_RETRYABLE`.

### 4.5 Templates

Create:

```json
{
  "template_code": "PAYMENT_COMPLETED",
  "message_template": "F-Pay: Payment of {{amount}} was completed. Reference: {{reference}}.",
  "is_active": true
}
```

Update:

```json
{
  "message_template": "F-Pay: Payment of {{amount}} completed. Ref {{reference}}.",
  "is_active": true
}
```

Rules:

- `template_code`: 2–100 characters, uppercase letters, digits and underscores, starting with a letter. Unique per company.
- Only channel `SMS` is accepted.
- Message: required, up to 1000 characters. Placeholders use `{{name}}`. Broken placeholder syntax is rejected.
- Every create or update increments `version`, including activation changes.

---

## 5. Outbox and worker behavior

1. Notification intent + audit record are inserted in one database transaction.
2. The worker claims due rows with `FOR UPDATE SKIP LOCKED` and sets `PROCESSING`.
3. On success: `SENT`, `provider_reference`, `sent_at`, `attempt_count + 1`.
4. On transient provider failure: `attempt_count + 1`, `QUEUED` with exponential backoff (`SMS_BACKOFF_BASE_SECONDS`, default 30s), or `DEAD_LETTER` when attempts reach `max_attempts` (default 3).
5. On permanent provider failure: `FAILED`.
6. Manual retry sets the status back to `QUEUED` and allows at least 3 fresh attempts.
7. On worker start, rows stuck in `PROCESSING` for more than 2 minutes are requeued or dead-lettered.
8. Internal event enqueue (`Service.Enqueue`) requires a dedupe key. Unique `(company_id, dedupe_key)` makes repeated events idempotent and returns the original notification.

Audit actions written: `NOTIFICATION_TEST_QUEUED`, `NOTIFICATION_QUEUED`, `NOTIFICATION_RETRY_REQUESTED`, `NOTIFICATION_TEMPLATE_CREATED`, `NOTIFICATION_TEMPLATE_UPDATED`.

---

## 6. SMS provider adapter

`backend/internal/notifications/sms` defines:

```go
type Provider interface {
    Name() string
    Send(ctx context.Context, msg Message) (Result, error)
}
```

Only the `log` adapter is available in this slice. It accepts every message and returns `log-<notification id>` as the provider reference. It sends no real SMS and never logs the recipient or message body. `SMS_PROVIDER` must be `log`; any other value stops startup.

To connect a real gateway, implement `sms.Provider` (classify errors as transient or permanent with `sms.ProviderError`) and register it in `internal/app/app.go`. Provider credentials belong in environment variables or a secret manager, never in the frontend.

---

## 7. Not implemented yet

- Real SMS gateway adapter and delivery receipt callbacks (`DELIVERED` stays unused).
- Delivery, payment and USSD modules. Internal `Enqueue` exists so those modules can emit SMS from business events.
- Audit log query endpoints, subscriptions, reporting, and platform tools beyond company approval.
- Row-level security in PostgreSQL; tenant isolation currently relies on company-scoped queries plus JWT company context and membership checks.
- Shared rate-limit storage for multiple API instances.

Implemented modules live in their own docs: `docs/api/platform.md` (company registration and approval) and `docs/api/farmers.md` (farmers and bank accounts).
