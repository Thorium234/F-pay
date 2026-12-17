# API_SPEC.md

# F-Pay API Specification

**Product:** F-Pay  
**API version:** v1  
**Status:** Proposed specification  
**Backend:** Go  
**Framework:** Gin (subject to existing repository review)  
**Database:** PostgreSQL  
**Frontend:** Next.js + TypeScript  
**Architecture:** Go modular monolith with Next.js Backend-for-Frontend (BFF)  
**Initial market:** Kenya  
**Default currency:** KES

---

# 1. Purpose

This document defines the API contract for F-Pay.

F-Pay is a multi-tenant agricultural payments and farmer management SaaS platform.

Agricultural companies use F-Pay to:

- Register and manage farmers.
- Manage company locations and collection centers.
- Record agricultural deliveries.
- Configure crop payment rates.
- Manage farmer deductions and advances.
- Create payment periods.
- Calculate farmer earnings.
- Generate payment batches.
- Review and approve payments.
- Initiate bank disbursements.
- Reconcile bank transactions.
- Notify farmers about payment progress.
- Provide farmers with account information through web and USSD.

The API must support multiple agricultural companies without exposing one company's information to another.

This document must be implemented alongside `README.md`, `PROJECT_SPEC.md`, and `DATABASE_SCHEMA.md`.

Before implementation, inspect the existing repository and preserve working endpoints and functionality where possible.

---
# 2. API architecture


## 2.1 Responsibilities


### Go backend

The Go backend is the authoritative API.

It owns:

- Authentication and authorization.
- Company tenant isolation.
- Farmer management.
- Agricultural operations.
- Delivery validation.
- Payment rate management.
- Payment calculations.
- Payment periods.
- Payment batch preparation.
- Approval workflows.
- Bank disbursement orchestration.
- Reconciliation.
- Audit logging.
- USSD business operations.
- SaaS subscription enforcement.
The Next.js Backend-for-Frontend is the single client-facing mediator for the web app, SMS client views/actions and the future React Native app. Go remains authoritative for all business rules and SMS delivery. See `docs/architecture/0001-bff-single-mediator.md`.

It may handle:

- Client session management (web cookies and CSRF; bearer-token channel for React Native later).
- Secure forwarding of requests to Go.
- Response shaping for client screens.
- CSRF protection where applicable.
- Client-facing request validation.
- Aggregating multiple Go API responses when appropriate.
- Exposing SMS notification/template views and actions to clients.

It must not:

- Calculate farmer earnings independently.
- Approve payment batches independently.
- Store authoritative payment balances.
- Read the core database or bypass Go authorization.
- Send SMS or hold SMS/payment provider credentials; Go owns SMS outbox, worker and provider adapter.
- Communicate directly with bank APIs to initiate company disbursements.
- Invent successful transaction statuses.

### External integrations

External integrations include:

- Banks and approved payment providers.
- SMS providers.
- USSD providers.
- Optional identity verification providers.

External providers must communicate with controlled Go integration endpoints.

---

# 3. API base URLs

Development:

```text
Go backend:
http://localhost:8080/api/v1

Next.js frontend:
http://localhost:3000

Next.js BFF:
http://localhost:3000/api
```

Production example:

```text
Go backend:
https://api.example.com/api/v1

Frontend:
https://app.example.com

BFF:
https://app.example.com/api
```

Actual production domains must be configured through environment variables.

---

# 4. API conventions

## 4.1 HTTP methods

| Method | Purpose |
|---|---|
| GET | Retrieve records |
| POST | Create records or execute controlled operations |
| PUT | Replace a resource where appropriate |
| PATCH | Partially update a resource |
| DELETE | Delete eligible non-financial resources |

Completed financial records must not be physically deleted through ordinary API endpoints.

Financial corrections must use explicit adjustment, reversal, or cancellation workflows.

## 4.2 Resource naming

Use lowercase plural resource names.

Examples:

```text
/farmers
/deliveries
/payment-periods
/payment-batches
/disbursements
```

Use nested resources when the parent relationship is important.

Example:

```text
/companies/{companyId}/farmers
```

The company ID in a URL is a resource selector, not proof of authorization. Go must verify the authenticated user's membership and permissions.

## 4.3 JSON format

Use JSON for request and response bodies.

Example:

```json
{
  "first_name": "John",
  "last_name": "Kamau",
  "primary_phone": "+254700000000"
}
```

Use ISO 8601 timestamps.

Example:

```text
2026-12-17T10:30:00Z
```

Use ISO 8601 dates for date-only fields.

Example:

```text
2026-12-17
```

## 4.4 Monetary values

All API monetary values must use integer minor units.

Example:

```json
{
  "amount_minor": 25050,
  "currency": "KES",
  "formatted_amount": "KES 250.50"
}
```

The authoritative value is `amount_minor`.

`formatted_amount` is optional presentation data and must not be used for calculations.

Never use floating-point numbers for money.

## 4.5 Pagination

List endpoints must support pagination.

Recommended query parameters:

```text
?page=1&limit=20
```

Optional filters:

```text
?search=john
?status=ACTIVE
?from=2026-01-01
?to=2026-12-31
?sort_by=created_at
?sort_order=desc
```

Maximum page size: 100 records unless a specific endpoint documents a different limit.

Example response:

```json
{
  "success": true,
  "data": [],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 120,
    "total_pages": 6
  }
}
```

For large financial exports, use asynchronous export jobs rather than returning unlimited records.

---

# 5. Standard response format

## 5.1 Successful response

```json
{
  "success": true,
  "message": "Farmer registered successfully.",
  "data": {
    "id": "uuid",
    "farmer_number": "FARM-001"
  }
}
```

## 5.2 Validation error

```json
{
  "success": false,
  "message": "Validation failed.",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": {
      "primary_phone": "Invalid phone number."
    }
  }
}
```

## 5.3 Authorization error

```json
{
  "success": false,
  "message": "You are not authorized to perform this action.",
  "error": {
    "code": "FORBIDDEN"
  }
}
```

## 5.4 Server error

```json
{
  "success": false,
  "message": "An unexpected error occurred.",
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "request_id": "request-uuid"
  }
}
```

Never expose:

- Database errors.
- SQL queries.
- Stack traces.
- Authentication secrets.
- Bank credentials.
- Internal provider tokens.

---

# 6. HTTP status codes

| Code | Meaning |
|---|---|
| 200 | Successful request |
| 201 | Resource created |
| 202 | Request accepted for asynchronous processing |
| 204 | Successful request with no response body |
| 400 | Invalid request |
| 401 | Unauthenticated |
| 403 | Authenticated but unauthorized |
| 404 | Resource not found |
| 409 | Conflict with current resource state |
| 422 | Validation or business-rule failure |
| 429 | Rate limit exceeded |
| 500 | Internal server error |
| 502 | External provider error |
| 503 | Service unavailable |
| 504 | External provider timeout |

Do not return HTTP 200 for failed financial operations.

---

# 7. Authentication and session management

## 7.1 Authentication endpoints

| Method | Endpoint | Description |
|---|---|---|
| POST | `/auth/login` | Authenticate user |
| POST | `/auth/logout` | End current session |
| POST | `/auth/refresh` | Refresh authentication |
| POST | `/auth/forgot-password` | Request password recovery |
| POST | `/auth/reset-password` | Reset password |
| POST | `/auth/verify-email` | Verify email |
| POST | `/auth/verify-phone` | Verify phone |
| GET | `/auth/me` | Retrieve authenticated user |

### Login request

```json
{
  "email": "admin@example.com",
  "password": "example-password"
}
```

### Login response

```json
{
  "success": true,
  "data": {
    "user": {
      "id": "uuid",
      "full_name": "Company Administrator",
      "email": "admin@example.com"
    },
    "companies": [
      {
        "id": "company-uuid",
        "name": "Example Agricultural Company"
      }
    ],
    "access_token": "example-token",
    "expires_in": 900
  }
}
```

Security requirements:

- Use short-lived access tokens or an appropriately secured session.
- Refresh tokens must be rotated and revocable.
- Never log credentials or tokens.
- Prefer secure, HttpOnly, SameSite cookies for browser sessions managed through the BFF.
- Protect cookie-authenticated state-changing requests against CSRF.
- Apply login rate limiting.
- Support account lockout or progressive throttling.
- Validate token issuer, audience, expiry, and signature.

The exact token delivery strategy must be consistent across the Go backend and Next.js BFF.

## 7.2 Company context

### Endpoint

```http
POST /auth/select-company
```

Request:

```json
{
  "company_id": "company-uuid"
}
```

The backend must verify that the authenticated user belongs to the requested company.

The selected company context must be securely represented in the resulting session or access token.

Never accept an arbitrary company ID as proof of membership.

## 7.3 Current user permissions

```http
GET /auth/me/permissions
```

Example response:

```json
{
  "success": true,
  "data": {
    "company_id": "company-uuid",
    "roles": [
      "FINANCE_MANAGER"
    ],
    "permissions": [
      "farmer.view",
      "payment.calculate",
      "payment_batch.create"
    ]
  }
}
```

The frontend may use permissions to control visibility, but Go must enforce them on every protected request.

---

# 8. Platform administration

Platform administration is separate from company administration.

## 8.1 Company management

| Method | Endpoint | Permission |
|---|---|---|
| GET | `/platform/companies` | platform.companies.view |
| POST | `/platform/companies` | platform.companies.create |
| GET | `/platform/companies/{id}` | platform.companies.view |
| PATCH | `/platform/companies/{id}` | platform.companies.update |
| POST | `/platform/companies/{id}/activate` | platform.companies.manage |
| POST | `/platform/companies/{id}/suspend` | platform.companies.manage |

Company suspension must not delete financial records.

## 8.2 Platform dashboard

```http
GET /platform/dashboard
```

Possible metrics:

- Registered companies.
- Active companies.
- Total registered farmers.
- Active subscriptions.
- Payment batches processed.
- System-level operational statistics.

Platform dashboard access must not imply unrestricted access to individual farmer banking information.

---

# 9. Company management

## 9.1 Company profile

| Method | Endpoint | Description |
|---|---|---|
| GET | `/company` | Current company profile |
| PATCH | `/company` | Update company profile |
| GET | `/company/settings` | Retrieve settings |
| PATCH | `/company/settings` | Update settings |
| GET | `/company/locations` | List locations |
| POST | `/company/locations` | Create location |
| GET | `/company/locations/{id}` | Retrieve location |
| PATCH | `/company/locations/{id}` | Update location |
| POST | `/company/locations/{id}/deactivate` | Deactivate location |

Company settings must be validated against a known configuration schema. Do not permit arbitrary configuration changes that can bypass security or financial controls.

## 9.2 Company users

| Method | Endpoint | Description |
|---|---|---|
| GET | `/company/users` | List company users |
| POST | `/company/users` | Invite or add user |
| GET | `/company/users/{id}` | Retrieve company user |
| PATCH | `/company/users/{id}` | Update company user |
| POST | `/company/users/{id}/deactivate` | Deactivate membership |
| GET | `/company/users/{id}/roles` | Retrieve roles |
| PUT | `/company/users/{id}/roles` | Assign roles |

Role assignments must be validated against the authenticated user's permissions.

---

# 10. Farmer management

## 10.1 Farmer endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/farmers` | List company farmers |
| POST | `/farmers` | Register farmer |
| GET | `/farmers/{id}` | Retrieve farmer |
| PATCH | `/farmers/{id}` | Update farmer |
| POST | `/farmers/{id}/deactivate` | Deactivate farmer |
| GET | `/farmers/{id}/deliveries` | Farmer delivery history |
| GET | `/farmers/{id}/payments` | Farmer payment history |
| GET | `/farmers/{id}/balance` | Farmer payment and deduction summary |
| GET | `/farmers/{id}/bank-accounts` | List authorized bank account details |
| POST | `/farmers/{id}/bank-accounts` | Add bank account |
| PATCH | `/farmers/{id}/bank-accounts/{accountId}` | Update bank account |
| POST | `/farmers/{id}/bank-accounts/{accountId}/verify` | Verify account |
| POST | `/farmers/{id}/bank-accounts/{accountId}/set-primary` | Set primary account |

The API must resolve farmer records through the current company's `company_farmers` relationship.

Do not expose global farmer information to unrelated companies.

## 10.2 Register farmer

```http
POST /farmers
```

Request:

```json
{
  "first_name": "John",
  "middle_name": "Mwangi",
  "last_name": "Kamau",
  "primary_phone": "+254700000000",
  "date_of_birth": "1980-01-01",
  "farmer_number": "FARM-001",
  "location_id": "location-uuid"
}
```

Response:

```json
{
  "success": true,
  "message": "Farmer registered successfully.",
  "data": {
    "farmer_id": "farmer-uuid",
    "company_farmer_id": "company-farmer-uuid",
    "farmer_number": "FARM-001",
    "status": "ACTIVE"
  }
}
```

Do not return sensitive national identification or bank account data unnecessarily.

## 10.3 Farmer duplicate detection

```http
POST /farmers/check-duplicate
```

Request:

```json
{
  "primary_phone": "+254700000000",
  "national_id": "12345678"
}
```

The endpoint must be permission-restricted and must not reveal whether a person is registered with another company.

Where a potential match exists, return a controlled result and use an authorized verification or linking process.

Never expose another company's farmer record to resolve duplicates.

---

# 11. Agricultural sector and crop management

| Method | Endpoint | Description |
|---|---|---|
| GET | `/sectors` | List supported sectors |
| GET | `/crops` | List crops |
| POST | `/company/sectors` | Enable a sector for company |
| GET | `/company/sectors` | List company sectors |
| POST | `/company/crops` | Configure company crop |
| GET | `/company/crops` | List company crops |

A company must only use sectors and crops enabled for its account.

Do not hardcode sugarcane-specific assumptions into generic crop endpoints.

---

# 12. Delivery management

## 12.1 Delivery endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/deliveries` | List deliveries |
| POST | `/deliveries` | Record delivery |
| GET | `/deliveries/{id}` | Retrieve delivery |
| PATCH | `/deliveries/{id}` | Update eligible draft delivery |
| POST | `/deliveries/{id}/submit` | Submit delivery |
| POST | `/deliveries/{id}/verify` | Verify delivery |
| POST | `/deliveries/{id}/reject` | Reject delivery |
| POST | `/deliveries/{id}/corrections` | Request correction |
| GET | `/deliveries/{id}/corrections` | View correction history |
| GET | `/deliveries/summary` | Delivery statistics |

## 12.2 Record delivery

```http
POST /deliveries
```

Request:

```json
{
  "company_farmer_id": "company-farmer-uuid",
  "crop_id": "crop-uuid",
  "location_id": "location-uuid",
  "delivery_number": "DEL-2026-0001",
  "delivery_date": "2026-12-17T09:00:00Z",
  "gross_quantity": "1250.500",
  "rejected_quantity": "20.000",
  "unit_of_measure": "KG"
}
```

Use decimal strings for quantities in API requests and responses to avoid unintended precision loss in JavaScript clients.

The backend calculates:

```text
net_quantity = gross_quantity - rejected_quantity
```

The frontend must not be trusted to supply an authoritative net quantity.

## 12.3 Verify delivery

```http
POST /deliveries/{id}/verify
```

Request:

```json
{
  "comments": "Weight verified against collection records."
}
```

A verified delivery must not be silently edited.

A correction must use the correction workflow.

---

# 13. Payment rates and deductions

## 13.1 Rate plans

| Method | Endpoint | Description |
|---|---|---|
| GET | `/payment-rate-plans` | List rate plans |
| POST | `/payment-rate-plans` | Create rate plan |
| GET | `/payment-rate-plans/{id}` | Retrieve rate plan |
| PATCH | `/payment-rate-plans/{id}` | Update eligible draft plan |
| GET | `/payment-rate-plans/{id}/versions` | List versions |
| POST | `/payment-rate-plans/{id}/versions` | Create version |
| POST | `/payment-rate-versions/{id}/submit` | Submit for approval |
| POST | `/payment-rate-versions/{id}/approve` | Approve version |

### Create rate version

```http
POST /payment-rate-plans/{id}/versions
```

Request:

```json
{
  "rate_per_unit_minor": 45000,
  "currency": "KES",
  "unit_of_measure": "TONNE",
  "effective_from": "2027-01-01",
  "effective_to": null
}
```

This represents KES 450 per tonne.

Approved rate versions must not be overwritten.

## 13.2 Deduction types

| Method | Endpoint | Description |
|---|---|---|
| GET | `/deduction-types` | List deduction types |
| POST | `/deduction-types` | Create deduction type |
| PATCH | `/deduction-types/{id}` | Update eligible deduction type |
| GET | `/farmers/{id}/deductions` | View farmer deductions |
| POST | `/farmers/{id}/deductions/advances` | Record authorized advance |
| POST | `/farmers/{id}/deductions/adjustments` | Record adjustment |
| GET | `/farmers/{id}/deductions/transactions` | View deduction history |

### Record advance

```http
POST /farmers/{id}/deductions/advances
```

Request:

```json
{
  "deduction_type_id": "deduction-type-uuid",
  "amount_minor": 500000,
  "currency": "KES",
  "reference": "ADV-2026-001",
  "description": "Fertilizer advance"
}
```

The backend must validate the user's permission and update the deduction account through an atomic database transaction.

---

# 14. Payment periods

| Method | Endpoint | Description |
|---|---|---|
| GET | `/payment-periods` | List periods |
| POST | `/payment-periods` | Create period |
| GET | `/payment-periods/{id}` | Retrieve period |
| PATCH | `/payment-periods/{id}` | Update eligible draft period |
| POST | `/payment-periods/{id}/open` | Open period |
| POST | `/payment-periods/{id}/close` | Close period |
| GET | `/payment-periods/{id}/summary` | Period summary |
| GET | `/payment-periods/{id}/deliveries` | Period deliveries |
| GET | `/payment-periods/{id}/calculations` | Period calculations |

## 14.1 Create payment period

```http
POST /payment-periods
```

Request:

```json
{
  "name": "January 2027 Payment Period",
  "period_start": "2027-01-01",
  "period_end": "2027-01-31",
  "expected_payment_date": "2027-02-10"
}
```

The backend must validate overlapping periods according to the company's payment policy.

Closing a payment period must not automatically authorize bank transfers.

---

# 15. Payment calculation engine

## 15.1 Calculation endpoints

| Method | Endpoint | Description |
|---|---|---|
| POST | `/payment-periods/{id}/calculations` | Start calculation |
| GET | `/payment-periods/{id}/calculations` | List calculations |
| GET | `/payment-calculations/{id}` | Retrieve calculation |
| GET | `/payment-calculations/{id}/items` | Retrieve calculation components |
| POST | `/payment-calculations/{id}/recalculate` | Request controlled recalculation |
| POST | `/payment-calculations/{id}/approve` | Approve calculation if workflow requires it |

## 15.2 Start calculation

```http
POST /payment-periods/{id}/calculations
```

Request:

```json
{
  "rate_plan_id": "rate-plan-uuid",
  "include_verified_deliveries_only": true
}
```

Response:

```json
{
  "success": true,
  "message": "Payment calculation accepted.",
  "data": {
    "job_id": "job-uuid",
    "status": "QUEUED"
  }
}
```

Large calculations should run asynchronously.

## 15.3 Calculation result

```json
{
  "success": true,
  "data": {
    "id": "calculation-uuid",
    "farmer": {
      "id": "company-farmer-uuid",
      "farmer_number": "FARM-001",
      "name": "John Kamau"
    },
    "total_quantity": "1250.500",
    "gross_amount_minor": 5627250,
    "total_deductions_minor": 500000,
    "net_amount_minor": 5127250,
    "currency": "KES",
    "status": "CALCULATED"
  }
}
```

The backend must calculate all financial values.

The frontend must not calculate authoritative earnings independently.

## 15.4 Calculation safeguards

- Only eligible verified deliveries are included.
- Approved historical rate versions are used.
- Deductions must be supported by valid deduction records.
- Every calculation must be reproducible.
- Recalculations must preserve previous results where required.
- A calculation already included in an approved batch must not be silently changed.
- The calculation process must be idempotent or have a clear calculation-version strategy.

---

# 16. Payment batch management

## 16.1 Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/payment-batches` | List batches |
| POST | `/payment-batches` | Create batch |
| GET | `/payment-batches/{id}` | Retrieve batch |
| GET | `/payment-batches/{id}/items` | List batch items |
| POST | `/payment-batches/{id}/validate` | Validate batch |
| POST | `/payment-batches/{id}/submit` | Submit for approval |
| POST | `/payment-batches/{id}/approve` | Approve batch |
| POST | `/payment-batches/{id}/reject` | Reject batch |
| POST | `/payment-batches/{id}/cancel` | Cancel eligible batch |
| GET | `/payment-batches/{id}/approvals` | Approval history |
| GET | `/payment-batches/{id}/summary` | Batch summary |

## 16.2 Create batch

```http
POST /payment-batches
```

Request:

```json
{
  "payment_period_id": "period-uuid",
  "calculation_ids": [
    "calculation-uuid-1",
    "calculation-uuid-2"
  ]
}
```

The backend must:

1. Verify that the period belongs to the company.
2. Verify that each calculation belongs to that period and company.
3. Check that each calculation is eligible.
4. Validate beneficiary payment destinations.
5. Reject duplicate farmer entries.
6. Calculate batch totals.
7. Create immutable beneficiary snapshots.
8. Record the preparer.

## 16.3 Validate batch

```http
POST /payment-batches/{id}/validate
```

Response:

```json
{
  "success": true,
  "data": {
    "valid": false,
    "total_beneficiaries": 100,
    "total_amount_minor": 250000000,
    "errors": [
      {
        "code": "INVALID_BANK_ACCOUNT",
        "company_farmer_id": "company-farmer-uuid",
        "message": "Beneficiary account requires verification."
      }
    ],
    "warnings": []
  }
}
```

A batch with blocking errors must not be approved.

## 16.4 Approve batch

```http
POST /payment-batches/{id}/approve
```

Request:

```json
{
  "comments": "Reviewed and approved for payment."
}
```

Approval rules:

- The approver must be authorized.
- The preparer must not approve their own batch where maker-checker separation is required.
- The batch must pass validation.
- The approval must apply to the exact batch snapshot.
- Any material change requires renewed approval.

---

# 17. Bank disbursement management

## 17.1 Bank integration configuration

| Method | Endpoint | Description |
|---|---|---|
| GET | `/bank-integrations` | List integrations |
| POST | `/bank-integrations` | Configure integration |
| GET | `/bank-integrations/{id}` | Retrieve integration metadata |
| PATCH | `/bank-integrations/{id}` | Update integration |
| POST | `/bank-integrations/{id}/test` | Test connectivity |
| POST | `/bank-integrations/{id}/activate` | Activate integration |
| POST | `/bank-integrations/{id}/deactivate` | Deactivate integration |

Bank secrets must be protected and must never be returned in API responses.

## 17.2 Initiate disbursement

```http
POST /payment-batches/{id}/disburse
```

Headers:

```http
Idempotency-Key: unique-operation-key
```

Request:

```json
{
  "bank_integration_id": "integration-uuid"
}
```

Response:

```json
{
  "success": true,
  "message": "Disbursement request accepted for processing.",
  "data": {
    "batch_id": "batch-uuid",
    "status": "PROCESSING",
    "job_id": "job-uuid"
  }
}
```

HTTP `202 Accepted` should be used when processing is asynchronous.

A successful API response means the request was accepted for processing. It does not mean the farmers have received their money.

## 17.3 Disbursement status

| Method | Endpoint | Description |
|---|---|---|
| GET | `/disbursements` | List disbursements |
| GET | `/disbursements/{id}` | Retrieve disbursement |
| GET | `/payment-batches/{id}/disbursements` | List batch disbursements |
| POST | `/disbursements/{id}/check-status` | Query provider status |
| POST | `/disbursements/{id}/retry` | Request safe retry |
| GET | `/disbursements/{id}/events` | View transaction events |

A retry endpoint must not blindly submit a second bank transfer.

Before retrying:

- Determine the current provider state.
- Verify that the previous request did not succeed.
- Confirm the retry is safe.
- Enforce the required permission.
- Record the retry attempt.

Unknown transaction states must remain `UNKNOWN` or `RECONCILIATION_REQUIRED` until resolved.

## 17.4 Bank callbacks

```http
POST /integrations/banks/{provider}/callbacks
```

Callbacks must:

- Authenticate the provider.
- Validate signatures or other provider authentication.
- Validate timestamps and replay protection where supported.
- Match provider references to existing disbursements.
- Reject invalid or unrelated transactions.
- Record the event before applying a valid state transition.
- Be idempotent.
- Never trust a callback merely because it reaches the endpoint.

Do not expose this endpoint as an ordinary user-authenticated route.

---

# 18. Bank reconciliation

| Method | Endpoint | Description |
|---|---|---|
| GET | `/reconciliations` | List reconciliation runs |
| POST | `/reconciliations` | Start reconciliation |
| GET | `/reconciliations/{id}` | Retrieve reconciliation |
| GET | `/reconciliations/{id}/items` | List reconciliation items |
| POST | `/reconciliations/{id}/upload-statement` | Upload statement |
| POST | `/reconciliations/{id}/process` | Process statement |
| POST | `/reconciliations/{id}/resolve-discrepancy` | Resolve discrepancy |

Statement uploads must validate:

- File type.
- File size.
- File structure.
- Company ownership.
- Integration or account association.
- Duplicate statement imports.

Statement data must not be trusted without validation.

## 18.1 Reconciliation result

```json
{
  "success": true,
  "data": {
    "reconciliation_id": "reconciliation-uuid",
    "matched": 95,
    "unmatched": 3,
    "amount_mismatches": 1,
    "duplicates": 1,
    "status": "REQUIRES_REVIEW"
  }
}
```

Reconciliation must not automatically mark unresolved transfers as successful.

---

# 19. Farmer payment history

## 19.1 Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/farmers/{id}/payment-history` | Retrieve payment history |
| GET | `/farmers/{id}/payment-summary` | Retrieve payment summary |
| GET | `/farmers/{id}/statements` | List statements |
| GET | `/farmers/{id}/statements/{statementId}` | Retrieve statement |

## 19.2 Payment history response

```json
{
  "success": true,
  "data": [
    {
      "payment_period": "January 2027",
      "gross_amount_minor": 5627250,
      "deductions_minor": 500000,
      "net_amount_minor": 5127250,
      "currency": "KES",
      "payment_status": "COMPLETED",
      "paid_at": "2027-02-10T12:00:00Z"
    }
  ]
}
```

Farmers must only access their own authorized company relationship and financial records.

---

# 20. Notifications

| Method | Endpoint | Description |
|---|---|---|
| GET | `/notifications` | List notifications |
| GET | `/notifications/{id}` | Retrieve notification |
| POST | `/notifications/test` | Send test notification |
| POST | `/notifications/{id}/retry` | Retry eligible notification |
| GET | `/notification-templates` | List templates |
| POST | `/notification-templates` | Create template |
| PATCH | `/notification-templates/{id}` | Update template |

Internal payment notifications should be triggered by verified business events.

Examples:

- Farmer registration completed.
- Delivery verified.
- Payment calculated.
- Payment approved.
- Payment submitted to bank.
- Payment confirmed by bank.
- Payment failed.

Do not notify farmers that money has been received when the bank has only accepted a transfer request.

---

# 21. USSD API

USSD provider callbacks must be separated from normal authenticated company APIs.

## 21.1 USSD callback

```http
POST /integrations/ussd/{provider}/callback
```

Example request:

```json
{
  "session_id": "provider-session-001",
  "phone_number": "+254700000000",
  "service_code": "*123#",
  "text": ""
}
```

Example response:

```text
CON Welcome to F-Pay
1. My payment status
2. My payment history
3. My delivery summary
4. Exit
```

The exact callback format depends on the selected USSD provider.

## 21.2 USSD session requirements

- Validate provider requests.
- Apply session expiration.
- Use a secure farmer verification process.
- Avoid exposing sensitive banking details.
- Limit the information available to unauthenticated callers.
- Apply rate limiting.
- Record security-relevant session events.
- Reuse the same Go business services used by web requests.

USSD must not implement separate payment calculations.

---

# 22. Audit logs

| Method | Endpoint | Description |
|---|---|---|
| GET | `/audit-logs` | List authorized audit records |
| GET | `/audit-logs/{id}` | Retrieve audit event |
| GET | `/audit-logs/export` | Export audit history |

Audit filters:

```text
?user_id=uuid
?action=PAYMENT_BATCH_APPROVED
&entity_type=payment_batches
&from=2026-01-01
&to=2026-12-31
```

Audit logs must be read-only through ordinary application APIs.

Only authorized auditors and administrators should access them.

Audit exports must also be tenant-scoped.

---

# 23. SaaS subscription management

| Method | Endpoint | Description |
|---|---|---|
| GET | `/subscription-plans` | List available plans |
| GET | `/company/subscription` | Current company subscription |
| POST | `/company/subscription` | Start subscription |
| POST | `/company/subscription/change-plan` | Change plan |
| GET | `/company/subscription/payments` | Subscription payment history |
| POST | `/integrations/subscriptions/{provider}/callback` | Provider callback |

Subscription restrictions must be enforced by Go middleware or application services.

Do not suspend access to historical financial records merely because a subscription expires.

Define which operations become restricted when a company subscription expires.

---

# 24. Dashboard and reporting APIs

## 24.1 Company dashboard

```http
GET /dashboard
```

Possible response:

```json
{
  "success": true,
  "data": {
    "total_farmers": 1500,
    "active_farmers": 1400,
    "total_deliveries": 5000,
    "current_period": {
      "name": "January 2027",
      "total_quantity": "125000.000",
      "estimated_payments_minor": 500000000
    },
    "payment_summary": {
      "pending_minor": 100000000,
      "processing_minor": 50000000,
      "completed_minor": 350000000
    }
  }
}
```

Dashboard totals must be derived from authorized company data.

## 24.2 Reports

| Method | Endpoint | Description |
|---|---|---|
| GET | `/reports/farmers` | Farmer report |
| GET | `/reports/deliveries` | Delivery report |
| GET | `/reports/payments` | Payment report |
| GET | `/reports/deductions` | Deduction report |
| GET | `/reports/disbursements` | Disbursement report |
| GET | `/reports/reconciliation` | Reconciliation report |

Reports must support relevant date, location, crop, and status filters.

Large reports should use background jobs and downloadable files with restricted access and expiry.

---

# 25. Background jobs

Some operations are too large or unreliable to execute inside a normal HTTP request.

Use background jobs for:

- Large farmer imports.
- Delivery imports.
- Payment calculations.
- Payment batch preparation.
- Bank disbursement processing.
- Reconciliation.
- Large report generation.
- Notification delivery.

## 25.1 Job endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/jobs/{id}` | Retrieve job status |
| GET | `/jobs/{id}/result` | Retrieve completed job result |

Example response:

```json
{
  "success": true,
  "data": {
    "id": "job-uuid",
    "type": "PAYMENT_CALCULATION",
    "status": "PROCESSING",
    "progress": 65,
    "created_at": "2026-12-17T10:00:00Z"
  }
}
```

A job must be company-scoped and accessible only to authorized users.

Use a database-backed job queue initially if that meets the workload requirements. Do not introduce Redis without a concrete requirement.

---

# 26. Imports and exports

F-Pay may need to import existing company records.

## 26.1 Farmer imports

| Method | Endpoint | Description |
|---|---|---|
| POST | `/imports/farmers` | Upload farmer import |
| GET | `/imports/{id}` | Retrieve import status |
| GET | `/imports/{id}/errors` | Retrieve import errors |
| POST | `/imports/{id}/confirm` | Confirm validated import |

## 26.2 Delivery imports

| Method | Endpoint | Description |
|---|---|---|
| POST | `/imports/deliveries` | Upload delivery import |
| GET | `/imports/{id}` | Retrieve import status |
| GET | `/imports/{id}/errors` | Retrieve import errors |
| POST | `/imports/{id}/confirm` | Confirm validated import |

Imports must use validation and preview before creating production records.

Never silently skip invalid records or overwrite existing financial data.

---

# 27. Security requirements

## 27.1 Authorization

Every protected endpoint must verify:

1. User authentication.
2. Company membership where applicable.
3. Required permission.
4. Resource ownership or tenant association.
5. Valid business-state transition.

Authorization must be enforced in the Go backend.

## 27.2 Tenant isolation

Never trust a frontend-supplied `company_id`.

The selected company context must be verified against the authenticated user's membership.

Every repository operation must apply the correct tenant scope.

## 27.3 Rate limiting

Apply rate limits to:

- Login.
- Password recovery.
- Phone verification.
- Farmer duplicate detection.
- USSD callbacks.
- Bank callbacks.
- Sensitive financial operations.

## 27.4 Sensitive information

Never expose:

- Plaintext passwords.
- Full national identification numbers unnecessarily.
- Full bank account numbers unnecessarily.
- Bank integration credentials.
- Access tokens.
- Refresh tokens.
- Encryption keys.

## 27.5 Idempotency

Require idempotency for operations that can cause duplicate financial or external side effects.

At minimum:

- Bank disbursement initiation.
- Bank callback processing.
- Payment batch creation where retried requests could duplicate batches.
- Deduction transactions.
- Subscription payment callbacks.

The backend must persist and validate idempotency keys.

## 27.6 Concurrency

Use database transactions and appropriate locking for:

- Payment batch approval.
- Disbursement state changes.
- Deduction balance updates.
- Payment calculation finalization.
- Resource status transitions.

A request must not bypass a state check because another request changed the record concurrently.

---

# 28. API documentation

Use OpenAPI 3.1.

The API contract should be maintained in:

```text
docs/
└── api/
    ├── openapi.yaml
    ├── authentication.md
    ├── farmers.md
    ├── deliveries.md
    ├── payments.md
    ├── disbursements.md
    ├── reconciliation.md
    └── integrations.md
```

The OpenAPI specification must include:

- Endpoint paths.
- HTTP methods.
- Request schemas.
- Response schemas.
- Authentication requirements.
- Permission requirements.
- Error responses.
- Pagination.
- Idempotency requirements.
- Examples.

Generate or validate documentation from the actual implementation.

Do not let the OpenAPI file become a fictional contract that does not match the code.

---

# 29. Suggested Go backend organization

Use a modular monolith.

```text
backend/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── config/
│   ├── database/
│   ├── middleware/
│   ├── auth/
│   ├── companies/
│   ├── users/
│   ├── farmers/
│   ├── agriculture/
│   ├── deliveries/
│   ├── pricing/
│   ├── deductions/
│   ├── payments/
│   ├── payment_batches/
│   ├── disbursements/
│   ├── reconciliation/
│   ├── notifications/
│   ├── ussd/
│   ├── audit/
│   ├── subscriptions/
│   └── integrations/
├── migrations/
├── docs/
│   └── api/
├── tests/
├── go.mod
└── README.md
```

Adapt this to the repository's existing structure rather than restructuring blindly.

Each module should contain appropriate handlers, services, repository interfaces, and models.

Keep financial business logic in services, not HTTP handlers.

---

# 30. Suggested Next.js BFF organization

```text
frontend/
├── app/
│   ├── api/
│   │   ├── auth/
│   │   ├── farmers/
│   │   ├── deliveries/
│   │   ├── payments/
│   │   └── reports/
│   ├── dashboard/
│   ├── farmers/
│   ├── deliveries/
│   ├── payments/
│   └── settings/
├── components/
├── lib/
│   ├── api-client.ts
│   ├── auth.ts
│   ├── permissions.ts
│   └── validation/
└── types/
```

The BFF must forward authenticated requests to Go.

Do not duplicate Go's payment, authorization, or reconciliation logic in TypeScript.

---

# 31. Implementation phases

## Phase 1: API foundation

Implement:

- Health endpoint.
- Authentication.
- Company selection.
- User permissions.
- Standard response format.
- Error handling.
- Tenant middleware.
- OpenAPI foundation.

Health endpoint:

```http
GET /health
```

Readiness endpoint:

```http
GET /ready
```

Do not expose sensitive infrastructure information through public health endpoints.

## Phase 2: Company and farmer management

Implement:

- Company profile.
- Company users.
- Roles and permissions.
- Farmer registration.
- Farmer updates.
- Farmer bank accounts.

## Phase 3: Agricultural operations

Implement:

- Sectors.
- Crops.
- Locations.
- Deliveries.
- Delivery verification.
- Delivery corrections.

## Phase 4: Pricing and deductions

Implement:

- Payment rate plans.
- Rate versioning.
- Deduction types.
- Farmer advances.
- Deduction transactions.

## Phase 5: Payment engine

Implement:

- Payment periods.
- Calculation jobs.
- Calculation history.
- Calculation validation.
- Farmer payment summaries.

## Phase 6: Payment batches

Implement:

- Batch preparation.
- Validation.
- Submission.
- Approval.
- Rejection.
- Cancellation.

## Phase 7: Bank integration

Implement:

- Bank configuration.
- Disbursement orchestration.
- Idempotency.
- Provider callbacks.
- Transaction status checking.
- Reconciliation.

## Phase 8: Farmer access and communications

Implement:

- SMS.
- USSD.
- Farmer payment history.
- Farmer statements.
- Delivery summaries.

## Phase 9: SaaS and reporting

Implement:

- Subscription management.
- Usage restrictions.
- Reports.
- Exports.
- Platform administration.

---

# 32. API testing requirements

Automated tests must cover the following.

## Authentication

- Invalid credentials are rejected.
- Expired access tokens are rejected.
- Revoked refresh tokens cannot be reused.
- Users cannot select companies they do not belong to.

## Tenant isolation

- Company A cannot access Company B's farmers.
- Company A cannot access Company B's payment batches.
- Company A cannot access Company B's bank integrations.
- Company A cannot approve Company B's payments.
- Changing a URL company ID does not bypass authorization.

## Farmers

- Farmer registration works.
- Duplicate company farmer numbers are rejected.
- Cross-company data is not exposed.
- Sensitive fields are not returned unnecessarily.

## Deliveries

- Invalid quantities are rejected.
- Cross-company farmer references are rejected.
- Verified deliveries cannot be silently changed.
- Unauthorized verification is rejected.

## Calculations

- Only eligible deliveries are included.
- Correct rate versions are used.
- Deduction calculations are correct.
- Recalculation preserves historical results.
- Concurrent calculations do not create duplicate financial records.

## Payment batches

- Batch totals match batch items.
- Invalid beneficiaries prevent approval.
- Preparers cannot approve their own batches where prohibited.
- Approved batches cannot be silently modified.

## Bank operations

- Duplicate requests do not create duplicate disbursements.
- Unknown transactions are not blindly retried.
- Failed transfers are not reported as successful.
- Provider callbacks are authenticated.
- Partial success is correctly represented.
- Reconciliation detects mismatches.

---

# 33. Definition of Done

The API specification is ready for implementation when:

- [ ] Existing endpoints have been inspected.
- [ ] Existing functionality has been mapped.
- [ ] Endpoint naming is consistent.
- [ ] Authentication and company context are defined.
- [ ] Tenant isolation is enforced.
- [ ] Role permissions are defined.
- [ ] Financial operations have explicit state transitions.
- [ ] Money uses integer minor units.
- [ ] Quantities use decimal-safe representations.
- [ ] Payment operations support idempotency.
- [ ] Bank callbacks are secured.
- [ ] Reconciliation is supported.
- [ ] API tests cover critical financial scenarios.
- [ ] OpenAPI documentation matches the implemented API.

---

# 34. Final engineering directive

F-Pay must have one authoritative backend for business and financial operations.

The Go backend owns the data, rules, authorization, calculations, and transaction states.

Next.js provides the user interface and BFF.

External banks remain authoritative for their transaction outcomes.

Never report that a farmer has been paid merely because F-Pay submitted a request.

Never allow company A to access company B's records.

Never allow a payment batch to bypass its approval process.

Never implement an endpoint without checking whether an equivalent feature already exists in the repository.

**Inspect first. Preserve working functionality. Implement missing capabilities in controlled phases. Test tenant isolation and financial integrity before adding more features.**
### Next.js BFF


