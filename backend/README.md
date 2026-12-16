# F-Pay Go Backend

Authoritative backend for F-Pay. This first slice contains:

- Health and readiness endpoints.
- Authentication with company context (JWT access tokens, rotating refresh tokens).
- Role permissions for company users.
- SMS notification module: templates, outbox, background worker, retry, audit records.
- PostgreSQL migrations applied automatically at startup.

See [../docs/api/notifications.md](../docs/api/notifications.md) for the implemented API.

## Requirements

- Go 1.25 or newer (`go.mod` uses Go 1.25).
- PostgreSQL 16 (13+ should work; `gen_random_uuid()` and `SKIP LOCKED` are used).
- Environment variables from [../.env.example](../.env.example).

## Layout

```text
backend/
├── cmd/
│   ├── api/          # HTTP server + SMS worker
│   └── seed/         # Development seed: company, admin user, default SMS templates
├── migrations/       # Embedded SQL migrations (0001_foundation.sql)
├── internal/
│   ├── access/       # Roles and permissions
│   ├── app/          # Wiring and router
│   ├── audit/        # Append-only audit writer
│   ├── auth/         # Login, tokens, company selection, middleware
│   ├── config/       # Environment configuration with validation
│   ├── database/     # Pool and migration runner
│   ├── httpx/        # Response envelope and errors
│   ├── middleware/   # Request ID, logging, recovery
│   ├── notifications/# Templates, outbox, worker, handlers
│   │   └── sms/      # SMS provider interface + development log adapter
│   └── testdb/       # PostgreSQL test schema helper
└── go.mod
```

## Run locally

```bash
cd backend
export DATABASE_URL="postgres://fpay:password@127.0.0.1:5432/fpay?sslmode=disable"
export JWT_SECRET="$(openssl rand -base64 48)"
export SEED_ADMIN_EMAIL="admin@example.co.ke"
export SEED_ADMIN_PASSWORD="choose-a-strong-password"

# Optional: create a dev company, an admin user and 4 default SMS templates.
go run ./cmd/seed

# Starts the API on :8080 and the SMS worker in the same process.
HTTP_ADDR=:8080 go run ./cmd/api
```

The server applies pending migrations on startup. The seed command is idempotent for the company, membership and templates; an existing user's password is not changed.

## Tests

```bash
# Unit tests only (PostgreSQL integration tests are skipped).
go test ./...

# Unit + PostgreSQL integration tests. Each test uses a temporary schema.
TEST_DATABASE_URL="postgres://fpay:password@127.0.0.1:5432/fpay_test?sslmode=disable" go test ./...
```

Integration tests cover the SMS outbox, retry/back-off, dedupe, template versioning, tenant isolation, auth token rotation/reuse detection, RBAC and HTTP status/error envelopes.

## SMS provider

`SMS_PROVIDER=log` is the only supported value. The log adapter accepts every message and sends no real SMS. Add a real gateway by implementing `sms.Provider` and wiring it in `internal/app/app.go`. Never log recipients, message bodies or provider credentials.
