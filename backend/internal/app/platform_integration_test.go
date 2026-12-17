package app_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Thorium234/F-pay/backend/internal/testdb"
)

var registrationPassword = testdb.TestPassword

type platformCompanyAPI struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	RegistrationNumber *string `json:"registration_number"`
	County             *string `json:"county"`
	ContactPerson      *string `json:"contact_person"`
	Status             string  `json:"status"`
	RejectionReason    *string `json:"rejection_reason"`
	AdminName          *string `json:"admin_name"`
	AdminEmail         *string `json:"admin_email"`
}

func TestCompanyRegistrationApprovalFlow(t *testing.T) {
	env := newTestEnv(t)
	adminA := env.companyToken(t, "admin-a@example.test", env.companyA)

	// Public registration creates a PENDING company.
	resp := env.do(t, http.MethodPost, "/api/v1/auth/register-company", "", map[string]any{
		"company_name":        "New Sugar Ltd",
		"registration_number": "REG-NEW-001",
		"county":              "Kakamega",
		"contact_person":      "Jane Wanjiru",
		"company_email":       "info@newsugar.co.ke",
		"company_phone":       "+254711000222",
		"full_name":           "Jane Admin",
		"email":               "jane@newsugar.co.ke",
		"password":            registrationPassword,
	})
	if resp.Status != http.StatusCreated {
		t.Fatalf("register company = %d %s", resp.Status, resp.Raw)
	}
	registered := decodeData[struct {
		CompanyID   string `json:"company_id"`
		CompanyName string `json:"company_name"`
		Status      string `json:"status"`
		AdminEmail  string `json:"admin_email"`
	}](t, resp)
	if registered.CompanyID == "" || registered.CompanyName != "New Sugar Ltd" || registered.Status != "PENDING" || registered.AdminEmail != "jane@newsugar.co.ke" {
		t.Fatalf("unexpected registration result: %+v", registered)
	}

	// Login is blocked until a platform administrator approves the company.
	resp = env.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email": "jane@newsugar.co.ke", "password": registrationPassword,
	})
	if resp.Status != http.StatusForbidden || resp.Body.Error.Code != "COMPANY_PENDING_APPROVAL" {
		t.Fatalf("login before approval = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email": "jane@newsugar.co.ke", "password": "wrong-password",
	})
	if resp.Status != http.StatusUnauthorized {
		t.Fatalf("wrong password before approval = %d %s", resp.Status, resp.Raw)
	}

	// Duplicate email and duplicate registration number conflict.
	resp = env.do(t, http.MethodPost, "/api/v1/auth/register-company", "", map[string]any{
		"company_name": "Another Ltd", "full_name": "Jane Admin",
		"email": "jane@newsugar.co.ke", "password": registrationPassword,
	})
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "EMAIL_EXISTS" {
		t.Fatalf("duplicate email = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/auth/register-company", "", map[string]any{
		"company_name": "Another Ltd", "registration_number": "REG-NEW-001",
		"full_name": "Other Admin", "email": "other@another.co.ke", "password": registrationPassword,
	})
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "REGISTRATION_NUMBER_EXISTS" {
		t.Fatalf("duplicate registration number = %d %s", resp.Status, resp.Raw)
	}

	// Registration validation.
	resp = env.do(t, http.MethodPost, "/api/v1/auth/register-company", "", map[string]any{
		"company_name": "", "full_name": "", "email": "not-an-email", "password": "short",
	})
	if resp.Status != http.StatusUnprocessableEntity || resp.Body.Error.Code != "VALIDATION_ERROR" {
		t.Fatalf("invalid registration = %d %s", resp.Status, resp.Raw)
	}
	for _, field := range []string{"company_name", "full_name", "email", "password"} {
		if resp.Body.Error.Details[field] == "" {
			t.Fatalf("missing validation detail for %s: %s", field, resp.Raw)
		}
	}

	// Platform endpoints require a platform administrator.
	resp = env.do(t, http.MethodGet, "/api/v1/platform/companies", "", nil)
	if resp.Status != http.StatusUnauthorized {
		t.Fatalf("unauth platform list = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/platform/companies", adminA, nil)
	if resp.Status != http.StatusForbidden || resp.Body.Error.Code != "FORBIDDEN" {
		t.Fatalf("company admin platform list = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/platform/companies/"+registered.CompanyID+"/approve", adminA, nil)
	if resp.Status != http.StatusForbidden {
		t.Fatalf("company admin approve = %d %s", resp.Status, resp.Raw)
	}

	// Platform admin signs in through the same login endpoint without a company.
	platformLogin, platformResp := env.login(t, "platform@example.test")
	if platformResp.Status != http.StatusOK || !platformLogin.IsPlatformAdmin || len(platformLogin.Companies) != 0 {
		t.Fatalf("platform login = %d %s", platformResp.Status, platformResp.Raw)
	}
	platformToken := platformLogin.AccessToken

	// Pending list shows the new company and its admin.
	resp = env.do(t, http.MethodGet, "/api/v1/platform/companies?status=PENDING&page=1&limit=10", platformToken, nil)
	if resp.Status != http.StatusOK || resp.Body.Pagination == nil || resp.Body.Pagination.Total != 1 {
		t.Fatalf("pending companies = %d %s", resp.Status, resp.Raw)
	}
	listed := decodeData[[]platformCompanyAPI](t, resp)
	if len(listed) != 1 || listed[0].ID != registered.CompanyID || listed[0].AdminEmail == nil || *listed[0].AdminEmail != "jane@newsugar.co.ke" {
		t.Fatalf("unexpected pending company: %+v", listed)
	}
	if listed[0].RegistrationNumber == nil || *listed[0].RegistrationNumber != "REG-NEW-001" {
		t.Fatalf("missing registration number: %+v", listed[0])
	}

	// Approve the company.
	resp = env.do(t, http.MethodPost, "/api/v1/platform/companies/"+registered.CompanyID+"/approve", platformToken, map[string]any{
		"reason": "Documents checked",
	})
	if resp.Status != http.StatusOK {
		t.Fatalf("approve = %d %s", resp.Status, resp.Raw)
	}
	approved := decodeData[platformCompanyAPI](t, resp)
	if approved.Status != "ACTIVE" {
		t.Fatalf("expected ACTIVE, got %+v", approved)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/platform/companies/"+registered.CompanyID+"/approve", platformToken, nil)
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "INVALID_COMPANY_STATUS" {
		t.Fatalf("approve again = %d %s", resp.Status, resp.Raw)
	}

	// Now the company admin can sign in through the same login form flow.
	janeLogin, janeResp := env.login(t, "jane@newsugar.co.ke")
	if janeResp.Status != http.StatusOK || len(janeLogin.Companies) != 1 || janeLogin.Companies[0].ID != registered.CompanyID {
		t.Fatalf("login after approval = %d %s", janeResp.Status, janeResp.Raw)
	}
	janeCompany := env.selectCompany(t, janeLogin.AccessToken, janeLogin.RefreshToken, registered.CompanyID)
	resp = env.do(t, http.MethodGet, "/api/v1/farmers", janeCompany.AccessToken, nil)
	if resp.Status != http.StatusOK || resp.Body.Pagination == nil || resp.Body.Pagination.Total != 0 {
		t.Fatalf("new company farmers = %d %s", resp.Status, resp.Raw)
	}
	// The new company is isolated from existing companies.
	resp = env.do(t, http.MethodGet, "/api/v1/farmers", janeCompany.AccessToken, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("new company list = %d %s", resp.Status, resp.Raw)
	}

	// Rejecting another company requires a reason and blocks login.
	resp = env.do(t, http.MethodPost, "/api/v1/auth/register-company", "", map[string]any{
		"company_name": "Reject Co", "full_name": "Bob Admin",
		"email": "bob@reject.co.ke", "password": registrationPassword,
	})
	if resp.Status != http.StatusCreated {
		t.Fatalf("register second company = %d %s", resp.Status, resp.Raw)
	}
	rejectedCompany := decodeData[struct {
		CompanyID string `json:"company_id"`
	}](t, resp)
	resp = env.do(t, http.MethodPost, "/api/v1/platform/companies/"+rejectedCompany.CompanyID+"/reject", platformToken, map[string]any{})
	if resp.Status != http.StatusUnprocessableEntity || resp.Body.Error.Details["reason"] == "" {
		t.Fatalf("reject without reason = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/platform/companies/"+rejectedCompany.CompanyID+"/reject", platformToken, map[string]any{
		"reason": "Incomplete documents",
	})
	if resp.Status != http.StatusOK {
		t.Fatalf("reject = %d %s", resp.Status, resp.Raw)
	}
	rejected := decodeData[platformCompanyAPI](t, resp)
	if rejected.Status != "INACTIVE" || rejected.RejectionReason == nil || *rejected.RejectionReason != "Incomplete documents" {
		t.Fatalf("unexpected rejected company: %+v", rejected)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email": "bob@reject.co.ke", "password": registrationPassword,
	})
	if resp.Status != http.StatusForbidden || resp.Body.Error.Code != "NO_ACTIVE_COMPANY" {
		t.Fatalf("login after rejection = %d %s", resp.Status, resp.Raw)
	}

	// Audit records were written.
	for action, companyID := range map[string]string{
		"COMPANY_REGISTERED": registered.CompanyID,
		"COMPANY_APPROVED":   registered.CompanyID,
		"COMPANY_REJECTED":   rejectedCompany.CompanyID,
	} {
		var count int
		if err := env.app.Pool.QueryRow(context.Background(), `
			SELECT COUNT(*) FROM audit_logs WHERE company_id = $1 AND action = $2`, companyID, action).Scan(&count); err != nil {
			t.Fatalf("count audit %s: %v", action, err)
		}
		if count != 1 {
			t.Fatalf("expected 1 %s audit row, got %d", action, count)
		}
	}

	// Platform admin /auth/me reports the platform flag.
	resp = env.do(t, http.MethodGet, "/api/v1/auth/me", platformToken, nil)
	me := decodeData[struct {
		IsPlatformAdmin bool `json:"is_platform_admin"`
		User            struct {
			Email string `json:"email"`
		} `json:"user"`
	}](t, resp)
	if resp.Status != http.StatusOK || !me.IsPlatformAdmin || me.User.Email != "platform@example.test" {
		t.Fatalf("platform me = %d %+v", resp.Status, me)
	}
}
