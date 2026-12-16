# Next.js Backend-for-Frontend Architecture

## Purpose
The BFF adapts Go API capabilities to frontend needs. It is not the authoritative business layer.

## Responsibilities
- Manage browser-facing session/cookie mechanics.
- Forward authenticated requests to the Go API.
- Aggregate a small number of API calls when this materially simplifies a screen.
- Normalize frontend response shapes and handle browser-specific concerns.
- Apply CSRF protections where cookie-based authentication is used.
- Avoid exposing internal service URLs, secrets or provider credentials.

## Must not
- Reimplement payment calculations, authorization rules or payment state transitions.
- Connect directly to payment providers.
- Use database access from Next.js for core business data if Go owns that domain.
- Trust a company ID supplied by the browser.
- treat hidden UI controls as authorization.

## Authentication contract
Document whether the browser uses secure, HttpOnly, SameSite cookies, a BFF session, or another selected pattern. Define refresh, expiry, logout, CSRF and session revocation behaviour. Do not store long-lived bearer tokens in localStorage by default.

## Error handling
Preserve stable API error codes. Do not leak stack traces, SQL errors or provider secrets to the browser.

## Testing
Test unauthorized requests, expired sessions, CSRF, tenant switching, upstream timeouts and malformed Go API responses.
