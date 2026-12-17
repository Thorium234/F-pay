# F-Pay System Architecture

## 1. Architectural direction
Start with a **modular monolith** in Go, PostgreSQL as the system of record, and a Next.js application with a Backend-for-Frontend (BFF). Add separate deployable services only when operational evidence justifies them.

## 2. Logical components
1. **Next.js frontend:** company console, farmer portal and administrative screens.
2. **Next.js BFF:** single client-facing mediator for the web app, SMS client views/actions and a future React Native app. It handles sessions, CSRF, response shaping and aggregation. It must not become a second business-logic implementation or call providers directly.
3. **Go API:** authoritative business rules, authorization, calculations, workflows, SMS outbox/worker and provider orchestration.
4. **PostgreSQL:** durable transactional data, tenant-scoped records and audit evidence.
5. **Integration adapters:** provider-specific API clients behind a common interface.
6. **USSD/SMS gateway adapters:** inbound session requests and outbound notifications.
7. **Background worker:** retries only where safe, callback processing, scheduled jobs and reconciliation imports. It may initially run in the same Go deployment as a separate process mode.

## 3. Request flow
Web browser -> Next.js BFF -> Go API -> PostgreSQL.
SMS client screens -> Next.js BFF -> Go API (SMS delivery runs in Go: outbox -> worker -> provider adapter).
Future React Native app -> BFF mobile channel -> Go API -> PostgreSQL.
External payment provider -> authenticated callback endpoint -> Go API -> callback inbox -> idempotent processing -> payment status update.
USSD aggregator -> USSD callback endpoint -> session handler -> Go application services.

See `docs/architecture/0001-bff-single-mediator.md`.

## 4. Trust boundaries
- Browser input is untrusted.
- The BFF is not a substitute for backend authorization.
- Provider callbacks are untrusted until signature/authentication and replay checks pass.
- Tenant identity must come from authenticated server-side context, never from a client-supplied company ID alone.
- Provider secrets must never be returned to the browser or written to logs.

## 5. Suggested Go modules
Adapt names to the existing repository instead of restructuring blindly:
- `identity`: users, authentication and sessions.
- `tenancy`: companies and tenant context.
- `access`: roles and permissions.
- `farmers`: global identity and company relationships.
- `agriculture`: crops, farms, contracts and deliveries.
- `periods`: payment periods and closure.
- `calculations`: rates, deductions and calculation snapshots.
- `payments`: batches, items, approvals and status lifecycle.
- `integrations/payments`: provider registry and adapters.
- `reconciliation`: provider statements and matching.
- `notifications`: SMS and other messages.
- `audit`: append-only business audit events.

## 6. Data ownership
PostgreSQL is the authoritative record for F-Pay workflow state. Provider systems remain authoritative for their transaction execution evidence. Store provider references and evidence needed to reconcile; do not claim F-Pay can guarantee external provider availability.

## 7. Operational principles
- Use database transactions for related state changes.
- Use an outbox/inbox pattern when reliable asynchronous delivery is needed.
- Use idempotency keys for externally visible side effects.
- Keep financial records immutable; correct through linked adjustments.
- Make background jobs observable and safe to rerun.
- Do not introduce Redis or a message broker until a measured requirement justifies it.

## 8. Architecture decisions to record
Create an Architecture Decision Record (ADR) for material choices: decision, context, alternatives, consequences, date and owner.
