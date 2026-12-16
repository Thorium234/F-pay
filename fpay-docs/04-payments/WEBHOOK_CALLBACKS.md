# Provider Webhook and Callback Handling

## Security
- Verify provider signature, certificate, token or other documented authentication mechanism.
- Use HTTPS.
- Validate timestamp/nonce where supported and reject replayed requests.
- Do not trust source IP alone unless the provider contract defines it as part of a layered control.
- Never accept a callback as proof of payment before authentication and schema validation.

## Processing pattern
1. Receive request with strict body-size limit.
2. Preserve raw payload securely with redaction controls.
3. Authenticate and validate schema.
4. Calculate a stable deduplication key.
5. Persist callback in an inbox table.
6. Return the provider-required acknowledgement promptly.
7. Process asynchronously and idempotently.
8. Match callback to the correct provider connection and transaction.
9. Record state transition and audit event.
10. Send unmatched or contradictory callbacks to an exception queue.

## Idempotency
A repeated callback must not create a second payment or duplicate ledger effect. Enforce uniqueness at the database layer where possible.

## Observability
Track received, authenticated, rejected, duplicate, processed and failed callback counts. Alert on processing backlog and repeated authentication failures.

## Provider-specific appendix
For each provider, document exact signature rules, required headers, event types, acknowledgement body, retry schedule and test fixtures from official documentation. Do not guess these details.
