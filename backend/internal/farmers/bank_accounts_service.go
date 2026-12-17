package farmers

import (
	"bytes"
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Thorium234/F-pay/backend/internal/audit"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

// Bank account verification statuses.
const (
	BankVerificationPending  = "PENDING"
	BankVerificationVerified = "VERIFIED"
)

// BankAccount is a stored farmer bank account. The account number is encrypted.
type BankAccount struct {
	ID                     string
	CompanyID              string
	CompanyFarmerID        string
	BankName               string
	BankCode               *string
	AccountName            string
	AccountNumberEncrypted []byte
	AccountFingerprint     []byte
	BranchName             *string
	VerificationStatus     string
	IsPrimary              bool
	VerifiedAt             *time.Time
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

// BankAccountView is the safe, masked view returned to clients.
type BankAccountView struct {
	ID                  string
	CompanyFarmerID     string
	BankName            string
	BankCode            *string
	AccountName         string
	AccountNumberMasked string
	BranchName          *string
	VerificationStatus  string
	IsPrimary           bool
	VerifiedAt          *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// AddBankAccountInput is the request to add a bank account to a farmer.
type AddBankAccountInput struct {
	CompanyID     string
	ActorID       string
	RequestID     string
	FarmerID      string
	BankName      string
	BankCode      string
	AccountName   string
	AccountNumber string
	BranchName    string
	IsPrimary     bool
}

// UpdateBankAccountInput is the request to change bank account details.
type UpdateBankAccountInput struct {
	CompanyID     string
	ActorID       string
	RequestID     string
	FarmerID      string
	AccountID     string
	BankName      *string
	BankCode      *string
	AccountName   *string
	AccountNumber *string
	BranchName    *string
	Reason        string
}

var accountNumberRe = regexp.MustCompile(`^[0-9]{4,20}$`)

func maskAccountNumber(number string) string {
	if len(number) <= 4 {
		return strings.Repeat("*", len(number))
	}
	return "****" + number[len(number)-4:]
}

func (s *Service) bankAccountView(a BankAccount) (BankAccountView, error) {
	if s.cipher == nil {
		return BankAccountView{}, fmt.Errorf("field cipher is not configured")
	}
	number, err := s.cipher.Decrypt(a.AccountNumberEncrypted)
	if err != nil {
		return BankAccountView{}, fmt.Errorf("decrypt bank account number: %w", err)
	}
	return BankAccountView{
		ID:                  a.ID,
		CompanyFarmerID:     a.CompanyFarmerID,
		BankName:            a.BankName,
		BankCode:            a.BankCode,
		AccountName:         a.AccountName,
		AccountNumberMasked: maskAccountNumber(number),
		BranchName:          a.BranchName,
		VerificationStatus:  a.VerificationStatus,
		IsPrimary:           a.IsPrimary,
		VerifiedAt:          a.VerifiedAt,
		CreatedAt:           a.CreatedAt,
		UpdatedAt:           a.UpdatedAt,
	}, nil
}

func (s *Service) bankAccountViews(accounts []BankAccount) ([]BankAccountView, error) {
	out := make([]BankAccountView, 0, len(accounts))
	for _, a := range accounts {
		v, err := s.bankAccountView(a)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func bankAccountAuditView(v BankAccountView) map[string]any {
	return map[string]any{
		"bank_account_id":       v.ID,
		"company_farmer_id":     v.CompanyFarmerID,
		"bank_name":             v.BankName,
		"bank_code":             v.BankCode,
		"account_name":          v.AccountName,
		"account_number_masked": v.AccountNumberMasked,
		"branch_name":           v.BranchName,
		"verification_status":   v.VerificationStatus,
		"is_primary":            v.IsPrimary,
	}
}

func validateAccountNumber(details map[string]string, field, raw string) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		details[field] = "Account number is required."
		return ""
	}
	if !accountNumberRe.MatchString(v) {
		details[field] = "Account number must be 4 to 20 digits."
		return ""
	}
	return v
}

// ListBankAccounts returns masked bank accounts for a farmer in the company.
func (s *Service) ListBankAccounts(ctx context.Context, companyID, farmerID string) ([]BankAccountView, error) {
	farmerID = strings.TrimSpace(farmerID)
	if _, err := uuid.Parse(farmerID); err != nil {
		return nil, httpx.Validation(map[string]string{"id": "Farmer ID is invalid."})
	}
	if _, err := s.repo.GetView(ctx, nil, companyID, farmerID, false); err != nil {
		return nil, err
	}
	accounts, err := s.repo.ListBankAccounts(ctx, nil, companyID, farmerID)
	if err != nil {
		return nil, err
	}
	return s.bankAccountViews(accounts)
}

// AddBankAccount encrypts and stores a new bank account for a farmer.
func (s *Service) AddBankAccount(ctx context.Context, in AddBankAccountInput) (BankAccountView, error) {
	farmerID := strings.TrimSpace(in.FarmerID)
	if _, err := uuid.Parse(farmerID); err != nil {
		return BankAccountView{}, httpx.Validation(map[string]string{"id": "Farmer ID is invalid."})
	}
	details := map[string]string{}
	bankName := requiredText(details, "bank_name", in.BankName, 150)
	accountName := requiredText(details, "account_name", in.AccountName, 200)
	accountNumber := validateAccountNumber(details, "account_number", in.AccountNumber)
	bankCode := optionalText(details, "bank_code", in.BankCode, 50)
	branchName := optionalText(details, "branch_name", in.BranchName, 150)
	if len(details) > 0 {
		return BankAccountView{}, httpx.Validation(details)
	}
	if s.cipher == nil {
		return BankAccountView{}, fmt.Errorf("field cipher is not configured")
	}
	encrypted, err := s.cipher.Encrypt(accountNumber)
	if err != nil {
		return BankAccountView{}, err
	}
	fingerprint := s.cipher.Fingerprint(in.CompanyID, accountNumber)

	tx, err := s.begin(ctx)
	if err != nil {
		return BankAccountView{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := s.repo.GetView(ctx, tx, in.CompanyID, farmerID, true); err != nil {
		return BankAccountView{}, err
	}
	count, err := s.repo.CountBankAccounts(ctx, tx, in.CompanyID, farmerID)
	if err != nil {
		return BankAccountView{}, err
	}
	primary := in.IsPrimary || count == 0
	if primary {
		if err := s.repo.ClearPrimaryBankAccounts(ctx, tx, in.CompanyID, farmerID, ""); err != nil {
			return BankAccountView{}, err
		}
	}
	created, err := s.repo.InsertBankAccount(ctx, tx, BankAccount{
		CompanyID:              in.CompanyID,
		CompanyFarmerID:        farmerID,
		BankName:               bankName,
		BankCode:               bankCode,
		AccountName:            accountName,
		AccountNumberEncrypted: encrypted,
		AccountFingerprint:     fingerprint,
		BranchName:             branchName,
		VerificationStatus:     BankVerificationPending,
		IsPrimary:              primary,
	})
	if err != nil {
		return BankAccountView{}, err
	}
	view, err := s.bankAccountView(created)
	if err != nil {
		return BankAccountView{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &in.CompanyID,
		ActorID:    &in.ActorID,
		Action:     "BANK_ACCOUNT_ADDED",
		EntityType: "farmer_bank_accounts",
		EntityID:   &created.ID,
		Next:       bankAccountAuditView(view),
		RequestID:  in.RequestID,
	}); err != nil {
		return BankAccountView{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return BankAccountView{}, err
	}
	return view, nil
}

// UpdateBankAccount changes bank account details. A reason is required and audit recorded.
// Changing the account number resets verification to PENDING.
func (s *Service) UpdateBankAccount(ctx context.Context, in UpdateBankAccountInput) (BankAccountView, error) {
	farmerID := strings.TrimSpace(in.FarmerID)
	accountID := strings.TrimSpace(in.AccountID)
	if _, err := uuid.Parse(farmerID); err != nil {
		return BankAccountView{}, httpx.Validation(map[string]string{"id": "Farmer ID is invalid."})
	}
	if _, err := uuid.Parse(accountID); err != nil {
		return BankAccountView{}, httpx.Validation(map[string]string{"accountId": "Bank account ID is invalid."})
	}
	if in.BankName == nil && in.BankCode == nil && in.AccountName == nil && in.AccountNumber == nil && in.BranchName == nil {
		return BankAccountView{}, httpx.Validation(map[string]string{"body": "Provide at least one field to update."})
	}
	details := map[string]string{}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		details["reason"] = "A reason is required to change bank account details."
	} else if utf8.RuneCountInString(reason) > 500 {
		details["reason"] = "Reason must be 500 characters or fewer."
	}
	var bankName, accountName, accountNumber string
	var bankCode, branchName *string
	if in.BankName != nil {
		bankName = requiredText(details, "bank_name", *in.BankName, 150)
	}
	if in.AccountName != nil {
		accountName = requiredText(details, "account_name", *in.AccountName, 200)
	}
	if in.AccountNumber != nil {
		accountNumber = validateAccountNumber(details, "account_number", *in.AccountNumber)
	}
	if in.BankCode != nil {
		bankCode = optionalText(details, "bank_code", *in.BankCode, 50)
	}
	if in.BranchName != nil {
		branchName = optionalText(details, "branch_name", *in.BranchName, 150)
	}
	if len(details) > 0 {
		return BankAccountView{}, httpx.Validation(details)
	}
	if s.cipher == nil {
		return BankAccountView{}, fmt.Errorf("field cipher is not configured")
	}

	tx, err := s.begin(ctx)
	if err != nil {
		return BankAccountView{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := s.repo.GetView(ctx, tx, in.CompanyID, farmerID, true); err != nil {
		return BankAccountView{}, err
	}
	previous, err := s.repo.GetBankAccount(ctx, tx, in.CompanyID, farmerID, accountID, true)
	if err != nil {
		return BankAccountView{}, err
	}
	previousView, err := s.bankAccountView(previous)
	if err != nil {
		return BankAccountView{}, err
	}
	updated := previous
	if in.BankName != nil {
		updated.BankName = bankName
	}
	if in.BankCode != nil {
		updated.BankCode = bankCode
	}
	if in.AccountName != nil {
		updated.AccountName = accountName
	}
	if in.BranchName != nil {
		updated.BranchName = branchName
	}
	if in.AccountNumber != nil {
		currentNumber, err := s.cipher.Decrypt(previous.AccountNumberEncrypted)
		if err != nil {
			return BankAccountView{}, fmt.Errorf("decrypt bank account number: %w", err)
		}
		encrypted, err := s.cipher.Encrypt(accountNumber)
		if err != nil {
			return BankAccountView{}, err
		}
		updated.AccountNumberEncrypted = encrypted
		updated.AccountFingerprint = s.cipher.Fingerprint(in.CompanyID, accountNumber)
		if accountNumber != currentNumber {
			updated.VerificationStatus = BankVerificationPending
			updated.VerifiedAt = nil
		} else if !bytes.Equal(updated.AccountFingerprint, previous.AccountFingerprint) {
			return BankAccountView{}, fmt.Errorf("account fingerprint mismatch")
		}
	}
	if err := s.repo.SaveBankAccount(ctx, tx, updated); err != nil {
		return BankAccountView{}, err
	}
	saved, err := s.repo.GetBankAccount(ctx, tx, in.CompanyID, farmerID, accountID, false)
	if err != nil {
		return BankAccountView{}, err
	}
	view, err := s.bankAccountView(saved)
	if err != nil {
		return BankAccountView{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &in.CompanyID,
		ActorID:    &in.ActorID,
		Action:     "BANK_ACCOUNT_UPDATED",
		EntityType: "farmer_bank_accounts",
		EntityID:   &saved.ID,
		Previous:   bankAccountAuditView(previousView),
		Next:       bankAccountAuditView(view),
		Reason:     reason,
		RequestID:  in.RequestID,
	}); err != nil {
		return BankAccountView{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return BankAccountView{}, err
	}
	return view, nil
}

// VerifyBankAccount marks a bank account as verified.
func (s *Service) VerifyBankAccount(ctx context.Context, companyID, actorID, requestID, farmerID, accountID string) (BankAccountView, error) {
	farmerID = strings.TrimSpace(farmerID)
	accountID = strings.TrimSpace(accountID)
	if _, err := uuid.Parse(farmerID); err != nil {
		return BankAccountView{}, httpx.Validation(map[string]string{"id": "Farmer ID is invalid."})
	}
	if _, err := uuid.Parse(accountID); err != nil {
		return BankAccountView{}, httpx.Validation(map[string]string{"accountId": "Bank account ID is invalid."})
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return BankAccountView{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := s.repo.GetView(ctx, tx, companyID, farmerID, true); err != nil {
		return BankAccountView{}, err
	}
	previous, err := s.repo.GetBankAccount(ctx, tx, companyID, farmerID, accountID, true)
	if err != nil {
		return BankAccountView{}, err
	}
	if previous.VerificationStatus == BankVerificationVerified {
		return BankAccountView{}, ErrBankAccountAlreadyVerified
	}
	previousView, err := s.bankAccountView(previous)
	if err != nil {
		return BankAccountView{}, err
	}
	now := s.now().UTC()
	previous.VerificationStatus = BankVerificationVerified
	previous.VerifiedAt = &now
	if err := s.repo.SaveBankAccount(ctx, tx, previous); err != nil {
		return BankAccountView{}, err
	}
	saved, err := s.repo.GetBankAccount(ctx, tx, companyID, farmerID, accountID, false)
	if err != nil {
		return BankAccountView{}, err
	}
	view, err := s.bankAccountView(saved)
	if err != nil {
		return BankAccountView{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &companyID,
		ActorID:    &actorID,
		Action:     "BANK_ACCOUNT_VERIFIED",
		EntityType: "farmer_bank_accounts",
		EntityID:   &saved.ID,
		Previous:   bankAccountAuditView(previousView),
		Next:       bankAccountAuditView(view),
		RequestID:  requestID,
	}); err != nil {
		return BankAccountView{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return BankAccountView{}, err
	}
	return view, nil
}

// SetPrimaryBankAccount marks one account as the farmer's primary destination.
func (s *Service) SetPrimaryBankAccount(ctx context.Context, companyID, actorID, requestID, farmerID, accountID string) (BankAccountView, error) {
	farmerID = strings.TrimSpace(farmerID)
	accountID = strings.TrimSpace(accountID)
	if _, err := uuid.Parse(farmerID); err != nil {
		return BankAccountView{}, httpx.Validation(map[string]string{"id": "Farmer ID is invalid."})
	}
	if _, err := uuid.Parse(accountID); err != nil {
		return BankAccountView{}, httpx.Validation(map[string]string{"accountId": "Bank account ID is invalid."})
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return BankAccountView{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := s.repo.GetView(ctx, tx, companyID, farmerID, true); err != nil {
		return BankAccountView{}, err
	}
	target, err := s.repo.GetBankAccount(ctx, tx, companyID, farmerID, accountID, true)
	if err != nil {
		return BankAccountView{}, err
	}
	if target.IsPrimary {
		view, err := s.bankAccountView(target)
		if err != nil {
			return BankAccountView{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return BankAccountView{}, err
		}
		return view, nil
	}
	previousView, err := s.bankAccountView(target)
	if err != nil {
		return BankAccountView{}, err
	}
	if err := s.repo.ClearPrimaryBankAccounts(ctx, tx, companyID, farmerID, accountID); err != nil {
		return BankAccountView{}, err
	}
	target.IsPrimary = true
	if err := s.repo.SaveBankAccount(ctx, tx, target); err != nil {
		return BankAccountView{}, err
	}
	saved, err := s.repo.GetBankAccount(ctx, tx, companyID, farmerID, accountID, false)
	if err != nil {
		return BankAccountView{}, err
	}
	view, err := s.bankAccountView(saved)
	if err != nil {
		return BankAccountView{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &companyID,
		ActorID:    &actorID,
		Action:     "BANK_ACCOUNT_PRIMARY_CHANGED",
		EntityType: "farmer_bank_accounts",
		EntityID:   &saved.ID,
		Previous:   bankAccountAuditView(previousView),
		Next:       bankAccountAuditView(view),
		RequestID:  requestID,
	}); err != nil {
		return BankAccountView{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return BankAccountView{}, err
	}
	return view, nil
}
