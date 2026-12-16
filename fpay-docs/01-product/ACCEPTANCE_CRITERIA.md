# Acceptance Criteria

A feature is complete only when its behaviour is demonstrable, tested and documented.

## General
- [ ] Requirements and edge cases are documented.
- [ ] Authorization is enforced on the server for every operation.
- [ ] Company/tenant scope is enforced in database queries and mutations.
- [ ] Validation errors are clear and stable.
- [ ] Important actions produce audit events.
- [ ] Tests cover success, invalid input, unauthorized access and failure paths.
- [ ] Logs do not expose passwords, tokens, provider credentials or personal data unnecessarily.
- [ ] API and user documentation are updated.

## Farmer management
- [ ] Create, view, update, deactivate and search farmer-company relationships.
- [ ] Duplicate detection does not merge records automatically.
- [ ] Sensitive identity changes require permission and an audit reason.
- [ ] A farmer can see only their own permitted information.

## Delivery and calculation
- [ ] Duplicate source deliveries are rejected or safely idempotent.
- [ ] Delivery corrections preserve original values and actor/reason.
- [ ] Only eligible verified deliveries enter a calculation.
- [ ] Decimal and rounding tests cover boundary values.
- [ ] Re-running a calculation with identical inputs and rule version gives the same result.
- [ ] Calculation snapshots can be reproduced and inspected.

## Payments
- [ ] Batch approval is bound to an immutable version.
- [ ] Idempotency prevents duplicate provider submissions.
- [ ] Timeout produces an unknown/pending-verification state, not an assumed failure.
- [ ] Provider acceptance is not shown as farmer receipt.
- [ ] Reconciliation identifies matched, unmatched, duplicate and amount-mismatched records.
- [ ] Reversal and adjustment preserve history.

## Release gate
No production release until critical security, tenant isolation, financial correctness, backup restore and provider sandbox tests pass.
