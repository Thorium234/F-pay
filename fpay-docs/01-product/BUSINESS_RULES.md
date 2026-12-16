# F-Pay Business Rules

**Status:** Draft baseline. Confirm each rule with pilot agricultural companies before production.

## 1. Purpose
This document defines business rules that must be enforced consistently by the Go backend. Frontend validation is for usability only and is never authoritative.

## 2. Company and farmer relationship
- A farmer may have a global identity and separate company-specific relationships.
- A farmer's membership, grower number, farm details, contract, crop, delivery history and payment eligibility are scoped to a company.
- A company must not see another company's private farmer or operational records.
- Do not merge two farmer identities automatically based only on a matching name or phone number. Use a verified identity-matching and review process.
- A farmer can have different grower numbers at different companies.

## 3. Delivery records
A delivery is eligible for payment only when it has passed the company's configured verification process.
- Record the company, farmer-company relationship, crop, delivery reference, delivery date, quantity, unit, buying point/collection centre and source of the record.
- Preserve the original submitted quantity and any corrected quantity.
- Corrections require a reason, actor, timestamp and audit event.
- A disputed, rejected, cancelled or unverified delivery must not silently enter a payable calculation.
- Prevent duplicate imports using a stable source reference and company scope.

## 4. Payment periods
- Each period belongs to one company and has an explicit start, end, currency and status.
- Define a cutoff rule for late-arriving or corrected deliveries.
- A period must be closed before a final payment batch is calculated.
- Reopening a closed period requires elevated permission, a reason and an audit event.
- Reopening must not silently mutate an already approved or submitted batch. Create a controlled adjustment or replacement process.

## 5. Calculation and deductions
- Use decimal-safe arithmetic or integer minor units. Never use binary floating point for money.
- Store calculation inputs, rule/version identifiers, rates, deductions and resulting amounts as an immutable calculation snapshot.
- Gross amount = eligible quantity × applicable rate, subject to documented rounding rules.
- Net payable = gross amount + approved additions - authorized deductions.
- Each deduction must have a type, amount or formula, effective dates, source and authorization.
- Do not invent or silently apply taxes, levies, advances, transport charges or provider fees. Each must be explicitly configured and legally/business validated.
- Define rounding at each calculation boundary and test it.

## 6. Payment eligibility
A farmer payment item must pass all configured checks before approval:
- Valid company relationship and farmer identifier.
- Eligible, verified delivery/calculation records.
- Positive or explicitly permitted zero/negative adjustment amount.
- Valid beneficiary details for the selected provider.
- No duplicate active payment item for the same obligation.
- No unresolved blocking dispute or compliance hold.

## 7. Approval and segregation of duties
- The person preparing a batch must not approve their own batch where maker-checker is enabled.
- Approval is tied to an immutable batch version or hash.
- Any material change after approval invalidates that approval.
- Record who prepared, reviewed, approved, submitted and reconciled each batch.

## 8. Corrections and adjustments
Never edit a completed financial transaction to make history appear different. Use reversal, adjustment or correction records linked to the original record. Preserve the original event and full reason trail.

## 9. Decisions requiring pilot confirmation
- Crop-specific units and conversion rules.
- Rate source and effective-date policy.
- Whether one farmer can receive multiple payments for one period.
- Deduction categories, caps, priority and dispute rules.
- Treatment of deceased, inactive, suspended or unverified farmers.
- Period cutoff and late delivery policy.
- Company-specific approval thresholds.
