# Contributing to F-Pay

## Before changing code
- Read the relevant product and architecture documents.
- Inspect the existing implementation before proposing a new module or migration.
- Confirm whether a feature already exists and improve it rather than duplicating it.
- Keep changes focused and avoid unrelated refactors.

## Development
- Follow existing repository conventions.
- Keep business rules in the Go application/domain layer, not duplicated in UI handlers.
- Add migrations for schema changes.
- Add tests for business rules, permissions and tenant isolation.
- Never commit secrets or real personal/financial data.
- Update API and documentation when contracts change.

## Pull requests
Describe problem, approach, alternatives, migrations, security impact, tests run and operational impact. Include screenshots for material UI changes.

## Financial code review
Require extra review for calculations, payment state transitions, provider integrations, approvals, reversals and reconciliation. Review idempotency and failure paths, not just the happy path.
