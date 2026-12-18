# F-Pay
### Multi-Company Agricultural Payments & Farmer Management Platform

**F-Pay** is a multi-tenant SaaS platform designed to help agricultural companies manage farmers, track produce deliveries, calculate farmer earnings, schedule payment cycles, and distribute payments directly from company bank accounts to farmers.

Built for agricultural organizations that work with large numbers of farmers, F-Pay provides centralized payment management, financial accountability, and accessible farmer services through a web dashboard and USSD.

The platform initially targets agricultural companies in Kenya, particularly sugar manufacturing companies and their contracted sugarcane farmers, with an architecture designed to support other agricultural sectors and markets.

---

## Quick start (local development)

### Option A — Docker available (recommended)

Start PostgreSQL, then run the Go backend and the Next.js web app in separate terminals:

```powershell
docker compose up -d postgres
cd backend; Copy-Item .env.example .env; go run ./cmd/api
cd web; Copy-Item .env.example .env.local; npm install; npm run dev
```

Or run everything with one script (starts PostgreSQL + backend + frontend):

```bash
./start-local.sh
```

Open `http://localhost:3000`. The backend applies database migrations on startup and creates a bootstrap platform admin from `.env`.

Local database credentials used by the script and Docker Compose: user `root`, password `root`, database `fpay`.

### Option B — No Docker (Go, PostgreSQL and Node.js already installed)

Make sure PostgreSQL is running and create an empty database first:

```powershell
# Windows PowerShell (psql is included with PostgreSQL)
psql -U postgres -c "CREATE ROLE root LOGIN PASSWORD 'root' SUPERUSER;"
psql -U root -d postgres -c "CREATE DATABASE fpay OWNER root;"
$env:DATABASE_URL="postgres://root:root@localhost:5432/fpay?sslmode=disable"

cd backend; Copy-Item .env.example .env; go run ./cmd/api
```

In another terminal:

```powershell
cd web; Copy-Item .env.example .env.local; npm install; npm run dev
```

If your PostgreSQL user/password differs, update `DATABASE_URL` in `backend/.env` before starting the backend.

For macOS/Linux equivalents and more detail, see `DEVELOPMENT.md`.

## Currently implemented

- Phase 1 foundation: auth, tenant isolation, companies, users, locations, farmers.
- Phase 2 agricultural operations: crops, deliveries and verification, corrections/disputes, rate plans and approvals, deductions/advances, payment periods, exact calculation snapshots and reproducible farmer statements.
- The Go backend owns all financial calculations. The Next.js BFF only forwards authenticated requests.

Open `/operations` after signing in to record deliveries, approve a rate, run calculations for a period and inspect a farmer statement.

---

## 1. The Problem

Agricultural companies work with hundreds or thousands of farmers who supply produce throughout the year.

Despite improvements in banking and digital payment infrastructure, many companies still rely on fragmented processes to manage farmer records, delivery information, payment calculations, and disbursements.

Common challenges include:

- Manual management of farmer records.
- Fragmented delivery and weighing records.
- Difficulties reconciling farmer deliveries against payment calculations.
- Delays between payment eligibility and actual disbursement.
- Manual preparation of payment schedules.
- Errors when processing payments for large numbers of farmers.
- Limited visibility into payment status.
- Difficulties providing farmers with accessible payment information.
- Limited access to payment records for farmers without smartphones.
- Administrative overhead when managing multiple factories, collection centers, and farmer groups.

These challenges affect both agricultural companies and the farmers who depend on timely payments.

## 2. The Solution

F-Pay provides a centralized platform through which agricultural companies can manage the complete farmer payment lifecycle.

Each participating company operates within its own isolated organizational environment.

Companies can:

- Register and manage farmers.
- Organize farmers by region, factory, collection center, or operational unit.
- Record and manage produce deliveries.
- Maintain farmer payment information.
- Configure payment rules and schedules.
- Calculate farmer earnings and applicable deductions.
- Generate payment batches.
- Review and approve payment runs.
- Initiate authorized bank disbursements.
- Track individual and bulk payment statuses.
- Reconcile payment results.
- Generate financial and operational reports.

Farmers can access their information through:

1. A web application.
2. USSD for feature-phone users.
3. SMS notifications for important account and payment events.

The objective is to make farmer payments more transparent, accessible, traceable, and efficient.

---

## 3. Product Vision

F-Pay aims to become a shared payment and farmer management infrastructure platform for agricultural companies.

Although the initial implementation focuses on sugarcane farmers, the platform should not be restricted to the sugar industry.

The underlying system should support organizations operating in:

- Sugarcane production.
- Coffee production.
- Tea production.
- Dairy farming.
- Maize production.
- Other agricultural supply chains.

Each company should be able to configure its own operational and payment requirements without affecting other organizations using the platform.

### Core principle

**One platform. Multiple companies. Independent farmer records. Controlled financial operations.**

---

## 4. System Architecture

F-Pay uses a decoupled architecture with Go as the core backend, PostgreSQL as the primary database, Next.js as the web application, and USSD as an alternative access channel.

### Technology Stack

| Component | Technology | Responsibility |
|---|---|---|
| Core Backend | Go (Golang) | Business logic, APIs, payment orchestration and authorization |
| Database | PostgreSQL | Persistent application and financial records |
| Backend for Frontend | Next.js server-side BFF | Web-specific API composition and session management |
| Web Frontend | Next.js + TypeScript | Company dashboards and farmer portal |
| USSD | USSD gateway integration | Feature-phone access for farmers |
| Notifications | SMS gateway | Payment and account notifications |
| Bank Integration | Bank disbursement APIs | Direct company-funded farmer payments |
| API Communication | REST / JSON | Communication between application components |

### High-Level Architecture

```mermaid
flowchart TB
    COMPANY[Company Administrators]
    FARMER_WEB[Farmer Web Portal]
    FARMER_USSD[Farmer Feature Phone]

    COMPANY --> NEXT
    FARMER_WEB --> NEXT

    NEXT[Next.js Frontend + BFF]

    FARMER_USSD --> USSD_PROVIDER[USSD Provider]
    USSD_PROVIDER --> GO

    NEXT --> GO[Go Core Backend API]

    GO --> AUTH[Authentication and Authorization]
    GO --> TENANT[Multi-Tenant Management]
    GO --> FARMERS[Farmer Management]
    GO --> DELIVERY[Delivery Management]
    GO --> PAYMENT[Payment Processing Engine]
    GO --> AUDIT[Audit and Reporting]

    AUTH --> DB[(PostgreSQL)]
    TENANT --> DB
    FARMERS --> DB
    DELIVERY --> DB
    PAYMENT --> DB
    AUDIT --> DB

    PAYMENT --> BANK[Bank Disbursement API]
    PAYMENT --> SMS[SMS Gateway]

    BANK --> RECON[Payment Reconciliation]
    RECON --> DB
```

### Architectural Responsibilities

**Go Core Backend**

The Go backend is the authoritative application service.

It owns:

- Authentication and authorization.
- Company and tenant management.
- Farmer management.
- Delivery management.
- Payment calculations.
- Payment scheduling.
- Payment approvals.
- Disbursement orchestration.
- Transaction verification.
- Reconciliation.
- Audit logging.
- Reporting data.

All critical business rules must reside in the Go backend.

**Next.js Backend for Frontend (BFF)**

The BFF provides a web-specific interface between the Next.js application and the Go backend.

Its responsibilities include:

- Managing secure web sessions.
- Handling browser-facing authentication flows.
- Aggregating backend responses where necessary.
- Transforming responses into frontend-specific formats.
- Managing server-side requests to the Go API.
- Preventing sensitive backend credentials from reaching the browser.

The BFF must not duplicate financial calculations or become an alternative source of business rules.

**USSD Integration**

USSD provides access for farmers who do not have smartphones or reliable internet connectivity.

USSD requests must use the same Go backend services and authorization rules as the web application.

USSD must not maintain separate farmer balances, payment records, or business logic.

---

## 5. Multi-Tenant SaaS Architecture

Multi-tenancy is a fundamental requirement, not an optional future enhancement.

F-Pay must support multiple independent agricultural companies using the same application infrastructure.

### Company Isolation

Every company must have its own:

- Company profile.
- Administrative users.
- Farmer records.
- Operational locations.
- Delivery records.
- Payment configurations.
- Payment schedules.
- Payment batches.
- Financial reports.
- Audit history.

Every company-owned record must be associated with the correct tenant.

Tenant isolation must be enforced by the backend and database access policies.

A company must never access another company's records by changing an identifier in an API request.

### Company Onboarding

A platform administrator should be able to:

1. Register a new agricultural company.
2. Configure its organizational details.
3. Assign its first company administrator.
4. Configure operational locations.
5. Configure supported payment methods.
6. Activate its subscription.
7. Allow the company administrator to manage its own organization.

### Company-Specific Configuration

Different companies may have different operating procedures.

F-Pay must support configurable:

- Payment schedules.
- Payment periods.
- Produce types.
- Measurement units.
- Pricing rules.
- Applicable deductions.
- Payment eligibility rules.
- Approval workflows.
- Bank disbursement settings.
- Notification preferences.

Company configurations must remain independent.

---

## 6. User Roles and Access Control

F-Pay requires role-based access control.

### Platform Roles

**Platform Super Administrator**

Responsible for the overall SaaS platform.

Capabilities:

- Register and manage companies.
- Activate and suspend organizations.
- Manage subscription plans.
- Monitor platform health.
- Manage platform-level configurations.
- Review platform-level audit events.

Platform administrators must not automatically gain unrestricted access to company financial operations.

### Company Roles

**Company Administrator**

- Manage company settings.
- Manage company users.
- Configure operational workflows.
- Manage payment configurations.
- Review company reports.
- Manage company-level permissions.

**Finance Manager**

- Review farmer payment records.
- Configure payment periods where authorized.
- Prepare payment batches.
- Review financial calculations.
- Generate financial reports.

**Finance Approver**

- Review payment batches.
- Approve or reject payment runs.
- Authorize disbursement requests according to company policy.

**Farmer Registration Officer**

- Register farmers.
- Update farmer information.
- Manage farmer records.
- Assign farmers to operational locations.

**Delivery Officer**

- Record deliveries.
- Review delivery information.
- Correct authorized delivery records.
- View delivery history.

**Auditor**

- Review financial records.
- Inspect audit trails.
- Review payment histories.
- Export authorized reports.

### Farmer Role

Farmers have access only to their own records.

They can:

- View their profile.
- View recorded deliveries.
- View payment calculations.
- View payment schedules.
- View completed payments.
- View pending payments.
- View deductions.
- Access historical statements.

Farmers must not be able to modify official delivery records or payment records.

---

## 7. Core Functional Modules

### 7.1 Company Management

Provides the foundation for multi-company SaaS operations.

Features:

- Company registration.
- Company profiles.
- Company status management.
- Company-specific configurations.
- Organizational units.
- Factory and collection-center management.
- Company user management.
- Subscription management.

### 7.2 Farmer Management

Each company manages its own farmer population.

Features:

- Farmer registration.
- Unique company-specific farmer numbers.
- Farmer profiles.
- National identification information.
- Contact information.
- Bank account information.
- Mobile payment details where supported.
- Farmer status management.
- Farmer group management.
- Operational location assignment.
- Farmer account history.

A farmer may work with more than one agricultural company. Each company's relationship and financial records must remain independently scoped.

Sensitive personal and financial information must be protected.

### 7.3 Delivery Management

Companies need reliable records of produce supplied by farmers.

Features:

- Delivery registration.
- Unique delivery references.
- Delivery dates.
- Farmer identification.
- Factory or collection-center identification.
- Produce type.
- Delivered quantity.
- Quality information where applicable.
- Applicable unit pricing.
- Delivery approval.
- Delivery correction history.
- Delivery statements.

Every delivery must be traceable to the company, farmer, recording user, and relevant operational location.

### 7.4 Payment Calculation Engine

The payment engine calculates farmer earnings according to company-configured rules.

It must support:

- Payment based on delivered quantities.
- Company-specific rates.
- Different payment periods.
- Applicable deductions.
- Adjustments.
- Outstanding balances.
- Previous payments.
- Payment eligibility.
- Final payable amounts.

All calculations must be performed by the Go backend.

Financial calculations must use appropriate decimal or integer minor-unit representations, never floating-point arithmetic for monetary values.

Every calculation should retain enough information to explain how the final payable amount was determined.

### 7.5 Payment Scheduling

Companies must be able to configure payment cycles.

Examples:

- Weekly.
- Monthly.
- After a specified production period.
- Company-defined payment dates.

The system must identify eligible farmers and calculate their payable amounts when a payment period becomes due.

Payment schedules must support:

- Payment period configuration.
- Payment eligibility checks.
- Payment batch preparation.
- Batch validation.
- Approval workflows.
- Payment execution.
- Reconciliation.
- Exception handling.

A payment schedule becoming due must not automatically authorize an unrestricted transfer of company funds.

### 7.6 Direct Bank Disbursement

This is one of F-Pay's most important modules.

F-Pay should allow agricultural companies to initiate farmer payments directly from their authorized company bank accounts through supported bank disbursement integrations.

Expected workflow:

1. A payment period becomes eligible.
2. The backend calculates farmer earnings.
3. The system generates a payment batch.
4. Finance personnel review the batch.
5. Authorized approvers approve the batch.
6. The payment engine submits disbursement instructions to the configured bank.
7. The bank processes individual payments.
8. F-Pay receives transaction responses or callbacks.
9. Payment statuses are verified.
10. The system reconciles successful, failed, and unresolved transactions.
11. Farmers receive payment notifications.

The platform must support individual transaction tracking within bulk payment batches.

Payment statuses should distinguish:

- DRAFT
- PENDING_APPROVAL
- APPROVED
- SUBMITTED
- PROCESSING
- COMPLETED
- FAILED
- REJECTED
- REVERSED
- RECONCILIATION_REQUIRED

A batch must never be marked fully successful simply because a bank accepted the initial submission.

Individual disbursements must be verified.

**Important financial rule:** F-Pay orchestrates payments from company-owned bank accounts. It does not hold customer deposits or farmer funds. Actual disbursements must be performed through appropriately authorized financial institutions and approved integrations.

The system must implement idempotency, duplicate-payment prevention, transaction references, retries with safeguards, and reconciliation.

### 7.7 Farmer Portal

Farmers should have access to a simple and responsive portal.

Features:

- Secure login.
- Farmer profile.
- Delivery history.
- Payment history.
- Earnings summary.
- Pending payment information.
- Deduction statements.
- Payment references.
- Historical statements.

The portal should prioritize usability on low-end smartphones and slow internet connections.

### 7.8 USSD Access

USSD is a core access channel, not an afterthought.

It enables farmers to access essential account information without a smartphone or mobile data connection.

Proposed menu:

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

Example payment menu:

```text
My Payments

1. Current Payment
2. Last Payment
3. Pending Amount
4. Payment History
0. Back
```

USSD requirements:

- Integrate with a supported USSD gateway.
- Validate incoming provider requests.
- Identify farmers using verified phone-number mappings and appropriate account verification.
- Maintain session state safely.
- Apply company and farmer authorization.
- Handle expired sessions.
- Validate user input.
- Prevent unauthorized record access.
- Return concise responses suitable for feature phones.
- Reuse existing Go business services.

USSD must remain read-only for sensitive financial operations in the initial release.

Farmers should never be able to authorize company disbursements through USSD.

### 7.9 SMS Notifications

Farmers should receive important notifications such as:

- Successful farmer registration.
- New delivery recorded.
- Delivery correction.
- Payment period announcement.
- Payment processing notification.
- Successful payment.
- Failed payment.
- Payment statement availability.

Notifications must not expose sensitive personal or bank account information.

### 7.10 Audit and Financial Accountability

All important operations must be recorded.

Examples:

- Administrator registered a farmer.
- Delivery officer recorded a delivery.
- Delivery quantity was corrected.
- Finance manager changed a payment configuration.
- Payment batch was generated.
- Approver approved a payment batch.
- Bank disbursement was initiated.
- Payment was confirmed.
- Payment failed.
- Payment was reconciled.

Audit records should capture:

- Actor.
- Company.
- Action.
- Affected entity.
- Previous values where appropriate.
- New values where appropriate.
- Timestamp.
- Request or transaction reference.

Financial audit records must not be silently deleted or rewritten.

---

## 8. SaaS Business Model

F-Pay is intended to operate as a business-to-business SaaS platform.

Agricultural companies subscribe to the service to manage their farmer operations and payment workflows.

Potential subscription models:

- Starter: Small agricultural organizations.
- Business: Medium-sized agricultural companies.
- Enterprise: Large agricultural companies with multiple factories and operational units.

Subscription plans may differ according to:

- Number of registered farmers.
- Number of administrative users.
- Monthly payment volume.
- Number of operational locations.
- Reporting capabilities.
- Integration requirements.
- Support arrangements.

Additional enterprise services may include custom integrations, onboarding, and dedicated support.

Subscription enforcement must never corrupt or silently interrupt financial records or payments already in progress.

---

## 9. Database and Data Management

PostgreSQL is the primary source of truth.

The database should support the following logical entities:

```text
platform_users
companies
company_users
subscriptions
roles
permissions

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
payment_deductions

payment_batches
payment_batch_items
disbursement_transactions
bank_callbacks
reconciliation_records

ussd_sessions
notification_records

audit_logs
```

These are proposed logical entities, not a claim that the database schema has already been implemented.

### Database Requirements

- Enforce company-level data isolation.
- Use foreign-key constraints.
- Use appropriate unique constraints.
- Use database transactions for financial operations.
- Use indexes for frequently queried records.
- Maintain consistent timestamps.
- Protect sensitive farmer information.
- Maintain reliable financial references.
- Support historical payment records.
- Prevent duplicate disbursement processing.

PostgreSQL Row-Level Security may be used as an additional tenant-isolation safeguard, alongside explicit authorization and tenant-scoped queries in the backend.

---

## 10. Security Requirements

F-Pay handles personal information and financial instructions.

Security must be considered a core requirement.

The system must implement:

- Secure authentication.
- Role-based authorization.
- Company-level tenant isolation.
- Password hashing.
- Secure session management.
- Strong secret management.
- HTTPS.
- API rate limiting.
- Request validation.
- SQL injection prevention.
- Secure bank integration credentials.
- Webhook signature verification where supported.
- Idempotent financial operations.
- Audit logging.
- Database backups.
- Controlled administrative access.
- Protection against unauthorized payment approvals.

Payment initiation and approval must be separated according to company-configured authorization policies.

The system must not expose banking credentials or payment-provider secrets to the frontend or USSD gateway.

Applicable Kenyan data protection, banking, payment-service, and contractual requirements must be assessed before production deployment.

---

## 11. Proposed Repository Structure

The following is the intended logical organization. It should be aligned with the actual repository before implementation.

```text
F-pay/
│
├── backend/
│   ├── cmd/
│   │   └── api/
│   │
│   ├── internal/
│   │   ├── auth/
│   │   ├── company/
│   │   ├── tenant/
│   │   ├── farmer/
│   │   ├── delivery/
│   │   ├── payment/
│   │   ├── disbursement/
│   │   ├── reconciliation/
│   │   ├── ussd/
│   │   ├── notification/
│   │   ├── audit/
│   │   ├── subscription/
│   │   └── reporting/
│   │
│   ├── migrations/
│   ├── pkg/
│   ├── tests/
│   ├── go.mod
│   └── README.md
│
├── bff/
│   └── Next.js server-side BFF
│
├── frontend/
│   ├── app/
│   ├── components/
│   ├── features/
│   ├── hooks/
│   ├── lib/
│   └── types/
│
├── docs/
│   ├── ARCHITECTURE.md
│   ├── DATABASE.md
│   ├── API.md
│   ├── USSD.md
│   ├── PAYMENT_FLOW.md
│   ├── TENANCY.md
│   └── SECURITY.md
│
├── deployment/
│
├── scripts/
│
├── .env.example
├── .gitignore
└── README.md
```

---

## 12. Development Roadmap

Implementation should proceed incrementally.

### Phase 1: Foundation

- Establish the Go backend.
- Establish PostgreSQL.
- Configure database migrations.
- Establish Next.js frontend.
- Implement the BFF.
- Configure environment management.
- Implement health checks.
- Establish API communication.

**Completion criteria:** All application components communicate successfully.

### Phase 2: Multi-Tenant Foundation

- Company registration.
- Company administration.
- Tenant identification.
- Company-scoped database access.
- Company user management.
- Role-based access control.
- Tenant isolation tests.

**Completion criteria:** Two or more companies can use the platform without accessing each other's records.

### Phase 3: Farmer Management

- Farmer registration.
- Farmer profiles.
- Farmer identification.
- Bank account management.
- Company-specific farmer numbers.
- Farmer search and filtering.
- Farmer portal authentication.

**Completion criteria:** Each company can independently manage its farmers.

### Phase 4: Delivery Management

- Produce configuration.
- Delivery registration.
- Delivery validation.
- Delivery history.
- Delivery adjustments.
- Delivery reports.

**Completion criteria:** Delivery records are reliably associated with the correct farmer and company.

### Phase 5: Payment Calculation

- Payment configuration.
- Payment periods.
- Payment eligibility.
- Produce-based calculations.
- Deduction management.
- Payment statements.
- Historical payment calculations.

**Completion criteria:** The system can generate correct and explainable farmer payment calculations.

### Phase 6: Payment Scheduling and Disbursement

- Payment batch generation.
- Batch validation.
- Approval workflows.
- Bank integration abstraction.
- Disbursement submission.
- Callback verification.
- Duplicate-payment protection.
- Reconciliation.
- Failed-payment management.

**Completion criteria:** An authorized company can process and reconcile a payment batch using an approved bank integration or sandbox.

### Phase 7: USSD Integration

- USSD provider integration.
- Session management.
- Farmer identification.
- Delivery inquiries.
- Payment inquiries.
- Payment history.
- Error handling.

**Completion criteria:** Farmers can access authorized account information using feature phones.

### Phase 8: Notifications and Audit

- SMS integration.
- Payment notifications.
- Delivery notifications.
- Administrative audit records.
- Financial audit records.
- Audit reports.

**Completion criteria:** Important operations are traceable and farmers receive relevant notifications.

### Phase 9: SaaS Operations


### Phase 10: Production Readiness

- Automated testing.
- Integration testing.
- Payment security testing.
- Tenant-isolation testing.
- Logging.
- Deployment automation.
- Operational documentation.

**Completion criteria:** The platform is ready for controlled production pilots.

---

## 13. Testing Requirements

The following areas require automated tests:

### Authentication and Authorization
- Login and logout.
- Token/session validation.
- Role permissions.
- Unauthorized access.
- Company isolation.

### Farmer Management
- Farmer registration.
- Duplicate identification handling.
- Company-specific farmer numbers.
- Farmer record access.

### Deliveries
- Valid delivery creation.
- Invalid quantities.
- Unauthorized modifications.
- Delivery corrections.
- Load testing.
- Database backup procedures.
- Monitoring.
- Historical record integrity.

- Tenant usage reporting.

**Completion criteria:** F-Pay can onboard and independently manage multiple paying companies.
### Payment Calculations
- Correct produce-based calculations.

- Deductions.
- Payment eligibility.
- Payment-period boundaries.
- Decimal precision.
- Recalculation and adjustment handling.


### Disbursements
- Duplicate submission prevention.

- Idempotency.
- Bank timeouts.
- Failed payments.

- Partial batch success.
- Callback verification.
- Reconciliation.
- Payment reversals.

### USSD
- Session continuation.
- Session expiration.

- Invalid inputs.
- Farmer identification.
- Tenant isolation.
- Unauthorized access.

### SaaS
- Company onboarding.
- Subscription enforcement.
- Company suspension.
- Tenant data isolation.

---

## 14. Development Principles

F-Pay must be developed as a financial and agricultural operations platform, not as a collection of unrelated CRUD modules.

Non-negotiable principles:

1. Go is the authoritative backend.
2. PostgreSQL is the source of truth.
3. All company-owned records must be tenant-scoped.
4. Financial calculations must be performed on the backend.
5. The BFF must not duplicate business rules.
6. USSD must reuse the same business services.
7. Bank integrations must use verified provider responses.
8. Financial operations must be auditable.
9. Duplicate disbursements must be prevented.
10. Failed operations must never be reported as successful.
11. Existing working functionality must not be replaced without inspection.
12. Features must be tested before being declared complete.
13. No unnecessary microservices or infrastructure should be introduced.
14. No AI or blockchain dependency is required.

---

## 15. Current Project Status

F-Pay is transitioning from its original single-domain farmer payment concept into a multi-tenant agricultural payment SaaS platform.


The new architecture and functional requirements must be established before implementation is considered complete.


| Component | Intended technology / status |

|---|---|
| Core backend | Go |
| Database | PostgreSQL |
| Backend for Frontend | Next.js server-side BFF |

| Web frontend | Next.js |

| USSD | Planned integration |
| Bank disbursement | Planned integration |
| SMS | Planned integration |
| Multi-company tenancy | Core architectural requirement |

| SaaS subscriptions | Planned capability |

A planned feature must not be represented as implemented until it has been developed and verified.

---

## 16. Long-Term Vision

F-Pay starts with a practical problem: helping agricultural companies pay their farmers accurately, securely and on time.

Its long-term objective is to become an agricultural payment and farmer management infrastructure platform that supports different companies, agricultural sectors and regions.

The platform should make it possible for an agricultural organization to manage its farmer network, account for produce supplied, calculate earnings and execute authorized payments through one reliable system.

**F-Pay: Connecting Agricultural Companies, Farmers and Payments.**

