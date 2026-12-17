# Implemented API: Farmer Management

**Status:** Farmer management slice including bank accounts. Covers farmer registration, company-farmer relationships, search, duplicate check, update with audit reason, deactivation, and encrypted bank accounts with verification and primary selection.

**Not in this slice yet:** operational locations, national ID capture, farmer portal access, delivery/payment history endpoints.

All endpoints are under `/api/v1` and require a Bearer access token with a company context (`select-company`). All queries are scoped to the company in the token. The browser calls these endpoints through the Next.js BFF at `/api/farmers/*`.

## Permissions

| Permission | Roles |
|---|---|
| `farmers.view` | `COMPANY_ADMIN`, `FINANCE_MANAGER`, `FINANCE_APPROVER`, `FARMER_REGISTRATION_OFFICER`, `DELIVERY_OFFICER`, `AUDITOR` |
| `farmers.manage` | `COMPANY_ADMIN`, `FARMER_REGISTRATION_OFFICER` |
| `bank_accounts.view` | `COMPANY_ADMIN`, `FINANCE_MANAGER`, `FINANCE_APPROVER`, `FARMER_REGISTRATION_OFFICER`, `AUDITOR` |
| `bank_accounts.manage` | `COMPANY_ADMIN`, `FINANCE_MANAGER`, `FARMER_REGISTRATION_OFFICER` |

Missing permission returns `403 FORBIDDEN`. Missing company context returns `403 COMPANY_CONTEXT_REQUIRED`.

## 1. Data model

- A farmer has a global identity row (`farmers`) and one company relationship (`company_farmers`) per company.
- The company relationship holds the company-specific `farmer_number`, `registration_date`, `status` and `assigned_officer_id`.
- `farmer_number` is unique inside one company. Two companies can use the same farmer number independently.
- Registering a farmer in a company creates a new global farmer row. Cross-company identity linking is not enabled yet, because matching by name or phone alone must not merge records automatically.
- Statuses: `ACTIVE`, `INACTIVE`, `SUSPENDED`, `PENDING_VERIFICATION`.

Farmer response object:

```json
{
  "farmer_id": "uuid",
  "company_farmer_id": "uuid",
  "farmer_number": "FARM-001",
  "first_name": "John",
  "middle_name": "Mwangi",
  "last_name": "Kamau",
  "full_name": "John Mwangi Kamau",
  "primary_phone": "+254700000000",
  "secondary_phone": null,
  "date_of_birth": "1980-01-02",
  "gender": "MALE",
  "status": "ACTIVE",
  "registration_date": "2026-12-16",
  "assigned_officer_id": null,
  "created_at": "2026-12-16T10:00:00Z",
  "updated_at": "2026-12-16T10:00:00Z"
}
```

Use `company_farmer_id` as `{id}` in `/farmers/{id}` routes.

## 2. Endpoints

### 2.1 List and search farmers

`GET /farmers?q=&status=&page=&limit=`

- `q` — optional search text (max 100 characters) over names, farmer number and primary phone. Wildcards `%` and `_` are treated as text.
- `status` — optional status filter.
- `page` default `1`; `limit` default `20`, max `100`.
- Returns `200` with paginated `data`.

### 2.2 Register farmer

`POST /farmers`

```json
{
  "first_name": "John",
  "middle_name": "Mwangi",
  "last_name": "Kamau",
  "primary_phone": "+254700000000",
  "secondary_phone": "+254700000001",
  "date_of_birth": "1980-01-02",
  "gender": "MALE",
  "farmer_number": "FARM-001"
}
```

- `first_name` and `last_name` are required (max 100 characters).
- `farmer_number` is required (max 100 characters), unique in the company.
- Phones are optional and must be E.164 (`+` and 8 to 15 digits).
- `date_of_birth` is optional (`YYYY-MM-DD`, not in the future).
- On success: `201` with the farmer object. Audit action: `FARMER_REGISTERED`.
- Errors: `422 VALIDATION_ERROR`, `409 FARMER_NUMBER_EXISTS`, `409 FARMER_PHONE_EXISTS` (same primary phone already exists in this company).

### 2.3 Check duplicate phone

`POST /farmers/check-duplicate`

```json
{ "primary_phone": "+254700000000" }
```

Returns `200`:

```json
{ "has_duplicate": true, "matches": [ /* farmer objects in this company */ ] }
```

The check only searches the current company. It never reveals whether a phone exists in another company. A match does not merge or change records.

### 2.4 Retrieve farmer

`GET /farmers/{id}` — returns one farmer relationship in the current company, or `404 FARMER_NOT_FOUND`.

### 2.5 Update farmer

`PATCH /farmers/{id}`

Provide one or more of `first_name`, `middle_name`, `last_name`, `primary_phone`, `secondary_phone`, `date_of_birth`, `gender`, plus a required `reason` (max 500 characters). An empty string clears an optional field.

- `reason` is required so every identity change has an audit reason.
- Audit action: `FARMER_UPDATED` with previous and new values; phone numbers in audit values are masked.
- Errors: `422 VALIDATION_ERROR`, `409 FARMER_PHONE_EXISTS`, `404 FARMER_NOT_FOUND`.

### 2.6 Deactivate farmer

`POST /farmers/{id}/deactivate`

Optional body: `{ "reason": "Left the cooperative" }`.

Sets the company relationship status to `INACTIVE`. Audit action: `FARMER_DEACTIVATED`. Returns `409 FARMER_INACTIVE` when already inactive and `404 FARMER_NOT_FOUND` for unknown or other-company IDs.

## 3. Farmer bank accounts

All routes are scoped to the company and the farmer relationship `{id}` (the `company_farmer_id`).

| Method | Endpoint | Permission |
|---|---|---|
| GET | `/farmers/{id}/bank-accounts` | `bank_accounts.view` |
| POST | `/farmers/{id}/bank-accounts` | `bank_accounts.manage` |
| PATCH | `/farmers/{id}/bank-accounts/{accountId}` | `bank_accounts.manage` |
| POST | `/farmers/{id}/bank-accounts/{accountId}/verify` | `bank_accounts.manage` |
| POST | `/farmers/{id}/bank-accounts/{accountId}/set-primary` | `bank_accounts.manage` |

Bank account response object (the raw account number is never returned):

```json
{
  "id": "uuid",
  "company_farmer_id": "uuid",
  "bank_name": "Equity Bank",
  "bank_code": "068",
  "account_name": "John Kamau",
  "account_number_masked": "****6789",
  "branch_name": "Nairobi",
  "verification_status": "PENDING",
  "is_primary": true,
  "verified_at": null,
  "created_at": "2026-12-17T09:00:00Z",
  "updated_at": "2026-12-17T09:00:00Z"
}
```

### 3.1 Add bank account

`POST /farmers/{id}/bank-accounts`

```json
{
  "bank_name": "Equity Bank",
  "bank_code": "068",
  "account_name": "John Kamau",
  "account_number": "0123456789",
  "branch_name": "Nairobi",
  "is_primary": false
}
```

- Required: `bank_name` (max 150), `account_name` (max 200), `account_number` (4 to 20 digits). Optional: `bank_code` (max 50), `branch_name` (max 150), `is_primary`.
- The account number is encrypted with AES-256-GCM before storage and gets a keyed HMAC fingerprint. The plaintext number is never stored or returned.
- The first account for a farmer becomes primary automatically; `is_primary: true` replaces the current primary.
- New accounts start as `PENDING` verification. Audit action: `BANK_ACCOUNT_ADDED` (masked number only).
- Errors: `422 VALIDATION_ERROR`, `404 FARMER_NOT_FOUND`, `409 BANK_ACCOUNT_EXISTS` (same account already on this farmer).

### 3.2 Update bank account

`PATCH /farmers/{id}/bank-accounts/{accountId}`

Use this endpoint to fix a wrong account number, account name or other bank details. Provide one or more of `bank_name`, `bank_code`, `account_name`, `account_number`, `branch_name`, plus a required `reason` (max 500 characters). At least one field is required in addition to `reason`.

```json
{
  "account_name": "John Kamau Mwangi",
  "account_number": "0123459999",
  "reason": "Wrong account number on the farmer form"
}
```

- `bank_name` (max 150) and `account_name` (max 200) cannot be empty when supplied.
- `account_number` must be 4 to 20 digits when supplied. It is encrypted again and gets a new keyed HMAC fingerprint. The plaintext number is never stored or returned.
- An empty `bank_code` or `branch_name` clears that field.
- **Verification reset:** changing the account number to a different value resets `verification_status` to `PENDING` and clears `verified_at`. The account must be verified again before it is treated as verified. Sending the same account number keeps the current verification status.
- Changing only `bank_name`, `account_name`, `bank_code` or `branch_name` does not change `verification_status` or `verified_at`. A verified account stays verified after a name-only change.
- Audit action: `BANK_ACCOUNT_UPDATED` with the `reason`, masked account numbers in the previous and new values, and the other changed fields.
- Errors: `422 VALIDATION_ERROR` (missing reason, no fields, bad account number, text too long), `404 FARMER_NOT_FOUND` or `404 BANK_ACCOUNT_NOT_FOUND`, `409 BANK_ACCOUNT_EXISTS` (the new account number is already on this farmer).

### 3.3 Verify bank account

`POST /farmers/{id}/bank-accounts/{accountId}/verify`

Sets `verification_status` to `VERIFIED` and records `verified_at`. Use this again after an account number change resets an account to `PENDING`. Audit action: `BANK_ACCOUNT_VERIFIED`. Returns `409 BANK_ACCOUNT_ALREADY_VERIFIED` if already verified.

### 3.4 Set primary bank account

`POST /farmers/{id}/bank-accounts/{accountId}/set-primary`

Marks the account primary and clears the previous primary in one transaction. Audit action: `BANK_ACCOUNT_PRIMARY_CHANGED`. Calling it again for the current primary succeeds without a new audit row.

Unknown accounts, accounts under another farmer, or farmers in another company return `404 FARMER_NOT_FOUND` or `404 BANK_ACCOUNT_NOT_FOUND`.

## 4. Frontend

- Screen: `/farmers` in `frontend/app/(console)/farmers/`. Farmer details include a bank accounts section: masked list, add form, **Edit**, mark verified and set primary.
- **Edit action:** each bank account has an **Edit** button that opens an inline form. Staff can change the bank name, account name, bank code, branch or enter a new account number, and must enter a reason. The current account number is never shown; leaving the new account number blank keeps the current number. The form sends `PATCH /api/farmers/[id]/bank-accounts/[accountId]`. After a new account number is saved, the UI shows the account as `Pending verification` again and the success message says verification is pending. No change or an empty reason shows an error and sends nothing.
- BFF routes: `GET|POST /api/farmers`, `GET|PATCH /api/farmers/[id]`, `POST /api/farmers/[id]/deactivate`, `POST /api/farmers/check-duplicate`, `GET|POST /api/farmers/[id]/bank-accounts`, `PATCH /api/farmers/[id]/bank-accounts/[accountId]`, `POST /api/farmers/[id]/bank-accounts/[accountId]/verify`, `POST /api/farmers/[id]/bank-accounts/[accountId]/set-primary`.
- The BFF only forwards requests and keeps the session cookies; all rules stay in Go.
