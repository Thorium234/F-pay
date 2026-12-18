package farmers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/f-pay/backend/internal/audit"
	"github.com/f-pay/backend/internal/common"
	"github.com/f-pay/backend/internal/tenancy"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

type createFarmerRequest struct {
	// Global identity fields
	NationalID     string `json:"national_id"`
	FirstName      string `json:"first_name"`
	LastName       string `json:"last_name"`
	OtherNames     string `json:"other_names"`
	Phone          string `json:"phone"`
	SecondaryPhone string `json:"secondary_phone"`
	Email          string `json:"email"`
	County         string `json:"county"`
	SubCounty      string `json:"sub_county"`
	Ward           string `json:"ward"`
	Village        string `json:"village"`
	// Company relationship fields
	FarmerNumber        string `json:"farmer_number"`
	DefaultLocationID   string `json:"default_location_id"`
	PreferredPayment    string `json:"preferred_payment_method"`
	BankName            string `json:"bank_name"`
	BankBranch          string `json:"bank_branch"`
	BankAccountNumber   string `json:"bank_account_number"`
	BankAccountName     string `json:"bank_account_name"`
	MobileMoneyProvider string `json:"mobile_money_provider"`
	MobileMoneyNumber   string `json:"mobile_money_number"`
	Notes               string `json:"notes"`
}

func (s *Service) Create(c *gin.Context) {
	actor := common.MustActor(c)
	companyID, ok := tenancy.CompanyIDFromContext(c)
	if !ok {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Missing company context.", nil)
		return
	}
	var req createFarmerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Phone = strings.TrimSpace(req.Phone)
	req.FarmerNumber = strings.TrimSpace(req.FarmerNumber)
	req.NationalID = strings.TrimSpace(req.NationalID)
	if req.FirstName == "" || req.LastName == "" || req.Phone == "" || req.FarmerNumber == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "first_name, last_name, phone, and farmer_number are required.", map[string]string{
			"first_name": "required", "last_name": "required", "phone": "required", "farmer_number": "required",
		})
		return
	}
	if req.PreferredPayment == "" {
		req.PreferredPayment = "BANK"
	}
	req.PreferredPayment = strings.ToUpper(strings.TrimSpace(req.PreferredPayment))
	switch req.PreferredPayment {
	case "BANK", "MOBILE_MONEY", "CASH_PICKUP", "CHEQUE":
	default:
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid preferred_payment_method.", nil)
		return
	}

	var defaultLocationID *uuid.UUID
	if strings.TrimSpace(req.DefaultLocationID) != "" {
		id, err := uuid.Parse(req.DefaultLocationID)
		if err != nil {
			common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid default_location_id.", nil)
			return
		}
		defaultLocationID = &id
	}

	ctx := c.Request.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to start transaction.", nil)
		return
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Resolve or create global farmer identity.
	var globalFarmerID uuid.UUID
	if req.NationalID != "" {
		err = tx.QueryRow(ctx, `SELECT id FROM global_farmers WHERE national_id=$1`, req.NationalID).Scan(&globalFarmerID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to lookup farmer identity.", nil)
			return
		}
	}
	if globalFarmerID == uuid.Nil {
		err = tx.QueryRow(ctx, `
			INSERT INTO global_farmers (national_id, first_name, last_name, other_names, primary_phone, secondary_phone, email, county, sub_county, ward, village)
			VALUES (NULLIF($1,''),$2,$3,NULLIF($4,''),$5,NULLIF($6,''),NULLIF($7,''),NULLIF($8,''),NULLIF($9,''),NULLIF($10,''),NULLIF($11,''))
			RETURNING id
		`, req.NationalID, req.FirstName, req.LastName, req.OtherNames, req.Phone, req.SecondaryPhone, req.Email, req.County, req.SubCounty, req.Ward, req.Village).Scan(&globalFarmerID)
		if err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create farmer identity.", map[string]string{"db": safeDBErr(err)})
			return
		}
	}

	// Validate location belongs to company if provided.
	if defaultLocationID != nil {
		var okLoc bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM company_locations WHERE id=$1 AND company_id=$2)`, *defaultLocationID, companyID).Scan(&okLoc); err != nil || !okLoc {
			common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "default_location_id does not belong to this company.", nil)
			return
		}
	}

	var companyFarmerID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO company_farmers (
			company_id, global_farmer_id, farmer_number, default_location_id,
			bank_name, bank_branch, bank_account_number, bank_account_name,
			mobile_money_provider, mobile_money_number, preferred_payment_method, notes
		) VALUES ($1,$2,$3,$4,NULLIF($5,''),NULLIF($6,''),NULLIF($7,''),NULLIF($8,''),NULLIF($9,''),NULLIF($10,''),$11,NULLIF($12,''))
		RETURNING id
	`, companyID, globalFarmerID, req.FarmerNumber, defaultLocationID,
		req.BankName, req.BankBranch, req.BankAccountNumber, req.BankAccountName,
		req.MobileMoneyProvider, req.MobileMoneyNumber, req.PreferredPayment, req.Notes).Scan(&companyFarmerID)
	if err != nil {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Failed to create company farmer relationship.", map[string]string{"db": safeDBErr(err)})
		return
	}

	if err := tx.Commit(ctx); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to commit.", nil)
		return
	}

	data := map[string]interface{}{
		"id":                       companyFarmerID,
		"company_id":               companyID,
		"global_farmer_id":         globalFarmerID,
		"farmer_number":            req.FarmerNumber,
		"first_name":               req.FirstName,
		"last_name":                req.LastName,
		"phone":                    req.Phone,
		"status":                   "ACTIVE",
		"preferred_payment_method": req.PreferredPayment,
	}
	_ = audit.Record(ctx, s.pool, audit.Event{
		CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "farmer.created", EntityType: "company_farmer", EntityID: &companyFarmerID,
		IPAddress: c.ClientIP(), After: data,
	})
	common.OK(c, http.StatusCreated, "Farmer registered.", data)
}

func (s *Service) List(c *gin.Context) {
	companyID, ok := tenancy.CompanyIDFromContext(c)
	if !ok {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Missing company context.", nil)
		return
	}
	ctx := c.Request.Context()
	rows, err := s.pool.Query(ctx, `
		SELECT cf.id, cf.company_id, cf.global_farmer_id, cf.farmer_number, cf.status,
		       cf.preferred_payment_method, cf.kyc_status, cf.default_location_id,
		       COALESCE(cf.bank_name,''), COALESCE(cf.mobile_money_number,''),
		       gf.first_name, gf.last_name, COALESCE(gf.other_names,''), gf.primary_phone,
		       COALESCE(gf.national_id,''), COALESCE(gf.county,''), COALESCE(gf.village,''),
		       cf.created_at, cf.updated_at
		FROM company_farmers cf
		JOIN global_farmers gf ON gf.id = cf.global_farmer_id
		WHERE cf.company_id = $1
		ORDER BY cf.created_at DESC
		LIMIT 200
	`, companyID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list farmers.", nil)
		return
	}
	defer rows.Close()
	type item struct {
		ID                uuid.UUID  `json:"id"`
		CompanyID         uuid.UUID  `json:"company_id"`
		GlobalFarmerID    uuid.UUID  `json:"global_farmer_id"`
		FarmerNumber      string     `json:"farmer_number"`
		Status            string     `json:"status"`
		PreferredPayment  string     `json:"preferred_payment_method"`
		KYCStatus         string     `json:"kyc_status"`
		DefaultLocationID *uuid.UUID `json:"default_location_id,omitempty"`
		BankName          string     `json:"bank_name"`
		MobileMoneyNumber string     `json:"mobile_money_number"`
		FirstName         string     `json:"first_name"`
		LastName          string     `json:"last_name"`
		OtherNames        string     `json:"other_names"`
		Phone             string     `json:"phone"`
		NationalID        string     `json:"national_id"`
		County            string     `json:"county"`
		Village           string     `json:"village"`
		CreatedAt         time.Time  `json:"created_at"`
		UpdatedAt         time.Time  `json:"updated_at"`
	}
	out := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.ID, &it.CompanyID, &it.GlobalFarmerID, &it.FarmerNumber, &it.Status,
			&it.PreferredPayment, &it.KYCStatus, &it.DefaultLocationID, &it.BankName, &it.MobileMoneyNumber,
			&it.FirstName, &it.LastName, &it.OtherNames, &it.Phone, &it.NationalID, &it.County, &it.Village,
			&it.CreatedAt, &it.UpdatedAt); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read farmers.", nil)
			return
		}
		out = append(out, it)
	}
	common.OK(c, http.StatusOK, "ok", out)
}

func (s *Service) Get(c *gin.Context) {
	companyID, ok := tenancy.CompanyIDFromContext(c)
	if !ok {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Missing company context.", nil)
		return
	}
	farmerID, err := uuid.Parse(c.Param("farmerId"))
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid farmer id.", nil)
		return
	}
	ctx := c.Request.Context()
	var it struct {
		ID                  uuid.UUID  `json:"id"`
		CompanyID           uuid.UUID  `json:"company_id"`
		GlobalFarmerID      uuid.UUID  `json:"global_farmer_id"`
		FarmerNumber        string     `json:"farmer_number"`
		Status              string     `json:"status"`
		PreferredPayment    string     `json:"preferred_payment_method"`
		KYCStatus           string     `json:"kyc_status"`
		DefaultLocationID   *uuid.UUID `json:"default_location_id,omitempty"`
		BankName            string     `json:"bank_name"`
		BankBranch          string     `json:"bank_branch"`
		BankAccountNumber   string     `json:"bank_account_number"`
		BankAccountName     string     `json:"bank_account_name"`
		MobileMoneyProvider string     `json:"mobile_money_provider"`
		MobileMoneyNumber   string     `json:"mobile_money_number"`
		FirstName           string     `json:"first_name"`
		LastName            string     `json:"last_name"`
		OtherNames          string     `json:"other_names"`
		Phone               string     `json:"phone"`
		NationalID          string     `json:"national_id"`
		County              string     `json:"county"`
		Village             string     `json:"village"`
		CreatedAt           time.Time  `json:"created_at"`
		UpdatedAt           time.Time  `json:"updated_at"`
	}
	err = s.pool.QueryRow(ctx, `
		SELECT cf.id, cf.company_id, cf.global_farmer_id, cf.farmer_number, cf.status,
		       cf.preferred_payment_method, cf.kyc_status, cf.default_location_id,
		       COALESCE(cf.bank_name,''), COALESCE(cf.bank_branch,''), COALESCE(cf.bank_account_number,''), COALESCE(cf.bank_account_name,''),
		       COALESCE(cf.mobile_money_provider,''), COALESCE(cf.mobile_money_number,''),
		       gf.first_name, gf.last_name, COALESCE(gf.other_names,''), gf.primary_phone,
		       COALESCE(gf.national_id,''), COALESCE(gf.county,''), COALESCE(gf.village,''),
		       cf.created_at, cf.updated_at
		FROM company_farmers cf
		JOIN global_farmers gf ON gf.id = cf.global_farmer_id
		WHERE cf.id = $1 AND cf.company_id = $2
	`, farmerID, companyID).Scan(&it.ID, &it.CompanyID, &it.GlobalFarmerID, &it.FarmerNumber, &it.Status,
		&it.PreferredPayment, &it.KYCStatus, &it.DefaultLocationID,
		&it.BankName, &it.BankBranch, &it.BankAccountNumber, &it.BankAccountName,
		&it.MobileMoneyProvider, &it.MobileMoneyNumber,
		&it.FirstName, &it.LastName, &it.OtherNames, &it.Phone, &it.NationalID, &it.County, &it.Village,
		&it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Important: do not leak existence across tenants.
			common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Farmer not found.", nil)
			return
		}
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load farmer.", nil)
		return
	}
	common.OK(c, http.StatusOK, "ok", it)
}

// safeDBErr returns a trimmed DB error string safe for dev diagnostics (no secrets).
func safeDBErr(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if len(msg) > 200 {
		msg = msg[:200] + "..."
	}
	return msg
}
