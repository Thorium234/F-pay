package farmers

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DBTX is satisfied by *pgxpool.Pool and pgx.Tx.
type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Repository wraps tenant-scoped farmer SQL queries.
type Repository struct {
	db DBTX
}

// NewRepository creates a farmers repository.
func NewRepository(db DBTX) *Repository { return &Repository{db: db} }

const farmerViewSelect = `
	SELECT cf.id, cf.farmer_id, cf.farmer_number,
	       f.first_name, f.middle_name, f.last_name,
	       f.primary_phone, f.secondary_phone, f.date_of_birth, f.gender,
	       cf.status, cf.registration_date, cf.assigned_officer_id,
	       f.created_at, GREATEST(f.updated_at, cf.updated_at)
	FROM company_farmers cf
	JOIN farmers f ON f.id = cf.farmer_id`

func scanFarmerView(row interface{ Scan(dest ...any) error }) (FarmerView, error) {
	var v FarmerView
	err := row.Scan(
		&v.CompanyFarmerID, &v.FarmerID, &v.FarmerNumber,
		&v.FirstName, &v.MiddleName, &v.LastName,
		&v.PrimaryPhone, &v.SecondaryPhone, &v.DateOfBirth, &v.Gender,
		&v.Status, &v.RegistrationDate, &v.AssignedOfficerID,
		&v.CreatedAt, &v.UpdatedAt,
	)
	return v, err
}

// InsertFarmer stores a new global farmer identity.
func (r *Repository) InsertFarmer(ctx context.Context, tx DBTX, f Farmer) (Farmer, error) {
	var out Farmer
	err := tx.QueryRow(ctx, `
		INSERT INTO farmers (first_name, middle_name, last_name, date_of_birth, primary_phone, secondary_phone, gender, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, first_name, middle_name, last_name, date_of_birth, primary_phone, secondary_phone, gender, status, created_at, updated_at`,
		f.FirstName, f.MiddleName, f.LastName, f.DateOfBirth, f.PrimaryPhone, f.SecondaryPhone, f.Gender, f.Status,
	).Scan(&out.ID, &out.FirstName, &out.MiddleName, &out.LastName, &out.DateOfBirth, &out.PrimaryPhone, &out.SecondaryPhone, &out.Gender, &out.Status, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return Farmer{}, fmt.Errorf("insert farmer: %w", err)
	}
	return out, nil
}

// InsertCompanyFarmer creates the company relationship for a farmer.
func (r *Repository) InsertCompanyFarmer(ctx context.Context, tx DBTX, cf CompanyFarmer) (CompanyFarmer, error) {
	var out CompanyFarmer
	err := tx.QueryRow(ctx, `
		INSERT INTO company_farmers (company_id, farmer_id, farmer_number, registration_date, assigned_officer_id, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, company_id, farmer_id, farmer_number, registration_date, assigned_officer_id, status, created_at, updated_at`,
		cf.CompanyID, cf.FarmerID, cf.FarmerNumber, cf.RegistrationDate, cf.AssignedOfficerID, cf.Status,
	).Scan(&out.ID, &out.CompanyID, &out.FarmerID, &out.FarmerNumber, &out.RegistrationDate, &out.AssignedOfficerID, &out.Status, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return CompanyFarmer{}, ErrFarmerNumberExists
		}
		return CompanyFarmer{}, fmt.Errorf("insert company farmer: %w", err)
	}
	return out, nil
}

// GetView returns one farmer relationship scoped to companyID.
func (r *Repository) GetView(ctx context.Context, q DBTX, companyID, companyFarmerID string, forUpdate bool) (FarmerView, error) {
	if q == nil {
		q = r.db
	}
	query := farmerViewSelect + ` WHERE cf.company_id = $1 AND cf.id = $2`
	if forUpdate {
		query += ` FOR UPDATE OF cf, f`
	}
	v, err := scanFarmerView(q.QueryRow(ctx, query, companyID, companyFarmerID))
	if errors.Is(err, pgx.ErrNoRows) {
		return FarmerView{}, ErrFarmerNotFound
	}
	if err != nil {
		return FarmerView{}, fmt.Errorf("get farmer: %w", err)
	}
	return v, nil
}

// PhoneExistsInCompany reports whether another farmer in the company already uses phone as primary phone.
func (r *Repository) PhoneExistsInCompany(ctx context.Context, q DBTX, companyID, phone, excludeCompanyFarmerID string) (bool, error) {
	if q == nil {
		q = r.db
	}
	query := `
		SELECT EXISTS (
			SELECT 1 FROM company_farmers cf
			JOIN farmers f ON f.id = cf.farmer_id
			WHERE cf.company_id = $1 AND f.primary_phone = $2`
	args := []any{companyID, phone}
	if excludeCompanyFarmerID != "" {
		query += ` AND cf.id <> $3`
		args = append(args, excludeCompanyFarmerID)
	}
	query += `)`
	var exists bool
	if err := q.QueryRow(ctx, query, args...).Scan(&exists); err != nil {
		return false, fmt.Errorf("check farmer phone: %w", err)
	}
	return exists, nil
}

// UpdateFarmerInCompany updates the editable farmer fields and touches the company relationship.
func (r *Repository) UpdateFarmerInCompany(ctx context.Context, tx DBTX, companyID, companyFarmerID, farmerID string, f Farmer) error {
	if _, err := tx.Exec(ctx, `
		UPDATE farmers
		SET first_name = $2, middle_name = $3, last_name = $4,
		    date_of_birth = $5, primary_phone = $6, secondary_phone = $7, gender = $8,
		    updated_at = now()
		WHERE id = $1`,
		farmerID, f.FirstName, f.MiddleName, f.LastName, f.DateOfBirth, f.PrimaryPhone, f.SecondaryPhone, f.Gender,
	); err != nil {
		return fmt.Errorf("update farmer: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE company_farmers SET updated_at = now()
		WHERE company_id = $1 AND id = $2`, companyID, companyFarmerID); err != nil {
		return fmt.Errorf("touch company farmer: %w", err)
	}
	return nil
}

// Deactivate marks a farmer relationship inactive.
func (r *Repository) Deactivate(ctx context.Context, tx DBTX, companyID, companyFarmerID string) error {
	tag, err := tx.Exec(ctx, `
		UPDATE company_farmers SET status = 'INACTIVE', updated_at = now()
		WHERE company_id = $1 AND id = $2 AND status <> 'INACTIVE'`, companyID, companyFarmerID)
	if err != nil {
		return fmt.Errorf("deactivate farmer: %w", err)
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	var exists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM company_farmers WHERE company_id = $1 AND id = $2)`,
		companyID, companyFarmerID).Scan(&exists); err != nil {
		return fmt.Errorf("check farmer for deactivate: %w", err)
	}
	if !exists {
		return ErrFarmerNotFound
	}
	return ErrFarmerInactive
}

// ListFarmers returns company farmers with optional search, status filter and pagination.
func (r *Repository) ListFarmers(ctx context.Context, companyID string, filter ListFilter) ([]FarmerView, int, error) {
	where := `cf.company_id = $1`
	args := []any{companyID}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where += fmt.Sprintf(" AND cf.status = $%d", len(args))
	}
	if filter.Query != "" {
		args = append(args, "%"+escapeLike(filter.Query)+"%")
		n := len(args)
		where += fmt.Sprintf(` AND (
			f.first_name ILIKE $%d ESCAPE '\' OR
			COALESCE(f.middle_name, '') ILIKE $%d ESCAPE '\' OR
			f.last_name ILIKE $%d ESCAPE '\' OR
			CONCAT_WS(' ', f.first_name, f.middle_name, f.last_name) ILIKE $%d ESCAPE '\' OR
			cf.farmer_number ILIKE $%d ESCAPE '\' OR
			COALESCE(f.primary_phone, '') ILIKE $%d ESCAPE '\'
		)`, n, n, n, n, n, n)
	}

	var total int
	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM company_farmers cf
		JOIN farmers f ON f.id = cf.farmer_id
		WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count farmers: %w", err)
	}

	listArgs := make([]any, 0, len(args)+2)
	listArgs = append(listArgs, args...)
	listArgs = append(listArgs, filter.Limit, (filter.Page-1)*filter.Limit)
	limitArg := len(args) + 1
	offsetArg := len(args) + 2
	query := farmerViewSelect + ` WHERE ` + where +
		fmt.Sprintf(" ORDER BY f.last_name, f.first_name, cf.farmer_number, cf.id LIMIT $%d OFFSET $%d", limitArg, offsetArg)
	rows, err := r.db.Query(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list farmers: %w", err)
	}
	defer rows.Close()
	out := make([]FarmerView, 0)
	for rows.Next() {
		v, err := scanFarmerView(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan farmer: %w", err)
		}
		out = append(out, v)
	}
	return out, total, rows.Err()
}

// FindMatchesByPhone returns company farmers with the given primary phone.
func (r *Repository) FindMatchesByPhone(ctx context.Context, q DBTX, companyID, phone, excludeCompanyFarmerID string) ([]FarmerView, error) {
	if q == nil {
		q = r.db
	}
	query := farmerViewSelect + ` WHERE cf.company_id = $1 AND f.primary_phone = $2`
	args := []any{companyID, phone}
	if excludeCompanyFarmerID != "" {
		query += ` AND cf.id <> $3`
		args = append(args, excludeCompanyFarmerID)
	}
	query += ` ORDER BY f.last_name, f.first_name, cf.id LIMIT 10`
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("find farmers by phone: %w", err)
	}
	defer rows.Close()
	out := make([]FarmerView, 0)
	for rows.Next() {
		v, err := scanFarmerView(rows)
		if err != nil {
			return nil, fmt.Errorf("scan farmer match: %w", err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}
