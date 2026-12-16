# Monitoring and Logging

## Application signals
- Request rate, latency and error rate.
- Database connection saturation and slow queries.
- Background job queue depth, age and failures.
- Provider adapter availability and latency.
- Callback receipt and processing backlog.
- Payment counts and amounts by internal status.
- Reconciliation exceptions and aged unknown transactions.
- SMS/USSD provider errors.

## Logging
Use structured logs with timestamp, level, service, environment, request/correlation ID and safe tenant context. Do not log passwords, tokens, full bank details, provider secrets or unnecessary personal data.

## Alerts
Alert on payment processing anomalies, aged unknown transactions, callback backlog, repeated authentication failures, database failure, backup failure and unusual provider error spikes.

## Operational dashboards
Separate technical health from financial operations. A healthy HTTP service does not prove payments are reconciled.

## Incident records
Record impact, timeline, affected companies/transactions, containment, recovery, reconciliation evidence and corrective actions.
