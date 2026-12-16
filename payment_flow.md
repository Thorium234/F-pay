# PAYMENT_FLOW.md

# F-Pay Payment Workflow and Provider Integration Specification

**Product:** F-Pay  
**Document:** PAYMENT_FLOW.md  
**Status:** Proposed engineering specification  
**Backend:** Go  
**Database:** PostgreSQL  
**Frontend:** Next.js + TypeScript  
**Architecture:** Modular monolith  
**Initial currency:** KES  
**Initial market:** Kenya

---

# 1. Purpose

This document defines the complete payment lifecycle in F-Pay, from agricultural delivery recording to farmer payment confirmation and bank reconciliation.

It also defines how agricultural companies can configure, connect, manage, and use their own payment providers.

F-Pay must support multiple payment providers without being locked into a single bank, mobile money service, or payment integration.

Examples of providers that companies may want to use include:

- Safaricom and supported M-Pesa services.
- Tuma.
- Commercial banks.
- Other mobile money providers.
- Approved payment service providers.
- Future payment providers supported by F-Pay.

Provider availability must depend on an actual supported integration, valid provider agreements, credentials, and technical compatibility. A provider name appearing in the interface does not mean its API is already integrated.

# 2. Core payment principles

The following rules are mandatory.

1. Each company controls which payment providers it connects.
2. Companies can configure more than one provider.
3. Companies can assign different providers to different payment methods or payment workflows.
4. F-Pay does not hold farmer funds.
5. Payments are initiated from the company's authorized bank or payment provider account.
6. Payment calculation and payment execution are separate processes.
7. A payment period reaching maturity does not automatically authorize transfers.
8. Every payment batch must pass validation and approval.
9. Every farmer payment must have an independently trackable transaction status.
10. A timeout must never cause an automatic duplicate payment.
11. Provider responses must be verified before reporting successful payment.
12. Partial payment batch success must be supported.
13. All payment operations must be auditable.
14. Provider credentials must be encrypted and protected.
15. Companies must not access another company's providers, credentials, transactions, or payment records.
16. The same payment workflow must work with different providers.
17. Provider-specific logic must not be scattered throughout the payment calculation engine.

---

# 3. High-level payment architecture

F-Pay uses a provider-independent payment engine.

```mermaid
flowchart TD
    A[Verified Agricultural Deliveries] --> B[Payment Calculation Engine]
    B --> C[Farmer Payment Calculations]
    C --> D[Payment Batch Preparation]
    D --> E[Batch Validation]
    E --> F[Finance Approval]
    F --> G[Payment Orchestrator]
    G --> H[Company Provider Configuration]
    H --> I{Selected Provider}
    I --> J[Bank Integration]
    I --> K[Safaricom Integration]
    I --> L[Tuma Integration]
    I --> M[Other Supported Providers]
    J --> N[Provider Response]
    K --> N
    L --> N
    M --> N
    N --> O[Transaction Status Verification]
    O --> P[Reconciliation]
    P --> Q[Farmer Payment History]
    P --> R[Notifications]
```

The payment engine calculates what each farmer should receive.

The payment orchestrator determines how the approved payment should be executed.

The provider adapter communicates with the selected external provider.

The reconciliation module determines whether the actual provider transaction agrees with F-Pay's records.

These responsibilities must remain separate.

---

# 4. Company-managed payment providers

## 4.1 Requirement

Every company must be able to manage its own payment providers.

Example:

Company A connects:

- Bank A.
- Safaricom M-Pesa.

Company B connects:

- Bank B.
- Tuma.
- Safaricom M-Pesa.


## 4.2 Provider management interface
**Settings → Payment Providers**

The page should display:

- Available provider integrations.
- Connected providers.
- Provider type.
- Connection status.
- Supported payment methods.
- Account or merchant reference.
- Last successful connection test.
- Last transaction status.

The company dashboard should contain:

- Configuration actions.
Company C connects:

A company must not see another company's provider credentials or transaction information.
- Enable and disable controls.

- Bank C only.


Suggested provider statuses:

- `NOT_CONFIGURED`
- `PENDING_CONFIGURATION`
- `PENDING_VERIFICATION`
- `ACTIVE`
- `INACTIVE`
- `SUSPENDED`
- `ERROR`
- `EXPIRED`

The interface must never display full secret credentials.

## 4.3 Provider categories

F-Pay should support a provider catalog with categories.

| Category | Examples | Purpose |
|---|---|---|
| Bank | Participating commercial banks | Direct bank transfers |
| Mobile money | Safaricom M-Pesa | Mobile wallet payments |
| Payment service provider | Tuma and other supported services | Payment aggregation or disbursement |
| Future provider | New approved integrations | Extensibility |


The provider category describes the integration type. It does not guarantee that every provider supports every operation.


---

# 5. Provider catalog and company configurations


Separate the global provider catalog from each company's provider configuration.


## 5.1 Global provider catalog

Recommended table: `payment_providers`

Stores providers supported by F-Pay.

Suggested fields:

| Field | Description |
|---|---|
| id | UUID |
| code | Unique provider identifier |
| name | Provider display name |
| category | BANK, MOBILE_MONEY, PAYMENT_SERVICE |
| description | Provider description |
| integration_type | API, FILE, MANUAL |
| supported_capabilities | Supported operations |
| is_available | Whether the integration is available |
| documentation_url | Official integration documentation |
| created_at | Creation timestamp |
| updated_at | Update timestamp |

Example provider codes:

```text
SAFARICOM_MPESA
TUMA
BANK_PROVIDER_A
BANK_PROVIDER_B
```

Use actual provider identifiers and integration capabilities after verifying the provider's documentation.

Do not hardcode provider names throughout the payment engine.

## 5.2 Company provider configuration

Recommended table: `company_payment_providers`.

Stores the provider connections configured by individual companies.

Suggested fields:

| Field | Description |
|---|---|
| id | UUID |
| company_id | Owning company |
| payment_provider_id | Provider catalog reference |
| display_name | Company-specific connection name |
| account_reference | Merchant, business, or account reference |
| credentials_encrypted | Encrypted credentials |
| configuration_encrypted | Protected provider settings |
| environment | SANDBOX or PRODUCTION |
| status | Connection status |
| verified_at | Last successful verification |
| last_tested_at | Last connection test |
| created_by | User who configured it |
| created_at | Creation timestamp |
| updated_at | Update timestamp |

A company may have multiple configurations for the same provider where the provider and business arrangement allow it.

Example:

```text
Company: Western Sugar Company

Connected providers:
    1. Safaricom M-Pesa
       Account: Company Collection Account
       Environment: PRODUCTION
       Status: ACTIVE

    2. Bank Provider A
       Account: Main Disbursement Account
       Environment: PRODUCTION
       Status: ACTIVE

    3. Tuma
       Account: Secondary Payment Account
       Environment: SANDBOX
       Status: PENDING_VERIFICATION
```

Do not assume one provider configuration equals one bank account. Some providers support multiple accounts or products under one merchant integration.

## 5.3 Provider credentials

Credentials must:

- Be encrypted before database storage.
- Use encryption keys stored outside the database.
- Never appear in ordinary API responses.
- Never appear in application logs.
- Support rotation.
- Support revocation.
- Be accessible only to the integration service that needs them.
- Be separated by company and environment.

Prefer a managed secret store when available.

Do not store credentials in ordinary company settings JSON.

## 5.4 Provider capability records

Recommended table: `payment_provider_capabilities`.

This describes what a provider integration can actually do.

Possible capabilities:

```text
PAYOUT
ACCOUNT_VALIDATION
TRANSACTION_STATUS_QUERY
TRANSACTION_REVERSAL
BALANCE_QUERY
STATEMENT_DOWNLOAD
WEBHOOK_CALLBACK
BULK_PAYOUT
```

Not every provider supports every capability.

The backend must check capability support before exposing an operation.

For example, a provider that supports only payment collection must not be selected for farmer disbursement.

---

# 6. Payment routing

Companies must be able to choose which configured provider handles a particular payment workflow.

## 6.1 Payment routing configuration

Recommended table: `company_payment_routes`.

Suggested fields:

| Field | Description |
|---|---|
| id | UUID |
| company_id | Owning company |
| company_payment_provider_id | Selected provider connection |
| payment_method | BANK_TRANSFER, MOBILE_MONEY |
| payment_purpose | FARMER_PAYOUT, REFUND, OTHER |
| priority | Provider priority |
| is_default | Default route |
| status | ACTIVE or INACTIVE |
| created_at | Creation timestamp |
| updated_at | Update timestamp |

Example routing:

| Payment purpose | Method | Provider |
|---|---|---|
| Farmer payment | Bank transfer | Bank A |
| Farmer payment | Mobile money | Safaricom |
| Secondary payment | Payment service | Tuma |

A company may define different routes for different payment methods.

## 6.2 Provider selection

Provider selection must follow explicit company configuration.

The system must not randomly choose a provider.

Selection sequence:

1. Determine the payment method.
2. Identify the company's active payment route.
3. Verify the provider connection is active.
4. Verify the provider supports the required capability.
5. Verify the provider environment.
6. Verify applicable transaction limits.
7. Validate beneficiary requirements.
8. Initiate the transaction.

If the selected provider is unavailable, the transaction should enter a controlled failure or review state.

Do not silently switch to another provider after a transfer may already have been submitted.

A fallback provider is safe only when the original transaction is confirmed not to have been executed.

---

# 7. Complete farmer payment lifecycle

The payment lifecycle has the following stages:

1. Delivery recording.
2. Delivery verification.
3. Payment period closure.
4. Payment calculation.
5. Calculation review.
6. Payment batch creation.
7. Batch validation.
8. Batch submission.
9. Finance approval.
10. Provider selection.
11. Disbursement preparation.
12. Provider submission.
13. Provider status verification.
14. Reconciliation.
15. Farmer notification.
16. Payment history update.

Each stage must have explicit state transitions.

---

# 8. Stage 1: Delivery recording

A farmer delivers agricultural produce to a company collection point.

Example:

```text
Farmer: John Kamau
Company: Western Sugar Company
Crop: Sugarcane
Collection Center: Center A
Gross Weight: 1,250.500 KG
Rejected Weight: 20.000 KG
Net Weight: 1,230.500 KG
```

F-Pay records the delivery.

The delivery must contain:

- Company.
- Company farmer relationship.
- Crop.
- Collection location.
- Delivery reference.
- Delivery date.
- Gross quantity.
- Rejected quantity.
- Net quantity.
- Recording officer.
- Verification status.

Delivery statuses:

```text
DRAFT
SUBMITTED
VERIFIED
REJECTED
CANCELLED
```

Only eligible verified deliveries may enter ordinary payment calculations.

---

# 9. Stage 2: Payment period closure

The company defines a payment period.

Example:

```text
Payment period: January 2027
Start: 2027-01-01
End: 2027-01-31
Expected payment date: 2027-02-10
```

When the period ends, the system may notify finance officers that the period is ready for closure.

The company must explicitly close the period.

Closing a period:

- Stops ordinary delivery additions.
- Locks the eligible delivery population.
- Identifies outstanding corrections.
- Allows payment calculations to begin.

Closing a period does not initiate payment.

---

# 10. Stage 3: Payment calculation

The payment calculation engine determines farmer earnings.

Example:

```text
Farmer: John Kamau

Net quantity: 1,230.500 KG
Rate: KES 45,000 per tonne

Gross earnings:
1.2305 tonnes × KES 45,000
= KES 55,372.50

Authorized deductions:
Fertilizer advance: KES 5,000.00
Transport deduction: KES 1,000.00

Total deductions:
KES 6,000.00

Net payment:
KES 49,372.50
```

The actual quantity conversion and rounding rules must be configurable and documented for each agricultural pricing model.

The calculation engine must:

- Use verified deliveries.
- Use the correct approved rate version.
- Apply valid deductions.
- Apply documented rounding rules.
- Record all calculation components.
- Preserve the calculation snapshot.
- Produce a farmer payment summary.

The calculation must not communicate with banks or mobile money providers.

---

# 11. Stage 4: Payment review

Finance officers review calculated farmer payments.

The review screen should display:

- Farmer number.
- Farmer name.
- Total deliveries.
- Total quantity.
- Gross earnings.
- Deductions.
- Net payment.
- Payment destination.
- Warnings.
- Calculation status.

Possible statuses:

```text
CALCULATED
UNDER_REVIEW
APPROVED
REJECTED
REQUIRES_CORRECTION
```

Any correction to delivery data or deductions must trigger an appropriate recalculation.

Approved historical calculations must not be silently overwritten.

---

# 12. Stage 5: Payment batch creation

Finance creates a payment batch from eligible calculations.

Example:

```text
Company: Western Sugar Company
Payment period: January 2027

Beneficiaries: 1,500
Total amount: KES 25,000,000.00

Selected payment method: BANK_TRANSFER
Selected provider: Bank Provider A
```

The batch must contain:

- Payment period.
- Beneficiaries.
- Amounts.
- Currency.
- Destination snapshots.
- Provider routing choice or intended payment method.
- Batch creator.
- Batch number.

The batch must have a unique reference.

Do not allow the same calculation to be included in multiple active payment batches.

---

# 13. Stage 6: Batch validation

Before approval, F-Pay validates the entire batch.

Validation includes:

## Farmer validation

- Farmer relationship is active.
- Beneficiary details are available.
- Beneficiary payment destination is verified.
- Farmer is eligible for payment.

## Financial validation

- Net payment is valid.
- Currency is supported.
- No duplicate payment item exists.
- Batch total equals the sum of its items.
- Deductions reconcile.
- Calculations belong to the selected period.

## Provider validation

- Selected provider is active.
- Provider supports the required payment operation.
- Provider credentials are valid.
- Provider account is configured.
- Payment method is supported.
- Transaction limits are respected.
- Beneficiary details meet provider requirements.

Validation results:

```text
VALID
VALID_WITH_WARNINGS
INVALID
```

A batch with blocking errors cannot be approved.

A warning must not be silently ignored where it represents a financial or security risk.

---

# 14. Stage 7: Payment approval

The payment batch must be approved before disbursement.

The preparer and approver must be different users where maker-checker controls are required.

Approval must capture:

- Batch ID.
- Approver.
- Approval timestamp.
- Approved amount.
- Beneficiary count.
- Provider or payment method selection.
- Batch snapshot or version.
- Approval comments.

If the batch changes materially after approval, its approval must be invalidated.

The system must require a new approval.

Approval does not itself mean that money has been transferred.

---

# 15. Stage 8: Provider selection and execution

After approval, F-Pay creates disbursement instructions.

The payment orchestrator uses the company's provider routing configuration.

Example:

```text
Approved batch
      |
      v
Payment method
      |
      v
Company payment route
      |
      v
Configured provider
      |
      v
Provider adapter
      |
      v
External provider API
```

The orchestrator must not contain provider-specific HTTP request logic.

It calls a common provider interface.

## 15.1 Go provider interface

Proposed conceptual interface:

```go
type PaymentProvider interface {
    Name() string

    Capabilities() []Capability

    ValidateConfiguration(
        ctx context.Context,
        config ProviderConfig,
    ) error

    TestConnection(
        ctx context.Context,
        config ProviderConfig,
    ) error

    ValidateBeneficiary(
        ctx context.Context,
        beneficiary Beneficiary,
    ) error

    SubmitPayout(
        ctx context.Context,
        request PayoutRequest,
    ) (PayoutResult, error)

    GetTransactionStatus(
        ctx context.Context,
        reference string,
    ) (TransactionStatus, error)

    VerifyCallback(
        ctx context.Context,
        request CallbackRequest,
    ) error
}
```

Optional operations such as reversal, statement retrieval, and account validation should be exposed through explicit optional capability interfaces.

Do not force every provider to implement operations it does not support.

The interface is a design proposal. Adapt it to actual provider behavior and the existing Go codebase.

## 15.2 Provider adapters

Suggested structure:

```text
backend/
└── internal/
    └── integrations/
        └── payments/
            ├── provider.go
            ├── registry.go
            ├── orchestrator.go
            ├── types.go
            ├── errors.go
            ├── adapters/
            │   ├── safaricom/
            │   ├── tuma/
            │   ├── banks/
            │   └── other/
            └── tests/
```

Each adapter is responsible for:

- Provider authentication.
- Request formatting.
- Provider-specific validation.
- Provider response parsing.
- Callback verification.
- Provider-specific error mapping.
- Status lookup.
- Provider-specific rate limits and timeouts.

The common payment engine must not need to know the internal request format of Safaricom, Tuma, or a bank.

---

# 16. Provider onboarding workflow

A company must be able to add a supported provider through its dashboard.

## Step 1: Choose provider

Example:

```text
Add Payment Provider

Available integrations:

Safaricom M-Pesa
Tuma
Bank Provider A
Bank Provider B
```

Only integrations actually implemented and available in the F-Pay deployment should be selectable.

## Step 2: Enter provider configuration

Depending on the provider, the company may need to supply:

- Business or merchant number.
- Account reference.
- API key.
- API secret.
- Client ID.
- Client secret.
- Signing credentials.
- Bank account identifier.
- Callback URL registration details.
- Environment selection.

The actual fields must be defined by the provider adapter.

Never display a generic credential form that accepts arbitrary fields without validation.

## Step 3: Validate credentials

F-Pay tests the connection using the provider's supported authentication and validation methods.

A failed test must not activate the connection.

## Step 4: Verify account ownership and permissions

Where the provider supports it, confirm that the configured account belongs to the company or that the company has the necessary authority to use it.

The required evidence depends on the provider and its contractual requirements.

## Step 5: Activate provider

After successful verification and authorized configuration:

```text
Provider status: ACTIVE
```

## Step 6: Configure routing

The company selects which payment methods and workflows use the provider.

A provider must not automatically become the default payment channel just because it was added.

---

# 17. Provider-specific considerations

## 17.1 Safaricom M-Pesa

F-Pay should support Safaricom integrations where the company has the appropriate business arrangement and API access.

Potential operations depend on the actual M-Pesa product and API permissions.

Examples may include:

- Business-to-customer disbursement.
- Transaction status checking.
- Callback handling.
- Account or transaction reconciliation.

Do not assume that every M-Pesa product supports farmer payouts.

The selected product must be verified against official Safaricom documentation and the company's approved account setup.

## 17.2 Tuma

Tuma should be treated as an independent provider adapter.

Before implementing its adapter, verify:

- Official API documentation.
- Whether it supports business disbursements.
- Authentication mechanism.
- Supported payment destinations.
- Transaction status API.
- Callback or webhook support.
- Transaction limits and fees.
- Sandbox availability.
- Reconciliation options.
- Commercial onboarding requirements.

Do not invent Tuma endpoints or assume its capabilities.

If Tuma supports only some payment operations, expose only those capabilities in F-Pay.

## 17.3 Banks

Each bank may have different:

- Authentication requirements.
- Corporate account onboarding.
- Bulk payment formats.
- API capabilities.
- Transaction references.
- Callback mechanisms.
- Statement formats.
- Transaction limits.

Do not assume every bank provides the same API.

Implement each bank through a separate adapter or a verified shared banking integration standard.

Where a bank only supports file-based payments, F-Pay may provide a controlled export and reconciliation workflow rather than pretending a direct API integration exists.

---

# 18. Stage 9: Disbursement preparation

After approval, the system creates one disbursement record for each farmer payment item.

Before external submission:

1. Confirm the batch remains approved.
2. Confirm the provider is active.
3. Confirm the selected route remains valid.
4. Confirm the beneficiary snapshot.
5. Confirm the payment amount and currency.
6. Generate a stable idempotency key.
7. Persist the disbursement intent.
8. Record the initiating user and timestamp.

The provider request must be based on the approved batch snapshot.

Changing the farmer's current bank account must not change an existing approved payment instruction.

---

# 19. Stage 10: Provider submission

The payment orchestrator submits the payment to the selected provider.

Example:

```text
Payment batch: BATCH-2027-001
Farmer: FARM-001
Amount: KES 49,372.50
Provider: Bank Provider A
Status: SUBMITTED
```

The system must persist the request before attempting external submission.

External calls must not run inside long-running database transactions.

## 19.1 Idempotency

Every submission must have a stable idempotency key.

Example:

```text
FPAY-COMPANY-BATCH-ITEM-UUID
```

The exact format may differ, but it must remain stable for the same logical payment operation.

The provider adapter must use the provider's own idempotency mechanism where available.

If a provider does not support idempotency, F-Pay must implement stricter submission and status-check controls.

Do not generate a new idempotency key simply because a request timed out.

---

# 20. Stage 11: Transaction status verification

An external provider may return several types of responses.

F-Pay must distinguish between:

- Request accepted.
- Transaction processing.
- Transaction completed.
- Transaction failed.
- Transaction rejected.
- Transaction status unknown.

Suggested disbursement statuses:

```text
PENDING
SUBMITTED
PROCESSING
COMPLETED
FAILED
REJECTED
UNKNOWN
RECONCILIATION_REQUIRED
REVERSED
```

A provider accepting a request is not proof of successful payment.

The system should verify transaction status using:

- Authenticated provider callbacks.
- Provider transaction-status queries.
- Bank statements.
- Reconciliation records.

Use multiple sources where necessary.

## 20.1 Unknown transaction handling

This is a critical failure scenario.

Example:

1. F-Pay submits a farmer payment.
2. The provider processes the request.
3. The network connection times out.
4. F-Pay does not receive the response.

F-Pay cannot assume that the payment failed.

The status must become:

```text
UNKNOWN
```

The system must:

1. Preserve the original provider reference and idempotency key.
2. Query the provider where supported.
3. Check authenticated callbacks.
4. Check reconciliation records.
5. Resolve the actual outcome.
6. Retry only when safe.

Never blindly resubmit an unknown payment.

---

# 21. Stage 12: Partial batch success

A payment batch may contain many farmers.

Example:

```text
Total beneficiaries: 1,000
Completed: 940
Failed: 30
Processing: 20
Unknown: 10
```

The batch must not be marked fully completed.

Suggested batch statuses:

```text
DRAFT
PENDING_APPROVAL
APPROVED
REJECTED
PROCESSING
PARTIALLY_COMPLETED
COMPLETED
FAILED
RECONCILIATION_REQUIRED
CANCELLED
```

Each beneficiary payment must maintain its own transaction status.

The batch status must be derived from its individual payment items and their latest verified states.

Do not use a single batch-level success flag as proof that every farmer was paid.

---

# 22. Stage 13: Reconciliation

Reconciliation compares F-Pay disbursement records with provider transaction records.

It must support:

- API-based reconciliation.
- Provider callbacks.
- Bank statement imports.
- Controlled manual reconciliation.

Reconciliation must identify:

- Successful payments.
- Failed payments.
- Unmatched transactions.
- Duplicate transactions.
- Amount mismatches.
- Reversed payments.
- Transactions with unknown status.

Example:

```text
Batch: BATCH-2027-001

F-Pay submitted: KES 25,000,000
Provider completed: KES 24,500,000
Provider failed: KES 300,000
Unresolved: KES 200,000

Reconciliation status: REQUIRES_REVIEW
```

Do not treat missing provider records as proof of failure or success.

Unresolved differences must be assigned to an authorized finance officer.

---

# 23. Stage 14: Farmer notification

Notifications must reflect verified transaction states.

Examples:

| Event | Notification |
|---|---|
| Payment calculation completed | Payment is being reviewed |
| Payment batch approved | Your payment has been approved |
| Provider accepted payment request | Your payment is being processed |
| Provider confirms completion | Your payment has been completed |
| Provider confirms failure | Your payment could not be completed |
| Transaction reversed | Your payment was reversed |

Do not send a payment-success message when the provider has only accepted a transaction request.

Notifications may use:

- SMS.
- USSD-accessible status.
- Email.
- In-app notifications.

The company should be able to configure supported notification providers separately from payment providers.

---

# 24. Provider failure and fallback strategy

Provider failures must be handled carefully.

Possible failures:

- Invalid credentials.
- Provider unavailable.
- Network timeout.
- Insufficient company account balance.
- Invalid beneficiary details.
- Transaction limit exceeded.
- Provider rejection.
- Duplicate transaction.
- Callback verification failure.

## 24.1 Safe fallback

A company may configure a secondary provider.

Example:

```text
Primary provider: Bank A
Secondary provider: Bank B
```

However, automatic fallback must only happen when F-Pay has established that the primary provider did not execute the transaction.

Safe examples:

- Primary provider rejects the request before creating a transaction.
- Authentication fails before submission.
- Provider confirms that the request was not accepted.

Unsafe examples:

- Network timeout after submission.
- Missing callback.
- Unknown transaction status.
- Provider response received but not yet verified.

In unsafe cases, stop automatic fallback and initiate status resolution.

Never pay the same farmer through two providers because the first provider responded slowly.

---

# 25. Provider transaction fees

Provider fees must be handled explicitly.

Some providers may charge:

- Fixed transaction fees.
- Percentage-based fees.
- Tiered fees.
- Company-level charges.
- Beneficiary-level charges.

F-Pay should record provider fees separately from farmer payment amounts.

Recommended table:

`provider_transaction_fees`

| Field | Description |
|---|---|
| id | UUID |
| company_id | Company |
| disbursement_id | Related disbursement |
| provider_configuration_id | Provider connection |
| fee_amount_minor | Fee amount |
| currency | Currency |
| fee_type | FIXED, PERCENTAGE, OTHER |
| charged_to | COMPANY or BENEFICIARY |
| provider_reference | Provider fee reference |
| created_at | Timestamp |

Rules:

- Do not silently deduct provider fees from farmer earnings.
- The company must explicitly define who bears the fee.
- Farmer deductions must be visible and authorized.
- Provider fee reports must reconcile with provider statements.

---

# 26. Payment provider APIs

The company dashboard should provide provider management endpoints.

## Provider catalog

```http
GET /api/v1/payment-providers
```

Returns providers available in the deployment.

## Company provider connections

```http
GET /api/v1/company/payment-providers
POST /api/v1/company/payment-providers
GET /api/v1/company/payment-providers/{id}
PATCH /api/v1/company/payment-providers/{id}
POST /api/v1/company/payment-providers/{id}/test
POST /api/v1/company/payment-providers/{id}/verify
POST /api/v1/company/payment-providers/{id}/activate
POST /api/v1/company/payment-providers/{id}/deactivate
```

## Provider routing

```http
GET /api/v1/company/payment-routes
POST /api/v1/company/payment-routes
PATCH /api/v1/company/payment-routes/{id}
POST /api/v1/company/payment-routes/{id}/activate
POST /api/v1/company/payment-routes/{id}/deactivate
```

## Provider capabilities

```http
GET /api/v1/company/payment-providers/{id}/capabilities
```

## Provider transactions

```http
GET /api/v1/company/payment-providers/{id}/transactions
```

All company endpoints must enforce tenant isolation.

Provider secrets must never be returned by GET or PATCH responses.

Credential updates should use a dedicated secure operation and must not return previously stored secrets.

---

# 27. Database additions

Extend `DATABASE_SCHEMA.md` with the following entities if they do not already exist.

## 27.1 `payment_providers`

Global provider catalog.

## 27.2 `company_payment_providers`

Company-specific provider configurations.

## 27.3 `payment_provider_capabilities`

Supported operations for each provider integration.

## 27.4 `company_payment_routes`

Company-defined payment routing rules.

## 27.5 `provider_transaction_fees`

Provider transaction charges.

## 27.6 `provider_configuration_events`

Records provider configuration changes.

Suggested fields:

- id
- company_id
- company_payment_provider_id
- event_type
- previous_status
- new_status
- changed_by
- description
- created_at

Provider configuration events must not include plaintext credentials.

## 27.7 `provider_callback_events`

Stores verified and processed provider callback events.

Suggested fields:

- id
- company_id
- company_payment_provider_id
- provider_event_id
- event_type
- signature_verified
- processing_status
- received_at
- processed_at
- sanitized_payload

Use a unique constraint on provider event identifiers where the provider guarantees their uniqueness.

Callback processing must be idempotent.

---

# 28. Payment security

Financial integrations require stronger controls than ordinary CRUD endpoints.

## 28.1 Provider access

- Encrypt credentials.
- Restrict access to integration services.
- Support credential rotation.
- Use separate sandbox and production credentials.
- Restrict provider management permissions.
- Audit provider configuration changes.

## 28.2 Payment execution

- Require explicit payment batch approval.
- Require appropriate disbursement permissions.
- Enforce maker-checker rules.
- Validate payment amounts.
- Enforce idempotency.
- Record provider responses.
- Verify callbacks.
- Protect against replay attacks.
- Restrict retries.
- Maintain complete transaction history.

## 28.3 Financial data

- Never log complete bank account numbers.
- Never log API secrets.
- Never expose full provider credentials.
- Avoid including sensitive farmer information in provider callback payloads.
- Protect financial reports with tenant-scoped authorization.

## 28.4 Operational safeguards

The system must provide:

- Provider connection monitoring.
- Failed transaction alerts.
- Unresolved transaction alerts.
- Reconciliation discrepancy reports.
- Provider outage visibility.
- Audit trails for manual intervention.

---

# 29. Payment state transition rules

State transitions must be explicitly validated.

Example disbursement transitions:

```text
PENDING
   |
   v
SUBMITTED
   |
   v
PROCESSING
   |
   +------> COMPLETED
   |
   +------> FAILED
   |
   +------> REJECTED
   |
   +------> UNKNOWN
                 |
                 v
       RECONCILIATION_REQUIRED
                 |
          +------+------+
          |             |
          v             v
      COMPLETED       FAILED
```

A completed payment may later be reversed by the provider.

Represent this through an explicit reversal event and the appropriate transaction state.

Do not erase the original successful payment.

Every state transition must record:

- Previous state.
- New state.
- Event source.
- Provider reference.
- Timestamp.
- User or system actor.
- Reason.

---

# 30. Required provider integration tests

Every provider adapter must pass a common integration test suite.

## Configuration tests

- Valid credentials are accepted.
- Invalid credentials are rejected.
- Missing configuration is rejected.
- Sandbox and production settings are separated.
- Credentials are not exposed in responses or logs.

## Payment tests

- Valid payout submission.
- Invalid beneficiary rejection.
- Invalid amount rejection.
- Duplicate idempotency request.
- Provider timeout.
- Provider rejection.
- Provider acceptance.
- Successful transaction status query.
- Failed transaction status query.
- Unknown transaction status.

## Callback tests

- Valid signature.
- Invalid signature.
- Duplicate callback.
- Replayed callback.
- Unknown provider reference.
- Callback arriving before the original HTTP response.
- Callback arriving after a transaction is already completed.

## Reconciliation tests

- Matched transaction.
- Missing transaction.
- Duplicate transaction.
- Amount mismatch.
- Reversed payment.
- Delayed provider statement.

No provider should be marked production-ready until it passes the required tests for its declared capabilities.

---

# 31. Implementation phases

## Phase 1: Provider-independent payment engine

Implement:

- Payment batch workflow.
- Approval.
- Disbursement records.
- Transaction state management.
- Idempotency.
- Audit events.

Do not begin by integrating multiple providers simultaneously.

## Phase 2: Provider registry and company configuration

Implement:

- Global provider catalog.
- Company provider connections.
- Credential encryption.
- Provider capability registry.
- Connection testing.
- Provider activation and deactivation.

## Phase 3: First real provider integration

Select one provider with verified documentation, access, and a workable test environment.

Implement:

- Authentication.
- Beneficiary validation where supported.
- Payment submission.
- Status checking.
- Callback verification.
- Error handling.
- Reconciliation.

## Phase 4: Additional provider integrations

Add further adapters independently.

Examples:

- Safaricom.
- Tuma.
- Participating banks.

Do not implement a provider based on its name alone.

## Phase 5: Payment routing

Implement:

- Company payment routes.
- Default provider selection.
- Payment method selection.
- Capability validation.
- Safe failure handling.

## Phase 6: Reconciliation and operations

Implement:

- Statement imports.
- API reconciliation.
- Transaction monitoring.
- Manual discrepancy resolution.
- Provider fee tracking.
- Operational reporting.

## Phase 7: Production readiness

Implement:

- Security review.
- Provider agreement verification.
- Production credentials.
- Transaction limits.
- Monitoring.
- Incident procedures.
- Financial reconciliation tests.

---

# 32. Acceptance criteria

The payment workflow is complete when:

- [ ] A company can configure more than one supported provider.
- [ ] A company can activate and deactivate its own provider connections.
- [ ] Different companies can use different providers.
- [ ] Provider credentials are protected.
- [ ] Provider capabilities are checked before use.
- [ ] Companies can define payment routing rules.
- [ ] The payment engine is independent of provider-specific APIs.
- [ ] Approved payment batches are immutable.
- [ ] Each farmer payment is independently tracked.
- [ ] Duplicate payment attempts are prevented.
- [ ] Unknown transactions are handled safely.
- [ ] Partial batch success is supported.
- [ ] Provider callbacks are authenticated.
- [ ] Reconciliation is supported.
- [ ] Provider fees are tracked separately.
- [ ] Provider configuration changes are audited.
- [ ] Farmer notifications reflect verified transaction outcomes.
- [ ] Tenant isolation is tested across all provider operations.

---

# 33. Final engineering directive

F-Pay must not be designed around one payment provider.

Companies must be able to connect the payment providers they are authorized to use, configure their own routes, and manage their own provider connections.

The payment engine must remain independent of Safaricom, Tuma, or any particular bank.

Every provider must be implemented through a controlled adapter with documented capabilities.

A provider must not be displayed as available for farmer payouts until its actual disbursement functionality has been implemented and tested.

The most important financial rule remains:

**A payment request being submitted is not the same as a farmer receiving money.**

F-Pay must verify transaction outcomes, handle uncertainty safely, and reconcile every disbursement.

Build the provider-independent payment engine first, integrate one real provider end-to-end, and only then expand the provider catalog.

