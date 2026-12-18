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
