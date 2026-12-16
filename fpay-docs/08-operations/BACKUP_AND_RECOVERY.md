# Backup and Recovery

## Objectives
Agree Recovery Point Objective (RPO) and Recovery Time Objective (RTO) with the business. Do not claim a recovery guarantee until tested.

## Backups
- Automated PostgreSQL backups with encryption.
- Point-in-time recovery where supported and justified.
- Separate backup credentials and storage access.
- Retention policy based on legal, contractual and operational needs.
- Backup success/failure monitoring.
- Protect exported financial and personal data.

## Restore drills
Regularly restore into an isolated environment and verify:
- Schema and migrations.
- Farmer/company relationships and tenant boundaries.
- Payment batches, items, audit events and provider references.
- Referential integrity and financial totals.
- Application can connect and serve read-only verification.

## Recovery
Document who declares an incident, who can restore, how write traffic is paused, how provider transactions are reconciled after restore and how duplicate submissions are prevented.

## Critical warning
Restoring the F-Pay database does not roll back transactions already executed by external providers. Reconcile external provider evidence before resuming payment submissions.
