# Authentication Specification

## Requirements
- Use a maintained password hashing algorithm such as Argon2id or bcrypt with an appropriate work factor.
- Enforce verified contact details where required by the business process.
- Use secure, HttpOnly, SameSite cookies for browser sessions where the chosen architecture supports them.
- Define access-token/session lifetime, refresh rotation, revocation and logout behaviour.
- Rate-limit login, password reset, OTP and verification endpoints.
- Do not reveal whether an email/phone exists in password recovery responses.
- Store OTPs hashed, expire them quickly, limit attempts and prevent reuse.
- Require stronger authentication for high-risk actions where appropriate.

## User lifecycle
Document invitation, registration, activation, suspension, deactivation, password reset and account recovery.

## Session lifecycle
Define creation, rotation, expiry, revocation, device/session listing and behaviour after role or company membership changes.

## Farmer access
If farmers use phone-based authentication, define SIM-swap risk controls, identity verification, shared-phone handling and recovery. A phone number alone should not be treated as proof of legal identity.

## Security tests
Test brute-force controls, token replay, expired tokens, refresh reuse, privilege escalation, account enumeration and revoked sessions.
