-- Farmer bank accounts. Account numbers are stored encrypted with a keyed HMAC
-- fingerprint for matching. Neither value is returned to clients.

CREATE TABLE farmer_bank_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies (id),
    company_farmer_id UUID NOT NULL REFERENCES company_farmers (id),
    bank_name VARCHAR(150) NOT NULL,
    bank_code VARCHAR(50),
    account_name VARCHAR(200) NOT NULL,
    account_number_encrypted BYTEA NOT NULL,
    account_fingerprint BYTEA NOT NULL,
    branch_name VARCHAR(150),
    verification_status VARCHAR(30) NOT NULL DEFAULT 'PENDING'
        CHECK (verification_status IN ('PENDING', 'VERIFIED')),
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX farmer_bank_accounts_farmer_fingerprint_unique
    ON farmer_bank_accounts (company_farmer_id, account_fingerprint);

CREATE UNIQUE INDEX farmer_bank_accounts_one_primary
    ON farmer_bank_accounts (company_farmer_id)
    WHERE is_primary;

CREATE INDEX farmer_bank_accounts_company_farmer_idx
    ON farmer_bank_accounts (company_id, company_farmer_id);
