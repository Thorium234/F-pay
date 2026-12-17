-- Farmer management: global farmer identities and company-farmer relationships.
-- A farmer identity is global; each company keeps its own relationship, farmer
-- number and status. Bank accounts, plots and locations are not part of this
-- migration yet.

CREATE TABLE farmers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    first_name VARCHAR(100) NOT NULL,
    middle_name VARCHAR(100),
    last_name VARCHAR(100) NOT NULL,
    date_of_birth DATE,
    primary_phone VARCHAR(30),
    secondary_phone VARCHAR(30),
    gender VARCHAR(30),
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE'
        CHECK (status IN ('ACTIVE', 'INACTIVE', 'SUSPENDED', 'PENDING_VERIFICATION')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE company_farmers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies (id),
    farmer_id UUID NOT NULL REFERENCES farmers (id),
    farmer_number VARCHAR(100) NOT NULL,
    registration_date DATE NOT NULL DEFAULT CURRENT_DATE,
    assigned_officer_id UUID REFERENCES users (id),
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE'
        CHECK (status IN ('ACTIVE', 'INACTIVE', 'SUSPENDED', 'PENDING_VERIFICATION')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT company_farmers_farmer_unique UNIQUE (company_id, farmer_id),
    CONSTRAINT company_farmers_number_unique UNIQUE (company_id, farmer_number)
);

CREATE INDEX company_farmers_company_status_idx ON company_farmers (company_id, status);
CREATE INDEX company_farmers_farmer_idx ON company_farmers (farmer_id);
CREATE INDEX farmers_primary_phone_idx ON farmers (primary_phone);
