# Agricultural Operations

## Scope
Model only the operational data required by the pilot crop/company. Avoid designing every crop workflow before validating the first one.

## Possible concepts
- Crop/product and variety.
- Farm/plot or production location.
- Company contract or grower agreement.
- Collection centre, weighbridge or buying point.
- Delivery ticket and source system reference.
- Quantity, unit, quality/grade and applicable rate.
- Verification, rejection, correction and dispute.

## Delivery lifecycle
`RECORDED` -> `PENDING_VERIFICATION` -> `VERIFIED` or `REJECTED`; a verified record may later enter a controlled correction process. Preserve original values and history.

## Data capture
Record source channel (manual, import, integration, USSD where suitable), operator/device metadata only where justified, timestamps and evidence references.

## Imports
- Validate file format and columns.
- Preview errors before commit.
- Use company-scoped source identifiers for deduplication.
- Provide row-level import results.
- Never partially import silently.

## Crop extensibility
Use configurable crop/product reference data and explicit units. Do not hard-code sugarcane assumptions into generic farmer or payment entities. Crop-specific rules should be explicit modules or configuration with tests.
