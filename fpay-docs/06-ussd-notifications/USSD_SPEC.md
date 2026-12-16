# USSD Specification

## Design constraints
USSD sessions are short-lived, text-only and may be interrupted. Menus must be shallow, concise and usable on basic phones.

## Proposed initial functions
- Farmer identity verification and safe account access.
- View latest payment status.
- View a concise recent statement summary.
- Check support/dispute reference and next steps.

Do not expose full bank details, sensitive identity data or another farmer's records.

## Session handling
- Validate aggregator signature/authentication.
- Treat every request as untrusted.
- Use session ID and provider metadata safely.
- Do not rely on in-memory session state across instances.
- Define timeout, back navigation, invalid input and duplicate request behaviour.
- Avoid storing sensitive values in USSD session payloads.

## Menu design
Keep each screen short. Use numbered choices and clear language. Support English and locally validated languages where required. Test on real handsets and networks.

## Security
Phone number/USSD origin is not sufficient identity proof for high-risk changes. Require an appropriate PIN/OTP or other verified mechanism, rate-limit attempts and protect against SIM-swap/shared-phone risks.

## Provider appendix
Document exact aggregator callback contract, encoding, request fields, response format, timeout and retry behaviour from official documentation.
