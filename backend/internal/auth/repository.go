package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DBTX is satisfied by *pgxpool.Pool and pgx.Tx.
type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Repository wraps auth-related SQL queries.
type Repository struct {
	db DBTX
}

// NewRepository creates an auth repository.
func NewRepository(db DBTX) *Repository { return &Repository{db: db} }

// FindUserByEmail loads a user by case-insensitive email.
func (r *Repository) FindUserByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := r.db.QueryRow(ctx, `
		SELECT u.id, u.full_name, u.email, u.phone, u.password_hash, u.is_active,
		       EXISTS (SELECT 1 FROM platform_admins pa WHERE pa.user_id = u.id)
		FROM users u WHERE lower(u.email) = lower($1)`, email).
		Scan(&u.ID, &u.FullName, &u.Email, &u.Phone, &u.PasswordHash, &u.IsActive, &u.IsPlatformAdmin)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrInvalidCredentials
	}
	if err != nil {
		return User{}, fmt.Errorf("find user by email: %w", err)
	}
	return u, nil
}

// ListMemberships returns active memberships in active companies.
func (r *Repository) ListMemberships(ctx context.Context, userID string) ([]Membership, error) {
	rows, err := r.db.Query(ctx, `
		SELECT c.id, c.name, cu.role
		FROM company_users cu
		JOIN companies c ON c.id = cu.company_id
		WHERE cu.user_id = $1 AND cu.is_active = TRUE AND c.status = 'ACTIVE'
		ORDER BY c.name`, userID)
	if err != nil {
		return nil, fmt.Errorf("list memberships: %w", err)
	}
	defer rows.Close()
	var out []Membership
	for rows.Next() {
		var m Membership
		if err := rows.Scan(&m.CompanyID, &m.CompanyName, &m.Role); err != nil {
			return nil, fmt.Errorf("scan membership: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// GetMembership returns one active membership in an active company.
func (r *Repository) GetMembership(ctx context.Context, userID, companyID string) (Membership, error) {
	var m Membership
	err := r.db.QueryRow(ctx, `
		SELECT c.id, c.name, cu.role
		FROM company_users cu
		JOIN companies c ON c.id = cu.company_id
		WHERE cu.user_id = $1 AND cu.company_id = $2
		  AND cu.is_active = TRUE AND c.status = 'ACTIVE'`, userID, companyID).
		Scan(&m.CompanyID, &m.CompanyName, &m.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return Membership{}, ErrCompanyNotFound
	}
	if err != nil {
		return Membership{}, fmt.Errorf("get membership: %w", err)
	}
	return m, nil
}

// GetUserAuthz returns the authenticated user's profile and active status.
func (r *Repository) GetUserAuthz(ctx context.Context, userID string) (User, error) {
	var u User
	err := r.db.QueryRow(ctx, `
		SELECT u.id, u.full_name, u.email, u.phone, u.password_hash, u.is_active,
		       EXISTS (SELECT 1 FROM platform_admins pa WHERE pa.user_id = u.id)
		FROM users u WHERE u.id = $1`, userID).
		Scan(&u.ID, &u.FullName, &u.Email, &u.Phone, &u.PasswordHash, &u.IsActive, &u.IsPlatformAdmin)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUnauthorized
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return u, nil
}

// HasPendingMembership reports whether the user belongs to a company waiting for approval.
func (r *Repository) HasPendingMembership(ctx context.Context, userID string) (bool, error) {
	var exists bool
	if err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM company_users cu
			JOIN companies c ON c.id = cu.company_id
			WHERE cu.user_id = $1 AND cu.is_active = TRUE AND c.status = 'PENDING'
		)`, userID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check pending membership: %w", err)
	}
	return exists, nil
}

// NewCompany holds the fields stored when a company registers.
type NewCompany struct {
	Name               string
	RegistrationNumber *string
	Email              *string
	Phone              *string
	County             *string
	ContactPerson      *string
}

// InsertCompany creates a PENDING company and returns its ID.
func (r *Repository) InsertCompany(ctx context.Context, tx DBTX, c NewCompany) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO companies (name, registration_number, email, phone, county, contact_person, status)
		VALUES ($1, $2, $3, $4, $5, $6, 'PENDING')
		RETURNING id`,
		c.Name, c.RegistrationNumber, c.Email, c.Phone, c.County, c.ContactPerson).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return "", ErrRegistrationNumberExists
		}
		return "", fmt.Errorf("insert company: %w", err)
	}
	return id, nil
}

// InsertUser creates a user account and returns its ID.
func (r *Repository) InsertUser(ctx context.Context, tx DBTX, fullName, email, phone, passwordHash string) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO users (full_name, email, phone, password_hash, is_active)
		VALUES ($1, $2, NULLIF($3, ''), $4, TRUE)
		RETURNING id`, fullName, email, phone, passwordHash).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return "", ErrEmailExists
		}
		return "", fmt.Errorf("insert user: %w", err)
	}
	return id, nil
}

// InsertMembership adds an active company membership for a user.
func (r *Repository) InsertMembership(ctx context.Context, tx DBTX, companyID, userID, role string) error {
	if _, err := tx.Exec(ctx, `
		INSERT INTO company_users (company_id, user_id, role, is_active)
		VALUES ($1, $2, $3, TRUE)`, companyID, userID, role); err != nil {
		return fmt.Errorf("insert membership: %w", err)
	}
	return nil
}

// CreateRefreshToken stores a hashed refresh token and returns its ID.
func (r *Repository) CreateRefreshToken(ctx context.Context, q DBTX, userID string, companyID *string, hash string, expiresAt time.Time) (string, error) {
	if q == nil {
		q = r.db
	}
	id := uuid.NewString()
	_, err := q.Exec(ctx, `
		INSERT INTO refresh_tokens (id, user_id, company_id, token_hash, expires_at)
		VALUES ($1, $2, $3, $4, $5)`, id, userID, companyID, hash, expiresAt)
	if err != nil {
		return "", fmt.Errorf("create refresh token: %w", err)
	}
	return id, nil
}

// RevokeUserRefreshToken revokes a refresh token only if it belongs to userID.
func (r *Repository) RevokeUserRefreshToken(ctx context.Context, q DBTX, userID, hash string) error {
	_, err := q.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at = now()
		WHERE token_hash = $1 AND user_id = $2 AND revoked_at IS NULL`, hash, userID)
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

// RevokeRefreshToken revokes a refresh token by hash. It succeeds if the token is unknown.
func (r *Repository) RevokeRefreshToken(ctx context.Context, hash string) error {
	if _, err := r.db.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at = now()
		WHERE token_hash = $1 AND revoked_at IS NULL`, hash); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

// RotateRefreshToken revokes oldHash and stores newHash inside tx.
// Reuse of a revoked token revokes every active refresh token of that user.
func (r *Repository) RotateRefreshToken(ctx context.Context, tx pgx.Tx, oldHash, newHash, newID string, newExpires time.Time) (RefreshRecord, error) {
	var rec RefreshRecord
	err := tx.QueryRow(ctx, `
		SELECT id, user_id, company_id, token_hash, expires_at, revoked_at, replaced_by
		FROM refresh_tokens WHERE token_hash = $1 FOR UPDATE`, oldHash).
		Scan(&rec.ID, &rec.UserID, &rec.CompanyID, &rec.TokenHash, &rec.ExpiresAt, &rec.RevokedAt, &rec.ReplacedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return RefreshRecord{}, ErrInvalidToken
	}
	if err != nil {
		return RefreshRecord{}, fmt.Errorf("load refresh token: %w", err)
	}
	if rec.RevokedAt != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE refresh_tokens SET revoked_at = now()
			WHERE user_id = $1 AND revoked_at IS NULL`, rec.UserID); err != nil {
			return RefreshRecord{}, fmt.Errorf("revoke token family: %w", err)
		}
		return RefreshRecord{}, ErrInvalidToken
	}
	if !rec.ExpiresAt.After(time.Now()) {
		return RefreshRecord{}, ErrInvalidToken
	}

	var userActive bool
	if err := tx.QueryRow(ctx, `SELECT is_active FROM users WHERE id = $1`, rec.UserID).Scan(&userActive); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return RefreshRecord{}, ErrInvalidToken
		}
		return RefreshRecord{}, fmt.Errorf("verify user for refresh: %w", err)
	}
	if !userActive {
		return RefreshRecord{}, ErrInvalidToken
	}
	if rec.CompanyID != nil {
		var ok bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM company_users cu JOIN companies c ON c.id = cu.company_id
				WHERE cu.user_id = $1 AND cu.company_id = $2
				  AND cu.is_active = TRUE AND c.status = 'ACTIVE'
			)`, rec.UserID, *rec.CompanyID).Scan(&ok); err != nil {
			return RefreshRecord{}, fmt.Errorf("verify membership for refresh: %w", err)
		}
		if !ok {
			return RefreshRecord{}, ErrInvalidToken
		}
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO refresh_tokens (id, user_id, company_id, token_hash, expires_at)
		VALUES ($1, $2, $3, $4, $5)`, newID, rec.UserID, rec.CompanyID, newHash, newExpires); err != nil {
		if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return RefreshRecord{}, ErrInvalidToken
		}
		return RefreshRecord{}, fmt.Errorf("store rotated refresh token: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at = now(), replaced_by = $1
		WHERE id = $2`, newID, rec.ID); err != nil {
		return RefreshRecord{}, fmt.Errorf("revoke rotated refresh token: %w", err)
	}
	return rec, nil
}
