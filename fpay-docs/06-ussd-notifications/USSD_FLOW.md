# USSD Interaction Flows

## Main menu
1. Payment status
2. Recent statement
3. Dispute/support
4. Language
0. Exit

This is a draft menu. Confirm menu length, language and aggregator constraints before implementation.

## Payment status
1. Authenticate farmer.
2. Resolve the farmer's company relationship using verified identifiers and user selection only if multiple relationships are supported.
3. Fetch only the latest permitted payment status.
4. Display a concise status and reference.
5. Avoid claiming success until the payment is confirmed by provider evidence and reconciliation rules.

## Statement summary
Display period, gross amount, authorized deductions, net amount and status only when the farmer is authenticated and the data is available. Paginate or limit recent records.

## Dispute/support
Allow viewing an existing reference or creating a basic support request. Do not attempt complex evidence uploads over USSD.

## Failure cases
Define messages for invalid input, session expiry, no linked farmer account, multiple company relationships, temporary service outage and rate limiting. Messages must not reveal whether another person's phone/account exists.

## Test scenarios
Interrupted session, repeated callback, expired session, wrong PIN, shared phone, multiple company relationships, stale payment status and aggregator timeout.
