package farmers_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Thorium234/F-pay/backend/internal/farmers"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
	"github.com/Thorium234/F-pay/backend/internal/secure"
	"github.com/Thorium234/F-pay/backend/internal/testdb"
)

type fixture struct {
	svc      *farmers.Service
	cipher   *secure.FieldCipher
	pool     *pgxpool.Pool
	companyA string
	companyB string
	actorA   string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool := testdb.Open(t)
	companyA := testdb.SeedCompany(t, pool, "Farmers Company A")
	companyB := testdb.SeedCompany(t, pool, "Farmers Company B")
	actorA := testdb.SeedUser(t, pool, "farmer-admin-a@example.test", companyA, "COMPANY_ADMIN")
	cipher, err := secure.NewFieldCipher([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("new field cipher: %v", err)
	}
	return &fixture{
		svc:      farmers.NewService(farmers.NewRepository(pool), pool.Begin, cipher),
		cipher:   cipher,
		pool:     pool,
		companyA: companyA,
		companyB: companyB,
		actorA:   actorA,
	}
}

func (f *fixture) register(t *testing.T, companyID string, in farmers.RegisterInput) farmers.FarmerView {
	t.Helper()
	in.CompanyID = companyID
	if in.ActorID == "" {
		in.ActorID = f.actorA
	}
	if in.FirstName == "" {
		in.FirstName = "John"
	}
	if in.LastName == "" {
		in.LastName = "Kamau"
	}
	if in.FarmerNumber == "" {
		in.FarmerNumber = "FARM-001"
	}
	v, err := f.svc.Register(context.Background(), in)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	return v
}

func requireAppError(t *testing.T, err error, status int, code string) *httpx.Error {
	t.Helper()
	var appErr *httpx.Error
	if !errors.As(err, &appErr) {
		t.Fatalf("expected app error %s, got %v", code, err)
	}
	if appErr.Status != status || appErr.Code != code {
		t.Fatalf("expected %d %s, got %d %s", status, code, appErr.Status, appErr.Code)
	}
	return appErr
}

func countAudit(t *testing.T, pool *pgxpool.Pool, companyID, action string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM audit_logs WHERE company_id = $1 AND action = $2`, companyID, action).Scan(&n); err != nil {
		t.Fatalf("count audit: %v", err)
	}
	return n
}

func TestRegisterFarmerAndAudit(t *testing.T) {
	f := newFixture(t)
	v := f.register(t, f.companyA, farmers.RegisterInput{
		FirstName:      "  John ",
		MiddleName:     "Mwangi",
		LastName:       "Kamau",
		PrimaryPhone:   "+254700000001",
		SecondaryPhone: "+254700000002",
		DateOfBirth:    "1980-01-02",
		Gender:         "MALE",
		FarmerNumber:   " FARM-001 ",
	})
	if v.FarmerID == "" || v.CompanyFarmerID == "" {
		t.Fatalf("missing ids: %+v", v)
	}
	if v.FirstName != "John" || v.LastName != "Kamau" || v.FarmerNumber != "FARM-001" || v.Status != farmers.StatusActive {
		t.Fatalf("unexpected farmer: %+v", v)
	}
	if v.PrimaryPhone == nil || *v.PrimaryPhone != "+254700000001" {
		t.Fatalf("unexpected primary phone: %+v", v.PrimaryPhone)
	}
	if v.DateOfBirth == nil || v.DateOfBirth.Format("2006-01-02") != "1980-01-02" {
		t.Fatalf("unexpected date of birth: %+v", v.DateOfBirth)
	}
	if v.RegistrationDate.IsZero() {
		t.Fatalf("missing registration date")
	}

	if got := countAudit(t, f.pool, f.companyA, "FARMER_REGISTERED"); got != 1 {
		t.Fatalf("expected 1 FARMER_REGISTERED audit row, got %d", got)
	}
	var values string
	if err := f.pool.QueryRow(context.Background(),
		`SELECT new_values::text FROM audit_logs WHERE company_id = $1 AND action = 'FARMER_REGISTERED'`, f.companyA).Scan(&values); err != nil {
		t.Fatalf("load audit values: %v", err)
	}
	if strings.Contains(values, "+254700000001") {
		t.Fatalf("audit values must mask phone numbers: %s", values)
	}
	if !strings.Contains(values, "+2547******01") {
		t.Fatalf("expected masked phone in audit values: %s", values)
	}
}

func TestRegisterValidation(t *testing.T) {
	f := newFixture(t)
	_, err := f.svc.Register(context.Background(), farmers.RegisterInput{
		CompanyID:    f.companyA,
		PrimaryPhone: "0700000000",
		DateOfBirth:  "not-a-date",
	})
	appErr := requireAppError(t, err, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
	for _, field := range []string{"first_name", "last_name", "farmer_number", "primary_phone", "date_of_birth"} {
		if appErr.Details[field] == "" {
			t.Fatalf("expected validation detail for %s, got %+v", field, appErr.Details)
		}
	}

	_, err = f.svc.Register(context.Background(), farmers.RegisterInput{
		CompanyID:    f.companyA,
		FirstName:    "John",
		LastName:     "Kamau",
		FarmerNumber: "FARM-009",
		DateOfBirth:  "2999-01-01",
	})
	appErr = requireAppError(t, err, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
	if appErr.Details["date_of_birth"] == "" {
		t.Fatalf("expected future date of birth to fail: %+v", appErr.Details)
	}
}

func TestDuplicateFarmerNumberAndPhone(t *testing.T) {
	f := newFixture(t)
	first := f.register(t, f.companyA, farmers.RegisterInput{
		PrimaryPhone: "+254700000001",
		FarmerNumber: "FARM-001",
	})

	_, err := f.svc.Register(context.Background(), farmers.RegisterInput{
		CompanyID: f.companyA, FirstName: "Other", LastName: "Person",
		FarmerNumber: "FARM-001", PrimaryPhone: "+254700000099",
	})
	requireAppError(t, err, http.StatusConflict, "FARMER_NUMBER_EXISTS")

	_, err = f.svc.Register(context.Background(), farmers.RegisterInput{
		CompanyID: f.companyA, FirstName: "Other", LastName: "Person",
		FarmerNumber: "FARM-002", PrimaryPhone: "+254700000001",
	})
	requireAppError(t, err, http.StatusConflict, "FARMER_PHONE_EXISTS")

	// Another company may use the same farmer number and phone independently.
	other := f.register(t, f.companyB, farmers.RegisterInput{
		FirstName: "Other", LastName: "Person",
		FarmerNumber: "FARM-001", PrimaryPhone: "+254700000001",
	})
	if other.FarmerID == first.FarmerID {
		t.Fatalf("registers in separate companies must not reuse another company's farmer identity")
	}

	// Duplicate check is scoped to the current company.
	matches, err := f.svc.CheckDuplicate(context.Background(), f.companyA, "+254700000001")
	if err != nil || len(matches) != 1 || matches[0].CompanyFarmerID != first.CompanyFarmerID {
		t.Fatalf("company A duplicate check = %+v, err=%v", matches, err)
	}
	matches, err = f.svc.CheckDuplicate(context.Background(), f.companyB, "+254700000001")
	if err != nil || len(matches) != 1 || matches[0].CompanyFarmerID != other.CompanyFarmerID {
		t.Fatalf("company B duplicate check = %+v, err=%v", matches, err)
	}

	onlyA := f.register(t, f.companyA, farmers.RegisterInput{
		PrimaryPhone: "+254700000077", FarmerNumber: "FARM-077",
	})
	matches, err = f.svc.CheckDuplicate(context.Background(), f.companyB, *onlyA.PrimaryPhone)
	if err != nil {
		t.Fatalf("company B duplicate check: %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("company B must not see company A farmers: %+v", matches)
	}

	_, err = f.svc.CheckDuplicate(context.Background(), f.companyA, "0700000000")
	requireAppError(t, err, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
}

func TestListSearchPaginationAndIsolation(t *testing.T) {
	f := newFixture(t)
	a := f.register(t, f.companyA, farmers.RegisterInput{
		FirstName: "John", LastName: "Kamau", FarmerNumber: "FARM-001", PrimaryPhone: "+254700000001",
	})
	f.register(t, f.companyA, farmers.RegisterInput{
		FirstName: "Mary", LastName: "Wanjiku", FarmerNumber: "FARM-002", PrimaryPhone: "+254700000002",
	})
	f.register(t, f.companyA, farmers.RegisterInput{
		FirstName: "Peter", LastName: "Otieno", FarmerNumber: "FARM-003", PrimaryPhone: "+254700000003",
	})
	f.register(t, f.companyB, farmers.RegisterInput{
		FirstName: "Other", LastName: "Person", FarmerNumber: "FARM-001", PrimaryPhone: "+254700000009",
	})

	items, total, page, limit, err := f.svc.List(context.Background(), f.companyA, 1, 2, "", "")
	if err != nil || total != 3 || len(items) != 2 || page != 1 || limit != 2 {
		t.Fatalf("page 1 = items %d total %d page %d limit %d err=%v", len(items), total, page, limit, err)
	}
	items, total, _, _, err = f.svc.List(context.Background(), f.companyA, 2, 2, "", "")
	if err != nil || total != 3 || len(items) != 1 {
		t.Fatalf("page 2 = items %d total %d err=%v", len(items), total, err)
	}

	for query, wantName := range map[string]string{
		"wanjiku":   "Mary",
		"FARM-002":  "Mary",
		"700000003": "Peter",
		"john kam":  "John",
		"%":         "",
	} {
		items, total, _, _, err = f.svc.List(context.Background(), f.companyA, 1, 20, query, "")
		if err != nil {
			t.Fatalf("search %q: %v", query, err)
		}
		if wantName == "" {
			if total != 0 {
				t.Fatalf("search %q should escape wildcard and return 0, got %d", query, total)
			}
			continue
		}
		if total != 1 || items[0].FirstName != wantName {
			t.Fatalf("search %q = total %d items %+v", query, total, items)
		}
	}

	items, total, _, _, err = f.svc.List(context.Background(), f.companyA, 0, 0, "", "inactive")
	if err != nil || total != 0 || len(items) != 0 {
		t.Fatalf("inactive filter = total %d err=%v", total, err)
	}
	_, _, _, _, err = f.svc.List(context.Background(), f.companyA, 1, 20, "", "UNKNOWN")
	requireAppError(t, err, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
	_, _, _, _, err = f.svc.List(context.Background(), f.companyA, 1, 500, "", "")
	requireAppError(t, err, http.StatusUnprocessableEntity, "VALIDATION_ERROR")

	// Another company cannot read or change company A's farmer.
	_, err = f.svc.Get(context.Background(), f.companyB, a.CompanyFarmerID)
	requireAppError(t, err, http.StatusNotFound, "FARMER_NOT_FOUND")
	reason := "No access"
	_, err = f.svc.Update(context.Background(), farmers.UpdateInput{
		CompanyID: f.companyB, ActorID: f.actorA, ID: a.CompanyFarmerID, FirstName: strPtr("Changed"), Reason: reason,
	})
	requireAppError(t, err, http.StatusNotFound, "FARMER_NOT_FOUND")
	_, err = f.svc.Deactivate(context.Background(), f.companyB, f.actorA, "", a.CompanyFarmerID, reason)
	requireAppError(t, err, http.StatusNotFound, "FARMER_NOT_FOUND")

	// Own company can read it.
	got, err := f.svc.Get(context.Background(), f.companyA, a.CompanyFarmerID)
	if err != nil || got.FarmerID != a.FarmerID {
		t.Fatalf("get own farmer = %+v err=%v", got, err)
	}
	_, err = f.svc.Get(context.Background(), f.companyA, "not-a-uuid")
	requireAppError(t, err, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
}

func TestUpdateRequiresReasonAndAudits(t *testing.T) {
	f := newFixture(t)
	v := f.register(t, f.companyA, farmers.RegisterInput{
		FirstName: "John", MiddleName: "Mwangi", LastName: "Kamau",
		PrimaryPhone: "+254700000001", FarmerNumber: "FARM-001",
	})
	f.register(t, f.companyA, farmers.RegisterInput{
		FirstName: "Mary", LastName: "Wanjiku", PrimaryPhone: "+254700000002", FarmerNumber: "FARM-002",
	})

	_, err := f.svc.Update(context.Background(), farmers.UpdateInput{
		CompanyID: f.companyA, ActorID: f.actorA, ID: v.CompanyFarmerID,
		FirstName: strPtr("Jon"), Reason: "  ",
	})
	appErr := requireAppError(t, err, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
	if appErr.Details["reason"] == "" {
		t.Fatalf("expected reason detail: %+v", appErr.Details)
	}

	_, err = f.svc.Update(context.Background(), farmers.UpdateInput{
		CompanyID: f.companyA, ActorID: f.actorA, ID: v.CompanyFarmerID,
		PrimaryPhone: strPtr("+254700000002"), Reason: "Move number",
	})
	requireAppError(t, err, http.StatusConflict, "FARMER_PHONE_EXISTS")

	updated, err := f.svc.Update(context.Background(), farmers.UpdateInput{
		CompanyID: f.companyA, ActorID: f.actorA, ID: v.CompanyFarmerID,
		FirstName: strPtr("Jonathan"), PrimaryPhone: strPtr("+254700000055"),
		SecondaryPhone: strPtr(""), Reason: "Correct spelling", RequestID: "req-update-1",
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.FirstName != "Jonathan" || updated.PrimaryPhone == nil || *updated.PrimaryPhone != "+254700000055" {
		t.Fatalf("unexpected updated farmer: %+v", updated)
	}
	if updated.MiddleName == nil || *updated.MiddleName != "Mwangi" {
		t.Fatalf("unchanged middle name was lost: %+v", updated.MiddleName)
	}
	if updated.SecondaryPhone != nil {
		t.Fatalf("expected secondary phone to clear, got %v", *updated.SecondaryPhone)
	}

	if got := countAudit(t, f.pool, f.companyA, "FARMER_UPDATED"); got != 1 {
		t.Fatalf("expected 1 FARMER_UPDATED audit row, got %d", got)
	}
	var reason string
	var prev, next string
	if err := f.pool.QueryRow(context.Background(), `
		SELECT COALESCE(reason, ''), previous_values::text, new_values::text
		FROM audit_logs WHERE company_id = $1 AND action = 'FARMER_UPDATED'`, f.companyA).Scan(&reason, &prev, &next); err != nil {
		t.Fatalf("load update audit: %v", err)
	}
	if reason != "Correct spelling" {
		t.Fatalf("audit reason = %q", reason)
	}
	if strings.Contains(prev, "+254700000001") || strings.Contains(next, "+254700000055") {
		t.Fatalf("audit values must mask phones: prev=%s next=%s", prev, next)
	}
	if !strings.Contains(prev, "+2547******01") || !strings.Contains(next, "+2547******55") {
		t.Fatalf("expected masked phones in audit: prev=%s next=%s", prev, next)
	}
}

func TestDeactivateFarmer(t *testing.T) {
	f := newFixture(t)
	v := f.register(t, f.companyA, farmers.RegisterInput{
		PrimaryPhone: "+254700000001", FarmerNumber: "FARM-001",
	})
	updated, err := f.svc.Deactivate(context.Background(), f.companyA, f.actorA, "req-deactivate-1", v.CompanyFarmerID, "Farmer left the cooperative")
	if err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	if updated.Status != farmers.StatusInactive {
		t.Fatalf("expected INACTIVE, got %s", updated.Status)
	}
	if got := countAudit(t, f.pool, f.companyA, "FARMER_DEACTIVATED"); got != 1 {
		t.Fatalf("expected 1 FARMER_DEACTIVATED audit row, got %d", got)
	}

	_, err = f.svc.Deactivate(context.Background(), f.companyA, f.actorA, "", v.CompanyFarmerID, "")
	requireAppError(t, err, http.StatusConflict, "FARMER_INACTIVE")

	_, err = f.svc.Deactivate(context.Background(), f.companyA, f.actorA, "", uuid.NewString(), "")
	requireAppError(t, err, http.StatusNotFound, "FARMER_NOT_FOUND")
}

func strPtr(s string) *string { return &s }
