# F-Pay Development Quickstart (Phase 1 foundation)

## Repository status

The repository previously contained only product/technical specifications. This change adds the first runnable vertical slice, following the authoritative specs:

- `backend/` — Go modular monolith (authoritative business backend)
- `web/` — Next.js frontend + BFF (session handling only, no business rules)
- `docker-compose.yml` — local PostgreSQL
- `.gitignore` — prevents committing `.env`/secrets/build outputs

## Local setup

### 1. Start PostgreSQL

With Docker:
```powershell
docker compose up -d postgres
```

Without Docker (PostgreSQL already installed and running) — create the database manually:
```powershell
psql -U postgres -c "CREATE DATABASE fpay;"
$env:DATABASE_URL="postgres://postgres:postgres@localhost:5432/fpay?sslmode=disable"
```

If your PostgreSQL user/password differs, update `DATABASE_URL` in `backend/.env` instead of setting the environment variable.

macOS/Linux equivalent:
```bash
createdb fpay
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/fpay?sslmode=disable'
```

### 2. Configure backend
```powershell
cd backend
Copy-Item .env.example .env
go run ./cmd/api
```

On first startup the backend applies migrations and seeds a platform admin using `BOOTSTRAP_ADMIN_EMAIL` / `BOOTSTRAP_ADMIN_PASSWORD` (defaults are in `.env.example`). Change these before exposing the service.

### 3. Configure web app
```powershell
cd web
Copy-Item .env.example .env.local
npm install
npm run dev
```

Open `http://localhost:3000`, sign in with the bootstrap admin credentials, then register companies (platform admin) and farmers via the console.

The platform admin console (`/admin`) lets you register companies and create company users. Signs in as a company user (with a single membership) then opens `/farmers`. Platform admins can also call company-scoped endpoints with an explicit `:companyId`.

## Architecture constraints honored

- Go owns auth, authorization, tenant checks, and data writes.
- BFF stores only an HttpOnly session cookie; it never calculates or authorizes.
- Company ID from browser is a resource selector; Go verifies access.
- Global farmer identity is separate from company-farmer relationship.
- Money columns are not floats (future payment modules will use integer minor units).

## Verified commands

```powershell
cd backend
go build ./...
go vet ./...
go test ./...
```

## Next implementation phases

Per `fpay-docs/01-product/ROADMAP.md`:

- Phase 2: deliveries, verification, periods, calculation snapshots
- Phase 3: payment batches, maker-checker approval, provider adapters, idempotency, reconciliation
- Phase 4: farmer portal, USSD provider flow, SMS
- Phase 5: production operations

Do not add AI/blockchain, microservice splits, or Redis without explicit technical justification and updated specs.
