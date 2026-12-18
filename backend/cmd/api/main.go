package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/f-pay/backend/internal/auth"
	"github.com/f-pay/backend/internal/config"
	"github.com/f-pay/backend/internal/db"
	"github.com/f-pay/backend/internal/httpx"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer pool.Close()

	// Migrations live next to the binary in deployments; in dev we use backend/migrations.
	migrationsDir := "migrations"
	if _, err := os.Stat(migrationsDir); err != nil {
		// fallback when running from repo root
		if _, err2 := os.Stat("backend/migrations"); err2 == nil {
			migrationsDir = "backend/migrations"
		}
	}
	if err := db.Migrate(ctx, pool, migrationsDir); err != nil {
		log.Fatalf("migration error: %v", err)
	}

	authSvc := auth.NewService(pool, cfg)
	if err := authSvc.BootstrapAdmin(ctx); err != nil {
		log.Fatalf("bootstrap admin error: %v", err)
	}

	router := httpx.NewRouter(cfg, pool)
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("f-pay api listening on %s (env=%s)", cfg.HTTPAddr, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Printf("shutdown signal received")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
