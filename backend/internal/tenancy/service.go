package tenancy

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/f-pay/backend/internal/audit"
	"github.com/f-pay/backend/internal/common"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

type createCompanyRequest struct {
	Name               string `json:"name"`
	RegistrationNumber string `json:"registration_number"`
	TaxPIN             string `json:"tax_pin"`
	Email              string `json:"email"`
	Phone              string `json:"phone"`
	Address            string `json:"address"`
	CountryCode        string `json:"country_code"`
}

func (s *Service) CreateCompany(c *gin.Context) {
	actor := common.MustActor(c)
	var req createCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Company name is required.", map[string]string{"name": "required"})
		return
	}
	if req.CountryCode == "" {
		req.CountryCode = "KE"
	}
	req.CountryCode = strings.ToUpper(strings.TrimSpace(req.CountryCode))

	ctx := c.Request.Context()
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		INSERT INTO companies (name, registration_number, tax_pin, email, phone, address, country_code, status)
		VALUES ($1,NULLIF($2,''),NULLIF($3,''),NULLIF($4,''),NULLIF($5,''),NULLIF($6,''),$7,'ACTIVE')
		RETURNING id
	`, req.Name, req.RegistrationNumber, req.TaxPIN, req.Email, req.Phone, req.Address, req.CountryCode).Scan(&id)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create company.", nil)
		return
	}
	// New tenants start with the seeded crop catalog enabled. Companies can still
	// adjust enabled crops later without changing global reference data.
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO company_sectors (company_id, sector_id)
		SELECT $1, id FROM agricultural_sectors WHERE is_active=true
		ON CONFLICT (company_id, sector_id) DO NOTHING
	`, id)
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO company_crops (company_id, crop_id)
		SELECT $1, id FROM crops WHERE is_active=true
		ON CONFLICT (company_id, crop_id) DO NOTHING
	`, id)
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO company_locations (company_id, name, location_code, location_type)
		VALUES ($1, 'Main collection centre', 'MAIN', 'COLLECTION_CENTRE')
		ON CONFLICT (company_id, location_code) DO NOTHING
	`, id)
	company := map[string]interface{}{
		"id": id, "name": req.Name, "registration_number": req.RegistrationNumber,
		"email": req.Email, "phone": req.Phone, "address": req.Address,
		"country_code": req.CountryCode, "status": "ACTIVE",
	}
	_ = audit.Record(ctx, s.pool, audit.Event{
		CompanyID: &id, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "company.created", EntityType: "company", EntityID: &id,
		IPAddress: c.ClientIP(), After: company,
	})
	common.OK(c, http.StatusCreated, "Company created.", company)
}

func (s *Service) ListCompanies(c *gin.Context) {
	ctx := c.Request.Context()
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, COALESCE(registration_number,''), COALESCE(email,''), COALESCE(phone,''),
		       COALESCE(address,''), country_code, default_currency, status, created_at, updated_at
		FROM companies ORDER BY created_at DESC LIMIT 200
	`)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list companies.", nil)
		return
	}
	defer rows.Close()
	type company struct {
		ID                 uuid.UUID `json:"id"`
		Name               string    `json:"name"`
		RegistrationNumber string    `json:"registration_number"`
		Email              string    `json:"email"`
		Phone              string    `json:"phone"`
		Address            string    `json:"address"`
		CountryCode        string    `json:"country_code"`
		DefaultCurrency    string    `json:"default_currency"`
		Status             string    `json:"status"`
		CreatedAt          time.Time `json:"created_at"`
		UpdatedAt          time.Time `json:"updated_at"`
	}
	out := []company{}
	for rows.Next() {
		var co company
		if err := rows.Scan(&co.ID, &co.Name, &co.RegistrationNumber, &co.Email, &co.Phone, &co.Address, &co.CountryCode, &co.DefaultCurrency, &co.Status, &co.CreatedAt, &co.UpdatedAt); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read companies.", nil)
			return
		}
		out = append(out, co)
	}
	common.OK(c, http.StatusOK, "ok", out)
}

func (s *Service) GetCompany(c *gin.Context) {
	actor := common.MustActor(c)
	companyID, err := uuid.Parse(c.Param("companyId"))
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid company id.", nil)
		return
	}
	// Tenant enforcement: platform admin allowed; company user only for own company.
	if actor.Role != "PLATFORM_ADMIN" {
		if actor.CompanyID == nil || *actor.CompanyID != companyID {
			common.Fail(c, http.StatusForbidden, "FORBIDDEN", "You do not have access to this company.", nil)
			return
		}
	}
	ctx := c.Request.Context()
	var co struct {
		ID                 uuid.UUID `json:"id"`
		Name               string    `json:"name"`
		RegistrationNumber string    `json:"registration_number"`
		Email              string    `json:"email"`
		Phone              string    `json:"phone"`
		Address            string    `json:"address"`
		CountryCode        string    `json:"country_code"`
		DefaultCurrency    string    `json:"default_currency"`
		Status             string    `json:"status"`
		CreatedAt          time.Time `json:"created_at"`
		UpdatedAt          time.Time `json:"updated_at"`
	}
	err = s.pool.QueryRow(ctx, `
		SELECT id, name, COALESCE(registration_number,''), COALESCE(email,''), COALESCE(phone,''),
		       COALESCE(address,''), country_code, default_currency, status, created_at, updated_at
		FROM companies WHERE id=$1
	`, companyID).Scan(&co.ID, &co.Name, &co.RegistrationNumber, &co.Email, &co.Phone, &co.Address, &co.CountryCode, &co.DefaultCurrency, &co.Status, &co.CreatedAt, &co.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Company not found.", nil)
			return
		}
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load company.", nil)
		return
	}
	common.OK(c, http.StatusOK, "ok", co)
}

// RequireCompanyAccess is middleware that ensures the authenticated actor is allowed
// to operate on :companyId. It also stores the resolved company ID in context.
func RequireCompanyAccess() gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, err := common.GetActor(c)
		if err != nil || actor.UserID == uuid.Nil {
			common.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.", nil)
			c.Abort()
			return
		}
		companyID, err := uuid.Parse(c.Param("companyId"))
		if err != nil {
			common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid company id.", nil)
			c.Abort()
			return
		}
		if actor.Role == "PLATFORM_ADMIN" {
			c.Set("company_id", companyID)
			c.Next()
			return
		}
		if actor.CompanyID == nil || *actor.CompanyID != companyID {
			common.Fail(c, http.StatusForbidden, "FORBIDDEN", "You do not have access to this company.", nil)
			c.Abort()
			return
		}
		c.Set("company_id", companyID)
		c.Next()
	}
}

func CompanyIDFromContext(c *gin.Context) (uuid.UUID, bool) {
	v, ok := c.Get("company_id")
	if !ok {
		return uuid.UUID{}, false
	}
	id, ok := v.(uuid.UUID)
	return id, ok
}
