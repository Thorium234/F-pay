# Environment Variables

This file defines naming and handling rules. The exact variables must be derived from the actual implementation.

## Rules
- Commit `.env.example` with safe placeholders only.
- Never commit `.env`, production credentials, private keys or real farmer data.
- Validate required variables at application startup.
- Fail fast on missing critical configuration.
- Redact secret values from startup logs and diagnostics.
- Keep separate values for development, staging and production.

## Suggested groups
### Go API
`APP_ENV`, `HTTP_ADDR`, `DATABASE_URL`, `LOG_LEVEL`, `CORS_ALLOWED_ORIGINS`.

### Authentication
Names depend on the selected session/token design. Include signing/encryption key references and explicit expiry settings. Never use a sample key in production.

### Provider integrations
Use secret-manager references or encrypted credential records. Do not place company provider secrets in public Next.js variables (`NEXT_PUBLIC_*`).

### Next.js BFF
`GO_API_BASE_URL`, browser session configuration and CSRF configuration as required by the chosen architecture.

## Documentation table
For every actual variable, document purpose, required environments, secret/non-secret classification, default (if safe), validation and rotation procedure.
