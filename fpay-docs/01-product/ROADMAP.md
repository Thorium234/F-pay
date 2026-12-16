# F-Pay Delivery Roadmap

This is a proposed sequence, not a promise of delivery dates. Re-estimate after repository inspection and pilot discovery.

## Phase 0: Discovery and validation
- Interview at least one agricultural company, finance operator, field/collection operator and farmers.
- Map the real delivery-to-payment process and current spreadsheets/system exports.
- Obtain official provider documentation and confirm corporate payout products, onboarding, fees, limits and settlement semantics.
- Confirm data protection, financial regulation and contractual responsibilities with qualified Kenyan advisers.
- Produce signed-off business rules and sample calculations.

**Exit:** A real pilot company validates workflows and sample calculations.

## Phase 1: Foundation
- Modular Go application, PostgreSQL migrations and configuration.
- Authentication, RBAC, company tenancy and audit trail.
- Farmer and company-farmer relationship management.
- Automated tenant isolation tests.

**Exit:** Cross-company access tests pass.

## Phase 2: Agricultural operations
- Crop/farm/contract reference data as required by the pilot.
- Delivery capture/import, verification, corrections and disputes.
- Period management and immutable calculation snapshots.

**Exit:** Finance staff can reproduce a sample farmer statement from source deliveries.

## Phase 3: Payments
- Payment batch review, maker-checker approval and immutable versions.
- Provider catalog, company-owned provider connections and capability registry.
- Start with one provider and its sandbox, then production certification.
- Idempotency, callback verification, status queries and reconciliation.

**Exit:** End-to-end pilot payments reconcile against provider evidence.

## Phase 4: Farmer channels
- Farmer portal and responsive company operations UI.
- USSD and SMS integration after provider workflows are stable.
- Low-connectivity and shared-phone testing.

**Exit:** Farmers can safely check statements and payment status.

## Phase 5: Production operations
- Monitoring, backups, restore drills, incident procedures and support workflows.
- Security review and performance testing.
- Controlled pilot rollout and measured expansion to additional providers/crops.

## Non-goals for early phases
- Microservices without a demonstrated scaling or ownership need.
- AI features.
- F-Pay holding customer funds or operating a pooled wallet.
- Integrating many providers before one complete integration is proven.
