package httpx

import (
	"net/http"
	"time"

	"github.com/f-pay/backend/internal/auth"
	"github.com/f-pay/backend/internal/common"
	"github.com/f-pay/backend/internal/config"
	"github.com/f-pay/backend/internal/farmers"
	"github.com/f-pay/backend/internal/middleware"
	"github.com/f-pay/backend/internal/operations"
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
	opsSvc := operations.NewService(pool)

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
				company.GET("/farmers/:farmerId/deductions", opsSvc.ListDeductionAccounts)
				company.GET("/farmers/:farmerId/deductions/transactions", opsSvc.ListDeductionTransactions)
				company.POST("/farmers/:farmerId/deductions/advances", opsSvc.RecordAdvance)
				company.GET("/farmers/:farmerId/statement", opsSvc.FarmerStatement)

				company.GET("/crops", opsSvc.ListCrops)
				company.POST("/crops", opsSvc.EnableCrop)

				company.GET("/deliveries", opsSvc.ListDeliveries)
				company.POST("/deliveries", opsSvc.CreateDelivery)
				company.GET("/deliveries/summary", opsSvc.DeliverySummary)
				company.GET("/deliveries/:deliveryId", opsSvc.GetDelivery)
				company.PATCH("/deliveries/:deliveryId", opsSvc.UpdateDelivery)
				company.POST("/deliveries/:deliveryId/submit", opsSvc.SubmitDelivery)
				company.POST("/deliveries/:deliveryId/verify", opsSvc.VerifyDelivery)
				company.POST("/deliveries/:deliveryId/reject", opsSvc.RejectDelivery)
				company.POST("/deliveries/:deliveryId/corrections", opsSvc.RequestCorrection)
				company.GET("/deliveries/:deliveryId/corrections", opsSvc.ListCorrections)
				company.POST("/deliveries/:deliveryId/corrections/:correctionId/approve", opsSvc.ApproveCorrection)
				company.POST("/deliveries/:deliveryId/disputes", opsSvc.OpenDispute)
				company.POST("/deliveries/:deliveryId/disputes/:disputeId/resolve", opsSvc.ResolveDispute)

				company.GET("/payment-rate-plans", opsSvc.ListRatePlans)
				company.POST("/payment-rate-plans", opsSvc.CreateRatePlan)
				company.GET("/payment-rate-plans/:planId", opsSvc.GetRatePlan)
				company.PATCH("/payment-rate-plans/:planId", opsSvc.UpdateRatePlan)
				company.GET("/payment-rate-plans/:planId/versions", opsSvc.ListRateVersions)
				company.POST("/payment-rate-plans/:planId/versions", opsSvc.CreateRateVersion)
				company.POST("/payment-rate-versions/:versionId/approve", opsSvc.ApproveRateVersion)

				company.GET("/deduction-types", opsSvc.ListDeductionTypes)
				company.POST("/deduction-types", opsSvc.CreateDeductionType)

				company.GET("/payment-periods", opsSvc.ListPeriods)
				company.POST("/payment-periods", opsSvc.CreatePeriod)
				company.GET("/payment-periods/:periodId", opsSvc.GetPeriod)
				company.PATCH("/payment-periods/:periodId", opsSvc.UpdatePeriod)
				company.POST("/payment-periods/:periodId/open", opsSvc.OpenPeriod)
				company.POST("/payment-periods/:periodId/close", opsSvc.ClosePeriod)
				company.GET("/payment-periods/:periodId/summary", opsSvc.PeriodSummary)
				company.GET("/payment-periods/:periodId/deliveries", opsSvc.PeriodDeliveries)
				company.GET("/payment-periods/:periodId/calculations", opsSvc.ListCalculations)
				company.POST("/payment-periods/:periodId/calculations", opsSvc.CalculatePeriod)

				company.GET("/payment-calculations/:calculationId", opsSvc.GetCalculation)
				company.GET("/payment-calculations/:calculationId/items", opsSvc.GetCalculationItems)
				company.POST("/payment-calculations/:calculationId/recalculate", opsSvc.Recalculate)
				company.POST("/payment-calculations/:calculationId/approve", opsSvc.ApproveCalculation)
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
