-- Agricultural setup: supported sectors and crops, company enablement and
-- company locations (factories, collection centers, headquarters).

CREATE TABLE sectors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(150) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE crops (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sector_id UUID NOT NULL REFERENCES sectors (id),
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(150) NOT NULL,
    default_unit VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO sectors (code, name) VALUES
    ('SUGAR', 'Sugar'),
    ('COFFEE', 'Coffee'),
    ('TEA', 'Tea');

INSERT INTO crops (sector_id, code, name, default_unit)
SELECT s.id, v.code, v.name, v.default_unit
FROM (
    VALUES
        ('SUGAR', 'SUGARCANE', 'Sugarcane', 'KG'),
        ('COFFEE', 'COFFEE_CHERRY', 'Coffee cherry', 'KG'),
        ('TEA', 'GREEN_LEAF', 'Green leaf tea', 'KG')
) AS v(sector_code, code, name, default_unit)
JOIN sectors s ON s.code = v.sector_code;

CREATE TABLE company_sectors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies (id),
    sector_id UUID NOT NULL REFERENCES sectors (id),
    enabled_by UUID REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, sector_id)
);

CREATE TABLE company_crops (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies (id),
    sector_id UUID NOT NULL REFERENCES sectors (id),
    crop_id UUID NOT NULL REFERENCES crops (id),
    local_name VARCHAR(150),
    unit_of_measure VARCHAR(20) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, crop_id)
);

CREATE INDEX company_crops_company_idx ON company_crops (company_id, is_active);

CREATE TABLE company_locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies (id),
    parent_id UUID REFERENCES company_locations (id),
    code VARCHAR(50) NOT NULL,
    name VARCHAR(150) NOT NULL,
    location_type VARCHAR(30) NOT NULL DEFAULT 'COLLECTION_CENTER'
        CHECK (location_type IN ('FACTORY', 'COLLECTION_CENTER', 'HEADQUARTERS', 'OTHER')),
    county VARCHAR(100),
    address TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, code)
);

CREATE INDEX company_locations_company_idx ON company_locations (company_id, is_active);
