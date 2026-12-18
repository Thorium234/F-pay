package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/f-pay/backend/internal/auth"
	"github.com/f-pay/backend/internal/common"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const testSecret = "test-only-secret-32-characters-minimum"

func testUser(t *testing.T) (uuid.UUID, string) {
	t.Helper()
	id := uuid.New()
	token, _, err := auth.IssueToken(testSecret, time.Hour, id, "user@example.com", "COMPANY_USER", nil)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	return id, token
}

func TestRequireAuthSetsActor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	id, token := testUser(t)
	r := gin.New()
	r.GET("/x", RequireAuth(testSecret), func(c *gin.Context) {
		a, err := common.GetActor(c)
		if err != nil {
			t.Errorf("missing actor")
			return
		}
		if a.UserID != id {
			t.Errorf("unexpected actor id: got %s want %s", a.UserID, id)
		}
		c.Status(http.StatusOK)
	})
	res := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", res.Code, res.Body.String())
	}
}

func TestRequireAuthRejectsMissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", RequireAuth(testSecret), func(c *gin.Context) { c.Status(http.StatusOK) })
	res := httptest.NewRecorder()
	r.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/x", nil))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", res.Code)
	}
}

func TestRequireAuthRejectsExpiredToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	id := uuid.New()
	token, _, err := auth.IssueToken(testSecret, -time.Hour, id, "u@example.com", "COMPANY_USER", nil)
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.GET("/x", RequireAuth(testSecret), func(c *gin.Context) { c.Status(http.StatusOK) })
	res := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(res, req)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", res.Code)
	}
}
