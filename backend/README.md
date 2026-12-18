# F-Pay Backend (Go)

This is the authoritative F-Pay backend (modular monolith). It owns authentication, tenant isolation, business rules, and audit logging.

## What is implemented (Phase 2 agricultural operations)

- Go + Gin HTTP API (`/api/v1`)
- PostgreSQL schema migrations (SQL, applied on startup)
- Secure password hashing (bcrypt) and JWT auth
- Platform bootstrap admin (created on first startup when no platform admin exists)
- Multi-tenant primitives:
  - `companies` (tenants)
  - `company_users` memberships with roles
  - tenant-scoped routes under `/api/v1/companies/:companyId/...`
  - tenant access enforced server-side (JWT company scope / platform admin only)
- Farmer management (tenant-scoped):
  - global farmer identity (`global_farmers`) + company relationship (`company_farmers`)
  - create/list/get company farmers
- Company locations (factories/collection centers)
- Audit events for key actions (login, company/farmer/location creation)
- Phase 2 agricultural operations:
  - crop reference data and company-enabled crops
  - delivery capture, submit/verify/reject lifecycle, corrections and disputes
  - rate plans with immutable approved versions
  - deduction types, advances, repayments and balances
  - payment periods with overlap checks and open/close transitions
  - exact calculation engine with reproducible JSON snapshots, superseded versions and farmer statements
  - string decimal quantities and integer minor-unit money; no binary floats for financial values
- USSD callback placeholder endpoint (NOT production-ready; requires provider signature verification)

## Not implemented yet (by design / next phases)

- Bulk delivery imports, provider-verified USSD, SMS notifications
- Payment batches, maker-checker batch approval, bank disbursement, reconciliation
- Pagination/filters on list endpoints beyond simple query filters

## Quick start

### Prerequisites
- Go (see `go.mod` for version)
- PostgreSQL

### Configure
```powershell
cd backend
Copy-Item .env.example .env
# Edit .env (DATABASE_URL, JWT_SECRET for non-dev)
```

### Run
```powershell
cd backend
go run ./cmd/api
```

On first run the server:
1. applies SQL migrations from `backend/migrations`
2. creates a bootstrap platform admin (from `BOOTSTRAP_ADMIN_*` env vars) if none exists

### Auth
- `POST /api/v1/auth/login` with JSON `{ "email": "...", "password": "..." }`
- For company users with multiple memberships, include `company_id`.
- Use `Authorization: Bearer <token>` for protected routes.

### Key endpoints
- `GET /healthz`
- `POST /api/v1/auth/login`
- `GET /api/v1/auth/me`
- `POST /api/v1/admin/companies` (platform admin)
- `GET /api/v1/admin/companies` (platform admin)
- `GET /api/v1/companies/:companyId` (tenant-scoped)
- `POST /api/v1/companies/:companyId/locations`
- `GET /api/v1/companies/:companyId/locations`
- `POST /api/v1/companies/:companyId/farmers`
- `GET /api/v1/companies/:companyId/farmers`
- `GET /api/v1/companies/:companyId/farmers/:farmerId`
- `GET|POST /api/v1/companies/:companyId/deliveries`
- `POST /api/v1/companies/:companyId/deliveries/:deliveryId/verify`
- `GET|POST /api/v1/companies/:companyId/payment-rate-plans`
- `POST /api/v1/companies/:companyId/payment-rate-versions/:versionId/approve`
- `GET|POST /api/v1/companies/:companyId/payment-periods`
- `POST /api/v1/companies/:companyId/payment-periods/:periodId/calculations`
- `GET /api/v1/companies/:companyId/payment-calculations/:calculationId`
- `GET /api/v1/companies/:companyId/farmers/:farmerId/statement`

## Notes / safety

- Money must use integer minor units (KES cents) when payments are implemented; no floats.
- Tenant isolation is enforced in handlers/queries (and schema uses composite FKs); do not trust client-supplied company IDs.
- USSD/bank/provider secrets must never be exposed to the frontend.
- This is a foundation; do not treat it as production-complete without security review, tests, and provider contracts.
