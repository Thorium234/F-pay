# SMS Notification Specification

## Use cases
- Registration/verification message.
- Delivery or statement availability alert.
- Payment submitted, pending, confirmed or failed notification.
- Dispute reference and status update.
- Security alert for sensitive account changes.

## Message rules
- Send only necessary information.
- Never include full bank account details, passwords, OTPs in ordinary notifications, or excessive personal data.
- Distinguish `submitted`, `pending`, `successful` and `failed`.
- Do not say funds have been received when the provider status is only accepted or pending.
- Localize templates and validate character limits/encoding cost.

## Delivery model
Store notification intent, template version, destination, provider message reference, status, attempt count and timestamps. Mask phone numbers in ordinary operational views.

## Reliability
Use an outbox or durable queue. Deduplicate notifications by business event and template purpose. Retry transient delivery failures with limits. Do not let SMS failure roll back a completed payment.

## Consent and privacy
Document lawful basis, opt-out rules where applicable, retention and access. Validate obligations with qualified privacy counsel.
