-- F-Pay initial schema (Phase 1 foundation)
-- Money is stored as integer minor units (KES cents). No floats.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS schema_migrations (
    version TEXT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS companies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(200) NOT NULL,
    registration_number VARCHAR(100),
    tax_pin VARCHAR(100),
    email VARCHAR(255),
    phone VARCHAR(30),
    address TEXT,
    country_code CHAR(2) NOT NULL DEFAULT 'KE',
    default_currency CHAR(3) NOT NULL DEFAULT 'KES',
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('PENDING','ACTIVE','SUSPENDED','CLOSED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS company_locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    parent_location_id UUID REFERENCES company_locations(id) ON DELETE RESTRICT,
    name VARCHAR(200) NOT NULL,
    location_code VARCHAR(50) NOT NULL,
    location_type VARCHAR(50) NOT NULL DEFAULT 'FACTORY',
    address TEXT,
    county VARCHAR(100),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (company_id, location_code),
    UNIQUE (id, company_id)
);

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name VARCHAR(200) NOT NULL,
    email VARCHAR(255) UNIQUE,
    phone VARCHAR(30),
    password_hash TEXT NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE','INACTIVE','LOCKED','PENDING_VERIFICATION')),
    is_platform_admin BOOLEAN NOT NULL DEFAULT FALSE,
    email_verified_at TIMESTAMPTZ,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS company_users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    role VARCHAR(50) NOT NULL CHECK (role IN ('COMPANY_ADMIN','FINANCE_MANAGER','FINANCE_APPROVER','FARMER_REGISTRATION_OFFICER','DELIVERY_OFFICER','AUDITOR')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (company_id, user_id),
    UNIQUE (id, company_id)
);

CREATE TABLE IF NOT EXISTS global_farmers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    national_id VARCHAR(30),
    passport_number VARCHAR(50),
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    other_names VARCHAR(150),
    date_of_birth DATE,
    gender VARCHAR(20),
    primary_phone VARCHAR(30) NOT NULL,
    secondary_phone VARCHAR(30),
    email VARCHAR(255),
    county VARCHAR(100),
    sub_county VARCHAR(100),
    ward VARCHAR(100),
    village VARCHAR(100),
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_global_farmers_national_id ON global_farmers(national_id) WHERE national_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS ux_global_farmers_passport ON global_farmers(passport_number) WHERE passport_number IS NOT NULL;

CREATE TABLE IF NOT EXISTS company_farmers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    global_farmer_id UUID NOT NULL REFERENCES global_farmers(id) ON DELETE RESTRICT,
    farmer_number VARCHAR(50) NOT NULL,
    registration_date DATE NOT NULL DEFAULT CURRENT_DATE,
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE','SUSPENDED','INACTIVE','DECEASED','BLACKLISTED')),
    default_location_id UUID,
    bank_name VARCHAR(100),
    bank_branch VARCHAR(100),
    bank_account_number VARCHAR(100),
    bank_account_name VARCHAR(200),
    mobile_money_provider VARCHAR(50),
    mobile_money_number VARCHAR(30),
    preferred_payment_method VARCHAR(30) NOT NULL DEFAULT 'BANK' CHECK (preferred_payment_method IN ('BANK','MOBILE_MONEY','CASH_PICKUP','CHEQUE')),
    kyc_status VARCHAR(30) NOT NULL DEFAULT 'PENDING' CHECK (kyc_status IN ('PENDING','VERIFIED','REJECTED')),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (company_id, farmer_number),
    UNIQUE (company_id, global_farmer_id),
    UNIQUE (id, company_id),
    CONSTRAINT fk_company_farmer_location FOREIGN KEY (default_location_id, company_id)
        REFERENCES company_locations(id, company_id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS audit_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID REFERENCES companies(id) ON DELETE RESTRICT,
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    actor_role VARCHAR(50),
    action VARCHAR(100) NOT NULL,
    entity_type VARCHAR(100) NOT NULL,
    entity_id UUID,
    request_id VARCHAR(100),
    ip_address VARCHAR(100),
    before_state JSONB,
    after_state JSONB,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_company_users_company ON company_users(company_id);
CREATE INDEX IF NOT EXISTS ix_company_users_user ON company_users(user_id);
CREATE INDEX IF NOT EXISTS ix_company_locations_company ON company_locations(company_id);
CREATE INDEX IF NOT EXISTS ix_company_farmers_company ON company_farmers(company_id);
CREATE INDEX IF NOT EXISTS ix_company_farmers_global ON company_farmers(global_farmer_id);
CREATE INDEX IF NOT EXISTS ix_audit_company_created ON audit_events(company_id, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_audit_entity ON audit_events(entity_type, entity_id);
