# F-Pay Go Backend

Authoritative backend for F-Pay. Implemented slices:

- Health and readiness endpoints.
- Authentication with company context (JWT access tokens, rotating refresh tokens).
- Company self-registration and platform administrator approval/rejection.
- Role permissions for company users and platform administrators.
- Farmer management: registration, company-farmer relationships, search, duplicate check, update with audit reason and deactivation.
- Farmer bank accounts: add/update/verify/set primary; account numbers encrypted with AES-256-GCM and keyed HMAC fingerprints, masked in responses and audit values.
- Agricultural setup: supported sectors and crops, company sector enablement, company crop configuration and company locations (factories, collection centers, headquarters).
- SMS notification module: templates, outbox, background worker, retry, audit records.
- PostgreSQL migrations applied automatically at startup.

See [../docs/api/farmers.md](../docs/api/farmers.md), [../docs/api/platform.md](../docs/api/platform.md), [../docs/api/agriculture.md](../docs/api/agriculture.md) and [../docs/api/notifications.md](../docs/api/notifications.md) for the implemented API.

## Requirements

- Go 1.25 or newer (`go.mod` uses Go 1.25).
- PostgreSQL 16 (13+ should work; `gen_random_uuid()` and `SKIP LOCKED` are used).
- Environment variables from [../.env.example](../.env.example).

## Layout

```text
backend/
├── cmd/
│   ├── api/          # HTTP server + SMS worker
│   └── seed/         # Development seed: company, admin user, platform admin grant, default SMS templates
├── migrations/       # Embedded SQL migrations (0001–0005)
├── internal/
│   ├── access/       # Roles and permissions
│   ├── agriculture/  # Sectors, crops, company setup and locations
│   ├── app/          # Wiring and router
│   ├── audit/        # Append-only audit writer
│   ├── auth/         # Login, company registration, tokens, company selection, middleware
│   ├── config/       # Environment configuration with validation
│   ├── database/     # Pool and migration runner
│   ├── farmers/      # Farmer registration, search, relationships, bank accounts, handlers
│   ├── httpx/        # Response envelope and errors
│   ├── middleware/   # Request ID, logging, recovery
│   ├── notifications/# Templates, outbox, worker, handlers
│   │   └── sms/      # SMS provider interface + development log adapter
│   ├── platform/     # Platform administrator company approval
│   ├── secure/       # Field encryption (AES-256-GCM) + keyed fingerprints
│   └── testdb/       # PostgreSQL test schema helper
└── go.mod
```

## Run locally

```bash
cd backend
export DATABASE_URL="postgres://fpay:password@127.0.0.1:5432/fpay?sslmode=disable"
export JWT_SECRET="$(openssl rand -base64 48)"
export FIELD_ENCRYPTION_KEY="$(openssl rand -base64 32)"
export SEED_ADMIN_EMAIL="admin@example.co.ke"
export SEED_ADMIN_PASSWORD="choose-a-strong-password"

# Optional: create a dev company, an admin user and 4 default SMS templates.
# Adds the seeded admin to platform_admins unless SEED_PLATFORM_ADMIN=false.
go run ./cmd/seed

# Starts the API on :8080 and the SMS worker in the same process.
HTTP_ADDR=:8080 go run ./cmd/api
```

The server applies pending migrations on startup. The seed command is idempotent for the company, membership, platform admin grant and templates; an existing user's password is not changed.

Platform approval access is granted only through the `platform_admins` table. The seed sets it for the seeded admin by default (`SEED_PLATFORM_ADMIN=true`). In production, add the user ID with a controlled database script; there is no public endpoint to grant platform administrator access.

## Tests

```bash
# Unit tests only (PostgreSQL integration tests are skipped).
go test ./...

# Unit + PostgreSQL integration tests. Each test uses a temporary schema.
TEST_DATABASE_URL="postgres://fpay:password@127.0.0.1:5432/fpay_test?sslmode=disable" go test ./...
```

Integration tests cover company registration and approval, agricultural setup, farmer management, bank accounts (encryption, masking, verification, primary selection), the SMS outbox, retry/back-off, dedupe, template versioning, tenant isolation, auth token rotation/reuse detection, RBAC and HTTP status/error envelopes.

## Sensitive fields

`FIELD_ENCRYPTION_KEY` (base64 of 32 random bytes, for example `openssl rand -base64 32`) encrypts sensitive fields such as farmer bank account numbers. It is required in production. In development, when it is not set, a key is derived from `JWT_SECRET` (never use that fallback in production). Rotate the key only with a re-encryption plan, because stored values cannot be decrypted with a different key.

## SMS provider

`SMS_PROVIDER=log` is the only supported value. The log adapter accepts every message and sends no real SMS. Add a real gateway by implementing `sms.Provider` and wiring it in `internal/app/app.go`. Never log recipients, message bodies or provider credentials.
