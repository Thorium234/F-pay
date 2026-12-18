-- F-Pay Phase 2: agricultural operations, rates, deductions, periods and calculation snapshots.

CREATE TABLE IF NOT EXISTS agricultural_sectors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    code VARCHAR(30) NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS company_sectors (
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    sector_id UUID NOT NULL REFERENCES agricultural_sectors(id) ON DELETE RESTRICT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (company_id, sector_id)
);

CREATE TABLE IF NOT EXISTS crops (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sector_id UUID NOT NULL REFERENCES agricultural_sectors(id) ON DELETE RESTRICT,
    name VARCHAR(100) NOT NULL,
    unit_of_measure VARCHAR(30) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (sector_id, name)
);

CREATE TABLE IF NOT EXISTS company_crops (
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    crop_id UUID NOT NULL REFERENCES crops(id) ON DELETE RESTRICT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (company_id, crop_id)
);

INSERT INTO agricultural_sectors (name, code) VALUES
    ('Sugarcane', 'SUGARCANE'), ('Coffee', 'COFFEE'), ('Tea', 'TEA'),
    ('Dairy', 'DAIRY'), ('Maize', 'MAIZE')
ON CONFLICT (name) DO NOTHING;

INSERT INTO crops (sector_id, name, unit_of_measure)
SELECT s.id, v.name, v.unit
FROM agricultural_sectors s
JOIN (VALUES
    ('Sugarcane', 'SUGARCANE', 'TONNE'),
    ('Coffee', 'COFFEE', 'KG'),
    ('Tea', 'TEA', 'KG'),
    ('Dairy', 'DAIRY', 'LITRE'),
    ('Maize', 'MAIZE', 'KG')
) AS v(sector_name, name, unit) ON v.sector_name = s.name
ON CONFLICT (sector_id, name) DO NOTHING;

-- Enable the common crops for every existing company (idempotent).
INSERT INTO company_sectors (company_id, sector_id)
SELECT c.id, s.id FROM companies c CROSS JOIN agricultural_sectors s
ON CONFLICT (company_id, sector_id) DO NOTHING;
INSERT INTO company_crops (company_id, crop_id)
SELECT c.id, cr.id FROM companies c CROSS JOIN crops cr
ON CONFLICT (company_id, crop_id) DO NOTHING;

-- Give existing tenants a usable delivery location for the pilot UI.
INSERT INTO company_locations (company_id, name, location_code, location_type)
SELECT c.id, 'Main collection centre', 'MAIN', 'COLLECTION_CENTRE'
FROM companies c
WHERE NOT EXISTS (SELECT 1 FROM company_locations cl WHERE cl.company_id=c.id)
ON CONFLICT (company_id, location_code) DO NOTHING;

CREATE TABLE IF NOT EXISTS delivery_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    company_farmer_id UUID NOT NULL,
    crop_id UUID NOT NULL REFERENCES crops(id) ON DELETE RESTRICT,
    location_id UUID NOT NULL,
    delivery_number VARCHAR(100) NOT NULL,
    delivery_date TIMESTAMPTZ NOT NULL,
    gross_quantity NUMERIC(14, 3) NOT NULL CHECK (gross_quantity >= 0),
    rejected_quantity NUMERIC(14, 3) NOT NULL DEFAULT 0 CHECK (rejected_quantity >= 0),
    net_quantity NUMERIC(14, 3) NOT NULL CHECK (net_quantity >= 0),
    unit_of_measure VARCHAR(30) NOT NULL,
    quality_grade VARCHAR(50),
    vehicle_registration VARCHAR(50),
    source_channel VARCHAR(30) NOT NULL DEFAULT 'MANUAL',
    source_reference VARCHAR(150),
    recorded_by UUID REFERENCES users(id) ON DELETE SET NULL,
    verified_by UUID REFERENCES users(id) ON DELETE SET NULL,
    verified_at TIMESTAMPTZ,
    status VARCHAR(30) NOT NULL DEFAULT 'DRAFT'
        CHECK (status IN ('DRAFT','SUBMITTED','VERIFIED','REJECTED','CANCELLED')),
    comments TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT ck_delivery_net CHECK (net_quantity = gross_quantity - rejected_quantity),
    CONSTRAINT uq_delivery_number UNIQUE (company_id, delivery_number),
    UNIQUE (id, company_id),
    CONSTRAINT fk_delivery_farmer FOREIGN KEY (company_farmer_id, company_id)
        REFERENCES company_farmers(id, company_id) ON DELETE RESTRICT,
    CONSTRAINT fk_delivery_location FOREIGN KEY (location_id, company_id)
        REFERENCES company_locations(id, company_id) ON DELETE RESTRICT
);
CREATE UNIQUE INDEX IF NOT EXISTS ux_delivery_source_reference
    ON delivery_records(company_id, source_reference) WHERE source_reference IS NOT NULL;
CREATE INDEX IF NOT EXISTS ix_delivery_period ON delivery_records(company_id, delivery_date, status);
CREATE INDEX IF NOT EXISTS ix_delivery_farmer ON delivery_records(company_farmer_id, delivery_date);

CREATE TABLE IF NOT EXISTS delivery_corrections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    delivery_id UUID NOT NULL,
    previous_values JSONB NOT NULL,
    corrected_values JSONB NOT NULL,
    reason TEXT NOT NULL,
    requested_by UUID REFERENCES users(id) ON DELETE SET NULL,
    approved_by UUID REFERENCES users(id) ON DELETE SET NULL,
    approved_at TIMESTAMPTZ,
    status VARCHAR(30) NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING','APPROVED','REJECTED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_correction_delivery FOREIGN KEY (delivery_id, company_id)
        REFERENCES delivery_records(id, company_id) ON DELETE RESTRICT
);
CREATE INDEX IF NOT EXISTS ix_correction_delivery ON delivery_corrections(delivery_id, created_at DESC);

CREATE TABLE IF NOT EXISTS delivery_disputes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    delivery_id UUID NOT NULL,
    raised_by UUID REFERENCES users(id) ON DELETE SET NULL,
    reason TEXT NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN','RESOLVED','REJECTED')),
    resolved_by UUID REFERENCES users(id) ON DELETE SET NULL,
    resolved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_dispute_delivery FOREIGN KEY (delivery_id, company_id)
        REFERENCES delivery_records(id, company_id) ON DELETE RESTRICT
);
CREATE INDEX IF NOT EXISTS ix_dispute_delivery ON delivery_disputes(delivery_id, status);

CREATE TABLE IF NOT EXISTS payment_rate_plans (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    crop_id UUID NOT NULL REFERENCES crops(id) ON DELETE RESTRICT,
    name VARCHAR(150) NOT NULL,
    description TEXT,
    currency CHAR(3) NOT NULL DEFAULT 'KES',
    status VARCHAR(30) NOT NULL DEFAULT 'DRAFT'
        CHECK (status IN ('DRAFT','ACTIVE','DISABLED')),
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    approved_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (company_id, name),
    UNIQUE (id, company_id)
);

CREATE TABLE IF NOT EXISTS payment_rate_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    rate_plan_id UUID NOT NULL,
    version_number INTEGER NOT NULL CHECK (version_number > 0),
    rate_per_unit_minor BIGINT NOT NULL CHECK (rate_per_unit_minor > 0),
    unit_of_measure VARCHAR(30) NOT NULL,
    effective_from DATE NOT NULL,
    effective_to DATE,
    status VARCHAR(30) NOT NULL DEFAULT 'DRAFT'
        CHECK (status IN ('DRAFT','APPROVED','REJECTED')),
    approved_by UUID REFERENCES users(id) ON DELETE SET NULL,
    approved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (rate_plan_id, version_number),
    CHECK (effective_to IS NULL OR effective_to >= effective_from),
    CONSTRAINT fk_rate_version_plan FOREIGN KEY (rate_plan_id, company_id)
        REFERENCES payment_rate_plans(id, company_id) ON DELETE RESTRICT,
    UNIQUE (id, company_id)
);
CREATE INDEX IF NOT EXISTS ix_rate_version_lookup
    ON payment_rate_versions(rate_plan_id, status, effective_from DESC);

CREATE TABLE IF NOT EXISTS deduction_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    name VARCHAR(150) NOT NULL,
    deduction_code VARCHAR(80) NOT NULL,
    calculation_method VARCHAR(30) NOT NULL DEFAULT 'MANUAL'
        CHECK (calculation_method IN ('FIXED_AMOUNT','PER_UNIT','PERCENTAGE','MANUAL')),
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (company_id, deduction_code)
);

CREATE TABLE IF NOT EXISTS farmer_deduction_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    company_farmer_id UUID NOT NULL,
    deduction_type_id UUID NOT NULL,
    reference VARCHAR(100),
    original_amount_minor BIGINT NOT NULL CHECK (original_amount_minor >= 0),
    outstanding_amount_minor BIGINT NOT NULL CHECK (outstanding_amount_minor >= 0),
    currency CHAR(3) NOT NULL DEFAULT 'KES',
    status VARCHAR(30) NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN','SETTLED','CANCELLED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_deduction_account_farmer FOREIGN KEY (company_farmer_id, company_id)
        REFERENCES company_farmers(id, company_id) ON DELETE RESTRICT,
    CONSTRAINT fk_deduction_account_type FOREIGN KEY (deduction_type_id, company_id)
        REFERENCES deduction_types(id, company_id) ON DELETE RESTRICT,
    UNIQUE (id, company_id)
);

CREATE TABLE IF NOT EXISTS farmer_deduction_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    deduction_account_id UUID NOT NULL,
    transaction_type VARCHAR(30) NOT NULL
        CHECK (transaction_type IN ('ADVANCE','REPAYMENT','ADJUSTMENT','REVERSAL')),
    amount_minor BIGINT NOT NULL CHECK (amount_minor <> 0),
    reference VARCHAR(150),
    description TEXT,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_deduction_txn_account FOREIGN KEY (deduction_account_id, company_id)
        REFERENCES farmer_deduction_accounts(id, company_id) ON DELETE RESTRICT
);
CREATE INDEX IF NOT EXISTS ix_deduction_txn_account ON farmer_deduction_transactions(deduction_account_id, created_at DESC);

CREATE TABLE IF NOT EXISTS payment_periods (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    name VARCHAR(150) NOT NULL,
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    expected_payment_date DATE,
    status VARCHAR(30) NOT NULL DEFAULT 'DRAFT'
        CHECK (status IN ('DRAFT','OPEN','CLOSED','PROCESSING','COMPLETED','CANCELLED')),
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    reopened_by UUID REFERENCES users(id) ON DELETE SET NULL,
    reopen_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (period_end >= period_start),
    UNIQUE (company_id, name),
    UNIQUE (id, company_id)
);

CREATE TABLE IF NOT EXISTS farmer_payment_calculations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    payment_period_id UUID NOT NULL,
    company_farmer_id UUID NOT NULL,
    rate_version_id UUID NOT NULL,
    version_number INTEGER NOT NULL DEFAULT 1 CHECK (version_number > 0),
    total_quantity NUMERIC(14, 3) NOT NULL,
    gross_amount_minor BIGINT NOT NULL,
    total_deductions_minor BIGINT NOT NULL CHECK (total_deductions_minor >= 0),
    net_amount_minor BIGINT NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'KES',
    calculation_snapshot JSONB NOT NULL,
    calculation_version VARCHAR(50) NOT NULL DEFAULT 'v1',
    calculated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    calculated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'CALCULATED'
        CHECK (status IN ('CALCULATED','APPROVED','SUPERSEDED','CANCELLED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_calculation_version UNIQUE (company_id, payment_period_id, company_farmer_id, version_number),
    CONSTRAINT fk_calculation_period FOREIGN KEY (payment_period_id, company_id)
        REFERENCES payment_periods(id, company_id) ON DELETE RESTRICT,
    CONSTRAINT fk_calculation_farmer FOREIGN KEY (company_farmer_id, company_id)
        REFERENCES company_farmers(id, company_id) ON DELETE RESTRICT,
    CONSTRAINT fk_calculation_rate FOREIGN KEY (rate_version_id, company_id)
        REFERENCES payment_rate_versions(id, company_id) ON DELETE RESTRICT,
    UNIQUE (id, company_id)
);
CREATE INDEX IF NOT EXISTS ix_calculation_period ON farmer_payment_calculations(payment_period_id, status);

CREATE TABLE IF NOT EXISTS payment_calculation_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    calculation_id UUID NOT NULL,
    item_type VARCHAR(30) NOT NULL
        CHECK (item_type IN ('DELIVERY','GROSS_EARNING','DEDUCTION','ADJUSTMENT','BONUS')),
    reference_id UUID,
    description TEXT NOT NULL,
    quantity NUMERIC(14, 3),
    rate_minor BIGINT,
    amount_minor BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_item_calculation FOREIGN KEY (calculation_id, company_id)
        REFERENCES farmer_payment_calculations(id, company_id) ON DELETE RESTRICT
);
CREATE INDEX IF NOT EXISTS ix_calculation_items ON payment_calculation_items(calculation_id, item_type);
