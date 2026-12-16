# Notification Architecture

## Components
Business event -> notification intent/outbox -> template renderer -> channel adapter (SMS initially) -> provider -> delivery receipt/status update.

## Principles
- Business workflows must not depend on synchronous SMS delivery.
- Use stable event IDs and deduplication keys.
- Keep templates versioned and localized.
- Separate message submission status from delivery receipt status.
- Store provider response metadata with redaction.
- Retry only transient failures and cap attempts.
- Provide dead-letter/manual review for persistent failures.

## Channel abstraction
A common notification service may expose send operations while channel adapters implement provider-specific behaviour. Do not over-generalize before more than one channel is required.

## Monitoring
Track queued, sent, delivered, failed, duplicate and aged notifications. Alert on provider outage and queue backlog.
