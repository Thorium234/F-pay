# Testing Strategy

## Test layers
1. Unit tests for business rules, calculations and state transitions.
2. Repository/integration tests against PostgreSQL.
3. API tests for validation, authentication, authorization and tenant isolation.
4. Provider adapter contract tests using official sandbox fixtures.
5. Callback tests for authentication, replay and duplicate delivery.
6. End-to-end tests for delivery-to-reconciliation workflows.
7. Load tests for realistic batch sizes and concurrent users.
8. Security tests and dependency/secret scanning.

## Financial invariants
- No duplicate external payment caused by retries.
- Approved batch version cannot change silently.
- A successful payment cannot be inferred from submission acceptance alone.
- Totals equal the sum of their immutable items under documented rounding rules.
- Reversals and adjustments preserve original evidence.

## Tenant isolation
Create at least two companies and assert that users, IDs, exports, search, background jobs and callbacks cannot cross boundaries.

## Test data
Use synthetic farmer identities and provider credentials. Never copy production personal or financial data into development environments without approved safeguards.

## CI gates
Run formatting, linting, unit tests, integration tests and migration checks. Fail builds on test failures. Document any intentionally skipped tests and owners.
