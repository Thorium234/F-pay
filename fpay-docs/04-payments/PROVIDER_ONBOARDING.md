# Company Payment Provider Onboarding

## Workflow
1. Company admin selects an available provider integration.
2. F-Pay displays the exact supported product and required configuration fields.
3. Company enters credentials or completes the provider's authorization flow.
4. Backend validates configuration and stores secrets encrypted.
5. Connection test is performed where the provider supports it.
6. Company ownership/authority and production enablement are verified.
7. Capabilities are recorded for that exact account/product.
8. Company admin configures an explicit payment route.
9. A controlled test payout is completed before production use, where permitted.
10. Connection activation and every later configuration change are audited.

## Connection states
`NOT_CONFIGURED`, `PENDING_CONFIGURATION`, `PENDING_VERIFICATION`, `ACTIVE`, `INACTIVE`, `SUSPENDED`, `ERROR`, `EXPIRED`.

Define allowed transitions and the actor allowed to trigger each transition.

## Provider record
Capture provider, product, company, display name, account identifier masked for display, environment, capabilities, status, credential version, last successful test and last error category. Do not store secrets in readable form.

## Operational checks
- Credential expiry and rotation.
- Provider account suspension.
- Rate limits and transaction limits.
- Provider maintenance windows.
- Callback endpoint registration.
- Fee and settlement terms.
- Support escalation contact.

## Important
Do not label an integration as supported merely because a provider name appears in a dropdown. A production-ready integration requires official documentation, a contract/authorization path, tested adapter, reconciliation evidence and operational support.
