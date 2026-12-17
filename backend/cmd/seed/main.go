// Command seed creates a development company, an administrator and default SMS templates.
// It is intended for local development only and never creates fake financial records.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/Thorium234/F-pay/backend/internal/database"
)

type defaultTemplate struct {
	code    string
	message string
}

var defaultTemplates = []defaultTemplate{
	{
		code:    "REGISTRATION_SUCCESS",
		message: "F-Pay: Your farmer registration is complete. Farmer number: {{farmer_number}}. Contact your company for help.",
	},
	{
		code:    "DELIVERY_RECORDED",
		message: "F-Pay: Delivery {{delivery_reference}} of {{quantity}} {{unit}} was recorded on {{delivery_date}}.",
	},
	{
		code:    "PAYMENT_COMPLETED",
		message: "F-Pay: Payment of {{amount}} was completed. Reference: {{reference}}.",
	},
	{
		code:    "PAYMENT_FAILED",
		message: "F-Pay: Payment of {{amount}} could not be completed. Reference: {{reference}}. Contact your company for help.",
	},
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fpay-seed:", err)
		os.Exit(1)
	}
}

func run() error {
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	companyName := envOr("SEED_COMPANY_NAME", "Demo Sugar Company")
	registration := strings.TrimSpace(os.Getenv("SEED_COMPANY_REGISTRATION"))
	adminName := envOr("SEED_ADMIN_NAME", "Company Administrator")
	adminEmail := strings.ToLower(strings.TrimSpace(os.Getenv("SEED_ADMIN_EMAIL")))
	adminPassword := os.Getenv("SEED_ADMIN_PASSWORD")
	if adminEmail == "" {
		return fmt.Errorf("SEED_ADMIN_EMAIL is required")
	}
	if len(adminPassword) < 8 {
		return fmt.Errorf("SEED_ADMIN_PASSWORD is required and must be at least 8 characters")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := database.Connect(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var companyID string
	err = tx.QueryRow(ctx, `SELECT id FROM companies WHERE lower(name) = lower($1)`, companyName).Scan(&companyID)
	switch {
	case err != nil && isNoRows(err):
		if err := tx.QueryRow(ctx, `
			INSERT INTO companies (name, registration_number, status)
			VALUES ($1, NULLIF($2, ''), 'ACTIVE')
			RETURNING id`, companyName, registration).Scan(&companyID); err != nil {
			return fmt.Errorf("create company: %w", err)
		}
	case err != nil:
		return fmt.Errorf("find company: %w", err)
	}

	var userID string
	userCreated := false
	err = tx.QueryRow(ctx, `SELECT id FROM users WHERE lower(email) = lower($1)`, adminEmail).Scan(&userID)
	switch {
	case err != nil && isNoRows(err):
		if err := tx.QueryRow(ctx, `
			INSERT INTO users (full_name, email, password_hash, is_active)
			VALUES ($1, $2, $3, TRUE)
			RETURNING id`, adminName, adminEmail, string(hash)).Scan(&userID); err != nil {
			return fmt.Errorf("create admin user: %w", err)
		}
		userCreated = true
	case err != nil:
		return fmt.Errorf("find admin user: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO company_users (company_id, user_id, role, is_active)
		VALUES ($1, $2, 'COMPANY_ADMIN', TRUE)
		ON CONFLICT (company_id, user_id) DO NOTHING`, companyID, userID); err != nil {
		return fmt.Errorf("create membership: %w", err)
	}

	isPlatformAdmin := !strings.EqualFold(envOr("SEED_PLATFORM_ADMIN", "true"), "false")
	if isPlatformAdmin {
		if _, err := tx.Exec(ctx, `
			INSERT INTO platform_admins (user_id) VALUES ($1)
			ON CONFLICT (user_id) DO NOTHING`, userID); err != nil {
			return fmt.Errorf("grant platform admin: %w", err)
		}
	}

	createdTemplates := 0
	for _, t := range defaultTemplates {
		tag, err := tx.Exec(ctx, `
			INSERT INTO notification_templates (company_id, template_code, channel, message_template, is_active, version)
			VALUES ($1, $2, 'SMS', $3, TRUE, 1)
			ON CONFLICT (company_id, template_code, channel) DO NOTHING`, companyID, t.code, t.message)
		if err != nil {
			return fmt.Errorf("create template %s: %w", t.code, err)
		}
		createdTemplates += int(tag.RowsAffected())
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	fmt.Printf("company_id=%s\nuser_id=%s\nadmin_email=%s\nadmin_created=%t\nplatform_admin=%t\ntemplates_created=%d\n",
		companyID, userID, adminEmail, userCreated, isPlatformAdmin, createdTemplates)
	if !userCreated {
		fmt.Println("note: existing admin user kept unchanged (password not reset)")
	}
	return nil
}

func isNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
