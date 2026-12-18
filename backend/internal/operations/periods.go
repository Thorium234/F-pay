package operations

import (
	"context"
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

const dateLayout = "2006-01-02"

type period struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	Start     time.Time  `json:"period_start"`
	End       time.Time  `json:"period_end"`
	Expected  *time.Time `json:"expected_payment_date,omitempty"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type periodRequest struct {
	Name                string `json:"name"`
	PeriodStart         string `json:"period_start"`
	PeriodEnd           string `json:"period_end"`
	ExpectedPaymentDate string `json:"expected_payment_date"`
}

type parsedPeriod struct {
	name     string
	start    time.Time
	end      time.Time
	expected *time.Time
}

func parsePeriodRequest(c *gin.Context, req periodRequest) (parsedPeriod, bool) {
	var out parsedPeriod
	out.name = strings.TrimSpace(req.Name)
	if out.name == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "name is required.", nil)
		return out, false
	}
	var err error
	out.start, err = time.Parse(dateLayout, strings.TrimSpace(req.PeriodStart))
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "period_start must be YYYY-MM-DD.", nil)
		return out, false
	}
	out.end, err = time.Parse(dateLayout, strings.TrimSpace(req.PeriodEnd))
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "period_end must be YYYY-MM-DD.", nil)
		return out, false
	}
	if out.end.Before(out.start) {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "period_end must not be before period_start.", nil)
		return out, false
	}
	if strings.TrimSpace(req.ExpectedPaymentDate) != "" {
		expected, err := time.Parse(dateLayout, strings.TrimSpace(req.ExpectedPaymentDate))
		if err != nil {
			common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "expected_payment_date must be YYYY-MM-DD.", nil)
			return out, false
		}
		out.expected = &expected
	}
	return out, true
}

func (s *Service) loadPeriod(ctx context.Context, companyID, id uuid.UUID) (period, error) {
	var p period
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, period_start, period_end, expected_payment_date, status, created_at, updated_at
		FROM payment_periods WHERE id=$1 AND company_id=$2
	`, id, companyID).Scan(&p.ID, &p.Name, &p.Start, &p.End, &p.Expected, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func (s *Service) periodOverlaps(ctx context.Context, companyID uuid.UUID, start, end time.Time, excludeID *uuid.UUID) (bool, error) {
	var exists bool
	sql := `
		SELECT EXISTS(SELECT 1 FROM payment_periods
		  WHERE company_id=$1 AND status<>'CANCELLED'
		    AND period_start <= $3 AND period_end >= $2
		    AND ($4::uuid IS NULL OR id<>$4))
	`
	err := s.pool.QueryRow(ctx, sql, companyID, start, end, excludeID).Scan(&exists)
	return exists, err
}

func (s *Service) CreatePeriod(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "COMPANY_ADMIN", "FINANCE_MANAGER") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	var req periodRequest
	if c.ShouldBindJSON(&req) != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	p, ok := parsePeriodRequest(c, req)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	overlap, err := s.periodOverlaps(ctx, companyID, p.start, p.end, nil)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to validate period dates.", nil)
		return
	}
	if overlap {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Payment period overlaps an existing active period.", nil)
		return
	}
	var id uuid.UUID
	err = s.pool.QueryRow(ctx, `
		INSERT INTO payment_periods (company_id, name, period_start, period_end, expected_payment_date, status, created_by)
		VALUES ($1,$2,$3,$4,$5,'DRAFT',$6) RETURNING id
	`, companyID, p.name, p.start, p.end, p.expected, actor.UserID).Scan(&id)
	if err != nil {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Failed to create period.", map[string]string{"db": dbErr(err)})
		return
	}
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "payment_period.created", EntityType: "payment_period", EntityID: &id, IPAddress: c.ClientIP(), After: req})
	common.OK(c, http.StatusCreated, "Payment period created.", map[string]interface{}{"id": id, "status": "DRAFT"})
}

func (s *Service) ListPeriods(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	rows, err := s.pool.Query(c.Request.Context(), `
		SELECT id, name, period_start, period_end, expected_payment_date, status, created_at, updated_at
		FROM payment_periods WHERE company_id=$1 ORDER BY period_start DESC
	`, companyID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list periods.", nil)
		return
	}
	defer rows.Close()
	out := []period{}
	for rows.Next() {
		var p period
		if err := rows.Scan(&p.ID, &p.Name, &p.Start, &p.End, &p.Expected, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read periods.", nil)
			return
		}
		out = append(out, p)
	}
	common.OK(c, http.StatusOK, "ok", out)
}

func (s *Service) GetPeriod(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("periodId"), "periodId")
	if !ok {
		return
	}
	p, err := s.loadPeriod(c.Request.Context(), companyID, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Payment period not found.", nil)
			return
		}
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load period.", nil)
		return
	}
	common.OK(c, http.StatusOK, "ok", p)
}

func (s *Service) UpdatePeriod(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "COMPANY_ADMIN", "FINANCE_MANAGER") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("periodId"), "periodId")
	if !ok {
		return
	}
	var req periodRequest
	if c.ShouldBindJSON(&req) != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	p, ok := parsePeriodRequest(c, req)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	current, err := s.loadPeriod(ctx, companyID, id)
	if err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Payment period not found.", nil)
		return
	}
	if current.Status != "DRAFT" {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Only draft periods can be edited.", nil)
		return
	}
	overlap, err := s.periodOverlaps(ctx, companyID, p.start, p.end, &id)
	if err != nil || overlap {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Payment period overlaps an existing active period.", nil)
		return
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE payment_periods SET name=$3, period_start=$4, period_end=$5, expected_payment_date=$6, updated_at=NOW()
		WHERE id=$1 AND company_id=$2 AND status='DRAFT'
	`, id, companyID, p.name, p.start, p.end, p.expected)
	if err != nil || tag.RowsAffected() == 0 {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Failed to update period.", nil)
		return
	}
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "payment_period.updated", EntityType: "payment_period", EntityID: &id, IPAddress: c.ClientIP(), After: req})
	common.OK(c, http.StatusOK, "Payment period updated.", map[string]interface{}{"id": id})
}

func (s *Service) transitionPeriod(c *gin.Context, to string, from string, roles ...string) {
	actor := common.MustActor(c)
	if !access.Require(c, roles...) {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("periodId"), "periodId")
	if !ok {
		return
	}
	tag, err := s.pool.Exec(c.Request.Context(), `
		UPDATE payment_periods SET status=$3, updated_at=NOW()
		WHERE id=$1 AND company_id=$2 AND status=$4
	`, id, companyID, to, from)
	if err != nil || tag.RowsAffected() == 0 {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Period is not in a state that allows this transition.", nil)
		return
	}
	_ = audit.Record(c.Request.Context(), s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "payment_period." + strings.ToLower(to), EntityType: "payment_period", EntityID: &id, IPAddress: c.ClientIP(),
		Metadata: map[string]interface{}{"from": from}})
	common.OK(c, http.StatusOK, "Payment period status updated.", map[string]interface{}{"id": id, "status": to})
}

func (s *Service) OpenPeriod(c *gin.Context) {
	s.transitionPeriod(c, "OPEN", "DRAFT", "COMPANY_ADMIN", "FINANCE_MANAGER")
}

func (s *Service) ClosePeriod(c *gin.Context) {
	s.transitionPeriod(c, "CLOSED", "OPEN", "COMPANY_ADMIN", "FINANCE_APPROVER")
}

func (s *Service) PeriodSummary(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("periodId"), "periodId")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	p, err := s.loadPeriod(ctx, companyID, id)
	if err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Payment period not found.", nil)
		return
	}
	nextDay := p.End.AddDate(0, 0, 1)
	var deliveryCount int64
	var netQuantity string
	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(SUM(net_quantity),0)::text
		FROM delivery_records
		WHERE company_id=$1 AND delivery_date >= $2 AND delivery_date < $3 AND status<>'CANCELLED'
	`, companyID, p.Start, nextDay).Scan(&deliveryCount, &netQuantity); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to summarize deliveries.", nil)
		return
	}
	var calcCount int64
	var gross, deductions, net int64
	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(SUM(gross_amount_minor),0), COALESCE(SUM(total_deductions_minor),0), COALESCE(SUM(net_amount_minor),0)
		FROM farmer_payment_calculations
		WHERE company_id=$1 AND payment_period_id=$2 AND status NOT IN ('CANCELLED','SUPERSEDED')
	`, companyID, id).Scan(&calcCount, &gross, &deductions, &net); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to summarize calculations.", nil)
		return
	}
	common.OK(c, http.StatusOK, "ok", map[string]interface{}{
		"period": p, "delivery_count": deliveryCount, "net_quantity": netQuantity,
		"calculation_count": calcCount, "gross_amount_minor": gross,
		"total_deductions_minor": deductions, "net_amount_minor": net, "currency": "KES",
	})
}

func (s *Service) PeriodDeliveries(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("periodId"), "periodId")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	p, err := s.loadPeriod(ctx, companyID, id)
	if err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Payment period not found.", nil)
		return
	}
	status := c.Query("status")
	sql := deliverySelect + ` WHERE d.company_id=$1 AND d.delivery_date >= $2 AND d.delivery_date < $3`
	args := []interface{}{companyID, p.Start, p.End.AddDate(0, 0, 1)}
	if status != "" {
		sql += ` AND d.status=$4`
		args = append(args, status)
	}
	sql += ` ORDER BY d.delivery_date, d.delivery_number`
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list period deliveries.", nil)
		return
	}
	defer rows.Close()
	out := []deliveryView{}
	for rows.Next() {
		d, err := scanDelivery(rows)
		if err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read period deliveries.", nil)
			return
		}
		out = append(out, d)
	}
	common.OK(c, http.StatusOK, "ok", out)
}
