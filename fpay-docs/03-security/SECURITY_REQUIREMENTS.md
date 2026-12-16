# Security Requirements

## Secrets and credentials
- Keep secrets out of source control, frontend bundles, logs and error responses.
- Encrypt provider credentials at rest using managed key material or a documented envelope-encryption design.
- Restrict who can create, view metadata for, rotate and revoke credentials.
- Never display a stored secret again after creation; show only masked metadata.
- Define key rotation and incident response procedures.

## Application security
- Validate input server-side and use parameterized SQL.
- Apply rate limits and request size limits.
- Use CSRF protection for cookie-authenticated browser actions.
- Set secure transport and browser security headers.
- Restrict CORS to known origins.
- Protect file uploads and exports.
- Avoid logging full identity documents, phone numbers, bank account details or authentication material.

## Financial integrity
- Use idempotency for payment submissions.
- Never blindly retry an unknown provider outcome.
- Preserve immutable transaction and audit evidence.
- Require explicit approvals and record their batch version.
- Separate payment initiation from confirmed completion.

## Privacy
Define collection purpose, lawful basis, retention, access, correction, deletion/anonymization and data-subject request procedures with qualified Kenyan privacy counsel. Do not assume every record can be deleted when financial retention duties apply.

## Verification
Conduct dependency scanning, static analysis, secret scanning, authorization tests, tenant isolation tests and an independent security review before production.
