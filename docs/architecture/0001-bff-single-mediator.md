# ADR 0001: One client mediator (BFF) for web, SMS client APIs and future React Native

**Status:** Accepted
**Date:** 2026-12-17

## Context

Earlier documents described the Next.js BFF as a web-only layer. The product needs one client-facing middle layer so the Go backend is not loaded with client concerns and a future React Native app can be added without a rewrite. Go must stay the authoritative core for identity, tenant isolation, financial rules, SMS delivery workflow and audit.

## Decision

1. The Next.js BFF (`frontend/app/api/**`) is the **single client-facing mediator** for all F-Pay client channels:
   - the Next.js web app (company console and platform approval console) now;
   - SMS notification views and actions used by clients now;
   - the future React Native app.
2. The **Go API remains authoritative**. It owns authentication and token checks, roles and permissions, tenant isolation, farmer and bank account rules, financial rules, audit records, and SMS templates, outbox, worker, retry, dedupe and provider adapter.
3. The BFF handles only client concerns: session cookies for the web, CSRF checks, calling Go server-side, request/response shaping, aggregation where a screen needs it, and stable error envelopes. The BFF must not read the database, hold payment or SMS provider keys, send SMS itself, or make business decisions.
4. **SMS boundary:** "SMS talks through the BFF" means clients read and manage SMS notifications and templates through the BFF, not that the BFF sends messages. Outbound SMS is queued and sent by Go. Provider callbacks (when a real gateway is added) go directly to an authenticated Go callback endpoint.
5. **Channel authentication plan:**
   - Web: HttpOnly access and refresh cookies (`fpay_access`, `fpay_refresh`, refresh scoped to `/api`) plus double-submit CSRF (`fpay_csrf` + `X-CSRF-Token`). Browser code never sees tokens.
   - React Native (when built): the BFF adds `/api/mobile/*` routes that accept bearer access/refresh tokens instead of cookies/CSRF and return the same envelopes. Go still verifies every token, role and company membership. These routes are not built yet; only the web channel exists at this time.
6. **USSD** stays a direct Go integration point as required by `specs.md`: the USSD provider calls authenticated Go callback endpoints, and Go reuses the same business services.

## Consequences

- Go endpoints remain transport-neutral REST/JSON. New clients reuse them through the BFF instead of creating backend copies.
- The BFF stays thin and easy to audit. Code review must reject business rules, SQL or provider calls inside `frontend/app/api`.
- Public endpoints (login, company registration) are rate-limited in Go; the BFF only forwards them.
- API changes are documented in `docs/api/` and this ADR is updated when the channel plan changes.

## Alignment

- `README.md` — system architecture and BFF responsibilities.
- `specs.md` — §3.2 components.
- `fpay-docs/02-architecture/BFF_ARCHITECTURE.md` and `SYSTEM_ARCHITECTURE.md`.
- `frontend/README.md` — routes and session behaviour.
- `docs/api/farmers.md`, `docs/api/notifications.md`, `docs/api/platform.md`.
