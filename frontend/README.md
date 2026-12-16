# F-Pay Next.js App (Frontend + BFF)

One Next.js App Router application provides both the browser UI and the Backend-for-Frontend (BFF), as suggested in `API_SPEC.md` §30. This is the simplest maintainable layout for the pilot: the browser only talks to same-origin `/api/*` routes, and those routes call the Go API server-side.

## Screens

- `/login` — email + password sign in; company picker when the user belongs to more than one company.
- `/notifications` — SMS console: queue a test SMS from a template, follow notification status, retry failed SMS, and create/edit/activate/deactivate company templates.
- `/` — redirects to `/notifications` or `/login`.

## BFF routes (`app/api/`)

| Route | Purpose |
|---|---|
| `GET /api/auth/csrf` | Ensure the CSRF cookie exists |
| `POST /api/auth/login` | Sign in; with one company the BFF selects it immediately |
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

## Auth and security notes

- Access and refresh tokens stay in HttpOnly cookies (`fpay_access`, `fpay_refresh`). Browser code never receives tokens.
- The BFF adds the `Authorization` header to Go requests, refreshes an expired access token once, and retries. If refresh fails, cookies are cleared and the session ends.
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
