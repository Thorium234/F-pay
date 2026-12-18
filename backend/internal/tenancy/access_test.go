package tenancy

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/f-pay/backend/internal/common"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func setupAccessRouter(actor common.Actor) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		common.SetActor(c, actor)
		c.Next()
	})
	r.GET("/companies/:companyId/farmers", RequireCompanyAccess(), func(c *gin.Context) {
		id, ok := CompanyIDFromContext(c)
		if !ok {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.JSON(http.StatusOK, gin.H{"company_id": id})
	})
	return r
}

func TestRequireCompanyAccessAllowsOwnCompany(t *testing.T) {
	companyID := uuid.New()
	r := setupAccessRouter(common.Actor{UserID: uuid.New(), CompanyID: &companyID, Role: "COMPANY_ADMIN"})
	res := httptest.NewRecorder()
	r.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/companies/"+companyID.String()+"/farmers", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", res.Code, res.Body.String())
	}
}

func TestRequireCompanyAccessDeniesOtherCompany(t *testing.T) {
	own := uuid.New()
	other := uuid.New()
	r := setupAccessRouter(common.Actor{UserID: uuid.New(), CompanyID: &own, Role: "COMPANY_ADMIN"})
	res := httptest.NewRecorder()
	r.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/companies/"+other.String()+"/farmers", nil))
	if res.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body=%s", res.Code, res.Body.String())
	}
}

func TestRequireCompanyAccessAllowsPlatformAdmin(t *testing.T) {
	companyID := uuid.New()
	r := setupAccessRouter(common.Actor{UserID: uuid.New(), Role: "PLATFORM_ADMIN"})
	res := httptest.NewRecorder()
	r.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/companies/"+companyID.String()+"/farmers", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", res.Code, res.Body.String())
	}
}

func TestRequireCompanyAccessDeniesMissingActor(t *testing.T) {
	r := setupAccessRouter(common.Actor{})
	res := httptest.NewRecorder()
	r.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/companies/"+uuid.NewString()+"/farmers", nil))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body=%s", res.Code, res.Body.String())
	}
}
