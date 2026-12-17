package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Thorium234/F-pay/backend/internal/access"
	"github.com/Thorium234/F-pay/backend/internal/app"
	"github.com/Thorium234/F-pay/backend/internal/config"
	"github.com/Thorium234/F-pay/backend/internal/testdb"
)

type testEnv struct {
	app           *app.App
	companyA      string
	companyB      string
	adminA        string
	adminB        string
	auditorA      string
	officerA      string
	registrarA    string
	platformAdmin string
	dual          string
}

func testConfig() config.Config {
	return config.Config{
		AppEnv:               "test",
		HTTPAddr:             ":0",
		JWTSecret:            "integration-test-secret-that-is-32-bytes-long!",
		JWTIssuer:            "fpay-api",
		JWTAudience:          "fpay",
		AccessTokenTTL:       15 * time.Minute,
		RefreshTokenTTL:      24 * time.Hour,
		SMSProvider:          "log",
		SMSWorkerInterval:    time.Second,
		SMSWorkerBatchSize:   10,
		SMSBackoffBase:       time.Second,
		LoginRateLimitPerMin: 1000,
	}
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	pool := testdb.Open(t)
	companyA := testdb.SeedCompany(t, pool, "Company A")
	companyB := testdb.SeedCompany(t, pool, "Company B")
	env := &testEnv{
		companyA:      companyA,
		companyB:      companyB,
		adminA:        testdb.SeedUser(t, pool, "admin-a@example.test", companyA, access.RoleCompanyAdmin),
		adminB:        testdb.SeedUser(t, pool, "admin-b@example.test", companyB, access.RoleCompanyAdmin),
		auditorA:      testdb.SeedUser(t, pool, "auditor-a@example.test", companyA, access.RoleAuditor),
		officerA:      testdb.SeedUser(t, pool, "officer-a@example.test", companyA, access.RoleDeliveryOfficer),
		registrarA:    testdb.SeedUser(t, pool, "registrar-a@example.test", companyA, access.RoleFarmerRegistrationOffice),
		platformAdmin: testdb.SeedUser(t, pool, "platform@example.test", "", ""),
		dual:          testdb.SeedUser(t, pool, "dual@example.test", companyA, access.RoleCompanyAdmin),
	}
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO platform_admins (user_id) VALUES ($1)`, env.platformAdmin); err != nil {
		t.Fatalf("seed platform admin: %v", err)
	}
	// Give the dual user a second membership in company B.
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO company_users (company_id, user_id, role, is_active)
		VALUES ($1, $2, $3, TRUE)`, companyB, env.dual, access.RoleFinanceManager); err != nil {
		t.Fatalf("seed second membership: %v", err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	a, err := app.New(testConfig(), pool, logger)
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	env.app = a
	return env
}

type apiEnvelope struct {
	Success    bool            `json:"success"`
	Message    string          `json:"message"`
	Data       json.RawMessage `json:"data"`
	Error      *apiError       `json:"error"`
	Pagination *struct {
		Page       int `json:"page"`
		Limit      int `json:"limit"`
		Total      int `json:"total"`
		TotalPages int `json:"total_pages"`
	} `json:"pagination"`
}

type apiError struct {
	Code      string            `json:"code"`
	Details   map[string]string `json:"details"`
	RequestID string            `json:"request_id"`
}

type apiResponse struct {
	Status int
	Raw    string
	Body   apiEnvelope
}

func (e *testEnv) do(t *testing.T, method, path, token string, body any) apiResponse {
	t.Helper()
	var reader io.Reader
	if body != nil {
		switch v := body.(type) {
		case string:
			reader = strings.NewReader(v)
		default:
			raw, err := json.Marshal(body)
			if err != nil {
				t.Fatalf("marshal request body: %v", err)
			}
			reader = bytes.NewReader(raw)
		}
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.app.Router.ServeHTTP(rec, req)
	resp := apiResponse{Status: rec.Code, Raw: rec.Body.String()}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp.Body); err != nil {
		t.Fatalf("%s %s returned invalid JSON (%d): %s", method, path, rec.Code, rec.Body.String())
	}
	return resp
}

func decodeData[T any](t *testing.T, resp apiResponse) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(resp.Body.Data, &out); err != nil {
		t.Fatalf("decode response data: %v (raw=%s)", err, resp.Raw)
	}
	return out
}

type loginData struct {
	User struct {
		ID       string `json:"id"`
		FullName string `json:"full_name"`
		Email    string `json:"email"`
	} `json:"user"`
	Companies []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"companies"`
	IsPlatformAdmin bool   `json:"is_platform_admin"`
	AccessToken     string `json:"access_token"`
	RefreshToken    string `json:"refresh_token"`
	ExpiresIn       int    `json:"expires_in"`
}

type selectData struct {
	Company struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"company"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

func (e *testEnv) login(t *testing.T, email string) (loginData, apiResponse) {
	t.Helper()
	resp := e.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email": email, "password": testdb.TestPassword,
	})
	return decodeData[loginData](t, resp), resp
}

func (e *testEnv) selectCompany(t *testing.T, accessToken, refreshToken, companyID string) selectData {
	t.Helper()
	resp := e.do(t, http.MethodPost, "/api/v1/auth/select-company", accessToken, map[string]any{
		"company_id": companyID, "refresh_token": refreshToken,
	})
	if resp.Status != http.StatusOK {
		t.Fatalf("select-company status = %d body=%s", resp.Status, resp.Raw)
	}
	return decodeData[selectData](t, resp)
}

func (e *testEnv) companyToken(t *testing.T, email, companyID string) string {
	t.Helper()
	login, _ := e.login(t, email)
	sel := e.selectCompany(t, login.AccessToken, login.RefreshToken, companyID)
	return sel.AccessToken
}

func TestHealthEndpoints(t *testing.T) {
	env := newTestEnv(t)
	for _, path := range []string{"/health", "/ready"} {
		resp := env.do(t, http.MethodGet, path, "", nil)
		if resp.Status != http.StatusOK || !resp.Body.Success {
			t.Fatalf("%s status=%d body=%s", path, resp.Status, resp.Raw)
		}
	}
	unknown := env.do(t, http.MethodGet, "/api/v1/does-not-exist", "", nil)
	if unknown.Status != http.StatusNotFound || unknown.Body.Error.Code != "NOT_FOUND" {
		t.Fatalf("unknown route = %d %s", unknown.Status, unknown.Raw)
	}
}

func TestAuthFlow(t *testing.T) {
	env := newTestEnv(t)

	// Invalid credentials.
	resp := env.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email": "admin-a@example.test", "password": "wrong-password",
	})
	if resp.Status != http.StatusUnauthorized || resp.Body.Error.Code != "INVALID_CREDENTIALS" {
		t.Fatalf("wrong password = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email": "nobody@example.test", "password": "whatever",
	})
	if resp.Status != http.StatusUnauthorized || resp.Body.Error.Code != "INVALID_CREDENTIALS" {
		t.Fatalf("unknown email = %d %s", resp.Status, resp.Raw)
	}

	// Successful login.
	login, resp := env.login(t, "admin-a@example.test")
	if resp.Status != http.StatusOK || login.AccessToken == "" || login.RefreshToken == "" || login.ExpiresIn <= 0 {
		t.Fatalf("login = %d %s", resp.Status, resp.Raw)
	}
	if len(login.Companies) != 1 || login.Companies[0].ID != env.companyA {
		t.Fatalf("unexpected companies: %+v", login.Companies)
	}

	// Unscoped token cannot list company notifications.
	resp = env.do(t, http.MethodGet, "/api/v1/notifications", login.AccessToken, nil)
	if resp.Status != http.StatusForbidden || resp.Body.Error.Code != "COMPANY_CONTEXT_REQUIRED" {
		t.Fatalf("unscoped notifications = %d %s", resp.Status, resp.Raw)
	}

	// Cannot select a company the user does not belong to.
	resp = env.do(t, http.MethodPost, "/api/v1/auth/select-company", login.AccessToken, map[string]any{
		"company_id": env.companyB,
	})
	if resp.Status != http.StatusForbidden || resp.Body.Error.Code != "COMPANY_ACCESS_DENIED" {
		t.Fatalf("foreign company select = %d %s", resp.Status, resp.Raw)
	}

	// Need a fresh login because the failed select does not consume the refresh token.
	login, _ = env.login(t, "admin-a@example.test")
	sel := env.selectCompany(t, login.AccessToken, login.RefreshToken, env.companyA)
	if sel.AccessToken == "" || sel.RefreshToken == "" || sel.Company.ID != env.companyA {
		t.Fatalf("unexpected select-company data: %+v", sel)
	}

	// /auth/me with company scope.
	resp = env.do(t, http.MethodGet, "/api/v1/auth/me", sel.AccessToken, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("me = %d %s", resp.Status, resp.Raw)
	}
	me := decodeData[struct {
		User struct {
			Email string `json:"email"`
		} `json:"user"`
		CurrentCompany *struct {
			ID string `json:"id"`
		} `json:"current_company"`
		Role string `json:"role"`
	}](t, resp)
	if me.User.Email != "admin-a@example.test" || me.CurrentCompany == nil || me.CurrentCompany.ID != env.companyA || me.Role != access.RoleCompanyAdmin {
		t.Fatalf("unexpected me: %+v", me)
	}

	// Permissions.
	resp = env.do(t, http.MethodGet, "/api/v1/auth/me/permissions", sel.AccessToken, nil)
	perms := decodeData[struct {
		CompanyID   string   `json:"company_id"`
		Roles       []string `json:"roles"`
		Permissions []string `json:"permissions"`
	}](t, resp)
	if perms.CompanyID != env.companyA || len(perms.Roles) != 1 || perms.Roles[0] != access.RoleCompanyAdmin {
		t.Fatalf("unexpected permissions payload: %+v", perms)
	}
	if !contains(perms.Permissions, access.PermNotificationsManage) || !contains(perms.Permissions, access.PermNotificationsView) {
		t.Fatalf("admin permissions missing: %v", perms.Permissions)
	}

	// Refresh token rotation.
	resp = env.do(t, http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{"refresh_token": sel.RefreshToken})
	if resp.Status != http.StatusOK {
		t.Fatalf("refresh = %d %s", resp.Status, resp.Raw)
	}
	pair := decodeData[struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}](t, resp)
	if pair.AccessToken == "" || pair.RefreshToken == "" || pair.RefreshToken == sel.RefreshToken {
		t.Fatalf("refresh did not rotate: %+v", pair)
	}

	// Reusing the old refresh token fails and revokes the token family.
	resp = env.do(t, http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{"refresh_token": sel.RefreshToken})
	if resp.Status != http.StatusUnauthorized || resp.Body.Error.Code != "INVALID_REFRESH_TOKEN" {
		t.Fatalf("reused refresh token = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{"refresh_token": pair.RefreshToken})
	if resp.Status != http.StatusUnauthorized {
		t.Fatalf("token family should be revoked after reuse: %d %s", resp.Status, resp.Raw)
	}

	// Logout revokes the refresh token.
	login, _ = env.login(t, "admin-a@example.test")
	resp = env.do(t, http.MethodPost, "/api/v1/auth/logout", "", map[string]any{"refresh_token": login.RefreshToken})
	if resp.Status != http.StatusOK {
		t.Fatalf("logout = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{"refresh_token": login.RefreshToken})
	if resp.Status != http.StatusUnauthorized {
		t.Fatalf("refresh after logout = %d %s", resp.Status, resp.Raw)
	}

	// Multi-company login lists both companies and can switch.
	dualLogin, _ := env.login(t, "dual@example.test")
	if len(dualLogin.Companies) != 2 {
		t.Fatalf("dual user companies = %+v", dualLogin.Companies)
	}
	dualB := env.selectCompany(t, dualLogin.AccessToken, dualLogin.RefreshToken, env.companyB)
	if dualB.Company.ID != env.companyB {
		t.Fatalf("dual user failed to select company B: %+v", dualB)
	}

	// Tokens are required.
	resp = env.do(t, http.MethodGet, "/api/v1/notifications", "", nil)
	if resp.Status != http.StatusUnauthorized || resp.Body.Error.Code != "UNAUTHORIZED" {
		t.Fatalf("missing token = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/notifications", "not-a-token", nil)
	if resp.Status != http.StatusUnauthorized {
		t.Fatalf("invalid token = %d %s", resp.Status, resp.Raw)
	}
}

type templateAPI struct {
	ID              string `json:"id"`
	TemplateCode    string `json:"template_code"`
	Channel         string `json:"channel"`
	MessageTemplate string `json:"message_template"`
	IsActive        bool   `json:"is_active"`
	Version         int    `json:"version"`
}

type notificationAPI struct {
	ID                string  `json:"id"`
	TemplateCode      *string `json:"template_code"`
	TemplateVersion   *int    `json:"template_version"`
	Channel           string  `json:"channel"`
	RecipientMasked   string  `json:"recipient_masked"`
	Message           string  `json:"message"`
	Status            string  `json:"status"`
	AttemptCount      int     `json:"attempt_count"`
	MaxAttempts       int     `json:"max_attempts"`
	FailureReason     *string `json:"failure_reason"`
	ProviderReference *string `json:"provider_reference"`
	SentAt            *string `json:"sent_at"`
	CreatedAt         string  `json:"created_at"`
}

func TestNotificationHTTPFlowAndPermissions(t *testing.T) {
	env := newTestEnv(t)
	adminA := env.companyToken(t, "admin-a@example.test", env.companyA)
	adminB := env.companyToken(t, "admin-b@example.test", env.companyB)

	// Create a template.
	resp := env.do(t, http.MethodPost, "/api/v1/notification-templates", adminA, map[string]any{
		"template_code":    "PAYMENT_COMPLETED",
		"message_template": "F-Pay: Payment of {{amount}} was completed. Reference: {{reference}}.",
	})
	if resp.Status != http.StatusCreated {
		t.Fatalf("create template = %d %s", resp.Status, resp.Raw)
	}
	tpl := decodeData[templateAPI](t, resp)
	if tpl.TemplateCode != "PAYMENT_COMPLETED" || !tpl.IsActive || tpl.Version != 1 || tpl.Channel != "SMS" {
		t.Fatalf("unexpected template: %+v", tpl)
	}

	// Duplicate code conflicts.
	resp = env.do(t, http.MethodPost, "/api/v1/notification-templates", adminA, map[string]any{
		"template_code": "PAYMENT_COMPLETED", "message_template": "Another {{amount}}",
	})
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "TEMPLATE_EXISTS" {
		t.Fatalf("duplicate template = %d %s", resp.Status, resp.Raw)
	}

	// List templates with pagination.
	resp = env.do(t, http.MethodGet, "/api/v1/notification-templates?page=1&limit=10", adminA, nil)
	if resp.Status != http.StatusOK || resp.Body.Pagination == nil || resp.Body.Pagination.Total != 1 {
		t.Fatalf("list templates = %d %s", resp.Status, resp.Raw)
	}

	// Update template.
	resp = env.do(t, http.MethodPatch, "/api/v1/notification-templates/"+tpl.ID, adminA, map[string]any{
		"message_template": "F-Pay: Payment of {{amount}} completed. Ref {{reference}}.",
	})
	if resp.Status != http.StatusOK {
		t.Fatalf("update template = %d %s", resp.Status, resp.Raw)
	}
	updated := decodeData[templateAPI](t, resp)
	if updated.Version != 2 {
		t.Fatalf("expected version 2, got %+v", updated)
	}

	// Queue a test SMS. The raw recipient must never be returned.
	resp = env.do(t, http.MethodPost, "/api/v1/notifications/test", adminA, map[string]any{
		"recipient":     "+254700000001",
		"template_code": "PAYMENT_COMPLETED",
		"variables":     map[string]string{"amount": "KES 47,000", "reference": "PAY-2026-001"},
	})
	if resp.Status != http.StatusAccepted {
		t.Fatalf("send test = %d %s", resp.Status, resp.Raw)
	}
	if strings.Contains(resp.Raw, "+254700000001") {
		t.Fatalf("response leaks raw recipient: %s", resp.Raw)
	}
	notif := decodeData[notificationAPI](t, resp)
	if notif.Status != "QUEUED" || notif.RecipientMasked != "+2547******01" || notif.Message != "F-Pay: Payment of KES 47,000 completed. Ref PAY-2026-001." {
		t.Fatalf("unexpected notification: %+v", notif)
	}
	if notif.TemplateVersion == nil || *notif.TemplateVersion != 2 {
		t.Fatalf("expected template version 2 snapshot: %+v", notif.TemplateVersion)
	}

	// List with filter and pagination.
	resp = env.do(t, http.MethodGet, "/api/v1/notifications?status=QUEUED&page=1&limit=20", adminA, nil)
	if resp.Status != http.StatusOK || resp.Body.Pagination == nil || resp.Body.Pagination.Total != 1 {
		t.Fatalf("list notifications = %d %s", resp.Status, resp.Raw)
	}
	if strings.Contains(resp.Raw, "+254700000001") {
		t.Fatalf("list response leaks raw recipient: %s", resp.Raw)
	}
	list := decodeData[[]notificationAPI](t, resp)
	if len(list) != 1 || list[0].ID != notif.ID {
		t.Fatalf("unexpected list: %+v", list)
	}

	// Run one worker pass, then fetch the notification.
	if processed, err := env.app.Notifications.ProcessDue(context.Background()); err != nil || processed != 1 {
		t.Fatalf("ProcessDue = %d, err=%v", processed, err)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/notifications/"+notif.ID, adminA, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("get notification = %d %s", resp.Status, resp.Raw)
	}
	sent := decodeData[notificationAPI](t, resp)
	if sent.Status != "SENT" || sent.ProviderReference == nil || *sent.ProviderReference != "log-"+notif.ID || sent.SentAt == nil {
		t.Fatalf("unexpected sent notification: %+v", sent)
	}

	// Retrying a sent notification conflicts.
	resp = env.do(t, http.MethodPost, "/api/v1/notifications/"+notif.ID+"/retry", adminA, nil)
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "NOTIFICATION_NOT_RETRYABLE" {
		t.Fatalf("retry sent = %d %s", resp.Status, resp.Raw)
	}

	// Tenant isolation over HTTP.
	resp = env.do(t, http.MethodGet, "/api/v1/notifications", adminB, nil)
	if resp.Status != http.StatusOK || resp.Body.Pagination == nil || resp.Body.Pagination.Total != 0 {
		t.Fatalf("company B list = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/notifications/"+notif.ID, adminB, nil)
	if resp.Status != http.StatusNotFound || resp.Body.Error.Code != "NOTIFICATION_NOT_FOUND" {
		t.Fatalf("company B get A's notification = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/notifications/"+notif.ID+"/retry", adminB, nil)
	if resp.Status != http.StatusNotFound {
		t.Fatalf("company B retry A's notification = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPatch, "/api/v1/notification-templates/"+tpl.ID, adminB, map[string]any{"is_active": false})
	if resp.Status != http.StatusNotFound {
		t.Fatalf("company B update A's template = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/notifications/test", adminB, map[string]any{
		"recipient": "+254700000001", "template_code": "PAYMENT_COMPLETED",
		"variables": map[string]string{"amount": "1", "reference": "2"},
	})
	if resp.Status != http.StatusNotFound || resp.Body.Error.Code != "TEMPLATE_NOT_FOUND" {
		t.Fatalf("company B send with A's template = %d %s", resp.Status, resp.Raw)
	}

	// Auditor can view but cannot manage.
	auditorA := env.companyToken(t, "auditor-a@example.test", env.companyA)
	resp = env.do(t, http.MethodGet, "/api/v1/notifications", auditorA, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("auditor list = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/notifications/test", auditorA, map[string]any{
		"recipient": "+254700000001", "template_code": "PAYMENT_COMPLETED",
		"variables": map[string]string{"amount": "1", "reference": "2"},
	})
	if resp.Status != http.StatusForbidden || resp.Body.Error.Code != "FORBIDDEN" {
		t.Fatalf("auditor send test = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPatch, "/api/v1/notification-templates/"+tpl.ID, auditorA, map[string]any{"is_active": false})
	if resp.Status != http.StatusForbidden {
		t.Fatalf("auditor update template = %d %s", resp.Status, resp.Raw)
	}

	// Delivery officer has no notification permissions.
	officerA := env.companyToken(t, "officer-a@example.test", env.companyA)
	resp = env.do(t, http.MethodGet, "/api/v1/notifications", officerA, nil)
	if resp.Status != http.StatusForbidden {
		t.Fatalf("delivery officer list = %d %s", resp.Status, resp.Raw)
	}

	// Input validation over HTTP.
	resp = env.do(t, http.MethodPost, "/api/v1/notifications/test", adminA, map[string]any{
		"recipient": "0700000000", "template_code": "PAYMENT_COMPLETED",
		"variables": map[string]string{"amount": "1", "reference": "2"},
	})
	if resp.Status != http.StatusUnprocessableEntity || resp.Body.Error.Code != "VALIDATION_ERROR" || resp.Body.Error.Details["recipient"] == "" {
		t.Fatalf("invalid phone = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/notifications/test", adminA, map[string]any{
		"recipient": "+254700000001", "template_code": "PAYMENT_COMPLETED",
		"variables": map[string]string{"amount": "1"},
	})
	if resp.Status != http.StatusUnprocessableEntity || resp.Body.Error.Code != "TEMPLATE_VARIABLES_MISSING" {
		t.Fatalf("missing variable = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/notifications/test", adminA, "{not valid json")
	if resp.Status != http.StatusUnprocessableEntity || resp.Body.Error.Code != "VALIDATION_ERROR" {
		t.Fatalf("invalid json = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/notifications?limit=500", adminA, nil)
	if resp.Status != http.StatusUnprocessableEntity {
		t.Fatalf("invalid limit = %d %s", resp.Status, resp.Raw)
	}
}

func contains(list []string, item string) bool {
	for _, v := range list {
		if v == item {
			return true
		}
	}
	return false
}
