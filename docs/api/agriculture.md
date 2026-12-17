# Implemented API: Agricultural Setup (Sectors, Crops and Locations)

**Status:** Company setup slice from `API_SPEC.md` Phase 3 (Agricultural operations). Covers supported sectors and crops, company enablement, company crop configuration and company locations.

All endpoints are under `/api/v1` and require a Bearer access token with a company context (`select-company`). All queries are scoped to the company in the token. The browser calls these endpoints through the Next.js BFF. The browser never calls Go directly.

## Permissions

| Permission | Roles |
|---|---|
| `company.view` | `COMPANY_ADMIN`, `FINANCE_MANAGER`, `FINANCE_APPROVER`, `FARMER_REGISTRATION_OFFICER`, `DELIVERY_OFFICER`, `AUDITOR` |
| `company.manage` | `COMPANY_ADMIN` |

Missing permission returns `403 FORBIDDEN`. Missing company context returns `403 COMPANY_CONTEXT_REQUIRED`.

## 1. Supported sectors and crops (catalog)

The catalog is shared by all companies. Migration `0005_agriculture.sql` seeds sectors `SUGAR`, `COFFEE`, `TEA` and crops `SUGARCANE` (`SUGAR`), `COFFEE_CHERRY` (`COFFEE`), `GREEN_LEAF` (`TEA`), each with default unit `KG`. The API stays generic and does not hardcode one crop.

| Method | Endpoint | Permission | Purpose |
|---|---|---|---|
| GET | `/sectors` | `company.view` | List supported sectors with an `enabled` flag for this company |
| GET | `/crops` | `company.view` | List supported crops (`sector_id` optional) with an `enabled` flag for this company |

Sector object: `{ "id", "code", "name", "enabled" }`.

Crop catalog object: `{ "id", "sector_id", "sector_code", "sector_name", "code", "name", "default_unit", "enabled" }`.

## 2. Company sectors

| Method | Endpoint | Permission | Purpose |
|---|---|---|---|
| GET | `/company/sectors` | `company.view` | List sectors enabled for this company |
| POST | `/company/sectors` | `company.manage` | Enable a supported sector for this company |

`POST /company/sectors` body: `{ "sector_id": "uuid" }`.

- Enabling is idempotent per company: a second call returns `409 SECTOR_ALREADY_ENABLED`.
- Audit action: `COMPANY_SECTOR_ENABLED`.
- Company sector object: `{ "sector_id", "code", "name", "created_at" }`.
- A company cannot use a sector it did not enable.

## 3. Company crops

| Method | Endpoint | Permission | Purpose |
|---|---|---|---|
| GET | `/company/crops` | `company.view` | List crops configured for this company |
| POST | `/company/crops` | `company.manage` | Configure a supported crop for this company |

`POST /company/crops` body:

```json
{
  "crop_id": "catalog-crop-uuid",
  "local_name": "Cane",
  "unit_of_measure": "TONNE"
}
```

- `crop_id` is required and must exist in the catalog.
- The crop's sector must be enabled for the company first; otherwise `409 SECTOR_NOT_ENABLED`.
- `local_name` is optional (max 150). `unit_of_measure` is optional (max 20); when omitted, the catalog `default_unit` is used. Units are stored uppercase.
- One crop can be configured once per company; a second call returns `409 CROP_ALREADY_CONFIGURED`.
- Audit action: `COMPANY_CROP_CONFIGURED`.
- Errors: `404 CROP_NOT_FOUND`, `409 SECTOR_NOT_ENABLED`, `409 CROP_ALREADY_CONFIGURED`, `422 VALIDATION_ERROR`.

Company crop object:

```json
{
  "id": "company-crop-uuid",
  "crop_id": "catalog-crop-uuid",
  "sector_id": "sector-uuid",
  "sector_code": "SUGAR",
  "code": "SUGARCANE",
  "name": "Sugarcane",
  "local_name": "Cane",
  "display_name": "Cane",
  "unit_of_measure": "TONNE",
  "is_active": true,
  "created_at": "2026-12-17T09:00:00Z",
  "updated_at": "2026-12-17T09:00:00Z"
}
```

Use the company crop `id` as `crop_id` when recording deliveries.

## 4. Company locations

Locations support factories, collection centers, headquarters and other operating points. A location can have a parent location to model a company structure such as Factory A -> Collection Center 1.

| Method | Endpoint | Permission | Purpose |
|---|---|---|---|
| GET | `/company/locations` | `company.view` | List company locations; `?active_only=true` returns active locations only |
| POST | `/company/locations` | `company.manage` | Create a location |
| GET | `/company/locations/{id}` | `company.view` | Retrieve a location |
| PATCH | `/company/locations/{id}` | `company.manage` | Update location details |
| POST | `/company/locations/{id}/deactivate` | `company.manage` | Deactivate a location |

`POST /company/locations` body:

```json
{
  "code": "FAC-1",
  "name": "Factory A",
  "location_type": "FACTORY",
  "parent_id": "optional-location-uuid",
  "county": "Kakamega",
  "address": "Optional address"
}
```

- Required: `code` (max 50, unique inside the company), `name` (max 150). `location_type` defaults to `COLLECTION_CENTER`; allowed: `FACTORY`, `COLLECTION_CENTER`, `HEADQUARTERS`, `OTHER`. Optional: `parent_id`, `county` (max 100), `address` (max 500).
- `parent_id` must be an active location in the same company and cannot be the location itself. A top-level location has `parent_id: null`.
- `PATCH /company/locations/{id}` accepts one or more of `code`, `name`, `location_type`, `parent_id`, `county`, `address`. An empty `parent_id`, `county` or `address` clears the field.
- Deactivating an already inactive location returns `409 LOCATION_INACTIVE`.
- Audit actions: `LOCATION_CREATED`, `LOCATION_UPDATED`, `LOCATION_DEACTIVATED`.
- Errors: `404 LOCATION_NOT_FOUND` (also used for locations in another company), `409 LOCATION_CODE_EXISTS`, `409 LOCATION_INACTIVE`, `422 VALIDATION_ERROR`.

Location object:

```json
{
  "id": "location-uuid",
  "parent_id": null,
  "code": "FAC-1",
  "name": "Factory A",
  "location_type": "FACTORY",
  "county": "Kakamega",
  "address": null,
  "is_active": true,
  "created_at": "2026-12-17T09:00:00Z",
  "updated_at": "2026-12-17T09:00:00Z"
}
```

## 5. Frontend and BFF

- Screen: `/company` — Company setup. Shows locations (add, edit, deactivate), sectors (enable) and crops (configure, list).
- BFF routes: `GET /api/sectors`, `GET /api/crops`, `GET|POST /api/company/sectors`, `GET|POST /api/company/crops`, `GET|POST /api/company/locations`, `PATCH /api/company/locations/[id]`, `POST /api/company/locations/[id]/deactivate`.
- All rules stay in Go; the BFF only forwards requests and keeps session cookies.
