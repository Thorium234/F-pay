package platform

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

// Repository wraps platform administration SQL queries.
type Repository struct {
	db DBTX
}

// NewRepository creates a platform repository.
func NewRepository(db DBTX) *Repository { return &Repository{db: db} }

const companySelect = `
	SELECT c.id, c.name, c.registration_number, c.email, c.phone, c.county, c.contact_person,
	       c.status, c.rejection_reason, a.full_name, a.email, c.created_at, c.updated_at
	FROM companies c
	LEFT JOIN LATERAL (
		SELECT u.full_name, u.email
		FROM company_users cu
		JOIN users u ON u.id = cu.user_id
		WHERE cu.company_id = c.id AND cu.role = 'COMPANY_ADMIN' AND cu.is_active = TRUE
		ORDER BY cu.created_at, u.id
		LIMIT 1
	) a ON TRUE`

func scanCompany(row interface{ Scan(dest ...any) error }) (Company, error) {
	var c Company
	err := row.Scan(&c.ID, &c.Name, &c.RegistrationNumber, &c.Email, &c.Phone, &c.County, &c.ContactPerson,
		&c.Status, &c.RejectionReason, &c.AdminName, &c.AdminEmail, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// GetCompany returns one company by ID, optionally locking it for update.
func (r *Repository) GetCompany(ctx context.Context, q DBTX, id string, forUpdate bool) (Company, error) {
	if q == nil {
		q = r.db
	}
	query := companySelect + ` WHERE c.id = $1`
	if forUpdate {
		query += ` FOR UPDATE OF c`
	}
	c, err := scanCompany(q.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Company{}, ErrCompanyNotFound
	}
	if err != nil {
		return Company{}, fmt.Errorf("get platform company: %w", err)
	}
	return c, nil
}

// ListCompanies returns companies with optional status filter, search and pagination.
func (r *Repository) ListCompanies(ctx context.Context, filter ListFilter) ([]Company, int, error) {
	where := `TRUE`
	args := []any{}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where += fmt.Sprintf(" AND c.status = $%d", len(args))
	}
	if filter.Query != "" {
		args = append(args, "%"+escapeLike(filter.Query)+"%")
		n := len(args)
		where += fmt.Sprintf(` AND (
			c.name ILIKE $%d ESCAPE '\' OR
			COALESCE(c.registration_number, '') ILIKE $%d ESCAPE '\' OR
			COALESCE(c.email, '') ILIKE $%d ESCAPE '\' OR
			COALESCE(c.county, '') ILIKE $%d ESCAPE '\' OR
			COALESCE(c.contact_person, '') ILIKE $%d ESCAPE '\'
		)`, n, n, n, n, n)
	}

	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM companies c WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count platform companies: %w", err)
	}

	listArgs := make([]any, 0, len(args)+2)
	listArgs = append(listArgs, args...)
	listArgs = append(listArgs, filter.Limit, (filter.Page-1)*filter.Limit)
	query := companySelect + ` WHERE ` + where +
		fmt.Sprintf(" ORDER BY c.created_at DESC, c.id DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	rows, err := r.db.Query(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list platform companies: %w", err)
	}
	defer rows.Close()
	out := make([]Company, 0)
	for rows.Next() {
		c, err := scanCompany(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan platform company: %w", err)
		}
		out = append(out, c)
	}
	return out, total, rows.Err()
}

// UpdateCompanyStatus updates a company status and optional rejection reason.
func (r *Repository) UpdateCompanyStatus(ctx context.Context, tx DBTX, id, status string, rejectionReason *string) error {
	tag, err := tx.Exec(ctx, `
		UPDATE companies
		SET status = $2, rejection_reason = $3, updated_at = now()
		WHERE id = $1`, id, status, rejectionReason)
	if err != nil {
		return fmt.Errorf("update company status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrCompanyNotFound
	}
	return nil
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}
