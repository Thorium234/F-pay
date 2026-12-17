// Package app assembles the API dependencies and HTTP router.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Thorium234/F-pay/backend/internal/access"
	"github.com/Thorium234/F-pay/backend/internal/agriculture"
	"github.com/Thorium234/F-pay/backend/internal/auth"
	"github.com/Thorium234/F-pay/backend/internal/config"
	"github.com/Thorium234/F-pay/backend/internal/database"
	"github.com/Thorium234/F-pay/backend/internal/farmers"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
	"github.com/Thorium234/F-pay/backend/internal/middleware"
	"github.com/Thorium234/F-pay/backend/internal/notifications"
	"github.com/Thorium234/F-pay/backend/internal/notifications/sms"
	"github.com/Thorium234/F-pay/backend/internal/platform"
	"github.com/Thorium234/F-pay/backend/internal/secure"
)

// App holds the wired application services and HTTP handler.
type App struct {
	Config        config.Config
	Pool          *database.Pool
	Router        *gin.Engine
	Auth          *auth.Service
	Notifications *notifications.Service
	Farmers       *farmers.Service
	Agriculture   *agriculture.Service
	Platform      *platform.Service
}

// New wires repositories, services and routes.
func New(cfg config.Config, pool *database.Pool, logger *slog.Logger) (*App, error) {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(middleware.RequestID(), middleware.Logger(logger), middleware.Recovery(logger))
	router.NoRoute(middleware.NoRoute())

	router.GET("/health", func(c *gin.Context) {
		httpx.OK(c, http.StatusOK, "", gin.H{"status": "ok", "service": "fpay-api"})
	})
	router.GET("/ready", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			logger.Error("readiness check failed", "request_id", httpx.RequestID(c), "error", err)
			httpx.Fail(c, http.StatusServiceUnavailable, "NOT_READY", "The service is not ready.", nil)
			return
		}
		httpx.OK(c, http.StatusOK, "", gin.H{"status": "ready"})
	})

	authRepo := auth.NewRepository(pool)
	authSvc, err := auth.NewService(authRepo, cfg, pool.Begin)
	if err != nil {
		return nil, err
	}

	var provider sms.Provider = sms.NewLogProvider(logger)
	notifSvc := notifications.NewService(notifications.Deps{
		Repo:        notifications.NewRepository(pool),
		Provider:    provider,
		Logger:      logger,
		BackoffBase: cfg.SMSBackoffBase,
		BatchSize:   cfg.SMSWorkerBatchSize,
	}, pool.Begin)

	masterKey, err := secure.MasterKey(cfg.FieldEncryptionKey, cfg.JWTSecret, cfg.IsProduction())
	if err != nil {
		return nil, err
	}
	fieldCipher, err := secure.NewFieldCipher(masterKey)
	if err != nil {
		return nil, err
	}
	farmersSvc := farmers.NewService(farmers.NewRepository(pool), pool.Begin, fieldCipher)
	agricultureSvc := agriculture.NewService(agriculture.NewRepository(pool), pool.Begin)
	platformSvc := platform.NewService(platform.NewRepository(pool), pool.Begin)

	v1 := router.Group("/api/v1")
	authMW := authSvc.AuthenticateMiddleware()
	auth.NewHandler(authSvc, cfg).Register(v1, v1, authMW)
	notifications.NewHandler(notifSvc).Register(
		v1,
		authMW,
		auth.RequireCompany(),
		auth.RequirePermission(access.PermNotificationsView),
		auth.RequirePermission(access.PermNotificationsManage),
	)
	farmers.NewHandler(farmersSvc).Register(
		v1,
		authMW,
		auth.RequireCompany(),
		auth.RequirePermission(access.PermFarmersView),
		auth.RequirePermission(access.PermFarmersManage),
		auth.RequirePermission(access.PermBankAccountsView),
		auth.RequirePermission(access.PermBankAccountsManage),
	)
	agriculture.NewHandler(agricultureSvc).Register(
		v1,
		authMW,
		auth.RequireCompany(),
		auth.RequirePermission(access.PermCompanyView),
		auth.RequirePermission(access.PermCompanyManage),
	)
	platform.NewHandler(platformSvc).Register(v1, authMW, auth.RequirePlatformAdmin())

	return &App{
		Config:        cfg,
		Pool:          pool,
		Router:        router,
		Auth:          authSvc,
		Notifications: notifSvc,
		Farmers:       farmersSvc,
		Agriculture:   agricultureSvc,
		Platform:      platformSvc,
	}, nil
}
