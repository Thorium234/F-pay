# API changes (implementation Phase 1)

These endpoints are implemented by the Go backend in addition to the authoritative `API_SPEC.md`.
List endpoints currently return a plain array in `data`; pagination (spec section 4.5) will be added when list volumes require it. No monetary values are returned yet.

| Method | Path | Auth | Purpose |
|---|---|---|---|
| GET | `/healthz` | none | Liveness probe |
| POST | `/api/v1/auth/login` | none | Issue bearer token. Body: `email`, `password`, optional `company_id` (required when user has multiple memberships). |
| GET | `/api/v1/auth/me` | bearer | Current authenticated identity + company scope |
| POST | `/api/v1/admin/companies` | platform admin | Register tenant company |
| GET | `/api/v1/admin/companies` | platform admin | List companies |
| POST | `/api/v1/admin/company-users` | platform admin | Create user + company membership. Body: `company_id`, `full_name`, `email`, `password`, `role` (company role from spec 6.2). |
| GET | `/api/v1/companies/:companyId` | tenant-scoped | Company profile |
| GET | `/api/v1/companies/:companyId/users` | tenant-scoped | Company user memberships |
| POST | `/api/v1/companies/:companyId/locations` | tenant-scoped | Create factory/collection centre |
| GET | `/api/v1/companies/:companyId/locations` | tenant-scoped | List company locations |
| POST | `/api/v1/companies/:companyId/farmers` | tenant-scoped | Create global farmer identity + company relationship |
| GET | `/api/v1/companies/:companyId/farmers` | tenant-scoped | List company farmers |
| GET | `/api/v1/companies/:companyId/farmers/:farmerId` | tenant-scoped | Get one farmer (404 if not in this tenant) |
| POST | `/api/v1/integrations/ussd/callback` | none (placeholder) | Returns `NOT_IMPLEMENTED`. Must require provider signature verification before implementation. |

## Tenant rule

For company users, the backend derives tenant from the JWT membership and rejects any `:companyId` that is not the active authorized company. Platform admins may address any company explicitly; `RequirePlatformAdmin` protects the `/admin` routes.

## Known deviations to resolve in later phases

- Pagination/filters on list endpoints.
- Refresh tokens, logout/session revocation, password reset (spec 6.1).
- Provider-verified USSD and SMS; bank/payment modules are not implemented.
