package app_test

import (
	"context"
	"net/http"
	"testing"
	"time"
)

type farmerAPI struct {
	FarmerID         string  `json:"farmer_id"`
	CompanyFarmerID  string  `json:"company_farmer_id"`
	FarmerNumber     string  `json:"farmer_number"`
	FirstName        string  `json:"first_name"`
	MiddleName       *string `json:"middle_name"`
	LastName         string  `json:"last_name"`
	FullName         string  `json:"full_name"`
	PrimaryPhone     *string `json:"primary_phone"`
	SecondaryPhone   *string `json:"secondary_phone"`
	DateOfBirth      *string `json:"date_of_birth"`
	Status           string  `json:"status"`
	RegistrationDate string  `json:"registration_date"`
}

type duplicateAPI struct {
	HasDuplicate bool        `json:"has_duplicate"`
	Matches      []farmerAPI `json:"matches"`
}

func TestFarmerHTTPFlowAndPermissions(t *testing.T) {
	env := newTestEnv(t)
	adminB := env.companyToken(t, "admin-b@example.test", env.companyB)
	auditorA := env.companyToken(t, "auditor-a@example.test", env.companyA)
	officerA := env.companyToken(t, "officer-a@example.test", env.companyA)
	registrarA := env.companyToken(t, "registrar-a@example.test", env.companyA)

	// Authentication and company context are required.
	resp := env.do(t, http.MethodGet, "/api/v1/farmers", "", nil)
	if resp.Status != http.StatusUnauthorized {
		t.Fatalf("unauth list = %d %s", resp.Status, resp.Raw)
	}
	login, _ := env.login(t, "admin-a@example.test")
	resp = env.do(t, http.MethodPost, "/api/v1/farmers", login.AccessToken, map[string]any{
		"first_name": "John", "last_name": "Kamau", "farmer_number": "FARM-001",
	})
	if resp.Status != http.StatusForbidden || resp.Body.Error.Code != "COMPANY_CONTEXT_REQUIRED" {
		t.Fatalf("no company create = %d %s", resp.Status, resp.Raw)
	}

	// Registration officer registers a farmer.
	resp = env.do(t, http.MethodPost, "/api/v1/farmers", registrarA, map[string]any{
		"first_name": "John", "middle_name": "Mwangi", "last_name": "Kamau",
		"primary_phone": "+254700000001", "date_of_birth": "1980-01-02",
		"farmer_number": "FARM-001",
	})
	if resp.Status != http.StatusCreated {
		t.Fatalf("register = %d %s", resp.Status, resp.Raw)
	}
	created := decodeData[farmerAPI](t, resp)
	if created.FarmerID == "" || created.CompanyFarmerID == "" || created.Status != "ACTIVE" ||
		created.FarmerNumber != "FARM-001" || created.FullName != "John Mwangi Kamau" {
		t.Fatalf("unexpected farmer: %+v", created)
	}
	if created.DateOfBirth == nil || *created.DateOfBirth != "1980-01-02" {
		t.Fatalf("unexpected date of birth: %+v", created.DateOfBirth)
	}
	if _, err := time.Parse("2006-01-02", created.RegistrationDate); err != nil {
		t.Fatalf("registration_date = %q: %v", created.RegistrationDate, err)
	}

	// Duplicate number and phone conflict within the company.
	resp = env.do(t, http.MethodPost, "/api/v1/farmers", registrarA, map[string]any{
		"first_name": "Other", "last_name": "Person", "farmer_number": "FARM-001",
	})
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "FARMER_NUMBER_EXISTS" {
		t.Fatalf("duplicate number = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/farmers", registrarA, map[string]any{
		"first_name": "Other", "last_name": "Person", "farmer_number": "FARM-002",
		"primary_phone": "+254700000001",
	})
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "FARMER_PHONE_EXISTS" {
		t.Fatalf("duplicate phone = %d %s", resp.Status, resp.Raw)
	}

	// Duplicate check only sees the current company.
	resp = env.do(t, http.MethodPost, "/api/v1/farmers/check-duplicate", registrarA, map[string]any{
		"primary_phone": "+254700000001",
	})
	if resp.Status != http.StatusOK {
		t.Fatalf("check duplicate = %d %s", resp.Status, resp.Raw)
	}
	dup := decodeData[duplicateAPI](t, resp)
	if !dup.HasDuplicate || len(dup.Matches) != 1 || dup.Matches[0].CompanyFarmerID != created.CompanyFarmerID {
		t.Fatalf("unexpected duplicate result: %+v", dup)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/farmers/check-duplicate", adminB, map[string]any{
		"primary_phone": "+254700000001",
	})
	if resp.Status != http.StatusOK {
		t.Fatalf("company B check duplicate = %d %s", resp.Status, resp.Raw)
	}
	dupB := decodeData[duplicateAPI](t, resp)
	if dupB.HasDuplicate || len(dupB.Matches) != 0 {
		t.Fatalf("company B must not see company A farmers: %+v", dupB)
	}

	// List, search and get.
	resp = env.do(t, http.MethodGet, "/api/v1/farmers?q=kamau&status=ACTIVE&page=1&limit=10", auditorA, nil)
	if resp.Status != http.StatusOK || resp.Body.Pagination == nil || resp.Body.Pagination.Total != 1 {
		t.Fatalf("auditor list = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/farmers/"+created.CompanyFarmerID, officerA, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("delivery officer get = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/farmers?page=1&limit=10", adminB, nil)
	if resp.Status != http.StatusOK || resp.Body.Pagination == nil || resp.Body.Pagination.Total != 0 {
		t.Fatalf("company B list = %d %s", resp.Status, resp.Raw)
	}

	// View-only roles cannot manage farmers.
	for _, token := range []string{auditorA, officerA} {
		resp = env.do(t, http.MethodPost, "/api/v1/farmers", token, map[string]any{
			"first_name": "Nope", "last_name": "Nope", "farmer_number": "FARM-099",
		})
		if resp.Status != http.StatusForbidden || resp.Body.Error.Code != "FORBIDDEN" {
			t.Fatalf("view-only create = %d %s", resp.Status, resp.Raw)
		}
		resp = env.do(t, http.MethodPatch, "/api/v1/farmers/"+created.CompanyFarmerID, token, map[string]any{
			"first_name": "Nope", "reason": "test",
		})
		if resp.Status != http.StatusForbidden {
			t.Fatalf("view-only update = %d %s", resp.Status, resp.Raw)
		}
		resp = env.do(t, http.MethodPost, "/api/v1/farmers/"+created.CompanyFarmerID+"/deactivate", token, nil)
		if resp.Status != http.StatusForbidden {
			t.Fatalf("view-only deactivate = %d %s", resp.Status, resp.Raw)
		}
	}

	// Another company cannot read or change this farmer.
	resp = env.do(t, http.MethodGet, "/api/v1/farmers/"+created.CompanyFarmerID, adminB, nil)
	if resp.Status != http.StatusNotFound || resp.Body.Error.Code != "FARMER_NOT_FOUND" {
		t.Fatalf("company B get = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPatch, "/api/v1/farmers/"+created.CompanyFarmerID, adminB, map[string]any{
		"first_name": "Hacked", "reason": "test",
	})
	if resp.Status != http.StatusNotFound {
		t.Fatalf("company B update = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/farmers/"+created.CompanyFarmerID+"/deactivate", adminB, nil)
	if resp.Status != http.StatusNotFound {
		t.Fatalf("company B deactivate = %d %s", resp.Status, resp.Raw)
	}

	// Update needs a reason and writes an audit record.
	resp = env.do(t, http.MethodPatch, "/api/v1/farmers/"+created.CompanyFarmerID, registrarA, map[string]any{
		"first_name": "Jonathan",
	})
	if resp.Status != http.StatusUnprocessableEntity || resp.Body.Error.Details["reason"] == "" {
		t.Fatalf("update without reason = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPatch, "/api/v1/farmers/"+created.CompanyFarmerID, registrarA, map[string]any{
		"first_name": "Jonathan", "reason": "Correct spelling",
	})
	if resp.Status != http.StatusOK {
		t.Fatalf("update = %d %s", resp.Status, resp.Raw)
	}
	updated := decodeData[farmerAPI](t, resp)
	if updated.FirstName != "Jonathan" || updated.FullName != "Jonathan Mwangi Kamau" {
		t.Fatalf("unexpected update: %+v", updated)
	}
	var auditCount int
	if err := env.app.Pool.QueryRow(context.Background(), `
		SELECT COUNT(*) FROM audit_logs
		WHERE company_id = $1 AND action = 'FARMER_UPDATED' AND reason = 'Correct spelling'`, env.companyA).Scan(&auditCount); err != nil {
		t.Fatalf("count audit: %v", err)
	}
	if auditCount != 1 {
		t.Fatalf("expected 1 update audit row, got %d", auditCount)
	}

	// Deactivate is idempotent only once; the second call conflicts.
	resp = env.do(t, http.MethodPost, "/api/v1/farmers/"+created.CompanyFarmerID+"/deactivate", registrarA, map[string]any{
		"reason": "Left the cooperative",
	})
	if resp.Status != http.StatusOK {
		t.Fatalf("deactivate = %d %s", resp.Status, resp.Raw)
	}
	if got := decodeData[farmerAPI](t, resp); got.Status != "INACTIVE" {
		t.Fatalf("expected INACTIVE, got %+v", got)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/farmers/"+created.CompanyFarmerID+"/deactivate", registrarA, nil)
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "FARMER_INACTIVE" {
		t.Fatalf("deactivate again = %d %s", resp.Status, resp.Raw)
	}

	// Company B can register its own farmer with the same number independently.
	resp = env.do(t, http.MethodPost, "/api/v1/farmers", adminB, map[string]any{
		"first_name": "Mary", "last_name": "Wanjiku", "farmer_number": "FARM-001",
		"primary_phone": "+254700000001",
	})
	if resp.Status != http.StatusCreated {
		t.Fatalf("company B register = %d %s", resp.Status, resp.Raw)
	}
	createdB := decodeData[farmerAPI](t, resp)
	if createdB.FarmerID == created.FarmerID {
		t.Fatalf("company B must not reuse company A's global farmer identity")
	}

	// Input validation.
	resp = env.do(t, http.MethodPost, "/api/v1/farmers", registrarA, "{not valid json")
	if resp.Status != http.StatusUnprocessableEntity || resp.Body.Error.Code != "VALIDATION_ERROR" {
		t.Fatalf("invalid json = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/farmers?limit=500", registrarA, nil)
	if resp.Status != http.StatusUnprocessableEntity {
		t.Fatalf("invalid limit = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/farmers/not-a-uuid", registrarA, nil)
	if resp.Status != http.StatusUnprocessableEntity {
		t.Fatalf("invalid id = %d %s", resp.Status, resp.Raw)
	}
}
