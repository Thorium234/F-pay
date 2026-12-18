# API changes (implementation Phases 1-2)

These endpoints are implemented by the Go backend in addition to the authoritative `API_SPEC.md`. List endpoints currently return a plain array in `data`; pagination will be added when list volumes require it.

All company-scoped endpoints below are prefixed with `/api/v1/companies/:companyId` so tenant resolution is explicit and enforced by `RequireCompanyAccess`.

## Phase 1 foundation

| Method | Path suffix | Auth | Purpose |
|---|---|---|---|
| GET | `/healthz` | none | Liveness probe |
| POST | `/api/v1/auth/login` | none | Issue bearer token. Body: `email`, `password`, optional `company_id`. |
| GET | `/api/v1/auth/me` | bearer | Current authenticated identity + company scope |
| POST | `/api/v1/admin/companies` | platform admin | Register tenant company and seed default crops/location |
| GET | `/api/v1/admin/companies` | platform admin | List companies |
| POST | `/api/v1/admin/company-users` | platform admin | Create user + company membership |
| GET | `` | tenant-scoped | Company profile |
| GET | `/users` | tenant-scoped | Company user memberships |
| POST | `/locations` | tenant-scoped | Create factory/collection centre |
| GET | `/locations` | tenant-scoped | List company locations |
| POST | `/farmers` | tenant-scoped | Create global farmer identity + company relationship |
| GET | `/farmers` | tenant-scoped | List company farmers |
| GET | `/farmers/:farmerId` | tenant-scoped | Get one farmer (404 if not in this tenant) |
| POST | `/api/v1/integrations/ussd/callback` | none (placeholder) | Returns `NOT_IMPLEMENTED`. |

## Phase 2 agricultural operations

| Method | Path suffix | Auth | Purpose |
|---|---|---|---|
| GET | `/crops` | tenant-scoped | Crop catalogue with company-enabled flags |
| POST | `/crops` | company admin/finance manager | Enable a crop for the company |
| GET/POST | `/deliveries` | GET tenant-scoped; POST delivery roles | List/record deliveries. Backend computes `net_quantity`. |
| GET | `/deliveries/summary` | tenant-scoped | Delivery counts and quantities by status |
| GET/PATCH | `/deliveries/:deliveryId` | GET tenant-scoped; PATCH delivery roles | Retrieve/update draft delivery |
| POST | `/deliveries/:deliveryId/submit` | delivery roles | Move draft to submitted |
| POST | `/deliveries/:deliveryId/verify` | delivery/finance roles | Verify a submitted delivery |
| POST | `/deliveries/:deliveryId/reject` | delivery roles | Reject a submitted delivery |
| POST/GET | `/deliveries/:deliveryId/corrections` | tenant-scoped | Request/list controlled corrections |
| POST | `/deliveries/:deliveryId/corrections/:correctionId/approve` | company admin/finance manager | Apply an approved correction and require re-verification |
| POST/GET | `/deliveries/:deliveryId/disputes` | tenant-scoped | Open/resolve delivery disputes |
| GET/POST | `/payment-rate-plans` | GET tenant-scoped; POST finance roles | Rate plans |
| GET/PATCH | `/payment-rate-plans/:planId` | GET tenant-scoped; PATCH finance roles | Retrieve/update draft plan |
| GET/POST | `/payment-rate-plans/:planId/versions` | GET tenant-scoped; POST finance roles | Rate versions |
| POST | `/payment-rate-versions/:versionId/approve` | finance approver/admin | Approve a draft version (overlap checked) |
| GET/POST | `/deduction-types` | GET tenant-scoped; POST finance roles | Deduction catalog |
| GET | `/farmers/:farmerId/deductions` | tenant-scoped | Farmer deduction balances |
| POST | `/farmers/:farmerId/deductions/advances` | finance roles | Atomic advance + account transaction |
| GET | `/farmers/:farmerId/deductions/transactions` | tenant-scoped | Deduction history |
| GET/POST | `/payment-periods` | GET tenant-scoped; POST finance roles | Periods (overlap checked) |
| GET/PATCH | `/payment-periods/:periodId` | GET tenant-scoped; PATCH finance roles | Retrieve/update draft period |
| POST | `/payment-periods/:periodId/open` | finance roles | Draft -> Open |
| POST | `/payment-periods/:periodId/close` | approver/admin | Open -> Closed |
| GET | `/payment-periods/:periodId/summary` | tenant-scoped | Period totals |
| GET | `/payment-periods/:periodId/deliveries` | tenant-scoped | Deliveries in period date range |
| GET/POST | `/payment-periods/:periodId/calculations` | GET tenant-scoped; POST finance roles | List/run calculations synchronously |
| GET | `/payment-calculations/:calculationId` | tenant-scoped | Calculation detail + snapshot |
| GET | `/payment-calculations/:calculationId/items` | tenant-scoped | Reconciliation items |
| POST | `/payment-calculations/:calculationId/recalculate` | finance roles | Controlled recalculation using snapshot plan |
| POST | `/payment-calculations/:calculationId/approve` | approver/admin | Approve calculated result |
| GET | `/farmers/:farmerId/statement` | tenant-scoped | Reproducible statement (calculation, items, source deliveries, deductions) |

## Tenant rule

For company users, the backend derives tenant from the JWT membership and rejects any `:companyId` that is not the active authorized company. Platform admins may address any company explicitly; `RequirePlatformAdmin` protects the `/admin` routes. The Next.js BFF forwards only the authenticated session's company context.

## Calculation rules

- Only `VERIFIED` deliveries for the plan's crop and period date range are eligible.
- An approved rate version must cover each delivery date and unit; missing coverage fails the whole run.
- Quantities are decimal strings parsed with `math/big.Rat`; money is integer minor units rounded half away from zero.
- Only open deduction balances in the rate plan currency are included, backed by deduction account records.
- Each new run stores a JSON snapshot and supersedes previous `CALCULATED` versions for that farmer/period. Approved calculations are not silently changed.
- Calculations do not authorize or execute bank transfers.

## Known deviations to resolve in later phases

- Calculations are synchronous (acceptable for the pilot volume); large runs should become async jobs.
- Bulk delivery imports and row-level import results are not implemented.
- Rate version `submit` is not separate from approval; `approve` acts on drafts.
- Pagination/filters on list endpoints.
- Refresh tokens, logout/session revocation, password reset.
- Provider-verified USSD and SMS; bank/payment modules are not implemented.
