package app_test

import (
	"net/http"
	"strings"
	"testing"
)

type bankAccountAPI struct {
	ID                  string  `json:"id"`
	CompanyFarmerID     string  `json:"company_farmer_id"`
	BankName            string  `json:"bank_name"`
	BankCode            *string `json:"bank_code"`
	AccountName         string  `json:"account_name"`
	AccountNumberMasked string  `json:"account_number_masked"`
	BranchName          *string `json:"branch_name"`
	VerificationStatus  string  `json:"verification_status"`
	IsPrimary           bool    `json:"is_primary"`
	VerifiedAt          *string `json:"verified_at"`
}

func TestFarmerBankAccountsHTTPFlow(t *testing.T) {
	env := newTestEnv(t)
	adminB := env.companyToken(t, "admin-b@example.test", env.companyB)
	auditorA := env.companyToken(t, "auditor-a@example.test", env.companyA)
	officerA := env.companyToken(t, "officer-a@example.test", env.companyA)
	registrarA := env.companyToken(t, "registrar-a@example.test", env.companyA)

	// Register a farmer to own bank accounts.
	resp := env.do(t, http.MethodPost, "/api/v1/farmers", registrarA, map[string]any{
		"first_name": "John", "last_name": "Kamau", "farmer_number": "FARM-201",
		"primary_phone": "+254700000201",
	})
	if resp.Status != http.StatusCreated {
		t.Fatalf("register farmer = %d %s", resp.Status, resp.Raw)
	}
	farmer := decodeData[farmerAPI](t, resp)
	base := "/api/v1/farmers/" + farmer.CompanyFarmerID + "/bank-accounts"

	// Add a bank account. The raw account number must never be returned.
	resp = env.do(t, http.MethodPost, base, registrarA, map[string]any{
		"bank_name": "Equity Bank", "bank_code": "068", "account_name": "John Kamau",
		"account_number": "0123456789", "branch_name": "Nairobi",
	})
	if resp.Status != http.StatusCreated {
		t.Fatalf("add bank account = %d %s", resp.Status, resp.Raw)
	}
	if strings.Contains(resp.Raw, "0123456789") {
		t.Fatalf("response leaks raw account number: %s", resp.Raw)
	}
	first := decodeData[bankAccountAPI](t, resp)
	if first.AccountNumberMasked != "****6789" || first.VerificationStatus != "PENDING" || !first.IsPrimary {
		t.Fatalf("unexpected bank account: %+v", first)
	}

	// Auditor can view; delivery officer has no bank account access.
	resp = env.do(t, http.MethodGet, base, auditorA, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("auditor list bank accounts = %d %s", resp.Status, resp.Raw)
	}
	list := decodeData[[]bankAccountAPI](t, resp)
	if len(list) != 1 || list[0].AccountNumberMasked != "****6789" {
		t.Fatalf("unexpected bank account list: %+v", list)
	}
	resp = env.do(t, http.MethodGet, base, officerA, nil)
	if resp.Status != http.StatusForbidden {
		t.Fatalf("delivery officer bank accounts = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, base, auditorA, map[string]any{
		"bank_name": "Equity Bank", "account_name": "John Kamau", "account_number": "0123456789",
	})
	if resp.Status != http.StatusForbidden {
		t.Fatalf("auditor add bank account = %d %s", resp.Status, resp.Raw)
	}

	// Duplicate account conflicts.
	resp = env.do(t, http.MethodPost, base, registrarA, map[string]any{
		"bank_name": "Equity Bank", "account_name": "John Kamau", "account_number": "0123456789",
	})
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "BANK_ACCOUNT_EXISTS" {
		t.Fatalf("duplicate bank account = %d %s", resp.Status, resp.Raw)
	}

	// Another company cannot see or change these accounts.
	resp = env.do(t, http.MethodGet, base, adminB, nil)
	if resp.Status != http.StatusNotFound || resp.Body.Error.Code != "FARMER_NOT_FOUND" {
		t.Fatalf("company B list bank accounts = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, base+"/"+first.ID+"/verify", adminB, nil)
	if resp.Status != http.StatusNotFound {
		t.Fatalf("company B verify = %d %s", resp.Status, resp.Raw)
	}

	// Verify, then update with a reason.
	resp = env.do(t, http.MethodPost, base+"/"+first.ID+"/verify", registrarA, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("verify = %d %s", resp.Status, resp.Raw)
	}
	verified := decodeData[bankAccountAPI](t, resp)
	if verified.VerificationStatus != "VERIFIED" || verified.VerifiedAt == nil {
		t.Fatalf("unexpected verified account: %+v", verified)
	}
	resp = env.do(t, http.MethodPost, base+"/"+first.ID+"/verify", registrarA, nil)
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "BANK_ACCOUNT_ALREADY_VERIFIED" {
		t.Fatalf("verify again = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPatch, base+"/"+first.ID, registrarA, map[string]any{
		"account_number": "1111222233",
	})
	if resp.Status != http.StatusUnprocessableEntity || resp.Body.Error.Details["reason"] == "" {
		t.Fatalf("update without reason = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPatch, base+"/"+first.ID, registrarA, map[string]any{
		"account_number": "1111222233", "reason": "Farmer changed account",
	})
	if resp.Status != http.StatusOK || strings.Contains(resp.Raw, "1111222233") {
		t.Fatalf("update account number = %d %s", resp.Status, resp.Raw)
	}
	updated := decodeData[bankAccountAPI](t, resp)
	if updated.AccountNumberMasked != "****2233" || updated.VerificationStatus != "PENDING" || updated.VerifiedAt != nil {
		t.Fatalf("changing number must reset verification: %+v", updated)
	}

	// Add a second account and make it primary.
	resp = env.do(t, http.MethodPost, base, registrarA, map[string]any{
		"bank_name": "KCB Bank", "account_name": "John Kamau", "account_number": "9876543210",
	})
	if resp.Status != http.StatusCreated {
		t.Fatalf("add second account = %d %s", resp.Status, resp.Raw)
	}
	second := decodeData[bankAccountAPI](t, resp)
	if second.IsPrimary {
		t.Fatalf("second account should not be primary: %+v", second)
	}
	resp = env.do(t, http.MethodPost, base+"/"+second.ID+"/set-primary", registrarA, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("set primary = %d %s", resp.Status, resp.Raw)
	}
	primary := decodeData[bankAccountAPI](t, resp)
	if !primary.IsPrimary || primary.ID != second.ID {
		t.Fatalf("unexpected primary account: %+v", primary)
	}

	// Validation errors.
	resp = env.do(t, http.MethodPost, base, registrarA, map[string]any{
		"bank_name": "Equity Bank", "account_name": "John Kamau", "account_number": "12ab",
	})
	if resp.Status != http.StatusUnprocessableEntity || resp.Body.Error.Details["account_number"] == "" {
		t.Fatalf("invalid account number = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, base, registrarA, "{not valid json")
	if resp.Status != http.StatusUnprocessableEntity {
		t.Fatalf("invalid json = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/farmers/not-a-uuid/bank-accounts", registrarA, nil)
	if resp.Status != http.StatusUnprocessableEntity {
		t.Fatalf("invalid farmer id = %d %s", resp.Status, resp.Raw)
	}
}
