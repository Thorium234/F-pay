-- Platform administration and company self-registration.
-- A public registration creates a PENDING company with a COMPANY_ADMIN user.
-- A platform administrator must approve the company before its users can sign in.

CREATE TABLE platform_admins (
    user_id UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE companies
    ADD COLUMN email VARCHAR(255),
    ADD COLUMN phone VARCHAR(30),
    ADD COLUMN county VARCHAR(100),
    ADD COLUMN contact_person VARCHAR(200),
    ADD COLUMN rejection_reason TEXT;

CREATE UNIQUE INDEX companies_registration_number_unique
    ON companies (lower(registration_number))
    WHERE registration_number IS NOT NULL AND registration_number <> '';
