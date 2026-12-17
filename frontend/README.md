# F-Pay Next.js App (Frontend + BFF)

One Next.js App Router application provides both the browser UI and the Backend-for-Frontend (BFF). The BFF is the single client-facing mediator for the Next.js web app, SMS notification views/actions and a future React Native app; Go keeps all business rules. The browser only talks to same-origin `/api/*` routes, and those routes call the Go API server-side. See [docs/architecture/0001-bff-single-mediator.md](../docs/architecture/0001-bff-single-mediator.md).

## Screens

- `/login` — one sign in form for everyone: company users, platform administrators and newly approved companies. Shows the company picker when the user belongs to more than one company.
- `/register` — company self-registration. The company waits for platform administrator approval before sign in works.
- `/platform` — platform administrator console: list companies, approve or reject pending registrations.
- `/company` — company setup: manage locations (factories, collection centers, headquarters; add, edit, deactivate), enable sectors and configure crops for the company.
- `/farmers` — farmer management: register farmers, check duplicate phones, search and filter the company farmer list, edit farmer details with an audit reason, deactivate farmers, and manage farmer bank accounts (add, edit with a required reason, verify, set primary; numbers are masked).
- `/notifications` — SMS console: queue a test SMS from a template, follow notification status, retry failed SMS, and create/edit/activate/deactivate company templates.
- `/` — sends signed-in users to `/farmers` or `/platform` (platform admin without a company); middleware redirects signed-out users to `/login`.

## BFF routes (`app/api/`)

| Route | Purpose |
|---|---|
| `GET /api/auth/csrf` | Ensure the CSRF cookie exists |
| `POST /api/auth/login` | Sign in; with one company the BFF selects it immediately |
| `POST /api/auth/register-company` | Public company registration (no session) |
| `POST /api/auth/select-company` | Switch company context |
| `POST /api/auth/logout` | Revoke refresh token and clear cookies |
| `GET /api/auth/me` | Current user and company |
| `GET /api/notifications` | List notifications (`status`, `page`, `limit`) |
| `GET /api/notifications/[id]` | Get one notification |
| `POST /api/notifications/test` | Queue a test SMS |
| `POST /api/notifications/[id]/retry` | Retry a failed notification |
| `GET /api/notification-templates` | List templates (`page`, `limit`) |
| `POST /api/notification-templates` | Create a template |
| `PATCH /api/notification-templates/[id]` | Update template message or active state |
| `GET /api/farmers` | List and search farmers (`q`, `status`, `page`, `limit`) |
| `POST /api/farmers` | Register a farmer |
| `GET /api/farmers/[id]` | Get one farmer |
| `PATCH /api/farmers/[id]` | Update farmer details (requires a reason) |
| `POST /api/farmers/[id]/deactivate` | Deactivate a farmer |
| `POST /api/farmers/check-duplicate` | Check primary phone for duplicates in this company |
| `GET /api/farmers/[id]/bank-accounts` | List masked bank accounts for a farmer |
| `POST /api/farmers/[id]/bank-accounts` | Add a bank account |
| `PATCH /api/farmers/[id]/bank-accounts/[accountId]` | Update bank account details (requires a reason) |
| `POST /api/farmers/[id]/bank-accounts/[accountId]/verify` | Mark a bank account verified |
| `POST /api/farmers/[id]/bank-accounts/[accountId]/set-primary` | Set the primary bank account |
| `GET /api/sectors` | List supported sectors with company enabled flag |
| `GET /api/crops` | List supported crops with company enabled flag |
| `GET /api/company/sectors` | List sectors enabled for this company |
| `POST /api/company/sectors` | Enable a sector for this company |
| `GET /api/company/crops` | List crops configured for this company |
| `POST /api/company/crops` | Configure a crop for this company |
| `GET /api/company/locations` | List company locations (`active_only=true` for active only) |
| `POST /api/company/locations` | Create a company location |
| `PATCH /api/company/locations/[id]` | Update a company location |
| `POST /api/company/locations/[id]/deactivate` | Deactivate a company location |
| `GET /api/platform/companies` | Platform admin: list companies |
| `POST /api/platform/companies/[id]/approve` | Platform admin: approve a pending company |
| `POST /api/platform/companies/[id]/reject` | Platform admin: reject a pending company |

### Bank account Edit action

Each bank account has an **Edit** button in the farmer details bank accounts section. The inline form lets staff fix a wrong account number, account name, bank name, bank code or branch.

- A reason is required. The form sends `PATCH /api/farmers/[id]/bank-accounts/[accountId]` with the changed fields and the reason.
- The current account number is never shown. Leaving the new account number blank keeps the current number.
- If no field changes, or the reason is empty, the form shows an error and sends nothing.
- Changing the account number to a different value resets verification to `PENDING` and clears the verified date. The account shows `Pending verification` again and staff must mark it verified again after checking the new number.
- Changing only the bank name, account name, bank code or branch does not reset verification.

## Auth and security notes

- Access and refresh tokens stay in HttpOnly cookies (`fpay_access`, `fpay_refresh`). Browser code never receives tokens.
- The BFF adds the `Authorization` header to Go requests, refreshes an expired access token once, and retries. If refresh fails, cookies are cleared and the session ends.
- `middleware.ts` redirects signed-in users away from `/login` and `/register` to `/`, and sends signed-out users to `/login` for console pages. This is only a cookie redirect; Go still verifies tokens, roles and company membership on every request.
- Future React Native support uses the same BFF with bearer tokens on `/api/mobile/*` (not built yet). The BFF never accesses the database, sends SMS or calls payment/SMS providers.
- State-changing requests require the `X-CSRF-Token` header to match the `fpay_csrf` cookie. An origin check is also applied when `Origin` is present; same-origin requests pass through `Sec-Fetch-Site`, which also works behind a reverse proxy.
- No payment, authorization or notification business rules live in the BFF. It forwards requests and shapes errors only.
- Go API errors pass through with their stable error codes. Network failures and malformed upstream responses become `502`/`504` envelopes without internal details.

## Run

```bash
cd frontend
npm install

# Server-side only. Never use a NEXT_PUBLIC_ prefix for this.
GO_API_BASE_URL=http://localhost:8080/api/v1 npm run dev
```

Open `http://localhost:3000`. The Go API must be running on port 8080.

Optional: `BFF_ALLOWED_ORIGINS` (comma-separated browser origins) if you need to allow state-changing requests from another origin.

## Checks

```bash
npm run typecheck
npm run build
```
