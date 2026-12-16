# Audit Logging Specification

## Events to record
Record security, configuration, identity, operational and financial events. Examples:
- User login success/failure, logout and account lock.
- User role or permission changes.
- Farmer identity or beneficiary detail changes.
- Delivery creation, verification, correction, rejection and dispute resolution.
- Rate/deduction rule changes.
- Period closure/reopening.
- Calculation creation and recalculation.
- Payment batch creation, modification, approval and submission.
- Provider connection changes and credential rotation.
- Payment status changes, reconciliation, reversal and adjustment.
- Data exports and privileged support access.

## Event fields
At minimum: event ID, timestamp (UTC), actor ID/type, company ID when applicable, action, resource type, resource ID, outcome, reason, request/correlation ID, source channel and carefully redacted before/after values.

## Integrity
- Application users must not update or delete audit history through ordinary APIs.
- Use append-only application behaviour and restrictive database permissions.
- Consider tamper-evident chaining or external archival for high-assurance deployments.
- Audit events must be written transactionally with the business action where feasible, or through a reliable transactional outbox.

## Example
`finance.user.updated farmer_payment_instruction` should record the field changed, masked old/new values where safe, actor, timestamp and reason. Do not store full bank credentials in audit payloads.

## Retention
Set retention by data category and legal/business requirement. Restrict audit access and log access to the audit trail itself.
