package farmers

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const bankAccountColumns = `id, company_id, company_farmer_id, bank_name, bank_code, account_name,
	account_number_encrypted, account_fingerprint, branch_name, verification_status, is_primary,
	verified_at, created_at, updated_at`

func scanBankAccount(row interface{ Scan(dest ...any) error }) (BankAccount, error) {
	var a BankAccount
	err := row.Scan(&a.ID, &a.CompanyID, &a.CompanyFarmerID, &a.BankName, &a.BankCode, &a.AccountName,
		&a.AccountNumberEncrypted, &a.AccountFingerprint, &a.BranchName, &a.VerificationStatus,
		&a.IsPrimary, &a.VerifiedAt, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

// InsertBankAccount stores a farmer bank account.
func (r *Repository) InsertBankAccount(ctx context.Context, tx DBTX, a BankAccount) (BankAccount, error) {
	created, err := scanBankAccount(tx.QueryRow(ctx, `
		INSERT INTO farmer_bank_accounts (
			company_id, company_farmer_id, bank_name, bank_code, account_name,
			account_number_encrypted, account_fingerprint, branch_name, verification_status, is_primary
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING `+bankAccountColumns,
		a.CompanyID, a.CompanyFarmerID, a.BankName, a.BankCode, a.AccountName,
		a.AccountNumberEncrypted, a.AccountFingerprint, a.BranchName, a.VerificationStatus, a.IsPrimary))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return BankAccount{}, ErrBankAccountExists
		}
		return BankAccount{}, fmt.Errorf("insert bank account: %w", err)
	}
	return created, nil
}

// GetBankAccount returns one bank account scoped to company and farmer.
func (r *Repository) GetBankAccount(ctx context.Context, q DBTX, companyID, companyFarmerID, id string, forUpdate bool) (BankAccount, error) {
	if q == nil {
		q = r.db
	}
	query := `SELECT ` + bankAccountColumns + `
		FROM farmer_bank_accounts
		WHERE company_id = $1 AND company_farmer_id = $2 AND id = $3`
	if forUpdate {
		query += ` FOR UPDATE`
	}
	a, err := scanBankAccount(q.QueryRow(ctx, query, companyID, companyFarmerID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return BankAccount{}, ErrBankAccountNotFound
	}
	if err != nil {
		return BankAccount{}, fmt.Errorf("get bank account: %w", err)
	}
	return a, nil
}

// ListBankAccounts returns the bank accounts of one company farmer.
func (r *Repository) ListBankAccounts(ctx context.Context, q DBTX, companyID, companyFarmerID string) ([]BankAccount, error) {
	if q == nil {
		q = r.db
	}
	rows, err := q.Query(ctx, `SELECT `+bankAccountColumns+`
		FROM farmer_bank_accounts
		WHERE company_id = $1 AND company_farmer_id = $2
		ORDER BY is_primary DESC, created_at ASC, id ASC`, companyID, companyFarmerID)
	if err != nil {
		return nil, fmt.Errorf("list bank accounts: %w", err)
	}
	defer rows.Close()
	out := make([]BankAccount, 0)
	for rows.Next() {
		a, err := scanBankAccount(rows)
		if err != nil {
			return nil, fmt.Errorf("scan bank account: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CountBankAccounts returns how many bank accounts a farmer has.
func (r *Repository) CountBankAccounts(ctx context.Context, q DBTX, companyID, companyFarmerID string) (int, error) {
	if q == nil {
		q = r.db
	}
	var count int
	if err := q.QueryRow(ctx, `
		SELECT COUNT(*) FROM farmer_bank_accounts
		WHERE company_id = $1 AND company_farmer_id = $2`, companyID, companyFarmerID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count bank accounts: %w", err)
	}
	return count, nil
}

// ClearPrimaryBankAccounts removes the primary flag from a farmer's accounts.
func (r *Repository) ClearPrimaryBankAccounts(ctx context.Context, tx DBTX, companyID, companyFarmerID, exceptID string) error {
	query := `UPDATE farmer_bank_accounts SET is_primary = FALSE, updated_at = now()
		WHERE company_id = $1 AND company_farmer_id = $2 AND is_primary = TRUE`
	args := []any{companyID, companyFarmerID}
	if exceptID != "" {
		query += ` AND id <> $3`
		args = append(args, exceptID)
	}
	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("clear primary bank accounts: %w", err)
	}
	return nil
}

// SaveBankAccount persists changes to an existing bank account.
func (r *Repository) SaveBankAccount(ctx context.Context, tx DBTX, a BankAccount) error {
	tag, err := tx.Exec(ctx, `
		UPDATE farmer_bank_accounts
		SET bank_name = $4, bank_code = $5, account_name = $6,
		    account_number_encrypted = $7, account_fingerprint = $8, branch_name = $9,
		    verification_status = $10, is_primary = $11, verified_at = $12, updated_at = now()
		WHERE id = $1 AND company_id = $2 AND company_farmer_id = $3`,
		a.ID, a.CompanyID, a.CompanyFarmerID, a.BankName, a.BankCode, a.AccountName,
		a.AccountNumberEncrypted, a.AccountFingerprint, a.BranchName,
		a.VerificationStatus, a.IsPrimary, a.VerifiedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrBankAccountExists
		}
		return fmt.Errorf("save bank account: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrBankAccountNotFound
	}
	return nil
}
