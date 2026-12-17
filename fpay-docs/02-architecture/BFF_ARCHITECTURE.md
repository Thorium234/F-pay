# Next.js Backend-for-Frontend Architecture

## Purpose
The BFF is the single client-facing mediator for F-Pay clients: the Next.js web app, SMS notification views and actions, and the future React Native app. It adapts Go API capabilities to client needs. It is not the authoritative business layer; Go remains authoritative.

Decision record: `docs/architecture/0001-bff-single-mediator.md`.

## Responsibilities
- Manage client-facing session/cookie mechanics (web now; bearer-token channel for React Native later).
- Forward authenticated requests to the Go API.
- Aggregate a small number of API calls when this materially simplifies a screen.
- Normalize client response shapes and handle client-specific concerns.
- Apply CSRF protections where cookie-based authentication is used.
- Avoid exposing internal service URLs, secrets or provider credentials.
- Expose SMS notification views and actions to clients. Outbound SMS is still queued and sent by Go.

## Must not
- Reimplement payment calculations, authorization rules or payment state transitions.
- Connect directly to payment providers or SMS providers.
- Use database access from Next.js for core business data if Go owns that domain.
- Trust a company ID supplied by the browser.
- Treat hidden UI controls as authorization.
- Send SMS messages or hold provider credentials.

## Channels
- **Web (Next.js):** same-origin `/api/*` BFF routes with HttpOnly access/refresh cookies and double-submit CSRF. Implemented.
- **SMS:** clients read and manage notifications/templates through BFF routes (`/api/notifications*`, `/api/notification-templates*`). Go owns the outbox, worker, dedupe, retry policy and provider adapter. Provider callbacks go directly to authenticated Go endpoints, not through the BFF.
- **React Native (future):** the BFF adds `/api/mobile/*` routes with bearer access/refresh tokens instead of cookies/CSRF and the same response envelopes. Go verifies every token, role and company membership. Not built yet.
- **USSD:** provider calls authenticated Go callback endpoints directly, reusing Go business services as required by `specs.md`.

## Authentication contract
Document whether the browser uses secure, HttpOnly, SameSite cookies, a BFF session, or another selected pattern. Define refresh, expiry, logout, CSRF and session revocation behaviour. Do not store long-lived bearer tokens in localStorage by default.

Current web contract: `fpay_access` (HttpOnly, path `/`, 15 minutes), `fpay_refresh` (HttpOnly, path `/api`, rotating opaque token), `fpay_csrf` (readable cookie) paired with `X-CSRF-Token`. The BFF refreshes once on `401` and clears cookies when refresh fails. See `docs/api/notifications.md` §2.

## Error handling
Preserve stable API error codes. Do not leak stack traces, SQL errors or provider secrets to the browser.

## Testing
Test unauthorized requests, expired sessions, CSRF, tenant switching, upstream timeouts and malformed Go API responses.
