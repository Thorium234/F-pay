# Farmer Management

## Identity model
Separate a global person identity from each company's farmer relationship. Company-specific grower numbers, contracts, crop details, farm details and payment instructions belong to the relationship, not the global identity.

## Registration
Define assisted registration, self-registration (if permitted), required fields, identity verification, consent/privacy notice and duplicate review.

## Data quality
- Normalize phone numbers to an agreed format.
- Validate required fields and permitted values.
- Keep change history for sensitive beneficiary details.
- Do not automatically merge by name or phone alone.
- Record data source and verification status.

## Farmer status
Define states such as `PENDING_VERIFICATION`, `ACTIVE`, `SUSPENDED`, `INACTIVE` and `DECEASED` only where operationally necessary. Document which actions each state permits.

## Access
Farmers may access only their own permitted profile, statements and payment statuses. Company users require appropriate company membership and permissions.

## Sensitive information
Minimize collection, mask bank/account identifiers in normal screens and restrict exports. Define retention and correction procedures.
