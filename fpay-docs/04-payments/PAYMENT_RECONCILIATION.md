# Payment Reconciliation

## Objective
Prove which farmer obligations were paid, which failed, which remain unknown and which require investigation by comparing F-Pay records with provider evidence.

## Inputs
- F-Pay payment batch and item records.
- Provider transaction references and status queries.
- Provider callbacks.
- Provider statements or settlement reports.
- Bank account evidence where contractually available.

## Match hierarchy
Use stable provider transaction ID first. Other matching fields may include company account, amount, currency, beneficiary reference and transaction date. Do not mark a payment paid based only on matching amount and phone number.

## Outcomes
`MATCHED_SUCCESS`, `MATCHED_FAILED`, `PENDING`, `UNKNOWN`, `UNMATCHED_PROVIDER`, `UNMATCHED_INTERNAL`, `AMOUNT_MISMATCH`, `DUPLICATE`, `MANUAL_REVIEW`.

## Rules
- Preserve source files and import metadata securely.
- Make imports idempotent.
- Record match rule, confidence/reason and reviewer where applicable.
- Never silently discard unmatched rows.
- A manual match requires permission, evidence and a reason.
- Reconciliation must not rewrite original payment submission data.
- Produce totals by batch, provider, currency and status, with explicit variance.

## Daily/period close
Define who reviews exceptions, how old unknown items are escalated and what evidence is required before marking a farmer payment complete.

## Acceptance tests
Test duplicate statement import, missing rows, duplicate provider references, amount mismatch, late callback, reversal after success and statement/callback disagreement.
