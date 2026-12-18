package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/f-pay/backend/internal/config"
)

func testRouter() http.Handler {
	cfg := config.Config{AppEnv: "test", CORSAllowedOrigins: []string{"http://localhost:3000"}}
	return NewRouter(cfg, nil)
}

func TestHealthz(t *testing.T) {
	res := httptest.NewRecorder()
	testRouter().ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", res.Code, res.Body.String())
	}
}

func TestProtectedRouteRequiresAuth(t *testing.T) {
	res := httptest.NewRecorder()
	testRouter().ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body=%s", res.Code, res.Body.String())
	}
}

func TestPhase2RoutesRequireAuth(t *testing.T) {
	paths := []string{
		"/api/v1/companies/00000000-0000-0000-0000-000000000001/deliveries",
		"/api/v1/companies/00000000-0000-0000-0000-000000000001/payment-rate-plans",
		"/api/v1/companies/00000000-0000-0000-0000-000000000001/payment-periods",
		"/api/v1/companies/00000000-0000-0000-0000-000000000001/farmers/00000000-0000-0000-0000-000000000002/statement",
	}
	for _, path := range paths {
		res := httptest.NewRecorder()
		testRouter().ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		if res.Code != http.StatusUnauthorized {
			t.Errorf("%s status = %d, want 401; body=%s", path, res.Code, res.Body.String())
		}
	}
}

func TestUnknownRouteReturnsNotFound(t *testing.T) {
	res := httptest.NewRecorder()
	testRouter().ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/does-not-exist", nil))
	if res.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body=%s", res.Code, res.Body.String())
	}
}

func TestCorsAllowsConfiguredOrigin(t *testing.T) {
	res := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	testRouter().ServeHTTP(res, req)
	if got := res.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("allow-origin = %q", got)
	}
}
