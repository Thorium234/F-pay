# Multi-Tenancy and Company Isolation

## 1. Invariant
A user acting for Company A must never read, modify, export or infer Company B's private data unless an explicitly authorized platform-level workflow permits it.

## 2. Tenant context
- Resolve company membership from the authenticated user and active authorized membership.
- Do not trust `company_id`, `tenant_id` or similar values supplied by the browser without verifying membership and permission.
- Every tenant-owned query and mutation must include tenant scope.
- Background jobs must carry an explicit tenant identifier and validate the referenced records belong to it.

## 3. Data classification
Mark each table as:
- Global reference data, such as a provider catalog.
- Global identity data, such as a carefully governed farmer identity.
- Tenant-owned data, such as company farmer relationship, delivery, rate, batch and provider connection.
- Platform administration data.

Document the classification in the schema. A global farmer identity must not expose one company's relationship or activity to another company.

## 4. Database safeguards
- Include `company_id` on tenant-owned records where practical.
- Use composite unique constraints and foreign keys to prevent cross-company references.
- Consider PostgreSQL Row-Level Security as defence in depth, not as a replacement for application authorization.
- Set tenant context transaction-locally if RLS is used; test connection-pool behaviour carefully.
- Avoid queries that load by primary key alone for tenant-owned records.

## 5. Required tests
- User from A cannot GET, PATCH, DELETE or export B's records.
- A cannot reference B's farmer relationship in a delivery.
- A cannot use B's provider connection or route.
- A cannot inspect B's payment batch by guessing IDs.
- Background tasks cannot cross tenant boundaries.
- Platform admin access is explicit, audited and narrowly scoped.

## 6. Platform support access
Support access must be time-bound, permissioned, reason-coded and audited. Do not provide routine staff with unrestricted access to customer financial or personal data.
