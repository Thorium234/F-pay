package agriculture

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DBTX is satisfied by *pgxpool.Pool and pgx.Tx.
type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Repository wraps agriculture setup SQL queries.
type Repository struct {
	db DBTX
}

// NewRepository creates an agriculture repository.
func NewRepository(db DBTX) *Repository { return &Repository{db: db} }

// ListSectors returns all supported sectors with company enablement state.
func (r *Repository) ListSectors(ctx context.Context, companyID string) ([]Sector, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.code, s.name,
		       EXISTS (SELECT 1 FROM company_sectors cs WHERE cs.company_id = $1 AND cs.sector_id = s.id)
		FROM sectors s ORDER BY s.name`, companyID)
	if err != nil {
		return nil, fmt.Errorf("list sectors: %w", err)
	}
	defer rows.Close()
	var out []Sector
	for rows.Next() {
		var s Sector
		if err := rows.Scan(&s.ID, &s.Code, &s.Name, &s.Enabled); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// ListCrops returns the supported crop catalog with company enablement state.
func (r *Repository) ListCrops(ctx context.Context, companyID, sectorID string) ([]CropCatalogItem, error) {
	query := `
		SELECT c.id, c.sector_id, s.code, s.name, c.code, c.name, c.default_unit,
		       EXISTS (SELECT 1 FROM company_crops cc WHERE cc.company_id = $1 AND cc.crop_id = c.id)
		FROM crops c JOIN sectors s ON s.id = c.sector_id`
	args := []any{companyID}
	if sectorID != "" {
		query += ` WHERE c.sector_id = $2`
		args = append(args, sectorID)
	}
	query += ` ORDER BY c.name`
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list crops: %w", err)
	}
	defer rows.Close()
	var out []CropCatalogItem
	for rows.Next() {
		var c CropCatalogItem
		if err := rows.Scan(&c.ID, &c.SectorID, &c.SectorCode, &c.SectorName, &c.Code, &c.Name, &c.DefaultUnit, &c.Enabled); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// SectorExists reports whether a supported sector exists.
func (r *Repository) SectorExists(ctx context.Context, q DBTX, sectorID string) (bool, error) {
	if q == nil {
		q = r.db
	}
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sectors WHERE id = $1)`, sectorID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check sector: %w", err)
	}
	return exists, nil
}

// SectorEnabled reports whether the company has enabled the sector.
func (r *Repository) SectorEnabled(ctx context.Context, q DBTX, companyID, sectorID string) (bool, error) {
	if q == nil {
		q = r.db
	}
	var exists bool
	err := q.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM company_sectors WHERE company_id = $1 AND sector_id = $2)`,
		companyID, sectorID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check company sector: %w", err)
	}
	return exists, nil
}

// ListCompanySectors returns the sectors enabled for a company.
func (r *Repository) ListCompanySectors(ctx context.Context, companyID string) ([]CompanySector, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.code, s.name, cs.created_at
		FROM company_sectors cs JOIN sectors s ON s.id = cs.sector_id
		WHERE cs.company_id = $1 ORDER BY s.name`, companyID)
	if err != nil {
		return nil, fmt.Errorf("list company sectors: %w", err)
	}
	defer rows.Close()
	var out []CompanySector
	for rows.Next() {
		var s CompanySector
		if err := rows.Scan(&s.SectorID, &s.Code, &s.Name, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// EnableCompanySector enables a sector for a company.
func (r *Repository) EnableCompanySector(ctx context.Context, tx DBTX, companyID, sectorID, actorID string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO company_sectors (company_id, sector_id, enabled_by) VALUES ($1, $2, $3)`,
		companyID, sectorID, actorID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrSectorAlreadyEnabled
		}
		return fmt.Errorf("enable company sector: %w", err)
	}
	return nil
}

// GetCropCatalog loads one catalog crop.
func (r *Repository) GetCropCatalog(ctx context.Context, q DBTX, cropID string) (CropCatalogItem, error) {
	if q == nil {
		q = r.db
	}
	var c CropCatalogItem
	err := q.QueryRow(ctx, `
		SELECT c.id, c.sector_id, s.code, s.name, c.code, c.name, c.default_unit
		FROM crops c JOIN sectors s ON s.id = c.sector_id WHERE c.id = $1`, cropID).
		Scan(&c.ID, &c.SectorID, &c.SectorCode, &c.SectorName, &c.Code, &c.Name, &c.DefaultUnit)
	if errors.Is(err, pgx.ErrNoRows) {
		return CropCatalogItem{}, ErrCropNotFound
	}
	if err != nil {
		return CropCatalogItem{}, fmt.Errorf("get crop: %w", err)
	}
	return c, nil
}

const companyCropSelect = `
	SELECT cc.id, cc.crop_id, cc.sector_id, s.code, c.code, c.name, cc.local_name,
	       cc.unit_of_measure, cc.is_active, cc.created_at, cc.updated_at
	FROM company_crops cc
	JOIN crops c ON c.id = cc.crop_id
	JOIN sectors s ON s.id = cc.sector_id`

func scanCompanyCrop(row interface{ Scan(dest ...any) error }) (CompanyCrop, error) {
	var c CompanyCrop
	err := row.Scan(&c.ID, &c.CropID, &c.SectorID, &c.SectorCode, &c.Code, &c.Name,
		&c.LocalName, &c.UnitOfMeasure, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// InsertCompanyCrop configures a crop for a company.
func (r *Repository) InsertCompanyCrop(ctx context.Context, tx DBTX, companyID, sectorID, cropID string, localName *string, unit, actorID string) (CompanyCrop, error) {
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO company_crops (company_id, sector_id, crop_id, local_name, unit_of_measure, created_by)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		companyID, sectorID, cropID, localName, unit, actorID).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return CompanyCrop{}, ErrCropAlreadyConfigured
		}
		return CompanyCrop{}, fmt.Errorf("insert company crop: %w", err)
	}
	c, err := scanCompanyCrop(tx.QueryRow(ctx, companyCropSelect+` WHERE cc.id = $1 AND cc.company_id = $2`, id, companyID))
	if err != nil {
		return CompanyCrop{}, fmt.Errorf("get company crop: %w", err)
	}
	return c, nil
}

// ListCompanyCrops returns crops configured for a company.
func (r *Repository) ListCompanyCrops(ctx context.Context, companyID string) ([]CompanyCrop, error) {
	rows, err := r.db.Query(ctx, companyCropSelect+` WHERE cc.company_id = $1 ORDER BY c.name`, companyID)
	if err != nil {
		return nil, fmt.Errorf("list company crops: %w", err)
	}
	defer rows.Close()
	var out []CompanyCrop
	for rows.Next() {
		c, err := scanCompanyCrop(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetCompanyCrop loads one crop configured for a company.
func (r *Repository) GetCompanyCrop(ctx context.Context, q DBTX, companyID, cropID string, forUpdate bool) (CompanyCrop, error) {
	if q == nil {
		q = r.db
	}
	query := companyCropSelect + ` WHERE cc.company_id = $1 AND cc.id = $2`
	if forUpdate {
		query += ` FOR UPDATE`
	}
	c, err := scanCompanyCrop(q.QueryRow(ctx, query, companyID, cropID))
	if errors.Is(err, pgx.ErrNoRows) {
		return CompanyCrop{}, ErrCropNotFound
	}
	if err != nil {
		return CompanyCrop{}, fmt.Errorf("get company crop: %w", err)
	}
	return c, nil
}

const locationSelect = `
	SELECT id, company_id, parent_id, code, name, location_type, county, address,
	       is_active, created_at, updated_at
	FROM company_locations`

func scanLocation(row interface{ Scan(dest ...any) error }) (Location, error) {
	var l Location
	err := row.Scan(&l.ID, &l.CompanyID, &l.ParentID, &l.Code, &l.Name, &l.LocationType,
		&l.County, &l.Address, &l.IsActive, &l.CreatedAt, &l.UpdatedAt)
	return l, err
}

// ListLocations returns company locations ordered by name.
func (r *Repository) ListLocations(ctx context.Context, companyID string, onlyActive bool) ([]Location, error) {
	query := locationSelect + ` WHERE company_id = $1`
	if onlyActive {
		query += ` AND is_active = TRUE`
	}
	query += ` ORDER BY name, code`
	rows, err := r.db.Query(ctx, query, companyID)
	if err != nil {
		return nil, fmt.Errorf("list locations: %w", err)
	}
	defer rows.Close()
	var out []Location
	for rows.Next() {
		l, err := scanLocation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// GetLocation loads one company location.
func (r *Repository) GetLocation(ctx context.Context, q DBTX, companyID, id string, forUpdate bool) (Location, error) {
	if q == nil {
		q = r.db
	}
	query := locationSelect + ` WHERE company_id = $1 AND id = $2`
	if forUpdate {
		query += ` FOR UPDATE`
	}
	l, err := scanLocation(q.QueryRow(ctx, query, companyID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Location{}, ErrLocationNotFound
	}
	if err != nil {
		return Location{}, fmt.Errorf("get location: %w", err)
	}
	return l, nil
}

// ValidParentLocation reports whether parentID is an active location in the company, excluding excludeID.
func (r *Repository) ValidParentLocation(ctx context.Context, q DBTX, companyID, parentID, excludeID string) (bool, error) {
	if q == nil {
		q = r.db
	}
	var ok bool
	err := q.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM company_locations
			WHERE company_id = $1 AND id = $2 AND is_active = TRUE
			  AND ($3::text = '' OR id <> NULLIF($3, '')::uuid)
		)`, companyID, parentID, excludeID).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("check parent location: %w", err)
	}
	return ok, nil
}

// InsertLocation creates a company location.
func (r *Repository) InsertLocation(ctx context.Context, tx DBTX, l Location, actorID string) (Location, error) {
	row := tx.QueryRow(ctx, `
		INSERT INTO company_locations (company_id, parent_id, code, name, location_type, county, address, is_active, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, TRUE, $8)
		RETURNING id, company_id, parent_id, code, name, location_type, county, address, is_active, created_at, updated_at`,
		l.CompanyID, l.ParentID, l.Code, l.Name, l.LocationType, l.County, l.Address, actorID)
	out, err := scanLocation(row)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Location{}, ErrLocationCodeExists
		}
		return Location{}, fmt.Errorf("insert location: %w", err)
	}
	return out, nil
}

// UpdateLocation saves changed location fields.
func (r *Repository) UpdateLocation(ctx context.Context, tx DBTX, l Location) (Location, error) {
	row := tx.QueryRow(ctx, `
		UPDATE company_locations
		SET parent_id = $3, code = $4, name = $5, location_type = $6, county = $7, address = $8, updated_at = now()
		WHERE company_id = $1 AND id = $2
		RETURNING id, company_id, parent_id, code, name, location_type, county, address, is_active, created_at, updated_at`,
		l.CompanyID, l.ID, l.ParentID, l.Code, l.Name, l.LocationType, l.County, l.Address)
	out, err := scanLocation(row)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Location{}, ErrLocationCodeExists
		}
		return Location{}, fmt.Errorf("update location: %w", err)
	}
	return out, nil
}

// DeactivateLocation marks a location inactive.
func (r *Repository) DeactivateLocation(ctx context.Context, tx DBTX, companyID, id string) (Location, error) {
	row := tx.QueryRow(ctx, `
		UPDATE company_locations SET is_active = FALSE, updated_at = now()
		WHERE company_id = $1 AND id = $2
		RETURNING id, company_id, parent_id, code, name, location_type, county, address, is_active, created_at, updated_at`,
		companyID, id)
	out, err := scanLocation(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Location{}, ErrLocationNotFound
	}
	if err != nil {
		return Location{}, fmt.Errorf("deactivate location: %w", err)
	}
	return out, nil
}
