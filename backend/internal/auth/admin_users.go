package auth

import (
	"net/http"
	"strings"
	"time"

	"github.com/f-pay/backend/internal/audit"
	"github.com/f-pay/backend/internal/common"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type createCompanyUserRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Role     string `json:"role"`
	// Platform admins explicitly choose the tenant. Never trust this from a company user.
	CompanyID string `json:"company_id"`
}

var allowedCompanyRoles = map[string]struct{}{
	"COMPANY_ADMIN":               {},
	"FINANCE_MANAGER":             {},
	"FINANCE_APPROVER":            {},
	"FARMER_REGISTRATION_OFFICER": {},
	"DELIVERY_OFFICER":            {},
	"AUDITOR":                     {},
}

// CreateCompanyUser is a platform-admin-only endpoint.
func (s *Service) CreateCompanyUser(c *gin.Context) {
	actor := common.MustActor(c)
	var req createCompanyUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Password = strings.TrimSpace(req.Password)
	req.Role = strings.ToUpper(strings.TrimSpace(req.Role))
	if req.FullName == "" || req.Email == "" || req.Password == "" || req.Role == "" || req.CompanyID == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "full_name, email, password, role and company_id are required.", nil)
		return
	}
	if _, ok := allowedCompanyRoles[req.Role]; !ok {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid company role.", map[string]string{"role": "unsupported"})
		return
	}
	companyID, err := uuid.Parse(req.CompanyID)
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid company_id.", nil)
		return
	}
	ctx := c.Request.Context()
	var companyStatus string
	if err := s.pool.QueryRow(ctx, `SELECT status FROM companies WHERE id=$1`, companyID).Scan(&companyStatus); err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Company does not exist.", nil)
		return
	}
	hash, err := HashPassword(req.Password)
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to start transaction.", nil)
		return
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var userID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO users (full_name, email, phone, password_hash, status)
		VALUES ($1,$2,NULLIF($3,''),$4,'ACTIVE')
		ON CONFLICT (email) DO UPDATE SET full_name=EXCLUDED.full_name, updated_at=NOW()
		RETURNING id
	`, req.FullName, req.Email, req.Phone, hash).Scan(&userID)
	if err != nil {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Failed to create user.", nil)
		return
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO company_users (company_id, user_id, role, is_active)
		VALUES ($1,$2,$3,true)
		ON CONFLICT (company_id, user_id) DO UPDATE SET role=EXCLUDED.role, is_active=true, updated_at=NOW()
	`, companyID, userID, req.Role)
	if err != nil {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Failed to assign company membership.", nil)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to commit.", nil)
		return
	}
	data := map[string]interface{}{
		"id": userID, "full_name": req.FullName, "email": req.Email,
		"company_id": companyID, "role": req.Role,
	}
	_ = audit.Record(ctx, s.pool, audit.Event{
		CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "company_user.created", EntityType: "user", EntityID: &userID,
		IPAddress: c.ClientIP(), After: data,
	})
	common.OK(c, http.StatusCreated, "Company user created.", data)
}

func (s *Service) ListCompanyUsers(c *gin.Context) {
	companyID, err := uuid.Parse(c.Param("companyId"))
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid company id.", nil)
		return
	}
	ctx := c.Request.Context()
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.full_name, COALESCE(u.email,''), cu.role, cu.is_active, cu.created_at
		FROM company_users cu
		JOIN users u ON u.id = cu.user_id
		WHERE cu.company_id=$1
		ORDER BY cu.created_at DESC
		LIMIT 200
	`, companyID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list users.", nil)
		return
	}
	defer rows.Close()
	type row struct {
		ID        uuid.UUID `json:"id"`
		FullName  string    `json:"full_name"`
		Email     string    `json:"email"`
		Role      string    `json:"role"`
		IsActive  bool      `json:"is_active"`
		CreatedAt time.Time `json:"created_at"`
	}
	out := []row{}
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.ID, &r.FullName, &r.Email, &r.Role, &r.IsActive, &r.CreatedAt); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read users.", nil)
			return
		}
		out = append(out, r)
	}
	common.OK(c, http.StatusOK, "ok", out)
}
