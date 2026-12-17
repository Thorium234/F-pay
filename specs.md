# F-Pay
# PROJECT_SPEC.md

**Project:** F-Pay  
**Product Category:** Multi-Tenant Agricultural Payment and Farmer Management SaaS  
**Initial Market:** Kenya  
**Initial Industry:** Sugarcane Manufacturing and Agricultural Companies  
**Backend:** Go (Golang)  
**Database:** PostgreSQL  
**Backend for Frontend:** Next.js BFF  
**Frontend:** Next.js + TypeScript  
**Farmer Access:** USSD + Web Portal  
**Payment Infrastructure:** Bank Disbursement Integrations  
**Architecture:** Modular Monolith  
**AI Dependency:** None  

**Document Status:** Authoritative Development Specification

---

# 1. PROJECT OVERVIEW

## 1.1 What is F-Pay?

F-Pay is a multi-tenant SaaS platform that enables agricultural companies to manage farmers, record produce deliveries, calculate farmer earnings, schedule payment cycles, and distribute payments directly from company bank accounts to farmers.

The platform is designed for companies working with large populations of farmers.

The initial target market is sugar manufacturing companies in Kenya that purchase sugarcane from contracted farmers.

However, the platform must support different agricultural companies without requiring a separate application or database for every organization.

F-Pay should provide a common infrastructure through which participating companies independently manage their operations.

## 1.2 Primary Objective

Build a reliable financial and agricultural operations platform that simplifies the relationship between agricultural companies and farmers.

8. Payment reconciliation.
9. Farmer web access.
10. USSD access.
11. SMS notifications.
12. Financial reporting.
13. Complete operational audit trails.

## 1.3 Product Philosophy

F-Pay is not:

- A digital wallet.
- A bank.
- A cryptocurrency platform.
- A general-purpose accounting system.
- A farmer marketplace.
- An AI-powered application.
- A platform that holds company or farmer deposits.

F-Pay is a software platform that manages agricultural operations and orchestrates authorized payments through external financial institutions.

The company remains the owner of the funds and retains control over payment authorization.

---

# 2. NON-NEGOTIABLE DEVELOPMENT RULES

These rules apply to all developers and coding agents working on F-Pay.

1. Inspect the existing repository before implementing anything.
2. Do not assume a feature is missing without inspecting the existing implementation.
3. Do not replace working functionality unnecessarily.
4. Do not introduce a new programming language for the core backend.
5. Go must remain the authoritative business backend.
6. PostgreSQL must remain the primary database.
7. Next.js must provide the frontend and dedicated BFF.
8. USSD must reuse Go backend business services.
9. All financial calculations must happen in Go.
10. All payment authorization must happen in Go.
11. Every company-owned record must be tenant-scoped.
12. Never trust a company identifier supplied by an untrusted frontend request.
13. Never expose banking credentials to the frontend.
14. Never treat a successful API submission as proof of successful payment.
15. Never retry an uncertain payment without checking its original transaction status.
16. Never delete completed financial records.
17. Never use floating-point arithmetic for monetary calculations.
18. Never bypass company approval workflows.
19. Never introduce AI or blockchain dependencies.
20. Never create microservices without a demonstrated technical requirement.
21. Do not introduce Redis or additional infrastructure without a justified need.
22. Do not mark a feature complete without tests and verification.
23. Document API changes.
24. Preserve backward compatibility where practical.

**Existing functionality must be improved rather than rewritten unless there is a documented technical reason to replace it.**

---

# 3. SYSTEM ARCHITECTURE

## 3.1 Architecture Decision

F-Pay must use a modular monolith architecture.

The Go backend should be organized into independent business modules while remaining deployable as one application.

The BFF, frontend and USSD gateway integration are separate application entry points, but they must share the same authoritative business services.

Do not split the backend into microservices during the initial development phases.

## 3.2 System Components

### A. Go Core Backend

The Go backend is the authoritative system.

It owns:

- Authentication.
- Authorization.
- Tenant management.
- Company management.
- Farmer management.
- Delivery records.
- Payment calculations.
- Payment schedules.
- Payment approvals.
- Bank disbursement.
- Reconciliation.
- Audit logging.
- Subscription management.
- Reporting data.
- USSD business operations.

Recommended framework: Gin.

### B. PostgreSQL

PostgreSQL stores all persistent application data.

It must support:

- Multi-tenant data isolation.
- Financial transaction integrity.
- Relational constraints.
- Database transactions.
- Historical records.
- Audit records.
- Payment reconciliation.
- Data consistency.

### C. Next.js BFF

The BFF is the single client-facing mediator between F-Pay clients and the Go backend. Clients are the Next.js web app, SMS notification views and actions, and a future React Native app.

It handles:

- Client authentication and session management (web cookies now; bearer-token channel for React Native later).
- Secure communication with Go APIs on behalf of clients.
- Response aggregation and shaping.
- Frontend-specific request handling and input checks.
- Secure session cookies and CSRF protection for the web.
- Channel routing (web now, mobile channel when the app is built).

The BFF must not implement its own payment calculations, financial rules or tenant authorization decisions. It must not access the database, call payment or SMS providers, or hold provider credentials. SMS templates, outbox, worker, retry and the provider adapter remain in Go.

Go remains authoritative. See `docs/architecture/0001-bff-single-mediator.md`.

### D. Next.js Frontend

The frontend provides separate experiences for:

- Platform administrators.
- Company administrators.
- Company finance personnel.
- Company operational personnel.
- Farmers.

The interface must be responsive and usable on low-end devices.

### E. USSD Gateway

USSD requests originate from an external provider.

The integration must:

1. Receive provider requests.
2. Validate the provider request.
3. Resolve the farmer's identity.
4. Establish or continue a session.
5. Call the appropriate Go business service.
6. Return a valid USSD response.
7. Handle session termination.

USSD must not communicate directly with PostgreSQL.

### F. Bank Integration

The backend communicates with approved banking APIs through a provider abstraction.

The implementation must support different banking providers without rewriting the payment engine.

---

# 4. ARCHITECTURAL FLOW

```mermaid
flowchart TD
    PA[Platform Administrator]
    CA[Company Administrator]
    FP[Farmer Portal]
    USSD[USSD Provider]

    PA --> BFF
    CA --> BFF
    FP --> BFF

    BFF[Next.js BFF]
    USSD --> GO

    BFF --> GO[Go Core Backend]

    GO --> AUTH[Authentication and Authorization]
    GO --> TENANT[Tenant Management]
    GO --> FARMER[Farmer Management]
    GO --> DELIVERY[Delivery Management]
    GO --> PAYMENT[Payment Engine]
    GO --> AUDIT[Audit Service]
    GO --> USSDMODULE[USSD Services]

    AUTH --> DB[(PostgreSQL)]
    TENANT --> DB
    FARMER --> DB
    DELIVERY --> DB
    PAYMENT --> DB
    AUDIT --> DB
    USSDMODULE --> DB

    PAYMENT --> BANK[Bank Integration]
    BANK --> RECON[Reconciliation]
    RECON --> DB

    PAYMENT --> SMS[SMS Provider]
```

All financial operations must follow the same authorization, validation and audit rules regardless of their entry point.

---

# 5. MULTI-TENANCY SPECIFICATION

## 5.1 Core Requirement

F-Pay must support multiple independent agricultural companies.

A company is a tenant.

Every company must operate independently within the shared SaaS platform.

Example:

```text
F-Pay Platform
│
├── Company A: Sugar Manufacturer
│   ├── Administrators
│   ├── Farmers
│   ├── Factories
│   ├── Deliveries
│   ├── Payment Configurations
│   └── Payment Records
│
├── Company B: Coffee Processor
│   ├── Administrators
│   ├── Farmers
│   ├── Collection Centers
│   ├── Deliveries
│   ├── Payment Configurations
│   └── Payment Records
│
└── Company C: Tea Producer
    ├── Administrators
    ├── Farmers
    ├── Factories
    ├── Deliveries
    ├── Payment Configurations
    └── Payment Records
```

## 5.2 Tenant Identification

Every authenticated company user must have an authorized tenant context.

The backend must derive the tenant from the authenticated identity and its active company membership.

Never trust a request such as:

```json
{
  "company_id": "another-company-id"
}
```

as proof of tenant authorization.

The backend must independently verify that the user has access to the requested company.

## 5.3 Data Isolation

All company-owned tables must contain an appropriate company or tenant reference.

Tenant isolation must be enforced through:

- Go authorization middleware.
- Tenant-scoped repository methods.
- Database constraints.
- PostgreSQL Row-Level Security where appropriate.
- Automated isolation tests.

Cross-tenant access must be denied even if a user manipulates:

- URL parameters.
- Query parameters.
- Request bodies.
- Record identifiers.
- API endpoints.

## 5.4 Farmer Relationships

A farmer may have relationships with more than one agricultural company.

Therefore, do not assume that one farmer record means one exclusive company relationship.

The data model must distinguish:

**Global farmer identity**

Represents the person.

**Company farmer relationship**

Represents that person's relationship with a particular company.

The company relationship must contain:

- Company-specific farmer number.
- Contract or registration information.
- Operational location.
- Company-specific status.
- Payment configuration references where applicable.
- Company-specific account history.

Financial records must always belong to the correct company relationship.

A farmer must not see another company's transactions through the same login.

---

# 6. AUTHENTICATION AND AUTHORIZATION

## 6.1 Authentication

Implement secure authentication for platform and company users.

Requirements:

- Secure password hashing.
- Login.
- Logout.
- Password reset.
- Session expiration.
- Refresh token handling where applicable.
- Account status validation.
- Session revocation.
- Authentication audit events.

For the web application, prefer secure HttpOnly cookies managed through the BFF.

USSD identity verification must use a separate appropriate flow.

## 6.2 Role-Based Access Control

### Platform Roles

**SUPER_ADMIN**

Controls platform-level operations.

Permissions:

- Register companies.
- Activate companies.
- Suspend companies.
- Manage subscription plans.
- Manage platform administrators.
- Monitor platform usage.
- View platform-level audit events.

Platform administration must not automatically grant permission to initiate company payments.

### Company Roles

**COMPANY_ADMIN**

- Manage company users.
- Manage company settings.
- Manage company operational locations.
- Configure company-specific workflows.
- Manage company-level permissions.

**FINANCE_MANAGER**

- View financial records.
- Prepare payment calculations.
- Generate payment batches.
- Review deductions.
- Generate financial reports.

**FINANCE_APPROVER**

- Review payment batches.
- Approve payment runs.
- Reject payment runs.
- Authorize disbursement according to configured company policy.

**FARMER_REGISTRATION_OFFICER**

- Register farmers.
- Update permitted farmer information.
- Manage company farmer relationships.
- Assign farmers to operational locations.

**DELIVERY_OFFICER**

- Record deliveries.
- View delivery records.
- Request delivery corrections.
- Manage authorized delivery operations.

**AUDITOR**

- View authorized financial records.
- Inspect audit history.
- Review payment calculations.
- Export authorized reports.

### Farmer Role

**FARMER**

- View own profile.
- View own deliveries.
- View payment calculations.
- View pending payments.
- View completed payments.
- View deductions.
- Access statements.

Farmers cannot directly modify official delivery records or financial calculations.

## 6.3 Permission Enforcement

Permissions must be checked in the Go backend.

Frontend route protection is not sufficient.

The backend must enforce authorization on every protected operation.

Payment preparation and approval must be separated.

The system must support configurable maker-checker controls, including restrictions that prevent a user from approving their own payment batch when required by company policy.

---

# 7. COMPANY MANAGEMENT MODULE

## 7.1 Company Registration

Platform administrators can register new companies.

Required fields:

- Company name.
- Registration number.
- Business category.
- Country.
- County or region.
- Physical address.
- Official email.
- Official phone number.
- Company contact person.
- Company status.

Company statuses:

- PENDING.
- ACTIVE.
- SUSPENDED.
- INACTIVE.

## 7.2 Company Configuration

Each company must independently configure:

- Produce types.
- Payment periods.
- Payment calculation rules.
- Payment rates.
- Deduction categories.
- Operational locations.
- Notification preferences.
- Approval workflows.
- Bank integrations.
- Supported payment channels.

No company's configuration may affect another company's environment.

## 7.3 Organizational Structure

Support company operational structures such as:

```text
Company
│
├── Factory A
│   ├── Collection Center 1
│   └── Collection Center 2
│
├── Factory B
│   ├── Collection Center 3
│   └── Collection Center 4
│
└── Administrative Headquarters
```

The structure must be flexible enough for companies that do not operate factories or collection centers.

---

# 8. FARMER MANAGEMENT MODULE

## 8.1 Farmer Registration

A company-authorized user can register a farmer.

Farmer information:

- Full name.
- National identification number where legally appropriate.
- Phone number.
- Alternative phone number.
- Address.
- County.
- Location.
- Farmer reference number.
- Registration date.
- Account status.

Sensitive personal data must be protected.

## 8.2 Farmer Identification

Each farmer must have a unique system identity.

Each company must also be able to assign its own farmer reference number.

A farmer may have:

```text
Global Farmer ID: F-100001

Company A Farmer Number: SUG-001
Company B Farmer Number: COF-209
```

These relationships must remain independent.

## 8.3 Farmer Payment Details

Support:

- Bank account details.
- Bank name.
- Branch information where required.
- Mobile payment details where supported.
- Account verification status.

Financial account details must be encrypted or otherwise protected using appropriate security controls.

Changes to payment destinations must require verification and produce audit records.

Payment destination changes must not silently alter an already-approved payment batch.

## 8.4 Farmer Account Status

Supported statuses:

- PENDING_VERIFICATION.
- ACTIVE.
- INACTIVE.
- SUSPENDED.
- CLOSED.

A suspended farmer must not automatically become eligible for new payment batches without the required authorization.

Previously completed financial records must remain available according to retention policies.

---

# 9. DELIVERY MANAGEMENT MODULE

## 9.1 Purpose

The delivery module records produce supplied by farmers.

Delivery records form the foundation of payment calculations.

## 9.2 Delivery Information

Each delivery must contain:

- Unique delivery reference.
- Company.
- Farmer relationship.
- Factory or collection center.
- Produce type.
- Delivery date.
- Recorded quantity.
- Measurement unit.
- Quality classification where applicable.
- Applicable pricing reference.
- Recording user.
- Verification status.

## 9.3 Delivery Statuses

- RECORDED.
- PENDING_VERIFICATION.
- VERIFIED.
- REJECTED.
- CORRECTION_REQUESTED.
- ADJUSTED.

## 9.4 Delivery Corrections

A delivery must not be silently overwritten after it has contributed to a financial calculation.

Corrections must:

1. Record the original value.
2. Record the corrected value.
3. Identify the responsible user.
4. Record the reason.
5. Record the timestamp.
6. Trigger recalculation where necessary.
7. Preserve the previous financial calculation history.

## 9.5 Duplicate Prevention

The system must prevent accidental duplicate delivery submissions.

Use appropriate unique delivery references, request idempotency and business validation.

---

# 10. PAYMENT CALCULATION ENGINE

## 10.1 Purpose

Calculate farmer earnings based on verified produce deliveries and company-specific payment policies.

## 10.2 Payment Configuration

Each company can configure:

- Produce type.
- Unit of measurement.
- Unit price.
- Effective date.
- Payment period.
- Applicable deductions.
- Eligibility rules.
- Adjustment policies.

Payment configurations must be versioned.

Changing a rate must not retroactively modify historical approved payment calculations.

## 10.3 Calculation Example

Assume:

```text
Farmer: John Doe
Verified quantity: 10,000 KG
Rate per KG: KES 5.00

Gross amount: KES 50,000

Deduction A: KES 2,000
Deduction B: KES 1,000

Net payable: KES 47,000
```

Formula:

```text
Gross Amount = Verified Quantity × Applicable Rate

Total Deductions = Sum of Approved Deductions

Net Payable = Gross Amount - Total Deductions
```

The actual calculation rules must be configurable and may differ between companies.

## 10.4 Financial Precision

Use decimal-safe calculations or integer minor currency units.

Never use float32 or float64 for financial values.

Store currency explicitly using ISO currency codes.

KES must be supported initially.

## 10.5 Calculation Records

Every calculation must preserve:

- Farmer relationship.
- Payment period.
- Eligible deliveries.
- Applied rates.
- Deduction references.
- Gross amount.
- Total deductions.
- Net payable.
- Calculation version.
- Calculation timestamp.
- Responsible process or user.

Approved calculations must be immutable.

Corrections must generate new adjustment records rather than destroying historical calculations.

---

# 11. PAYMENT PERIOD MANAGEMENT

## 11.1 Purpose

Companies must be able to define when farmers become eligible for payment.

Payment schedules must be configurable independently for each company.

## 11.2 Supported Schedules

- Weekly.
- Monthly.
- Quarterly where appropriate.
- Company-defined custom periods.
- Production-cycle-based payment periods.

## 11.3 Payment Period Lifecycle

```text
OPEN
  |
  v
CLOSING
  |
  v
CALCULATION_READY
  |
  v
REVIEW_REQUIRED
  |
  v
APPROVAL_REQUIRED
  |
  v
PAYMENT_BATCH_CREATED
  |
  v
PROCESSING
  |
  v
RECONCILIATION
  |
  v
CLOSED
```

The exact transition rules must be enforced by the backend.

## 11.4 Scheduled Execution

The backend must support scheduled processing.

When a payment period becomes due:

1. Identify eligible farmers.
2. Retrieve verified deliveries.
3. Apply relevant company payment rules.
4. Calculate earnings.
5. Apply approved deductions.
6. Generate payment calculations.
7. Prepare a payment batch for review.

The scheduler must not bypass the approval workflow.

A payment period becoming due is not equivalent to authorization to transfer funds.

---

# 12. PAYMENT BATCH MANAGEMENT

## 12.1 Purpose

A payment batch groups individual farmer payments into one controlled processing operation.

Example:

```text
Payment Batch: PAY-2026-001

Company: Example Sugar Company

Farmers: 2,000

Total Amount: KES 18,500,000

Status: PENDING_APPROVAL
```

## 12.2 Batch Information

- Batch reference.
- Company.
- Payment period.
- Number of farmers.
- Total amount.
- Currency.
- Creation timestamp.
- Created by.
- Approval history.
- Execution status.

## 12.3 Batch Validation

Before approval, verify:

- All farmers are eligible.
- Farmer payment details are valid.
- Calculations are complete.
- No duplicate payment exists.
- Company bank integration is active.
- Available authorization limits are respected where applicable.
- Required approval conditions are satisfied.

## 12.4 Batch Immutability

Once approved, a batch must not be silently modified.

Changes require cancellation or controlled amendment according to the payment lifecycle.

Any amendment must create a traceable record and require reapproval when material financial details change.

---

# 13. BANK DISBURSEMENT MODULE

## 13.1 Primary Requirement

F-Pay must support direct disbursement from agricultural companies' bank accounts to farmers.

The system must integrate with authorized bank payment APIs.

The company owns the funds.

F-Pay manages the payment instructions and transaction lifecycle.

## 13.2 Provider Abstraction

The payment engine must not be tightly coupled to one bank.

Define a provider interface that supports:

- Beneficiary validation where available.
- Payment submission.
- Transaction status lookup.
- Callback processing.
- Transaction reconciliation.
- Reversal or cancellation requests where supported.

Each provider adapter must document its actual capabilities.

Do not assume every bank supports the same operations.

## 13.3 Payment Submission

Before submission:

1. Validate company authorization.
2. Validate payment batch approval.
3. Validate beneficiaries.
4. Validate amounts.
5. Validate bank account information.
6. Generate unique transaction references.
7. Record the submission attempt.
8. Submit through the configured provider.

## 13.4 Transaction Statuses

Each farmer payment must have its own status.

Supported statuses:

- PENDING.
- SUBMITTED.
- PROCESSING.
- COMPLETED.
- FAILED.
- REJECTED.
- UNKNOWN.
- REVERSED.
- RECONCILIATION_REQUIRED.

UNKNOWN must be treated as an unresolved financial outcome, not as a failed payment eligible for immediate resubmission.

## 13.5 Idempotency

Every disbursement request must have a unique idempotency key.

The backend must prevent the same payment from being submitted twice because of:

- Network timeouts.
- User retries.
- Browser refreshes.
- Duplicate callbacks.
- Background worker restarts.
- Provider communication failures.

## 13.6 Partial Batch Success

A batch may contain both successful and failed transactions.

Example:

```text
Total farmer payments: 2,000

Completed: 1,950
Failed: 30
Processing: 10
Unknown: 10
```

The system must preserve individual transaction statuses.

Only unresolved or failed transactions should enter appropriate exception-handling workflows.

Successful transactions must never be resubmitted simply because other transactions in the batch failed.

## 13.7 Reconciliation

Reconciliation must compare:

- Internal payment records.
- Bank transaction references.
- Provider callbacks.
- Bank statements or transaction reports where available.

Discrepancies must be flagged.

A payment must not be marked COMPLETED based only on the initial submission response.

---

# 14. USSD MODULE

## 14.1 Purpose

Provide farmers with access to essential account information through feature phones.

USSD is a core product requirement.

## 14.2 Proposed Menu

```text
Welcome to F-Pay

1. My Profile
2. My Deliveries
3. My Payments
4. Pending Payments
5. Payment History
6. Contact Company
0. Exit
```

## 14.3 Farmer Identification

The USSD integration must identify farmers using their registered mobile numbers and an appropriate verification mechanism.

Phone number matching alone must not be considered sufficient authentication for sensitive operations.

Where necessary, use a PIN or another suitable verification method.

## 14.4 Payment Menu

```text
My Payments

1. Current Payment
2. Last Payment
3. Pending Amount
4. Payment History
0. Back
```

## 14.5 Security Requirements

- Validate provider requests.
- Validate farmer identity.
- Prevent cross-company information access.
- Limit session duration.
- Prevent brute-force PIN attempts.
- Apply request rate limits.
- Avoid exposing sensitive banking information.
- Log security-relevant activity.
- Expire inactive sessions.

## 14.6 USSD Restrictions

Initial USSD functionality is read-only.

Farmers cannot:

- Approve payment batches.
- Initiate company payments.
- Modify delivery quantities.
- Change payment calculations.
- Modify company configurations.

---

# 15. NOTIFICATION MODULE

Support SMS notifications initially.

Required events:

- Farmer registration.
- Delivery registration.
- Delivery correction.
- Payment period announcement.
- Payment batch processing.
- Payment completion.
- Payment failure.
- Payment statement availability.

Notifications must be generated from authoritative backend events.

Notification failures must not reverse successful financial transactions.

Use background processing with retry safeguards.

---

# 16. AUDIT LOGGING

## 16.1 Purpose

Maintain a reliable record of important system operations.

## 16.2 Required Events

Record:

- Authentication events.
- Company creation.
- Company configuration changes.
- Farmer registration.
- Farmer profile updates.
- Payment destination changes.
- Delivery creation.
- Delivery corrections.
- Payment configuration changes.
- Payment calculation.
- Payment batch creation.
- Approval and rejection.
- Bank submission.
- Transaction callbacks.
- Payment reconciliation.
- User and permission changes.

## 16.3 Audit Fields

Every audit record should contain:

```text
id
company_id
actor_id
action
entity_type
entity_id
previous_values
new_values
reason
request_id
timestamp
```

Platform-level events may have no company ID.

Audit records must be protected against unauthorized modification and deletion.

Sensitive personal and banking information must be excluded or appropriately redacted.

---

# 17. SUBSCRIPTION MANAGEMENT

F-Pay is a SaaS product.

Platform administrators must be able to configure subscription plans.

## 17.1 Subscription Features

- Plan registration.
- Company subscription.
- Subscription activation.
- Subscription expiry.
- Renewal.
- Suspension.
- Usage tracking.
- Plan limits.

## 17.2 Possible Pricing Dimensions

- Registered farmers.
- Administrative users.
- Monthly payment batches.
- Transaction volumes.
- Operational locations.
- Enterprise integration requirements.

Subscription limits must not corrupt financial records or interrupt an already-authorized payment workflow.

The exact pricing model is a commercial decision and must remain configurable.

---

# 18. DATABASE DESIGN REQUIREMENTS

## 18.1 Proposed Core Entities

```text
platform_users
companies
company_users
roles
permissions
user_roles
subscriptions
subscription_plans

farmers
farmer_company_relationships
farmer_bank_accounts
farmer_groups

factories
collection_centers
produce_types

delivery_records
delivery_adjustments

payment_configurations
payment_periods
payment_calculations
payment_calculation_items
payment_deductions

payment_batches
payment_batch_items
disbursement_transactions
disbursement_attempts
bank_callbacks
reconciliation_records

ussd_sessions
notification_records

audit_logs
```

This is a logical entity inventory, not a requirement to create all tables before implementing the first working feature.

## 18.2 Database Rules

- Use UUIDs for primary identifiers where appropriate.
- Use foreign keys.
- Use appropriate unique constraints.
- Use database transactions.
- Add indexes for common queries.
- Use explicit tenant relationships.
- Use appropriate timestamp fields.
- Use decimal-safe monetary storage.
- Preserve financial history.
- Implement appropriate soft deletion for operational records.
- Never cascade-delete completed financial records.

## 18.3 Financial Data Integrity

Financial calculations and payment operations must use database transactions where necessary.

Payment records must have stable references.

The system must preserve the relationship between:

```text
Company
  |
  v
Farmer Relationship
  |
  v
Verified Deliveries
  |
  v
Payment Calculation
  |
  v
Payment Batch
  |
  v
Individual Disbursement
  |
  v
Bank Confirmation
  |
  v
Reconciliation
```

---

# 19. API DESIGN

## 19.1 API Versioning

All core backend APIs must use versioned routes.

Example:

```text
/api/v1/
```

## 19.2 Proposed API Groups

### Authentication

```text
POST /api/v1/auth/login
POST /api/v1/auth/logout
POST /api/v1/auth/refresh
POST /api/v1/auth/forgot-password
POST /api/v1/auth/reset-password
GET  /api/v1/auth/me
```

### Platform Companies

```text
GET    /api/v1/platform/companies
POST   /api/v1/platform/companies
GET    /api/v1/platform/companies/:id
PATCH  /api/v1/platform/companies/:id
POST   /api/v1/platform/companies/:id/activate
POST   /api/v1/platform/companies/:id/suspend
```

### Company Management

```text
GET   /api/v1/company/profile
PATCH /api/v1/company/profile
GET   /api/v1/company/users
POST  /api/v1/company/users
GET   /api/v1/company/locations
POST  /api/v1/company/locations
```

### Farmers

```text
GET    /api/v1/farmers
POST   /api/v1/farmers
GET    /api/v1/farmers/:id
PATCH  /api/v1/farmers/:id
GET    /api/v1/farmers/:id/deliveries
GET    /api/v1/farmers/:id/payments
GET    /api/v1/farmers/:id/statements
```

### Deliveries

```text
GET   /api/v1/deliveries
POST  /api/v1/deliveries
GET   /api/v1/deliveries/:id
PATCH /api/v1/deliveries/:id
POST  /api/v1/deliveries/:id/verify
POST  /api/v1/deliveries/:id/request-correction
```

### Payment Configuration

```text
GET   /api/v1/payment-configurations
POST  /api/v1/payment-configurations
GET   /api/v1/payment-configurations/:id
PATCH /api/v1/payment-configurations/:id
```

### Payment Periods

```text
GET  /api/v1/payment-periods
POST /api/v1/payment-periods
GET  /api/v1/payment-periods/:id
POST /api/v1/payment-periods/:id/prepare
POST /api/v1/payment-periods/:id/close
```

### Payment Batches

```text
GET  /api/v1/payment-batches
POST /api/v1/payment-batches
GET  /api/v1/payment-batches/:id
POST /api/v1/payment-batches/:id/submit-for-approval
POST /api/v1/payment-batches/:id/approve
POST /api/v1/payment-batches/:id/reject
POST /api/v1/payment-batches/:id/execute
```

### Disbursements

```text
GET /api/v1/disbursements
GET /api/v1/disbursements/:id
POST /api/v1/disbursements/:id/reconcile
```

### USSD

```text
POST /api/v1/ussd/callback
```

### Reporting

```text
GET /api/v1/reports/farmers
GET /api/v1/reports/deliveries
GET /api/v1/reports/payments
GET /api/v1/reports/outstanding-payments
GET /api/v1/reports/reconciliation
```

These routes are proposed API contracts. They must be finalized against actual implementation and provider capabilities.

## 19.3 API Standards

Every API must:

- Validate input.
- Authenticate protected requests.
- Enforce authorization.
- Enforce tenant scope.
- Return consistent response structures.
- Use appropriate HTTP status codes.
- Support pagination where necessary.
- Avoid leaking internal errors.
- Log relevant request identifiers.
- Document request and response schemas.

---

# 20. FRONTEND SPECIFICATION

## 20.1 Design Objectives

The frontend must be:

- Responsive.
- Mobile-first.
- Accessible.
- Professional.
- Fast.
- Easy to navigate.
- Suitable for low-end devices.

Avoid unnecessary animations and excessive frontend dependencies.

## 20.2 Platform Dashboard

Must display:

- Total registered companies.
- Active companies.
- Suspended companies.
- Subscription information.
- Platform activity.
- Platform-level operational metrics.

## 20.3 Company Dashboard

Must display:

- Total farmers.
- Active farmers.
- Total recorded deliveries.
- Total produce supplied.
- Current payment period.
- Pending payment calculations.
- Pending approval batches.
- Completed disbursements.
- Failed disbursements.
- Outstanding farmer payments.

All dashboard information must be scoped to the authenticated company.

## 20.4 Farmer Dashboard

Must display:

- Farmer profile.
- Delivery summary.
- Total earnings.
- Pending payments.
- Completed payments.
- Recent transactions.
- Payment history.

## 20.5 Frontend Engineering Rules

- Use TypeScript.
- Use reusable components.
- Use clear feature-based organization.
- Keep financial business rules out of React components.
- Use the BFF for browser-facing API communication.
- Never store sensitive banking credentials in frontend code.
- Provide loading, error and empty states.
- Validate user input.
- Support pagination for large datasets.
- Protect against accidental duplicate submissions.
- Display payment statuses accurately.

---

# 21. SECURITY AND COMPLIANCE

F-Pay handles sensitive personal and financial information.

Security is mandatory.

## 21.1 Security Requirements

- HTTPS.
- Secure authentication.
- Password hashing.
- Role-based authorization.
- Tenant isolation.
- Rate limiting.
- Input validation.
- SQL injection prevention.
- Secure cookies.
- CSRF protection where applicable.
- Secure environment variables.
- Encryption of sensitive data.
- Audit logging.
- Secure webhook validation.
- Database backups.
- Access revocation.
- Dependency security updates.

## 21.2 Financial Security

- Separate payment preparation and approval.
- Enforce maker-checker authorization where configured.
- Prevent duplicate submissions.
- Verify bank responses.
- Maintain transaction references.
- Preserve immutable payment history.
- Reconcile bank transactions.
- Flag uncertain transaction outcomes.
- Require controlled changes to farmer payment destinations.

## 21.3 Regulatory Considerations

Before production deployment, assess applicable:

- Kenya Data Protection Act, 2019.
- Office of the Data Protection Commissioner requirements.
- Banking integration agreements.
- Payment-service regulatory requirements.
- Electronic transaction and record-retention requirements.
- Tax and financial reporting obligations.

F-Pay must not assume that operating payment software automatically authorizes it to provide regulated financial services.

Legal and compliance review is required for each intended operating model.

---

# 22. TESTING REQUIREMENTS

No module is complete without appropriate tests.

## 22.1 Unit Testing

Test:

- Payment calculations.
- Deduction rules.
- Eligibility conditions.
- Payment period boundaries.
- Role permissions.
- Tenant authorization.
- Delivery validation.
- State transitions.

## 22.2 Integration Testing

Test:

- Go and PostgreSQL communication.
- BFF and Go API communication.
- Bank provider adapters.
- USSD provider callbacks.
- SMS integration.
- Authentication workflows.

## 22.3 Financial Testing

Mandatory scenarios:

1. Successful individual payment.
2. Successful bulk payment.
3. Partial batch success.
4. Failed transaction.
5. Provider timeout.
6. Duplicate submission.
7. Duplicate callback.
8. Unknown transaction status.
9. Payment reversal.
10. Reconciliation mismatch.
11. Unauthorized payment approval.
12. Invalid beneficiary account.

## 22.4 Multi-Tenant Testing

Create at least two independent test companies.

Verify that:

- Company A cannot access Company B farmers.
- Company A cannot access Company B deliveries.
- Company A cannot access Company B payment batches.
- Company A cannot access Company B reports.
- Company A cannot modify Company B records.
- A farmer's relationship with one company does not expose another company's data.
- Platform administrators cannot bypass company financial authorization.

Cross-tenant access tests must be automated.

---

# 23. DEVELOPMENT PHASES

Development must proceed in controlled phases.

Do not implement every module simultaneously.

## PHASE 1: PROJECT FOUNDATION

Implement:

- Go backend structure.
- PostgreSQL configuration.
- Database migrations.
- Next.js application.
- Next.js BFF.
- Environment configuration.
- Health endpoints.
- Structured logging.
- Basic API communication.

**Exit criteria:** All core application components communicate correctly.

## PHASE 2: MULTI-TENANT FOUNDATION

Implement:

- Platform authentication.
- Company registration.
- Company users.
- Tenant context.
- Role-based authorization.
- Tenant-scoped database access.
- Company settings.
- Tenant isolation tests.

**Exit criteria:** Multiple companies can operate independently.

## PHASE 3: FARMER MANAGEMENT

Implement:

- Farmer registration.
- Farmer profiles.
- Farmer company relationships.
- Farmer account details.
- Farmer search.
- Farmer portal access.

**Exit criteria:** Each company can manage its farmer population independently.

## PHASE 4: DELIVERY MANAGEMENT

Implement:

- Produce types.
- Operational locations.
- Delivery records.
- Delivery verification.
- Delivery corrections.
- Delivery reporting.

**Exit criteria:** Verified delivery information can be retrieved and traced.

## PHASE 5: PAYMENT ENGINE

Implement:

- Payment configurations.
- Payment rates.
- Payment periods.
- Earnings calculations.
- Deduction rules.
- Farmer statements.
- Calculation history.

**Exit criteria:** Payment calculations are correct, repeatable and explainable.

## PHASE 6: PAYMENT WORKFLOW

Implement:

- Payment batch generation.
- Batch validation.
- Approval workflows.
- Payment scheduling.
- Payment state management.
- Disbursement abstractions.

**Exit criteria:** Authorized payment batches can be safely prepared and approved.

## PHASE 7: BANK INTEGRATION

Implement:

- A supported bank sandbox integration.
- Beneficiary validation where supported.
- Payment submission.
- Callback processing.
- Status inquiries.
- Idempotency.
- Reconciliation.
- Failed-payment management.

**Exit criteria:** A test payment batch can be submitted, verified and reconciled without duplicate payments.

## PHASE 8: USSD AND SMS

Implement:

- USSD provider integration.
- Session management.
- Farmer verification.
- Delivery inquiries.
- Payment inquiries.
- Payment history.
- SMS notifications.

**Exit criteria:** A farmer can access authorized information using a feature phone.

## PHASE 9: SAAS OPERATIONS

Implement:

- Subscription management.
- Subscription plans.
- Usage tracking.
- Company onboarding.
- Company suspension.
- Platform administration.
- Tenant usage reporting.

**Exit criteria:** Multiple paying companies can operate independently.

## PHASE 10: PRODUCTION READINESS

Implement:

- Automated test coverage.
- Security review.
- Tenant isolation review.
- Financial integrity testing.
- Load testing.
- Monitoring.
- Backups.
- Deployment automation.
- Documentation.

**Exit criteria:** The application is ready for controlled production deployment.

---

# 24. DEFINITION OF DONE

A feature is not complete merely because a page or API endpoint exists.

Every feature must satisfy the following conditions:

1. Backend implementation exists.
2. Database changes are implemented.
3. Authorization is enforced.
4. Tenant isolation is enforced where applicable.
5. Input validation exists.
6. Error handling is implemented.
7. Required audit events are recorded.
8. Automated tests exist.
9. Frontend integration works where applicable.
10. API documentation is updated.
11. No critical regression is introduced.
12. The feature has been manually or automatically verified.

For financial features, payment integrity tests are additionally mandatory.

---

# 25. OUT OF SCOPE FOR THE INITIAL RELEASE

The following are deliberately excluded unless explicitly approved in a future specification.

- AI-based predictions.
- Cryptocurrency.
- Blockchain.
- Digital wallets holding customer funds.
- Peer-to-peer lending.
- Automated credit scoring.
- Farmer marketplaces.
- International currency conversion.
- Complex agricultural trading exchanges.
- Unnecessary microservices.
- Unnecessary infrastructure.
- Direct manipulation of company bank accounts outside approved banking APIs.

The initial objective is reliable farmer management and company-funded payments.

---

# 26. FUTURE EXPANSION

After the initial platform is stable, F-Pay may expand to support:

- Additional agricultural sectors.
- Additional countries.
- Multiple bank integrations.
- Mobile money disbursement.
- Advanced financial reconciliation.
- Agricultural cooperative management.
- Farmer contract management.
- Agricultural input deductions.
- Additional operational integrations.
- Accounting system integrations.
- Enterprise APIs.

Future features must not compromise the core financial and tenant-isolation architecture.

---

# 27. FINAL ENGINEERING DIRECTIVE

F-Pay must be developed as a dependable multi-company financial operations platform.

The implementation must prioritize:

1. Financial correctness.
2. Tenant isolation.
3. Security.
4. Data integrity.
5. Reliable bank integrations.
6. Accessible farmer services.
7. Maintainable architecture.
8. Operational simplicity.

Do not build features simply because they appear in a generic SaaS checklist.

Every feature must solve a real problem for agricultural companies or farmers.

Do not overengineer the initial release.

Do not introduce unnecessary dependencies.

Do not sacrifice financial integrity for development speed.

Do not claim a feature is implemented when it is only documented or mocked.

**The ultimate objective is to give agricultural companies a reliable system for managing farmers and paying them accurately, securely and on time.**

---

# PRODUCT STATEMENT

**F-Pay**

*Connecting Agricultural Companies, Farmers and Payments.*

One platform. Multiple companies. Independent farmer management. Reliable payment operations.
The system must provide:

1. Independent company environments.
