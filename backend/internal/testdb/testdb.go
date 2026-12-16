// Package testdb opens isolated PostgreSQL schemas for integration tests.
package testdb

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/Thorium234/F-pay/backend/internal/database"
)

// TestPassword is the password used for seeded test users.
const TestPassword = "Test-Password-123!"

// Open creates a fresh schema in TEST_DATABASE_URL, applies all migrations and
// drops the schema when the test finishes.
func Open(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}
	ctx := context.Background()

	adminCfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	adminCfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	admin, err := pgxpool.NewWithConfig(ctx, adminCfg)
	if err != nil {
		t.Fatalf("connect admin pool: %v", err)
	}
	if err := admin.Ping(ctx); err != nil {
		admin.Close()
		t.Fatalf("ping database: %v", err)
	}

	schema := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.Exec(ctx, `CREATE SCHEMA `+pgx.Identifier{schema}.Sanitize()); err != nil {
		admin.Close()
		t.Fatalf("create test schema: %v", err)
	}

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		admin.Close()
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		admin.Close()
		t.Fatalf("connect test pool: %v", err)
	}
	if err := database.Migrate(ctx, pool); err != nil {
		pool.Close()
		_, _ = admin.Exec(ctx, `DROP SCHEMA IF EXISTS `+pgx.Identifier{schema}.Sanitize()+` CASCADE`)
		admin.Close()
		t.Fatalf("migrate test schema: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(context.Background(), `DROP SCHEMA IF EXISTS `+pgx.Identifier{schema}.Sanitize()+` CASCADE`)
		admin.Close()
	})
	return pool
}

// SeedCompany inserts an active company and returns its ID.
func SeedCompany(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO companies (name, status) VALUES ($1, 'ACTIVE') RETURNING id`, name).Scan(&id); err != nil {
		t.Fatalf("seed company: %v", err)
	}
	return id
}

// SeedUser inserts a user with the test password and a company membership.
func SeedUser(t *testing.T, pool *pgxpool.Pool, email, companyID, role string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(TestPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}
	ctx := context.Background()
	var id string
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (full_name, email, password_hash, is_active)
		VALUES ($1, $2, $3, TRUE) RETURNING id`, "Test User", email, string(hash)).Scan(&id); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if companyID != "" {
		if _, err := pool.Exec(ctx, `
			INSERT INTO company_users (company_id, user_id, role, is_active)
			VALUES ($1, $2, $3, TRUE)`, companyID, id, role); err != nil {
			t.Fatalf("seed membership: %v", err)
		}
	}
	return id
}
