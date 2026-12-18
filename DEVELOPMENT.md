# F-Pay Development Quickstart (Phase 2 agricultural operations)

## Repository status

The runnable implementation follows the authoritative specs. It currently includes the Phase 1 foundation plus Phase 2 agricultural operations:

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

Or use the all-in-one launcher (starts PostgreSQL, backend and web):
```bash
./start-local.sh
```

The launcher uses local-only credentials `root` / `root` and database `fpay`. It creates `.env` files with generated secrets if they do not exist, keeps app logs in `.run-logs/`, and leaves PostgreSQL running when stopped with Ctrl+C. On Windows, run it from Git Bash.

Without Docker (PostgreSQL already installed and running) — create the role and database manually:
```powershell
psql -U postgres -c "CREATE ROLE root LOGIN PASSWORD 'root' SUPERUSER;"
psql -U root -d postgres -c "CREATE DATABASE fpay OWNER root;"
$env:DATABASE_URL="postgres://root:root@localhost:5432/fpay?sslmode=disable"
```

If your PostgreSQL user/password differs, update `DATABASE_URL` in `backend/.env` instead of setting the environment variable.

macOS/Linux equivalent:
```bash
createuser -s root
psql -U postgres -c "ALTER ROLE root WITH PASSWORD 'root';"
createdb -O root fpay
export DATABASE_URL='postgres://root:root@localhost:5432/fpay?sslmode=disable'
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

The platform admin console (`/admin`) lets you register companies and create company users. Sign in as a company user (with a single membership) then open `/farmers`. Platform admins can also call company-scoped endpoints with an explicit `:companyId`.

### Phase 2 flow

Open `/operations` as a company user or platform admin with a company selected:

1. Register farmers on `/farmers` first; new companies receive a default collection location and the seeded crop catalogue.
2. Record a delivery, submit it, then verify it. Verified deliveries are the only ones eligible for calculation.
3. Create a rate plan and version, then approve the version. Rates use integer minor units (`45000` = KES 450 per unit).
4. Create and open a payment period whose dates cover the verified deliveries.
5. Run `Calculate earnings`; open a calculation's `Statement` to see source deliveries, rate snapshots, deductions and net pay.

The calculation engine uses `math/big` decimal arithmetic and rounds half away from zero to minor units. It stores immutable snapshots and supersedes previous calculated versions; approved calculations are not silently overwritten.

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

- Phase 2: implemented above; remaining hardening includes imports and deeper dispute workflow
- Phase 3: payment batches, maker-checker approval, provider adapters, idempotency, reconciliation
- Phase 4: farmer portal, USSD provider flow, SMS
- Phase 5: production operations

Do not add AI/blockchain, microservice splits, or Redis without explicit technical justification and updated specs.
