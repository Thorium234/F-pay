# Deployment Guide

## Environments
Maintain separate local, test/staging and production environments. Use separate databases and provider credentials. Never point staging at production payout credentials.

## Components
- Next.js frontend/BFF.
- Go API and optional worker process.
- PostgreSQL.
- TLS termination/reverse proxy.
- Secret management and backup storage.
- Monitoring/log aggregation.

## Deployment sequence
1. Build immutable artifacts.
2. Run automated tests and security checks.
3. Back up database before risky migrations.
4. Apply backward-compatible migrations.
5. Deploy API/worker and frontend in a controlled order.
6. Run health checks and smoke tests.
7. Monitor errors, latency and job backlog.
8. Roll back application code where safe; use forward-fix or documented recovery for irreversible data migrations.

## Production controls
- TLS everywhere.
- Least-privilege database users.
- Private database networking.
- Secrets supplied at runtime.
- Restricted administrative access.
- Documented incident and rollback procedure.

## Provider production readiness
Do not enable real payouts until provider approval, callback security, idempotency, reconciliation, limits and support escalation are verified.
