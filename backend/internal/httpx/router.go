package httpx

import (
	"net/http"
	"time"

	"github.com/f-pay/backend/internal/auth"
	"github.com/f-pay/backend/internal/common"
	"github.com/f-pay/backend/internal/config"
	"github.com/f-pay/backend/internal/farmers"
	"github.com/f-pay/backend/internal/middleware"
	"github.com/f-pay/backend/internal/tenancy"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(cfg config.Config, pool *pgxpool.Pool) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), cors(cfg.CORSAllowedOrigins))

	r.GET("/healthz", func(c *gin.Context) {
		common.OK(c, http.StatusOK, "ok", map[string]interface{}{
			"status": "ok",
			"time":   time.Now().UTC().Format(time.RFC3339),
		})
	})

	authSvc := auth.NewService(pool, cfg)
	tenantSvc := tenancy.NewService(pool)
	farmerSvc := farmers.NewService(pool)

	api := r.Group("/api/v1")
	{
		api.POST("/auth/login", authSvc.Login)

		authed := api.Group("")
		authed.Use(middleware.RequireAuth(cfg.JWTSecret))
		{
			authed.GET("/auth/me", authSvc.Me)

			// Platform admin
			admin := authed.Group("/admin")
			admin.Use(middleware.RequirePlatformAdmin())
			{
				admin.POST("/companies", tenantSvc.CreateCompany)
				admin.GET("/companies", tenantSvc.ListCompanies)
				admin.POST("/company-users", authSvc.CreateCompanyUser)
			}

			// Company-scoped routes. Tenant is derived from JWT for company users;
			// platform admins may access by :companyId but are still explicit.
			company := authed.Group("/companies/:companyId")
			company.Use(tenancy.RequireCompanyAccess())
			{
				company.GET("", tenantSvc.GetCompany)
				company.GET("/users", authSvc.ListCompanyUsers)
				company.POST("/locations", tenantSvc.CreateLocation)
				company.GET("/locations", tenantSvc.ListLocations)

				company.POST("/farmers", farmerSvc.Create)
				company.GET("/farmers", farmerSvc.List)
				company.GET("/farmers/:farmerId", farmerSvc.Get)
			}
		}
	}

	// USSD callback placeholder - real provider signature verification required before production.
	api.POST("/integrations/ussd/callback", func(c *gin.Context) {
		common.Fail(c, http.StatusNotImplemented, "NOT_IMPLEMENTED", "USSD callback is not configured. Provider signature verification and session handling are required.", nil)
	})

	r.NoRoute(func(c *gin.Context) {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Route not found.", nil)
	})
	return r
}

func cors(allowed []string) gin.HandlerFunc {
	allowedSet := map[string]struct{}{}
	for _, o := range allowed {
		allowedSet[o] = struct{}{}
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			if _, ok := allowedSet[origin]; ok {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Vary", "Origin")
				c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-Id")
				c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				c.Header("Access-Control-Allow-Credentials", "true")
			}
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
