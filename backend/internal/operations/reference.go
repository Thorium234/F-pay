package operations

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/f-pay/backend/internal/access"
	"github.com/f-pay/backend/internal/audit"
	"github.com/f-pay/backend/internal/common"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type cropRow struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Unit         string    `json:"unit_of_measure"`
	SectorName   string    `json:"sector_name"`
	IsActive     bool      `json:"is_active"`
	EnabledForCo bool      `json:"enabled_for_company,omitempty"`
}

func (s *Service) ListCrops(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	rows, err := s.pool.Query(ctx, `
		SELECT cr.id, cr.name, cr.unit_of_measure, se.name, cr.is_active,
		       EXISTS(SELECT 1 FROM company_crops cc WHERE cc.company_id=$1 AND cc.crop_id=cr.id AND cc.is_active)
		FROM crops cr JOIN agricultural_sectors se ON se.id=cr.sector_id
		ORDER BY se.name, cr.name
	`, companyID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list crops.", nil)
		return
	}
	defer rows.Close()
	out := []cropRow{}
	for rows.Next() {
		var r cropRow
		if err := rows.Scan(&r.ID, &r.Name, &r.Unit, &r.SectorName, &r.IsActive, &r.EnabledForCo); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read crops.", nil)
			return
		}
		out = append(out, r)
	}
	common.OK(c, http.StatusOK, "ok", out)
}

func (s *Service) EnableCrop(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "COMPANY_ADMIN", "FINANCE_MANAGER") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	var req struct {
		CropID string `json:"crop_id"`
	}
	if c.ShouldBindJSON(&req) != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	cropID, ok := parseUUID(c, req.CropID, "crop_id")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var active bool
	if err := s.pool.QueryRow(ctx, `SELECT is_active FROM crops WHERE id=$1`, cropID).Scan(&active); err != nil || !active {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Crop does not exist or is inactive.", nil)
		return
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO company_crops (company_id, crop_id, is_active)
		VALUES ($1,$2,true)
		ON CONFLICT (company_id, crop_id) DO UPDATE SET is_active=true
	`, companyID, cropID); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to enable crop.", nil)
		return
	}
	_ = audit.Record(ctx, s.pool, audit.Event{
		CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "crop.enabled", EntityType: "crop", EntityID: &cropID, IPAddress: c.ClientIP(),
	})
	common.OK(c, http.StatusOK, "Crop enabled for company.", map[string]interface{}{"company_id": companyID, "crop_id": cropID})
}

type createRatePlanRequest struct {
	CropID      string `json:"crop_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Currency    string `json:"currency"`
}

func (s *Service) CreateRatePlan(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "COMPANY_ADMIN", "FINANCE_MANAGER") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	var req createRatePlanRequest
	if c.ShouldBindJSON(&req) != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	cropID, ok := parseUUID(c, req.CropID, "crop_id")
	if !ok {
		return
	}
	if req.Name == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "name is required.", nil)
		return
	}
	if req.Currency == "" {
		req.Currency = "KES"
	}
	req.Currency = strings.ToUpper(strings.TrimSpace(req.Currency))
	ctx := c.Request.Context()
	var enabled bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM company_crops WHERE company_id=$1 AND crop_id=$2 AND is_active=true)`, companyID, cropID).Scan(&enabled); err != nil || !enabled {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Crop is not enabled for this company.", nil)
		return
	}
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		INSERT INTO payment_rate_plans (company_id, crop_id, name, description, currency, status, created_by)
		VALUES ($1,$2,$3,NULLIF($4,''),$5,'DRAFT',$6)
		RETURNING id
	`, companyID, cropID, req.Name, req.Description, req.Currency, actor.UserID).Scan(&id)
	if err != nil {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Failed to create rate plan.", map[string]string{"db": dbErr(err)})
		return
	}
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "rate_plan.created", EntityType: "payment_rate_plan", EntityID: &id, IPAddress: c.ClientIP(), After: req})
	common.OK(c, http.StatusCreated, "Rate plan created.", map[string]interface{}{"id": id, "company_id": companyID, "crop_id": cropID, "name": req.Name, "status": "DRAFT"})
}

func (s *Service) ListRatePlans(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	rows, err := s.pool.Query(ctx, `
		SELECT rp.id, rp.crop_id, cr.name, rp.name, rp.currency, rp.status, rp.created_at, rp.updated_at
		FROM payment_rate_plans rp JOIN crops cr ON cr.id=rp.crop_id
		WHERE rp.company_id=$1 ORDER BY rp.created_at DESC LIMIT 200
	`, companyID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list rate plans.", nil)
		return
	}
	defer rows.Close()
	type row struct {
		ID        uuid.UUID `json:"id"`
		CropID    uuid.UUID `json:"crop_id"`
		CropName  string    `json:"crop_name"`
		Name      string    `json:"name"`
		Currency  string    `json:"currency"`
		Status    string    `json:"status"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
	}
	out := []row{}
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.ID, &r.CropID, &r.CropName, &r.Name, &r.Currency, &r.Status, &r.CreatedAt, &r.UpdatedAt); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read rate plans.", nil)
			return
		}
		out = append(out, r)
	}
	common.OK(c, http.StatusOK, "ok", out)
}

func (s *Service) GetRatePlan(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	planID, ok := parseUUID(c, c.Param("planId"), "planId")
	if !ok {
		return
	}
	var out struct {
		ID          uuid.UUID `json:"id"`
		CompanyID   uuid.UUID `json:"company_id"`
		CropID      uuid.UUID `json:"crop_id"`
		CropName    string    `json:"crop_name"`
		Name        string    `json:"name"`
		Description string    `json:"description"`
		Currency    string    `json:"currency"`
		Status      string    `json:"status"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
	}
	err := s.pool.QueryRow(c.Request.Context(), `
		SELECT rp.id, rp.company_id, rp.crop_id, cr.name, rp.name,
		       COALESCE(rp.description,''), rp.currency, rp.status, rp.created_at, rp.updated_at
		FROM payment_rate_plans rp JOIN crops cr ON cr.id=rp.crop_id
		WHERE rp.company_id=$1 AND rp.id=$2
	`, companyID, planID).Scan(&out.ID, &out.CompanyID, &out.CropID, &out.CropName, &out.Name,
		&out.Description, &out.Currency, &out.Status, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Rate plan not found.", nil)
			return
		}
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load rate plan.", nil)
		return
	}
	common.OK(c, http.StatusOK, "ok", out)
}

func (s *Service) UpdateRatePlan(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "COMPANY_ADMIN", "FINANCE_MANAGER") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	planID, ok := parseUUID(c, c.Param("planId"), "planId")
	if !ok {
		return
	}
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if c.ShouldBindJSON(&req) != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	var status string
	if err := s.pool.QueryRow(c.Request.Context(), `SELECT status FROM payment_rate_plans WHERE id=$1 AND company_id=$2`, planID, companyID).Scan(&status); err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Rate plan not found.", nil)
		return
	}
	if status != "DRAFT" {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Only draft rate plans can be edited.", nil)
		return
	}
	if req.Name == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "name is required.", nil)
		return
	}
	tag, err := s.pool.Exec(c.Request.Context(), `
		UPDATE payment_rate_plans SET name=$3, description=NULLIF($4,''), updated_at=NOW()
		WHERE id=$1 AND company_id=$2 AND status='DRAFT'
	`, planID, companyID, req.Name, req.Description)
	if err != nil || tag.RowsAffected() == 0 {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Failed to update rate plan.", map[string]string{"db": dbErr(err)})
		return
	}
	_ = audit.Record(c.Request.Context(), s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "rate_plan.updated", EntityType: "payment_rate_plan", EntityID: &planID, IPAddress: c.ClientIP(), After: req})
	common.OK(c, http.StatusOK, "Rate plan updated.", map[string]interface{}{"id": planID})
}

type createRateVersionRequest struct {
	RatePerUnitMinor int64  `json:"rate_per_unit_minor"`
	UnitOfMeasure    string `json:"unit_of_measure"`
	EffectiveFrom    string `json:"effective_from"`
	EffectiveTo      string `json:"effective_to"`
}

func (s *Service) CreateRateVersion(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "COMPANY_ADMIN", "FINANCE_MANAGER") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	planID, ok := parseUUID(c, c.Param("planId"), "planId")
	if !ok {
		return
	}
	var req createRateVersionRequest
	if c.ShouldBindJSON(&req) != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	req.UnitOfMeasure = strings.ToUpper(strings.TrimSpace(req.UnitOfMeasure))
	if req.RatePerUnitMinor <= 0 || req.UnitOfMeasure == "" || req.EffectiveFrom == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "rate_per_unit_minor, unit_of_measure and effective_from are required.", nil)
		return
	}
	ctx := c.Request.Context()
	var planStatus string
	if err := s.pool.QueryRow(ctx, `SELECT status FROM payment_rate_plans WHERE id=$1 AND company_id=$2`, planID, companyID).Scan(&planStatus); err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Rate plan not found.", nil)
		return
	}
	if planStatus == "DISABLED" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Rate plan is disabled.", nil)
		return
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to start transaction.", nil)
		return
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var nextVersion int
	if err := tx.QueryRow(ctx, `SELECT COALESCE(MAX(version_number),0)+1 FROM payment_rate_versions WHERE rate_plan_id=$1`, planID).Scan(&nextVersion); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to determine version number.", nil)
		return
	}
	var id uuid.UUID
	var effectiveTo interface{}
	if strings.TrimSpace(req.EffectiveTo) != "" {
		effectiveTo = req.EffectiveTo
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO payment_rate_versions (company_id, rate_plan_id, version_number, rate_per_unit_minor, unit_of_measure, effective_from, effective_to, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,'DRAFT')
		RETURNING id
	`, companyID, planID, nextVersion, req.RatePerUnitMinor, req.UnitOfMeasure, req.EffectiveFrom, effectiveTo).Scan(&id)
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid effective dates.", map[string]string{"db": dbErr(err)})
		return
	}
	if err := tx.Commit(ctx); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to commit.", nil)
		return
	}
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "rate_version.created", EntityType: "payment_rate_version", EntityID: &id, IPAddress: c.ClientIP(), After: req})
	common.OK(c, http.StatusCreated, "Rate version created.", map[string]interface{}{"id": id, "rate_plan_id": planID, "version_number": nextVersion, "status": "DRAFT"})
}

func (s *Service) ListRateVersions(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	planID, ok := parseUUID(c, c.Param("planId"), "planId")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	rows, err := s.pool.Query(ctx, `
		SELECT id, version_number, rate_per_unit_minor, unit_of_measure, effective_from,
		       COALESCE(effective_to::text,''), status, approved_at, created_at
		FROM payment_rate_versions
		WHERE company_id=$1 AND rate_plan_id=$2 ORDER BY version_number DESC
	`, companyID, planID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list rate versions.", nil)
		return
	}
	defer rows.Close()
	out := []map[string]interface{}{}
	for rows.Next() {
		var id uuid.UUID
		var version int
		var rate int64
		var unit, from, to, status string
		var approvedAt *time.Time
		var created time.Time
		if err := rows.Scan(&id, &version, &rate, &unit, &from, &to, &status, &approvedAt, &created); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read rate versions.", nil)
			return
		}
		out = append(out, map[string]interface{}{"id": id, "version_number": version, "rate_per_unit_minor": rate,
			"unit_of_measure": unit, "effective_from": from, "effective_to": to, "status": status,
			"approved_at": approvedAt, "created_at": created})
	}
	common.OK(c, http.StatusOK, "ok", out)
}

func (s *Service) ApproveRateVersion(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "FINANCE_APPROVER", "COMPANY_ADMIN") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	versionID, ok := parseUUID(c, c.Param("versionId"), "versionId")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var planID uuid.UUID
	var from time.Time
	var to *time.Time
	var status string
	if err := s.pool.QueryRow(ctx, `SELECT rate_plan_id, effective_from, effective_to, status FROM payment_rate_versions WHERE id=$1 AND company_id=$2`, versionID, companyID).
		Scan(&planID, &from, &to, &status); err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Rate version not found.", nil)
		return
	}
	if status != "DRAFT" {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Only draft rate versions can be approved.", nil)
		return
	}
	var overlap bool
	if to == nil {
		overlap = false
		_ = s.pool.QueryRow(ctx, `
			SELECT EXISTS(SELECT 1 FROM payment_rate_versions
			  WHERE rate_plan_id=$1 AND status='APPROVED' AND id<>$2 AND effective_from <= $4
			    AND (effective_to IS NULL OR effective_to >= $3))
		`, planID, versionID, from, from).Scan(&overlap)
	} else {
		_ = s.pool.QueryRow(ctx, `
			SELECT EXISTS(SELECT 1 FROM payment_rate_versions
			  WHERE rate_plan_id=$1 AND status='APPROVED' AND id<>$2
			    AND effective_from <= $4 AND (effective_to IS NULL OR effective_to >= $3))
		`, planID, versionID, from, *to).Scan(&overlap)
	}
	if overlap {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Approved rate version overlaps an existing approved version.", nil)
		return
	}
	if _, err := s.pool.Exec(ctx, `
		UPDATE payment_rate_versions SET status='APPROVED', approved_by=$3, approved_at=NOW()
		WHERE id=$1 AND company_id=$2 AND status='DRAFT'
	`, versionID, companyID, actor.UserID); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to approve rate version.", nil)
		return
	}
	_, _ = s.pool.Exec(ctx, `UPDATE payment_rate_plans SET status='ACTIVE', updated_at=NOW() WHERE id=$1 AND company_id=$2 AND status='DRAFT'`, planID, companyID)
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "rate_version.approved", EntityType: "payment_rate_version", EntityID: &versionID, IPAddress: c.ClientIP()})
	common.OK(c, http.StatusOK, "Rate version approved.", map[string]interface{}{"id": versionID, "status": "APPROVED"})
}

type createDeductionTypeRequest struct {
	Name              string `json:"name"`
	Code              string `json:"deduction_code"`
	CalculationMethod string `json:"calculation_method"`
	Description       string `json:"description"`
}

func (s *Service) CreateDeductionType(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "COMPANY_ADMIN", "FINANCE_MANAGER") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	var req createDeductionTypeRequest
	if c.ShouldBindJSON(&req) != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	req.CalculationMethod = strings.ToUpper(strings.TrimSpace(req.CalculationMethod))
	if req.Name == "" || req.Code == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "name and deduction_code are required.", nil)
		return
	}
	if req.CalculationMethod == "" {
		req.CalculationMethod = "MANUAL"
	}
	var id uuid.UUID
	err := s.pool.QueryRow(c.Request.Context(), `
		INSERT INTO deduction_types (company_id, name, deduction_code, calculation_method, description)
		VALUES ($1,$2,$3,$4,NULLIF($5,'')) RETURNING id
	`, companyID, req.Name, req.Code, req.CalculationMethod, req.Description).Scan(&id)
	if err != nil {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Failed to create deduction type.", map[string]string{"db": dbErr(err)})
		return
	}
	_ = audit.Record(c.Request.Context(), s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "deduction_type.created", EntityType: "deduction_type", EntityID: &id, IPAddress: c.ClientIP(), After: req})
	common.OK(c, http.StatusCreated, "Deduction type created.", map[string]interface{}{"id": id, "company_id": companyID, "name": req.Name, "deduction_code": req.Code})
}

func (s *Service) ListDeductionTypes(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	rows, err := s.pool.Query(c.Request.Context(), `
		SELECT id, name, deduction_code, calculation_method, is_active
		FROM deduction_types WHERE company_id=$1 ORDER BY name
	`, companyID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list deduction types.", nil)
		return
	}
	defer rows.Close()
	out := []map[string]interface{}{}
	for rows.Next() {
		var id uuid.UUID
		var name, code, method string
		var active bool
		if err := rows.Scan(&id, &name, &code, &method, &active); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read deduction types.", nil)
			return
		}
		out = append(out, map[string]interface{}{"id": id, "name": name, "deduction_code": code, "calculation_method": method, "is_active": active})
	}
	common.OK(c, http.StatusOK, "ok", out)
}

type advanceRequest struct {
	DeductionTypeID string `json:"deduction_type_id"`
	AmountMinor     int64  `json:"amount_minor"`
	Currency        string `json:"currency"`
	Reference       string `json:"reference"`
	Description     string `json:"description"`
}

func (s *Service) RecordAdvance(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "COMPANY_ADMIN", "FINANCE_MANAGER") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	farmerID, ok := parseUUID(c, c.Param("farmerId"), "farmerId")
	if !ok {
		return
	}
	var req advanceRequest
	if c.ShouldBindJSON(&req) != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	typeID, ok := parseUUID(c, req.DeductionTypeID, "deduction_type_id")
	if !ok {
		return
	}
	req.Reference = strings.TrimSpace(req.Reference)
	if req.AmountMinor <= 0 || req.Reference == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "amount_minor must be positive and reference is required.", nil)
		return
	}
	if req.Currency == "" {
		req.Currency = "KES"
	}
	req.Currency = strings.ToUpper(strings.TrimSpace(req.Currency))
	ctx := c.Request.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to start transaction.", nil)
		return
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var farmerOK, typeOK bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM company_farmers WHERE id=$1 AND company_id=$2)`, farmerID, companyID).Scan(&farmerOK); err != nil || !farmerOK {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Farmer not found in this company.", nil)
		return
	}
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM deduction_types WHERE id=$1 AND company_id=$2 AND is_active=true)`, typeID, companyID).Scan(&typeOK); err != nil || !typeOK {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Deduction type not found or inactive.", nil)
		return
	}
	var accountID uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT id FROM farmer_deduction_accounts
		WHERE company_id=$1 AND company_farmer_id=$2 AND deduction_type_id=$3 AND reference=$4
	`, companyID, farmerID, typeID, req.Reference).Scan(&accountID)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to lookup deduction account.", nil)
			return
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO farmer_deduction_accounts
				(company_id, company_farmer_id, deduction_type_id, reference, original_amount_minor, outstanding_amount_minor, currency)
			VALUES ($1,$2,$3,$4,$5,$5,$6) RETURNING id
		`, companyID, farmerID, typeID, req.Reference, req.AmountMinor, req.Currency).Scan(&accountID)
		if err != nil {
			common.Fail(c, http.StatusConflict, "CONFLICT", "Failed to create deduction account.", map[string]string{"db": dbErr(err)})
			return
		}
	} else {
		var currency string
		if err := tx.QueryRow(ctx, `SELECT currency FROM farmer_deduction_accounts WHERE id=$1 AND company_id=$2`, accountID, companyID).Scan(&currency); err != nil || currency != req.Currency {
			common.Fail(c, http.StatusConflict, "CONFLICT", "Currency does not match existing deduction account.", nil)
			return
		}
		if _, err := tx.Exec(ctx, `
			UPDATE farmer_deduction_accounts
			SET outstanding_amount_minor=outstanding_amount_minor+$4, updated_at=NOW()
			WHERE id=$1 AND company_id=$2 AND status='OPEN'
		`, accountID, companyID, farmerID, req.AmountMinor); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update deduction balance.", nil)
			return
		}
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO farmer_deduction_transactions (company_id, deduction_account_id, transaction_type, amount_minor, reference, description, created_by)
		VALUES ($1,$2,'ADVANCE',$3,$4,NULLIF($5,''),$6)
	`, companyID, accountID, req.AmountMinor, req.Reference, req.Description, actor.UserID); err != nil {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Duplicate advance reference.", map[string]string{"db": dbErr(err)})
		return
	}
	if err := tx.Commit(ctx); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to commit.", nil)
		return
	}
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "deduction.advance", EntityType: "farmer_deduction_account", EntityID: &accountID, IPAddress: c.ClientIP(), After: req})
	common.OK(c, http.StatusCreated, "Advance recorded.", map[string]interface{}{"id": accountID, "company_farmer_id": farmerID, "amount_minor": req.AmountMinor})
}

type repaymentRequest struct {
	DeductionAccountID string `json:"deduction_account_id"`
	AmountMinor        int64  `json:"amount_minor"`
	Reference          string `json:"reference"`
	Description        string `json:"description"`
}

func (s *Service) RecordRepayment(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "COMPANY_ADMIN", "FINANCE_MANAGER") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	var req repaymentRequest
	if c.ShouldBindJSON(&req) != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	accountID, ok := parseUUID(c, req.DeductionAccountID, "deduction_account_id")
	if !ok {
		return
	}
	req.Reference = strings.TrimSpace(req.Reference)
	if req.AmountMinor <= 0 || req.Reference == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "amount_minor must be positive and reference is required.", nil)
		return
	}
	ctx := c.Request.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to start transaction.", nil)
		return
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var outstanding int64
	if err := tx.QueryRow(ctx, `SELECT outstanding_amount_minor FROM farmer_deduction_accounts WHERE id=$1 AND company_id=$2 AND status='OPEN'`, accountID, companyID).Scan(&outstanding); err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Deduction account not found or closed.", nil)
		return
	}
	if req.AmountMinor > outstanding {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Repayment exceeds outstanding balance.", map[string]int64{"outstanding_minor": outstanding})
		return
	}
	if _, err := tx.Exec(ctx, `
		UPDATE farmer_deduction_accounts
		SET outstanding_amount_minor=outstanding_amount_minor-$4,
		    status=CASE WHEN outstanding_amount_minor-$4=0 THEN 'SETTLED' ELSE status END,
		    updated_at=NOW()
		WHERE id=$1 AND company_id=$2
	`, accountID, companyID, req.Reference, req.AmountMinor); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update deduction balance.", nil)
		return
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO farmer_deduction_transactions (company_id, deduction_account_id, transaction_type, amount_minor, reference, description, created_by)
		VALUES ($1,$2,'REPAYMENT',$3,$4,NULLIF($5,''),$6)
	`, companyID, accountID, req.AmountMinor, req.Reference, req.Description, actor.UserID); err != nil {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Duplicate repayment reference.", map[string]string{"db": dbErr(err)})
		return
	}
	if err := tx.Commit(ctx); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to commit.", nil)
		return
	}
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "deduction.repayment", EntityType: "farmer_deduction_account", EntityID: &accountID, IPAddress: c.ClientIP(), After: req})
	common.OK(c, http.StatusOK, "Repayment recorded.", map[string]interface{}{"id": accountID, "amount_minor": req.AmountMinor})
}

func (s *Service) ListDeductionAccounts(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	farmerID, ok := parseUUID(c, c.Param("farmerId"), "farmerId")
	if !ok {
		return
	}
	rows, err := s.pool.Query(c.Request.Context(), `
		SELECT da.id, da.reference, da.original_amount_minor, da.outstanding_amount_minor, da.currency, da.status,
		       dt.name, dt.deduction_code
		FROM farmer_deduction_accounts da JOIN deduction_types dt ON dt.id=da.deduction_type_id
		WHERE da.company_id=$1 AND da.company_farmer_id=$2 ORDER BY da.created_at DESC
	`, companyID, farmerID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list deduction accounts.", nil)
		return
	}
	defer rows.Close()
	out := []map[string]interface{}{}
	for rows.Next() {
		var id uuid.UUID
		var ref, currency, status, name, code string
		var original, outstanding int64
		if err := rows.Scan(&id, &ref, &original, &outstanding, &currency, &status, &name, &code); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read deduction accounts.", nil)
			return
		}
		out = append(out, map[string]interface{}{"id": id, "reference": ref, "original_amount_minor": original,
			"outstanding_amount_minor": outstanding, "currency": currency, "status": status, "deduction_name": name, "deduction_code": code})
	}
	common.OK(c, http.StatusOK, "ok", out)
}

func (s *Service) ListDeductionTransactions(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	farmerID, ok := parseUUID(c, c.Param("farmerId"), "farmerId")
	if !ok {
		return
	}
	rows, err := s.pool.Query(c.Request.Context(), `
		SELECT t.id, t.deduction_account_id, t.transaction_type, t.amount_minor, t.reference, t.created_at
		FROM farmer_deduction_transactions t
		JOIN farmer_deduction_accounts da ON da.id=t.deduction_account_id AND da.company_id=t.company_id
		WHERE t.company_id=$1 AND da.company_farmer_id=$2
		ORDER BY t.created_at DESC LIMIT 200
	`, companyID, farmerID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list deduction transactions.", nil)
		return
	}
	defer rows.Close()
	out := []map[string]interface{}{}
	for rows.Next() {
		var id, accountID uuid.UUID
		var kind, ref string
		var amount int64
		var created time.Time
		if err := rows.Scan(&id, &accountID, &kind, &amount, &ref, &created); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read deduction transactions.", nil)
			return
		}
		out = append(out, map[string]interface{}{"id": id, "deduction_account_id": accountID, "transaction_type": kind,
			"amount_minor": amount, "reference": ref, "created_at": created})
	}
	common.OK(c, http.StatusOK, "ok", out)
}
