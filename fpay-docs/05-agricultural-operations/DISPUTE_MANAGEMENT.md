# Dispute Management

## Dispute categories
Examples: farmer identity mismatch, delivery quantity/quality dispute, missing delivery, rate disagreement, deduction challenge, beneficiary detail issue and payment not received.

## Lifecycle
`OPEN` -> `UNDER_REVIEW` -> `AWAITING_EVIDENCE` -> `RESOLVED` or `REJECTED` -> `CLOSED`.

## Requirements
- Assign a unique dispute reference.
- Link the dispute to the farmer relationship and relevant delivery/calculation/payment item.
- Capture category, description, evidence, owner, timestamps and status history.
- Restrict evidence access by company and role.
- Record decision, reason, reviewer and corrective action.
- Escalate overdue cases.

## Financial impact
Define whether a dispute blocks only one delivery, one farmer's payment item or an entire batch. Default to the narrowest safe hold. A dispute resolution must create controlled correction/adjustment records; do not overwrite historical financial data.
