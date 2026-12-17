package farmers_test

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/Thorium234/F-pay/backend/internal/farmers"
)

func TestBankAccountAddEncryptAndAudit(t *testing.T) {
	f := newFixture(t)
	farmer := f.register(t, f.companyA, farmers.RegisterInput{
		PrimaryPhone: "+254700000001", FarmerNumber: "FARM-001",
	})

	first, err := f.svc.AddBankAccount(context.Background(), farmers.AddBankAccountInput{
		CompanyID: f.companyA, ActorID: f.actorA, RequestID: "req-bank-1", FarmerID: farmer.CompanyFarmerID,
		BankName: "Equity Bank", BankCode: "068", AccountName: "John Kamau",
		AccountNumber: "0123456789", BranchName: "Nairobi",
	})
	if err != nil {
		t.Fatalf("add bank account: %v", err)
	}
	if first.AccountNumberMasked != "****6789" || first.VerificationStatus != farmers.BankVerificationPending || !first.IsPrimary {
		t.Fatalf("unexpected bank account view: %+v", first)
	}
	if first.VerifiedAt != nil {
		t.Fatalf("new account must not be verified")
	}

	// At rest: ciphertext must not contain the plaintext digits, and decrypts to the number.
	var encrypted, fingerprint []byte
	if err := f.pool.QueryRow(context.Background(), `
		SELECT account_number_encrypted, account_fingerprint
		FROM farmer_bank_accounts WHERE id = $1`, first.ID).Scan(&encrypted, &fingerprint); err != nil {
		t.Fatalf("load stored bank account: %v", err)
	}
	if bytes.Contains(encrypted, []byte("0123456789")) {
		t.Fatalf("stored bank account number is plaintext")
	}
	if bytes.Contains(fingerprint, []byte("0123456789")) {
		t.Fatalf("stored fingerprint contains plaintext")
	}
	plain, err := f.cipher.Decrypt(encrypted)
	if err != nil || plain != "0123456789" {
		t.Fatalf("decrypt stored number = %q, err=%v", plain, err)
	}

	if got := countAudit(t, f.pool, f.companyA, "BANK_ACCOUNT_ADDED"); got != 1 {
		t.Fatalf("expected 1 BANK_ACCOUNT_ADDED audit row, got %d", got)
	}
	var auditValues string
	if err := f.pool.QueryRow(context.Background(), `
		SELECT new_values::text FROM audit_logs
		WHERE company_id = $1 AND action = 'BANK_ACCOUNT_ADDED'`, f.companyA).Scan(&auditValues); err != nil {
		t.Fatalf("load bank audit: %v", err)
	}
	if strings.Contains(auditValues, "0123456789") {
		t.Fatalf("audit values must mask account numbers: %s", auditValues)
	}
	if !strings.Contains(auditValues, "****6789") {
		t.Fatalf("expected masked account number in audit: %s", auditValues)
	}

	// Second account is not primary unless requested; duplicate number conflicts.
	second, err := f.svc.AddBankAccount(context.Background(), farmers.AddBankAccountInput{
		CompanyID: f.companyA, ActorID: f.actorA, FarmerID: farmer.CompanyFarmerID,
		BankName: "KCB Bank", AccountName: "John Kamau", AccountNumber: "9876543210",
	})
	if err != nil {
		t.Fatalf("add second bank account: %v", err)
	}
	if second.IsPrimary {
		t.Fatalf("second account must not become primary automatically")
	}
	_, err = f.svc.AddBankAccount(context.Background(), farmers.AddBankAccountInput{
		CompanyID: f.companyA, ActorID: f.actorA, FarmerID: farmer.CompanyFarmerID,
		BankName: "Equity Bank", AccountName: "John Kamau", AccountNumber: "0123456789",
	})
	requireAppError(t, err, http.StatusConflict, "BANK_ACCOUNT_EXISTS")

	accounts, err := f.svc.ListBankAccounts(context.Background(), f.companyA, farmer.CompanyFarmerID)
	if err != nil || len(accounts) != 2 {
		t.Fatalf("list bank accounts = %d, err=%v", len(accounts), err)
	}
	if accounts[0].ID != first.ID || accounts[0].AccountNumberMasked != "****6789" {
		t.Fatalf("primary must be listed first and masked: %+v", accounts[0])
	}
}

func TestBankAccountValidationAndTenantIsolation(t *testing.T) {
	f := newFixture(t)
	farmer := f.register(t, f.companyA, farmers.RegisterInput{PrimaryPhone: "+254700000001", FarmerNumber: "FARM-001"})
	other := f.register(t, f.companyA, farmers.RegisterInput{PrimaryPhone: "+254700000002", FarmerNumber: "FARM-002"})
	account, err := f.svc.AddBankAccount(context.Background(), farmers.AddBankAccountInput{
		CompanyID: f.companyA, ActorID: f.actorA, FarmerID: farmer.CompanyFarmerID,
		BankName: "Equity Bank", AccountName: "John Kamau", AccountNumber: "0123456789",
	})
	if err != nil {
		t.Fatalf("add bank account: %v", err)
	}

	_, err = f.svc.AddBankAccount(context.Background(), farmers.AddBankAccountInput{
		CompanyID: f.companyA, ActorID: f.actorA, FarmerID: farmer.CompanyFarmerID,
		AccountNumber: "12ab",
	})
	appErr := requireAppError(t, err, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
	for _, field := range []string{"bank_name", "account_name", "account_number"} {
		if appErr.Details[field] == "" {
			t.Fatalf("expected validation detail for %s: %+v", field, appErr.Details)
		}
	}

	// Another company cannot see or change this farmer's accounts.
	_, err = f.svc.ListBankAccounts(context.Background(), f.companyB, farmer.CompanyFarmerID)
	requireAppError(t, err, http.StatusNotFound, "FARMER_NOT_FOUND")
	_, err = f.svc.AddBankAccount(context.Background(), farmers.AddBankAccountInput{
		CompanyID: f.companyB, ActorID: f.actorA, FarmerID: farmer.CompanyFarmerID,
		BankName: "Equity Bank", AccountName: "John Kamau", AccountNumber: "1111222233",
	})
	requireAppError(t, err, http.StatusNotFound, "FARMER_NOT_FOUND")
	_, err = f.svc.VerifyBankAccount(context.Background(), f.companyB, f.actorA, "", farmer.CompanyFarmerID, account.ID)
	requireAppError(t, err, http.StatusNotFound, "FARMER_NOT_FOUND")
	reason := "No access"
	_, err = f.svc.UpdateBankAccount(context.Background(), farmers.UpdateBankAccountInput{
		CompanyID: f.companyB, ActorID: f.actorA, FarmerID: farmer.CompanyFarmerID, AccountID: account.ID,
		BankName: strPtr("Other"), Reason: reason,
	})
	requireAppError(t, err, http.StatusNotFound, "FARMER_NOT_FOUND")

	// An account cannot be addressed through another farmer in the same company.
	_, err = f.svc.VerifyBankAccount(context.Background(), f.companyA, f.actorA, "", other.CompanyFarmerID, account.ID)
	requireAppError(t, err, http.StatusNotFound, "BANK_ACCOUNT_NOT_FOUND")
	_, err = f.svc.ListBankAccounts(context.Background(), f.companyA, "bad-id")
	requireAppError(t, err, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
}

func TestBankAccountVerifyUpdateAndPrimary(t *testing.T) {
	f := newFixture(t)
	farmer := f.register(t, f.companyA, farmers.RegisterInput{PrimaryPhone: "+254700000001", FarmerNumber: "FARM-001"})
	first, err := f.svc.AddBankAccount(context.Background(), farmers.AddBankAccountInput{
		CompanyID: f.companyA, ActorID: f.actorA, FarmerID: farmer.CompanyFarmerID,
		BankName: "Equity Bank", AccountName: "John Kamau", AccountNumber: "0123456789",
	})
	if err != nil {
		t.Fatalf("add first: %v", err)
	}
	second, err := f.svc.AddBankAccount(context.Background(), farmers.AddBankAccountInput{
		CompanyID: f.companyA, ActorID: f.actorA, FarmerID: farmer.CompanyFarmerID,
		BankName: "KCB Bank", AccountName: "John Kamau", AccountNumber: "9876543210",
	})
	if err != nil {
		t.Fatalf("add second: %v", err)
	}

	verified, err := f.svc.VerifyBankAccount(context.Background(), f.companyA, f.actorA, "req-verify", farmer.CompanyFarmerID, first.ID)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if verified.VerificationStatus != farmers.BankVerificationVerified || verified.VerifiedAt == nil {
		t.Fatalf("unexpected verified account: %+v", verified)
	}
	_, err = f.svc.VerifyBankAccount(context.Background(), f.companyA, f.actorA, "", farmer.CompanyFarmerID, first.ID)
	requireAppError(t, err, http.StatusConflict, "BANK_ACCOUNT_ALREADY_VERIFIED")

	// Update requires a reason.
	_, err = f.svc.UpdateBankAccount(context.Background(), farmers.UpdateBankAccountInput{
		CompanyID: f.companyA, ActorID: f.actorA, FarmerID: farmer.CompanyFarmerID, AccountID: first.ID,
		BankName: strPtr("Equity Bank Kenya"),
	})
	appErr := requireAppError(t, err, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
	if appErr.Details["reason"] == "" {
		t.Fatalf("expected reason detail: %+v", appErr.Details)
	}

	// Changing only the name keeps verification. Changing the number resets it.
	renamed, err := f.svc.UpdateBankAccount(context.Background(), farmers.UpdateBankAccountInput{
		CompanyID: f.companyA, ActorID: f.actorA, FarmerID: farmer.CompanyFarmerID, AccountID: first.ID,
		BankName: strPtr("Equity Bank Kenya"), Reason: "Correct bank name",
	})
	if err != nil || renamed.VerificationStatus != farmers.BankVerificationVerified || renamed.AccountNumberMasked != "****6789" {
		t.Fatalf("rename account = %+v, err=%v", renamed, err)
	}
	changed, err := f.svc.UpdateBankAccount(context.Background(), farmers.UpdateBankAccountInput{
		CompanyID: f.companyA, ActorID: f.actorA, FarmerID: farmer.CompanyFarmerID, AccountID: first.ID,
		AccountNumber: strPtr("1111222233"), Reason: "Farmer changed account",
	})
	if err != nil {
		t.Fatalf("change number: %v", err)
	}
	if changed.VerificationStatus != farmers.BankVerificationPending || changed.VerifiedAt != nil || changed.AccountNumberMasked != "****2233" {
		t.Fatalf("changing number must reset verification: %+v", changed)
	}
	if got := countAudit(t, f.pool, f.companyA, "BANK_ACCOUNT_UPDATED"); got != 2 {
		t.Fatalf("expected 2 BANK_ACCOUNT_UPDATED audit rows, got %d", got)
	}
	var prevValues, nextValues string
	if err := f.pool.QueryRow(context.Background(), `
		SELECT previous_values::text, new_values::text FROM audit_logs
		WHERE company_id = $1 AND action = 'BANK_ACCOUNT_UPDATED' ORDER BY created_at DESC LIMIT 1`, f.companyA).Scan(&prevValues, &nextValues); err != nil {
		t.Fatalf("load update audit: %v", err)
	}
	if strings.Contains(prevValues, "0123456789") || strings.Contains(nextValues, "1111222233") {
		t.Fatalf("bank audit must mask account numbers: prev=%s next=%s", prevValues, nextValues)
	}

	// Changing to an existing number conflicts.
	_, err = f.svc.UpdateBankAccount(context.Background(), farmers.UpdateBankAccountInput{
		CompanyID: f.companyA, ActorID: f.actorA, FarmerID: farmer.CompanyFarmerID, AccountID: first.ID,
		AccountNumber: strPtr("9876543210"), Reason: "Duplicate",
	})
	requireAppError(t, err, http.StatusConflict, "BANK_ACCOUNT_EXISTS")

	// Move primary to the second account.
	primary, err := f.svc.SetPrimaryBankAccount(context.Background(), f.companyA, f.actorA, "req-primary", farmer.CompanyFarmerID, second.ID)
	if err != nil || !primary.IsPrimary {
		t.Fatalf("set primary = %+v, err=%v", primary, err)
	}
	accounts, err := f.svc.ListBankAccounts(context.Background(), f.companyA, farmer.CompanyFarmerID)
	if err != nil {
		t.Fatalf("list after primary change: %v", err)
	}
	primaryCount := 0
	for _, a := range accounts {
		if a.IsPrimary {
			primaryCount++
			if a.ID != second.ID {
				t.Fatalf("wrong primary account: %+v", a)
			}
		}
	}
	if primaryCount != 1 {
		t.Fatalf("expected exactly one primary account, got %d", primaryCount)
	}
	if got := countAudit(t, f.pool, f.companyA, "BANK_ACCOUNT_PRIMARY_CHANGED"); got != 1 {
		t.Fatalf("expected 1 primary change audit row, got %d", got)
	}
	// Setting the same primary again is idempotent.
	again, err := f.svc.SetPrimaryBankAccount(context.Background(), f.companyA, f.actorA, "", farmer.CompanyFarmerID, second.ID)
	if err != nil || !again.IsPrimary {
		t.Fatalf("set primary again = %+v, err=%v", again, err)
	}
	if got := countAudit(t, f.pool, f.companyA, "BANK_ACCOUNT_PRIMARY_CHANGED"); got != 1 {
		t.Fatalf("idempotent primary change should not add audit, got %d", got)
	}
}
