# Implemented API: Company Registration and Platform Approval

**Status:** Company self-registration, platform administrator approval and rejection.

All company admin users sign in through the same `POST /auth/login` form and BFF login route. A company created by registration starts as `PENDING` and cannot sign in until a platform administrator approves it.

The browser calls these endpoints through the Next.js BFF. The browser never calls Go directly.

## 1. Public company registration

`POST /api/v1/auth/register-company`

No token is required. Rate-limited per client IP.

```json
{
  "company_name": "New Sugar Ltd",
  "registration_number": "REG-NEW-001",
  "county": "Kakamega",
  "contact_person": "Jane Wanjiru",
  "company_email": "info@newsugar.co.ke",
  "company_phone": "+254711000222",
  "full_name": "Jane Admin",
  "email": "jane@newsugar.co.ke",
  "password": "choose-a-strong-password"
}
```

- Required: `company_name` (max 200), `full_name` (max 200), `email`, `password` (8 to 72 characters).
- Optional: `registration_number` (unique where supplied), `county`, `contact_person`, `company_email`, `company_phone`.
- Creates a `PENDING` company, the admin user with role `COMPANY_ADMIN`, and their membership.
- Audit action: `COMPANY_REGISTERED`.
- Success: `201` with `company_id`, `company_name`, `status: "PENDING"`, `admin_email`. No tokens are issued.
- Errors: `422 VALIDATION_ERROR`, `409 EMAIL_EXISTS`, `409 REGISTRATION_NUMBER_EXISTS`.

### Login before approval

`POST /api/v1/auth/login` with the registered email and password returns `403 COMPANY_PENDING_APPROVAL` while the company is `PENDING`. A rejected company (`INACTIVE`) returns `403 NO_ACTIVE_COMPANY` for that user. Wrong credentials still return `401 INVALID_CREDENTIALS`.

## 2. Platform administrator endpoints

All routes require a Bearer access token whose user is in `platform_admins`. A company role does not grant access. Platform endpoints do not require a company context.

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/platform/companies` | List companies (`status`, `q`, `page`, `limit`) |
| POST | `/platform/companies/{id}/approve` | Approve a `PENDING` company |
| POST | `/platform/companies/{id}/reject` | Reject a `PENDING` company (reason required) |

Company object:

```json
{
  "id": "uuid",
  "name": "New Sugar Ltd",
  "registration_number": "REG-NEW-001",
  "email": "info@newsugar.co.ke",
  "phone": "+254711000222",
  "county": "Kakamega",
  "contact_person": "Jane Wanjiru",
  "status": "PENDING",
  "rejection_reason": null,
  "admin_name": "Jane Admin",
  "admin_email": "jane@newsugar.co.ke",
  "created_at": "2026-12-17T09:00:00Z",
  "updated_at": "2026-12-17T09:00:00Z"
}
```

- Approve sets status `ACTIVE`. Optional body: `{ "reason": "Documents checked" }`. Audit action: `COMPANY_APPROVED`.
- Reject sets status `INACTIVE` and stores `rejection_reason`. Body: `{ "reason": "Incomplete documents" }` (required, max 500). Audit action: `COMPANY_REJECTED`.
- Only `PENDING` companies can be approved or rejected; other states return `409 INVALID_COMPANY_STATUS`.
- Errors: `401 UNAUTHORIZED`, `403 FORBIDDEN`, `404 COMPANY_NOT_FOUND`, `409 INVALID_COMPANY_STATUS`, `422 VALIDATION_ERROR`.

## 3. Platform administrator bootstrap

- Development seed (`backend/cmd/seed`) adds the seeded admin user to `platform_admins` unless `SEED_PLATFORM_ADMIN=false`.
- Production: insert the user ID into `platform_admins` with a controlled database script. There is no public endpoint to grant platform administrator access.

## 4. Frontend and BFF

- `/register` — public company registration form. On success it tells the user to sign in after approval.
- `/login` — the same sign in form for company users and platform administrators. After login the user goes to `/farmers`, or `/platform` for a platform administrator with no company.
- `/platform` — platform approval console (approve/reject companies with status filter and search).
- Redirects: `frontend/middleware.ts` sends signed-in users away from `/login` and `/register`, and sends signed-out users to `/login` for console pages.
- BFF routes: `POST /api/auth/register-company`, `GET /api/platform/companies`, `POST /api/platform/companies/[id]/approve`, `POST /api/platform/companies/[id]/reject`.
