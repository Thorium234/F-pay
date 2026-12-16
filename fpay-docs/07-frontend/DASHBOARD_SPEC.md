# Dashboard Specification

## Company dashboard
Potential widgets:
- Active farmers and pending verification.
- Deliveries awaiting verification.
- Current payment period and closure state.
- Payment batches by lifecycle status.
- Reconciliation exceptions requiring action.
- Recent audit/security events visible to the user's role.

## Finance dashboard
- Gross payable, deductions and net payable by period.
- Batch preparation/approval queue.
- Provider submission totals by status.
- Unknown, failed and unmatched transaction queue.
- Exportable reports with permission checks and audit events.

## Farmer portal
- Profile and linked company relationship(s).
- Delivery history where company policy permits.
- Statement by period.
- Payment status and reference.
- Dispute/support history.

## Platform administration
- Company onboarding and subscription state if SaaS billing is in scope.
- Provider integration health at aggregate level.
- Support access with explicit audit trail.
- No unrestricted browsing of tenant financial data by default.

## Rules
Every widget must define its data source, tenant scope, permission, refresh behaviour and empty/error state. Do not display invented metrics or imply real-time freshness when data is delayed.
