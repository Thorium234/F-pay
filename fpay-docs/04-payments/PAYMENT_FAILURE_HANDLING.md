# Payment Failure and Recovery

## Core rule
A network timeout is not proof that a provider did not execute a payment.

## Suggested transaction states
`CREATED`, `VALIDATING`, `READY`, `SUBMITTED`, `ACCEPTED`, `PENDING`, `UNKNOWN`, `SUCCEEDED`, `FAILED`, `REJECTED`, `REVERSAL_PENDING`, `REVERSED`, `REQUIRES_REVIEW`.

Map provider-specific statuses into these internal states without losing the raw provider status.

## Timeout handling
1. Persist the attempt and idempotency key before submission.
2. Submit once.
3. If response is lost or ambiguous, mark `UNKNOWN`.
4. Query provider status or await authenticated callback.
5. Retry only when the provider contract and evidence establish that retry is safe.
6. Escalate unresolved cases to reconciliation/manual review.

## Retry policy
- Retry transient read operations with bounded backoff.
- Do not blindly retry money movement.
- Reuse the same idempotency key only where the provider explicitly supports that semantic.
- Record every attempt and response category.

## Partial batch outcomes
Track each beneficiary item independently. Derive batch status from item statuses; never assume all items succeeded because the API request was accepted.

## Reversals and corrections
A reversal is a new linked event, not deletion of the original success. Record provider reference, amount, reason, actor and outcome.

## Support
Provide an exception queue for unknown, aged pending, mismatched and failed transactions with clear ownership and escalation deadlines.
