package operations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/f-pay/backend/internal/access"
	"github.com/f-pay/backend/internal/audit"
	"github.com/f-pay/backend/internal/common"
	"github.com/f-pay/backend/internal/money"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type calcDelivery struct {
	ID           uuid.UUID
	FarmerID     uuid.UUID
	FarmerNumber string
	FarmerName   string
	Date         time.Time
	Quantity     string
	Unit         string
}

type calcLine struct {
	Delivery      calcDelivery
	RateVersionID uuid.UUID
	RateMinor     int64
	AmountMinor   int64
}

type calcDeduction struct {
	ID          uuid.UUID
	Name        string
	Reference   string
	AmountMinor int64
	Currency    string
}

type farmerCalc struct {
	ID              uuid.UUID
	Number          string
	Name            string
	Lines           []calcLine
	Deductions      []calcDeduction
	GrossMinor      int64
	DeductionsMinor int64
	NetMinor        int64
}

type calculationResult struct {
	RunID            uuid.UUID `json:"job_id"`
	Status           string    `json:"status"`
	CalculationCount int       `json:"calculation_count"`
	FarmerCount      int       `json:"farmer_count"`
	Currency         string    `json:"currency"`
	PeriodID         uuid.UUID `json:"payment_period_id"`
	NetAmountMinor   int64     `json:"net_amount_minor"`
}

type calculationView struct {
	ID                   uuid.UUID       `json:"id"`
	PeriodID             uuid.UUID       `json:"payment_period_id"`
	PeriodName           string          `json:"payment_period_name"`
	CompanyFarmerID      uuid.UUID       `json:"company_farmer_id"`
	FarmerNumber         string          `json:"farmer_number"`
	FarmerName           string          `json:"farmer_name"`
	RateVersionID        uuid.UUID       `json:"rate_version_id"`
	VersionNumber        int             `json:"version_number"`
	TotalQuantity        string          `json:"total_quantity"`
	GrossAmountMinor     int64           `json:"gross_amount_minor"`
	TotalDeductionsMinor int64           `json:"total_deductions_minor"`
	NetAmountMinor       int64           `json:"net_amount_minor"`
	Currency             string          `json:"currency"`
	Snapshot             json.RawMessage `json:"calculation_snapshot,omitempty"`
	CalculationVersion   string          `json:"calculation_version"`
	CalculatedAt         time.Time       `json:"calculated_at"`
	Status               string          `json:"status"`
}

const calculationSelect = `
	SELECT c.id, c.payment_period_id, p.name, c.company_farmer_id, cf.farmer_number,
	       gf.first_name || ' ' || gf.last_name, c.rate_version_id, c.version_number,
	       c.total_quantity::text, c.gross_amount_minor, c.total_deductions_minor,
	       c.net_amount_minor, c.currency, c.calculation_snapshot, c.calculation_version,
	       c.calculated_at, c.status
	FROM farmer_payment_calculations c
	JOIN payment_periods p ON p.id=c.payment_period_id AND p.company_id=c.company_id
	JOIN company_farmers cf ON cf.id=c.company_farmer_id AND cf.company_id=c.company_id
	JOIN global_farmers gf ON gf.id=cf.global_farmer_id
`

func scanCalculation(row interface{ Scan(...interface{}) error }) (calculationView, error) {
	var c calculationView
	var raw []byte
	err := row.Scan(&c.ID, &c.PeriodID, &c.PeriodName, &c.CompanyFarmerID, &c.FarmerNumber,
		&c.FarmerName, &c.RateVersionID, &c.VersionNumber, &c.TotalQuantity,
		&c.GrossAmountMinor, &c.TotalDeductionsMinor, &c.NetAmountMinor, &c.Currency,
		&raw, &c.CalculationVersion, &c.CalculatedAt, &c.Status)
	if len(raw) > 0 {
		c.Snapshot = json.RawMessage(raw)
	}
	return c, err
}

func (s *Service) findApprovedRate(ctx context.Context, companyID, planID uuid.UUID, unit string, deliveredAt time.Time) (uuid.UUID, int64, error) {
	var id uuid.UUID
	var rate int64
	err := s.pool.QueryRow(ctx, `
		SELECT id, rate_per_unit_minor
		FROM payment_rate_versions
		WHERE company_id=$1 AND rate_plan_id=$2 AND status='APPROVED' AND unit_of_measure=$3
		  AND effective_from <= $4::date AND (effective_to IS NULL OR effective_to >= $4::date)
		ORDER BY effective_from DESC, version_number DESC LIMIT 1
	`, companyID, planID, strings.ToUpper(strings.TrimSpace(unit)), deliveredAt).Scan(&id, &rate)
	return id, rate, err
}

func (s *Service) loadFarmerDeductions(ctx context.Context, companyID, farmerID uuid.UUID, currency string) ([]calcDeduction, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT da.id, dt.name, COALESCE(da.reference,''), da.outstanding_amount_minor, da.currency
		FROM farmer_deduction_accounts da
		JOIN deduction_types dt ON dt.id=da.deduction_type_id AND dt.company_id=da.company_id
		WHERE da.company_id=$1 AND da.company_farmer_id=$2 AND da.status='OPEN' AND da.outstanding_amount_minor>0
		ORDER BY da.created_at, da.id
	`, companyID, farmerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []calcDeduction{}
	for rows.Next() {
		var d calcDeduction
		if err := rows.Scan(&d.ID, &d.Name, &d.Reference, &d.AmountMinor, &d.Currency); err != nil {
			return nil, err
		}
		if strings.TrimSpace(d.Currency) != currency {
			return nil, fmt.Errorf("deduction %s uses %s but rate plan uses %s", d.ID, d.Currency, currency)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Service) runCalculations(c *gin.Context, companyID, periodID, planID uuid.UUID, actor common.Actor) (calculationResult, bool) {
	var result calculationResult
	ctx := c.Request.Context()
	p, err := s.loadPeriod(ctx, companyID, periodID)
	if err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Payment period not found.", nil)
		return result, false
	}
	if p.Status != "OPEN" && p.Status != "CLOSED" {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Calculations require an open or closed payment period.", nil)
		return result, false
	}
	var planCurrency string
	var planStatus string
	var cropID uuid.UUID
	if err := s.pool.QueryRow(ctx, `SELECT currency, status, crop_id FROM payment_rate_plans WHERE id=$1 AND company_id=$2`, planID, companyID).
		Scan(&planCurrency, &planStatus, &cropID); err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Rate plan not found.", nil)
		return result, false
	}
	if planStatus == "DISABLED" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Rate plan is disabled.", nil)
		return result, false
	}
	planCurrency = strings.ToUpper(strings.TrimSpace(planCurrency))
	nextDay := p.End.AddDate(0, 0, 1)
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.company_farmer_id, cf.farmer_number, gf.first_name || ' ' || gf.last_name,
		       d.delivery_date, d.net_quantity::text, d.unit_of_measure
		FROM delivery_records d
		JOIN company_farmers cf ON cf.id=d.company_farmer_id AND cf.company_id=d.company_id
		JOIN global_farmers gf ON gf.id=cf.global_farmer_id
		WHERE d.company_id=$1 AND d.crop_id=$2 AND d.status='VERIFIED'
		  AND d.delivery_date >= $3 AND d.delivery_date < $4
		ORDER BY cf.farmer_number, d.delivery_date, d.delivery_number
	`, companyID, cropID, p.Start, nextDay)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load verified deliveries.", nil)
		return result, false
	}
	defer rows.Close()
	farmers := map[uuid.UUID]*farmerCalc{}
	order := []uuid.UUID{}
	for rows.Next() {
		var d calcDelivery
		if err := rows.Scan(&d.ID, &d.FarmerID, &d.FarmerNumber, &d.FarmerName, &d.Date, &d.Quantity, &d.Unit); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read verified deliveries.", nil)
			return result, false
		}
		rateID, rateMinor, err := s.findApprovedRate(ctx, companyID, planID, d.Unit, d.Date)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				common.Fail(c, http.StatusConflict, "MISSING_RATE", "No approved rate version covers delivery "+d.FarmerNumber+" on "+d.Date.Format(dateLayout)+".", map[string]interface{}{"delivery_id": d.ID, "unit": d.Unit})
				return result, false
			}
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to resolve rate version.", nil)
			return result, false
		}
		q, err := money.ParseQuantity(d.Quantity)
		if err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Stored delivery quantity is invalid.", nil)
			return result, false
		}
		amount, err := money.RateToMinor(q, rateMinor)
		if err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Calculated amount overflowed.", nil)
			return result, false
		}
		fc, exists := farmers[d.FarmerID]
		if !exists {
			fc = &farmerCalc{ID: d.FarmerID, Number: d.FarmerNumber, Name: d.FarmerName, Deductions: []calcDeduction{}}
			farmers[d.FarmerID] = fc
			order = append(order, d.FarmerID)
		}
		fc.Lines = append(fc.Lines, calcLine{Delivery: d, RateVersionID: rateID, RateMinor: rateMinor, AmountMinor: amount})
		gross, err := money.AddMinor(fc.GrossMinor, amount)
		if err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gross total overflowed.", nil)
			return result, false
		}
		fc.GrossMinor = gross
	}
	if len(order) == 0 {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "No verified deliveries found for this crop and period.", nil)
		return result, false
	}
	for _, id := range order {
		fc := farmers[id]
		deductions, err := s.loadFarmerDeductions(ctx, companyID, id, planCurrency)
		if err != nil {
			common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), map[string]string{"farmer_id": id.String()})
			return result, false
		}
		fc.Deductions = deductions
		for _, d := range deductions {
			fc.DeductionsMinor, err = money.AddMinor(fc.DeductionsMinor, d.AmountMinor)
			if err != nil {
				common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Deduction total overflowed.", nil)
				return result, false
			}
		}
		fc.NetMinor, err = money.AddMinor(fc.GrossMinor, -fc.DeductionsMinor)
		if err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Net amount overflowed.", nil)
			return result, false
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to start calculation transaction.", nil)
		return result, false
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	result = calculationResult{RunID: uuid.New(), Status: "COMPLETED", FarmerCount: len(order), Currency: planCurrency, PeriodID: periodID}
	calculatedAt := time.Now().UTC()
	for _, id := range order {
		fc := farmers[id]
		var approved bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS(SELECT 1 FROM farmer_payment_calculations
			  WHERE company_id=$1 AND payment_period_id=$2 AND company_farmer_id=$3 AND status='APPROVED')
		`, companyID, periodID, id).Scan(&approved); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to check calculation state.", nil)
			return result, false
		}
		if approved {
			common.Fail(c, http.StatusConflict, "CONFLICT", "An approved calculation already exists for farmer "+fc.Number+". Use a controlled adjustment instead.", nil)
			return result, false
		}
		var version int
		if err := tx.QueryRow(ctx, `
			SELECT COALESCE(MAX(version_number),0)+1 FROM farmer_payment_calculations
			WHERE company_id=$1 AND payment_period_id=$2 AND company_farmer_id=$3
		`, companyID, periodID, id).Scan(&version); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to determine calculation version.", nil)
			return result, false
		}
		if _, err := tx.Exec(ctx, `
			UPDATE farmer_payment_calculations SET status='SUPERSEDED', created_at=created_at
			WHERE company_id=$1 AND payment_period_id=$2 AND company_farmer_id=$3 AND status='CALCULATED'
		`, companyID, periodID, id); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to supersede previous calculation.", nil)
			return result, false
		}
		deliverySnapshots := []map[string]interface{}{}
		items := []map[string]interface{}{}
		totalQuantity := "0.000"
		for _, line := range fc.Lines {
			deliverySnapshots = append(deliverySnapshots, map[string]interface{}{
				"delivery_id": line.Delivery.ID, "delivery_date": line.Delivery.Date.Format(time.RFC3339),
				"quantity": line.Delivery.Quantity, "unit_of_measure": line.Delivery.Unit,
				"rate_version_id": line.RateVersionID, "rate_minor": line.RateMinor, "amount_minor": line.AmountMinor,
			})
			items = append(items, map[string]interface{}{
				"item_type": "DELIVERY", "reference_id": line.Delivery.ID,
				"description": "Verified delivery " + line.Delivery.Date.Format(dateLayout),
				"quantity":    line.Delivery.Quantity, "rate_minor": line.RateMinor, "amount_minor": line.AmountMinor,
			})
			q, _ := money.ParseQuantity(line.Delivery.Quantity)
			sum, _ := money.ParseQuantity(totalQuantity)
			totalQuantity = money.FormatQuantity(new(big.Rat).Add(q, sum))
		}
		deductionSnapshots := []map[string]interface{}{}
		for _, d := range fc.Deductions {
			deductionSnapshots = append(deductionSnapshots, map[string]interface{}{
				"deduction_account_id": d.ID, "name": d.Name, "reference": d.Reference,
				"outstanding_amount_minor": d.AmountMinor, "currency": d.Currency,
			})
			items = append(items, map[string]interface{}{
				"item_type": "DEDUCTION", "reference_id": d.ID,
				"description":  "Outstanding deduction: " + d.Name,
				"amount_minor": -d.AmountMinor,
			})
		}
		snapshot := map[string]interface{}{
			"calculation_version": "v1", "rounding": "half_away_from_zero_to_minor_units",
			"generated_at": calculatedAt, "run_id": result.RunID,
			"period":       map[string]interface{}{"id": periodID, "start": p.Start.Format(dateLayout), "end": p.End.Format(dateLayout)},
			"rate_plan_id": planID, "currency": planCurrency,
			"farmer":     map[string]interface{}{"id": fc.ID, "farmer_number": fc.Number, "name": fc.Name},
			"deliveries": deliverySnapshots, "deductions": deductionSnapshots,
			"totals": map[string]interface{}{
				"total_quantity": totalQuantity, "gross_amount_minor": fc.GrossMinor,
				"total_deductions_minor": fc.DeductionsMinor, "net_amount_minor": fc.NetMinor,
			},
		}
		snapshotJSON, err := json.Marshal(snapshot)
		if err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to build calculation snapshot.", nil)
			return result, false
		}
		var calculationID uuid.UUID
		err = tx.QueryRow(ctx, `
			INSERT INTO farmer_payment_calculations (
				company_id, payment_period_id, company_farmer_id, rate_version_id, version_number,
				total_quantity, gross_amount_minor, total_deductions_minor, net_amount_minor, currency,
				calculation_snapshot, calculation_version, calculated_at, calculated_by, status
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'v1',$12,$13,'CALCULATED') RETURNING id
		`, companyID, periodID, id, fc.Lines[0].RateVersionID, version, totalQuantity, fc.GrossMinor,
			fc.DeductionsMinor, fc.NetMinor, planCurrency, snapshotJSON, calculatedAt, actor.UserID).Scan(&calculationID)
		if err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to store calculation.", map[string]string{"db": dbErr(err)})
			return result, false
		}
		for _, item := range items {
			var ref interface{}
			if v, ok := item["reference_id"].(uuid.UUID); ok {
				ref = v
			}
			var qty interface{}
			if v, ok := item["quantity"].(string); ok && v != "" {
				qty = v
			}
			var rate interface{}
			if v, ok := item["rate_minor"].(int64); ok {
				rate = v
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO payment_calculation_items (company_id, calculation_id, item_type, reference_id, description, quantity, rate_minor, amount_minor)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
			`, companyID, calculationID, item["item_type"], ref, item["description"], qty, rate, item["amount_minor"]); err != nil {
				common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to store calculation item.", nil)
				return result, false
			}
		}
		result.NetAmountMinor, err = money.AddMinor(result.NetAmountMinor, fc.NetMinor)
		if err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Net total overflowed.", nil)
			return result, false
		}
		result.CalculationCount++
	}
	if err := tx.Commit(ctx); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to commit calculations.", nil)
		return result, false
	}
	result.Status = "COMPLETED"
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "payment_calculation.run", EntityType: "payment_period", EntityID: &periodID, IPAddress: c.ClientIP(), After: result})
	return result, true
}

type calculateRequest struct {
	RatePlanID          string `json:"rate_plan_id"`
	IncludeVerifiedOnly *bool  `json:"include_verified_deliveries_only"`
}

func (s *Service) CalculatePeriod(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "FINANCE_MANAGER", "COMPANY_ADMIN") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	periodID, ok := parseUUID(c, c.Param("periodId"), "periodId")
	if !ok {
		return
	}
	var req calculateRequest
	if c.ShouldBindJSON(&req) != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	planID, ok := parseUUID(c, req.RatePlanID, "rate_plan_id")
	if !ok {
		return
	}
	if req.IncludeVerifiedOnly != nil && !*req.IncludeVerifiedOnly {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Only verified deliveries are eligible for calculation.", nil)
		return
	}
	result, ok := s.runCalculations(c, companyID, periodID, planID, actor)
	if !ok {
		return
	}
	common.OK(c, http.StatusOK, "Payment calculation completed.", result)
}

func (s *Service) ListCalculations(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	periodID, ok := parseUUID(c, c.Param("periodId"), "periodId")
	if !ok {
		return
	}
	rows, err := s.pool.Query(c.Request.Context(), calculationSelect+`
		WHERE c.company_id=$1 AND c.payment_period_id=$2
		ORDER BY c.version_number DESC, c.calculated_at DESC
	`, companyID, periodID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list calculations.", nil)
		return
	}
	defer rows.Close()
	out := []calculationView{}
	for rows.Next() {
		calc, err := scanCalculation(rows)
		if err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read calculations.", nil)
			return
		}
		out = append(out, calc)
	}
	common.OK(c, http.StatusOK, "ok", out)
}

func (s *Service) GetCalculation(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("calculationId"), "calculationId")
	if !ok {
		return
	}
	calc, err := scanCalculation(s.pool.QueryRow(c.Request.Context(), calculationSelect+` WHERE c.company_id=$1 AND c.id=$2`, companyID, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Calculation not found.", nil)
			return
		}
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load calculation.", nil)
		return
	}
	common.OK(c, http.StatusOK, "ok", calc)
}

func (s *Service) calculationItems(ctx context.Context, companyID, id uuid.UUID) ([]map[string]interface{}, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, item_type, COALESCE(reference_id::text,''), description,
		       COALESCE(quantity::text,''), rate_minor, amount_minor, created_at
		FROM payment_calculation_items
		WHERE company_id=$1 AND calculation_id=$2
		ORDER BY CASE item_type WHEN 'DELIVERY' THEN 0 WHEN 'GROSS_EARNING' THEN 1 WHEN 'DEDUCTION' THEN 2 ELSE 3 END, created_at
	`, companyID, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]interface{}{}
	for rows.Next() {
		var itemID uuid.UUID
		var kind, ref, description, quantity string
		var rate *int64
		var amount int64
		var created time.Time
		if err := rows.Scan(&itemID, &kind, &ref, &description, &quantity, &rate, &amount, &created); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{"id": itemID, "item_type": kind, "reference_id": ref,
			"description": description, "quantity": quantity, "rate_minor": rate, "amount_minor": amount, "created_at": created})
	}
	return out, rows.Err()
}

func (s *Service) GetCalculationItems(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("calculationId"), "calculationId")
	if !ok {
		return
	}
	items, err := s.calculationItems(c.Request.Context(), companyID, id)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list calculation items.", nil)
		return
	}
	common.OK(c, http.StatusOK, "ok", items)
}

func (s *Service) ApproveCalculation(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "FINANCE_APPROVER", "COMPANY_ADMIN") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("calculationId"), "calculationId")
	if !ok {
		return
	}
	tag, err := s.pool.Exec(c.Request.Context(), `
		UPDATE farmer_payment_calculations SET status='APPROVED'
		WHERE company_id=$1 AND id=$2 AND status='CALCULATED'
	`, companyID, id)
	if err != nil || tag.RowsAffected() == 0 {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Calculation is not in a state that can be approved.", nil)
		return
	}
	_ = audit.Record(c.Request.Context(), s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "payment_calculation.approved", EntityType: "farmer_payment_calculation", EntityID: &id, IPAddress: c.ClientIP()})
	common.OK(c, http.StatusOK, "Calculation approved.", map[string]interface{}{"id": id, "status": "APPROVED"})
}

func (s *Service) Recalculate(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "FINANCE_MANAGER", "COMPANY_ADMIN") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("calculationId"), "calculationId")
	if !ok {
		return
	}
	var raw []byte
	err := s.pool.QueryRow(c.Request.Context(), `
		SELECT calculation_snapshot FROM farmer_payment_calculations WHERE company_id=$1 AND id=$2
	`, companyID, id).Scan(&raw)
	if err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Calculation not found.", nil)
		return
	}
	var snapshot struct {
		RatePlanID uuid.UUID `json:"rate_plan_id"`
		Period     struct {
			ID uuid.UUID `json:"id"`
		} `json:"period"`
	}
	if err := json.Unmarshal(raw, &snapshot); err != nil || snapshot.RatePlanID == uuid.Nil || snapshot.Period.ID == uuid.Nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Calculation snapshot is invalid.", nil)
		return
	}
	result, ok := s.runCalculations(c, companyID, snapshot.Period.ID, snapshot.RatePlanID, actor)
	if !ok {
		return
	}
	common.OK(c, http.StatusOK, "Payment calculation completed.", result)
}

func (s *Service) FarmerStatement(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	farmerID, ok := parseUUID(c, c.Param("farmerId"), "farmerId")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	sql := calculationSelect + ` WHERE c.company_id=$1 AND c.company_farmer_id=$2`
	args := []interface{}{companyID, farmerID}
	if periodID := c.Query("period_id"); periodID != "" {
		id, ok := parseUUID(c, periodID, "period_id")
		if !ok {
			return
		}
		sql += ` AND c.payment_period_id=$3`
		args = append(args, id)
	}
	sql += ` ORDER BY c.calculated_at DESC LIMIT 1`
	calc, err := scanCalculation(s.pool.QueryRow(ctx, sql, args...))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			common.Fail(c, http.StatusNotFound, "NOT_FOUND", "No calculation found for this farmer.", nil)
			return
		}
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load statement.", nil)
		return
	}
	items, err := s.calculationItems(ctx, companyID, calc.ID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load statement items.", nil)
		return
	}
	p, err := s.loadPeriod(ctx, companyID, calc.PeriodID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load statement period.", nil)
		return
	}
	rows, err := s.pool.Query(ctx, deliverySelect+`
		WHERE d.company_id=$1 AND d.company_farmer_id=$2 AND d.delivery_date >= $3 AND d.delivery_date < $4
		ORDER BY d.delivery_date, d.delivery_number
	`, companyID, farmerID, p.Start, p.End.AddDate(0, 0, 1))
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load statement deliveries.", nil)
		return
	}
	defer rows.Close()
	deliveries := []deliveryView{}
	for rows.Next() {
		d, err := scanDelivery(rows)
		if err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read statement deliveries.", nil)
			return
		}
		deliveries = append(deliveries, d)
	}
	deductions, err := s.loadFarmerDeductions(ctx, companyID, farmerID, calc.Currency)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load farmer deductions.", nil)
		return
	}
	common.OK(c, http.StatusOK, "ok", map[string]interface{}{
		"calculation": calc, "items": items, "period": p,
		"deliveries": deliveries, "deduction_accounts": deductions,
	})
}
