package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/f-pay/backend/internal/audit"
	"github.com/f-pay/backend/internal/common"
	"github.com/f-pay/backend/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	pool *pgxpool.Pool
	cfg  config.Config
}

func NewService(pool *pgxpool.Pool, cfg config.Config) *Service {
	return &Service{pool: pool, cfg: cfg}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	// Optional: when a user belongs to multiple companies, client selects one.
	CompanyID string `json:"company_id"`
}

type userRow struct {
	ID              uuid.UUID
	FullName        string
	Email           string
	PasswordHash    string
	Status          string
	IsPlatformAdmin bool
}

func (s *Service) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" || req.Password == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Email and password are required.", nil)
		return
	}
	ctx := c.Request.Context()
	var u userRow
	err := s.pool.QueryRow(ctx, `SELECT id, full_name, COALESCE(email,''), password_hash, status, is_platform_admin FROM users WHERE lower(email)=$1`, req.Email).
		Scan(&u.ID, &u.FullName, &u.Email, &u.PasswordHash, &u.Status, &u.IsPlatformAdmin)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			common.Fail(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password.", nil)
			return
		}
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to authenticate.", nil)
		return
	}
	if u.Status != "ACTIVE" {
		common.Fail(c, http.StatusForbidden, "ACCOUNT_INACTIVE", "Account is not active.", nil)
		return
	}
	if err := CheckPassword(u.PasswordHash, req.Password); err != nil {
		common.Fail(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password.", nil)
		return
	}

	// Determine role / company scope.
	role := "COMPANY_USER"
	var tokenCompanyID *uuid.UUID
	var memberships []map[string]interface{}
	if u.IsPlatformAdmin {
		role = "PLATFORM_ADMIN"
	} else {
		rows, err := s.pool.Query(ctx, `
			SELECT cu.company_id, cu.role, c.name, c.status
			FROM company_users cu
			JOIN companies c ON c.id = cu.company_id
			WHERE cu.user_id=$1 AND cu.is_active=true
			ORDER BY c.name
		`, u.ID)
		if err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load memberships.", nil)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var cid uuid.UUID
			var mrole, cname, cstatus string
			if err := rows.Scan(&cid, &mrole, &cname, &cstatus); err != nil {
				common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load memberships.", nil)
				return
			}
			memberships = append(memberships, map[string]interface{}{
				"company_id": cid, "company_name": cname, "company_status": cstatus, "role": mrole,
			})
		}
		if len(memberships) == 0 {
			common.Fail(c, http.StatusForbidden, "NO_COMPANY_MEMBERSHIP", "No active company membership found for this user.", nil)
			return
		}
		// Resolve company scope.
		if req.CompanyID != "" {
			requested, err := uuid.Parse(req.CompanyID)
			if err != nil {
				common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid company_id.", nil)
				return
			}
			found := false
			for _, m := range memberships {
				if m["company_id"].(uuid.UUID) == requested {
					if m["company_status"].(string) != "ACTIVE" {
						common.Fail(c, http.StatusForbidden, "COMPANY_INACTIVE", "Company is not active.", nil)
						return
					}
					tokenCompanyID = &requested
					role = m["role"].(string)
					found = true
					break
				}
			}
			if !found {
				common.Fail(c, http.StatusForbidden, "FORBIDDEN", "You do not have access to the requested company.", nil)
				return
			}
		} else if len(memberships) == 1 {
			cid := memberships[0]["company_id"].(uuid.UUID)
			if memberships[0]["company_status"].(string) != "ACTIVE" {
				common.Fail(c, http.StatusForbidden, "COMPANY_INACTIVE", "Company is not active.", nil)
				return
			}
			tokenCompanyID = &cid
			role = memberships[0]["role"].(string)
		} else {
			// Multiple memberships: require selection.
			common.Fail(c, http.StatusBadRequest, "COMPANY_SELECTION_REQUIRED", "Select a company to continue.", map[string]interface{}{"memberships": memberships})
			return
		}
	}

	token, exp, err := IssueToken(s.cfg.JWTSecret, s.cfg.JWTTTL, u.ID, u.Email, role, tokenCompanyID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to issue token.", nil)
		return
	}
	_, _ = s.pool.Exec(ctx, `UPDATE users SET last_login_at=NOW(), updated_at=NOW() WHERE id=$1`, u.ID)
	_ = audit.Record(ctx, s.pool, audit.Event{
		CompanyID:  tokenCompanyID,
		ActorID:    &u.ID,
		ActorRole:  role,
		Action:     "auth.login",
		EntityType: "user",
		EntityID:   &u.ID,
		IPAddress:  c.ClientIP(),
		Metadata:   map[string]interface{}{"email": u.Email},
	})

	common.OK(c, http.StatusOK, "Login successful.", map[string]interface{}{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_at":   exp.Format(time.RFC3339),
		"user": map[string]interface{}{
			"id": u.ID, "full_name": u.FullName, "email": u.Email,
			"is_platform_admin": u.IsPlatformAdmin,
			"role":              role,
			"company_id":        tokenCompanyID,
		},
		"memberships": memberships,
	})
}

func (s *Service) Me(c *gin.Context) {
	actor := common.MustActor(c)
	ctx := c.Request.Context()
	var fullName, email string
	var isPlatformAdmin bool
	err := s.pool.QueryRow(ctx, `SELECT full_name, COALESCE(email,''), is_platform_admin FROM users WHERE id=$1`, actor.UserID).Scan(&fullName, &email, &isPlatformAdmin)
	if err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "User not found.", nil)
		return
	}
	resp := map[string]interface{}{
		"id": actor.UserID, "full_name": fullName, "email": email,
		"is_platform_admin": isPlatformAdmin, "role": actor.Role, "company_id": actor.CompanyID,
	}
	// include company name if scoped
	if actor.CompanyID != nil {
		var cname, cstatus string
		if err := s.pool.QueryRow(ctx, `SELECT name, status FROM companies WHERE id=$1`, *actor.CompanyID).Scan(&cname, &cstatus); err == nil {
			resp["company_name"] = cname
			resp["company_status"] = cstatus
		}
	}
	common.OK(c, http.StatusOK, "ok", resp)
}

// BootstrapAdmin ensures there is at least one platform admin user.
// It is safe to call on every startup.
func (s *Service) BootstrapAdmin(ctx context.Context) error {
	var count int
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE is_platform_admin=true`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	hash, err := HashPassword(s.cfg.BootstrapAdminPass)
	if err != nil {
		return err
	}
	email := strings.ToLower(strings.TrimSpace(s.cfg.BootstrapAdminEmail))
	_, err = s.pool.Exec(ctx, `
		INSERT INTO users (full_name, email, password_hash, status, is_platform_admin, email_verified_at)
		VALUES ($1,$2,$3,'ACTIVE',true,NOW())
		ON CONFLICT (email) DO NOTHING
	`, s.cfg.BootstrapAdminName, email, hash)
	return err
}
