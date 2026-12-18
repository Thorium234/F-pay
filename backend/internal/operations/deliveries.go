package operations

import (
	"encoding/json"
	"errors"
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

type deliveryRequest struct {
	CompanyFarmerID     string `json:"company_farmer_id"`
	CropID              string `json:"crop_id"`
	LocationID          string `json:"location_id"`
	DeliveryNumber      string `json:"delivery_number"`
	DeliveryDate        string `json:"delivery_date"`
	GrossQuantity       string `json:"gross_quantity"`
	RejectedQuantity    string `json:"rejected_quantity"`
	UnitOfMeasure       string `json:"unit_of_measure"`
	QualityGrade        string `json:"quality_grade"`
	VehicleRegistration string `json:"vehicle_registration"`
	SourceChannel       string `json:"source_channel"`
	SourceReference     string `json:"source_reference"`
}

type parsedDelivery struct {
	farmerID   uuid.UUID
	cropID     uuid.UUID
	locationID uuid.UUID
	number     string
	date       string
	gross      *big.Rat
	rejected   *big.Rat
	net        *big.Rat
	unit       string
	grade      string
	vehicle    string
	source     string
	sourceRef  string
}

func parseDeliveryRequest(c *gin.Context, req deliveryRequest) (parsedDelivery, bool) {
	var out parsedDelivery
	var ok bool
	if out.farmerID, ok = parseUUID(c, req.CompanyFarmerID, "company_farmer_id"); !ok {
		return out, false
	}
	if out.cropID, ok = parseUUID(c, req.CropID, "crop_id"); !ok {
		return out, false
	}
	if out.locationID, ok = parseUUID(c, req.LocationID, "location_id"); !ok {
		return out, false
	}
	out.number = strings.TrimSpace(req.DeliveryNumber)
	out.date = strings.TrimSpace(req.DeliveryDate)
	out.unit = strings.ToUpper(strings.TrimSpace(req.UnitOfMeasure))
	out.source = strings.ToUpper(strings.TrimSpace(req.SourceChannel))
	if out.source == "" {
		out.source = "MANUAL"
	}
	out.sourceRef = strings.TrimSpace(req.SourceReference)
	out.grade = strings.TrimSpace(req.QualityGrade)
	out.vehicle = strings.TrimSpace(req.VehicleRegistration)
	if out.number == "" || out.date == "" || out.unit == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "delivery_number, delivery_date and unit_of_measure are required.", nil)
		return out, false
	}
	var err error
	out.gross, err = money.ParseQuantity(req.GrossQuantity)
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid gross_quantity.", map[string]string{"gross_quantity": err.Error()})
		return out, false
	}
	rejected := strings.TrimSpace(req.RejectedQuantity)
	if rejected == "" {
		rejected = "0"
	}
	out.rejected, err = money.ParseQuantity(rejected)
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid rejected_quantity.", map[string]string{"rejected_quantity": err.Error()})
		return out, false
	}
	out.net = new(big.Rat).Sub(out.gross, out.rejected)
	if out.net.Sign() < 0 {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "rejected_quantity cannot exceed gross_quantity.", nil)
		return out, false
	}
	if _, err := time.Parse(time.RFC3339, out.date); err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "delivery_date must be RFC3339.", nil)
		return out, false
	}
	return out, true
}

func (s *Service) validateDeliveryRefs(c *gin.Context, companyID uuid.UUID, d parsedDelivery) bool {
	ctx := c.Request.Context()
	var farmerOK, locationOK, cropOK bool
	_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM company_farmers WHERE id=$1 AND company_id=$2)`, d.farmerID, companyID).Scan(&farmerOK)
	_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM company_locations WHERE id=$1 AND company_id=$2 AND is_active=true)`, d.locationID, companyID).Scan(&locationOK)
	_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM company_crops WHERE crop_id=$1 AND company_id=$2 AND is_active=true)`, d.cropID, companyID).Scan(&cropOK)
	if !farmerOK || !locationOK || !cropOK {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Farmer, crop and location must belong to this company.", map[string]bool{
			"farmer": farmerOK, "crop": cropOK, "location": locationOK,
		})
		return false
	}
	return true
}

func (s *Service) CreateDelivery(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "DELIVERY_OFFICER", "COMPANY_ADMIN") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	var req deliveryRequest
	if c.ShouldBindJSON(&req) != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	d, ok := parseDeliveryRequest(c, req)
	if !ok || !s.validateDeliveryRefs(c, companyID, d) {
		return
	}
	var sourceRef interface{}
	if d.sourceRef != "" {
		sourceRef = d.sourceRef
	}
	ctx := c.Request.Context()
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		INSERT INTO delivery_records (
			company_id, company_farmer_id, crop_id, location_id, delivery_number, delivery_date,
			gross_quantity, rejected_quantity, net_quantity, unit_of_measure, quality_grade,
			vehicle_registration, source_channel, source_reference, recorded_by, status
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,NULLIF($11,''),NULLIF($12,''),$13,$14,$15,'DRAFT')
		RETURNING id
	`, companyID, d.farmerID, d.cropID, d.locationID, d.number, d.date,
		money.FormatQuantity(d.gross), money.FormatQuantity(d.rejected), money.FormatQuantity(d.net), d.unit,
		d.grade, d.vehicle, d.source, sourceRef, actor.UserID).Scan(&id)
	if err != nil {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Failed to record delivery (duplicate number or source reference?).", map[string]string{"db": dbErr(err)})
		return
	}
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "delivery.created", EntityType: "delivery_record", EntityID: &id, IPAddress: c.ClientIP(),
		After: map[string]interface{}{"delivery_number": d.number, "net_quantity": money.FormatQuantity(d.net)}})
	common.OK(c, http.StatusCreated, "Delivery recorded.", map[string]interface{}{
		"id": id, "delivery_number": d.number, "net_quantity": money.FormatQuantity(d.net), "status": "DRAFT",
	})
}

type deliveryView struct {
	ID               uuid.UUID  `json:"id"`
	CompanyFarmerID  uuid.UUID  `json:"company_farmer_id"`
	FarmerNumber     string     `json:"farmer_number"`
	FarmerName       string     `json:"farmer_name"`
	CropID           uuid.UUID  `json:"crop_id"`
	CropName         string     `json:"crop_name"`
	LocationID       uuid.UUID  `json:"location_id"`
	LocationName     string     `json:"location_name"`
	DeliveryNumber   string     `json:"delivery_number"`
	DeliveryDate     time.Time  `json:"delivery_date"`
	GrossQuantity    string     `json:"gross_quantity"`
	RejectedQuantity string     `json:"rejected_quantity"`
	NetQuantity      string     `json:"net_quantity"`
	UnitOfMeasure    string     `json:"unit_of_measure"`
	QualityGrade     string     `json:"quality_grade"`
	SourceChannel    string     `json:"source_channel"`
	Status           string     `json:"status"`
	VerifiedAt       *time.Time `json:"verified_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

const deliverySelect = `
	SELECT d.id, d.company_farmer_id, cf.farmer_number, gf.first_name || ' ' || gf.last_name,
	       d.crop_id, cr.name, d.location_id, cl.name, d.delivery_number, d.delivery_date,
	       d.gross_quantity::text, d.rejected_quantity::text, d.net_quantity::text,
	       d.unit_of_measure, COALESCE(d.quality_grade,''), d.source_channel, d.status, d.verified_at, d.created_at
	FROM delivery_records d
	JOIN company_farmers cf ON cf.id=d.company_farmer_id AND cf.company_id=d.company_id
	JOIN global_farmers gf ON gf.id=cf.global_farmer_id
	JOIN crops cr ON cr.id=d.crop_id
	JOIN company_locations cl ON cl.id=d.location_id AND cl.company_id=d.company_id
`

func scanDelivery(rows interface{ Scan(...interface{}) error }) (deliveryView, error) {
	var d deliveryView
	var grade string
	err := rows.Scan(&d.ID, &d.CompanyFarmerID, &d.FarmerNumber, &d.FarmerName,
		&d.CropID, &d.CropName, &d.LocationID, &d.LocationName, &d.DeliveryNumber, &d.DeliveryDate,
		&d.GrossQuantity, &d.RejectedQuantity, &d.NetQuantity, &d.UnitOfMeasure, &grade,
		&d.SourceChannel, &d.Status, &d.VerifiedAt, &d.CreatedAt)
	d.QualityGrade = grade
	return d, err
}

func (s *Service) ListDeliveries(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	q := c.Query("search")
	status := c.Query("status")
	sql := deliverySelect + ` WHERE d.company_id=$1`
	args := []interface{}{companyID}
	if status != "" {
		sql += ` AND d.status=$2`
		args = append(args, status)
	}
	if q != "" {
		sql += ` AND (d.delivery_number ILIKE $3 OR cf.farmer_number ILIKE $3)`
		args = append(args, "%"+q+"%")
	}
	sql += ` ORDER BY d.delivery_date DESC, d.created_at DESC LIMIT 200`
	rows, err := s.pool.Query(c.Request.Context(), sql, args...)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list deliveries.", nil)
		return
	}
	defer rows.Close()
	out := []deliveryView{}
	for rows.Next() {
		d, err := scanDelivery(rows)
		if err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read deliveries.", nil)
			return
		}
		out = append(out, d)
	}
	common.OK(c, http.StatusOK, "ok", out)
}

func (s *Service) GetDelivery(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("deliveryId"), "deliveryId")
	if !ok {
		return
	}
	row := s.pool.QueryRow(c.Request.Context(), deliverySelect+` WHERE d.company_id=$1 AND d.id=$2`, companyID, id)
	d, err := scanDelivery(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Delivery not found.", nil)
			return
		}
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load delivery.", nil)
		return
	}
	common.OK(c, http.StatusOK, "ok", d)
}

func (s *Service) UpdateDelivery(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "DELIVERY_OFFICER", "COMPANY_ADMIN") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("deliveryId"), "deliveryId")
	if !ok {
		return
	}
	var req deliveryRequest
	if c.ShouldBindJSON(&req) != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	d, ok := parseDeliveryRequest(c, req)
	if !ok || !s.validateDeliveryRefs(c, companyID, d) {
		return
	}
	ctx := c.Request.Context()
	var status string
	if err := s.pool.QueryRow(ctx, `SELECT status FROM delivery_records WHERE id=$1 AND company_id=$2`, id, companyID).Scan(&status); err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Delivery not found.", nil)
		return
	}
	if status != "DRAFT" {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Only draft deliveries can be edited directly. Use the correction workflow.", nil)
		return
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE delivery_records SET company_farmer_id=$3, crop_id=$4, location_id=$5, delivery_number=$6,
			delivery_date=$7, gross_quantity=$8, rejected_quantity=$9, net_quantity=$10, unit_of_measure=$11,
			quality_grade=NULLIF($12,''), vehicle_registration=NULLIF($13,''), source_channel=$14,
			source_reference=NULLIF($15,''), updated_at=NOW()
		WHERE id=$1 AND company_id=$2 AND status='DRAFT'
	`, id, companyID, d.farmerID, d.cropID, d.locationID, d.number, d.date,
		money.FormatQuantity(d.gross), money.FormatQuantity(d.rejected), money.FormatQuantity(d.net), d.unit,
		d.grade, d.vehicle, d.source, d.sourceRef)
	if err != nil || tag.RowsAffected() == 0 {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Failed to update delivery.", map[string]string{"db": dbErr(err)})
		return
	}
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "delivery.updated", EntityType: "delivery_record", EntityID: &id, IPAddress: c.ClientIP(), After: d})
	common.OK(c, http.StatusOK, "Delivery updated.", map[string]interface{}{"id": id, "net_quantity": money.FormatQuantity(d.net)})
}

func (s *Service) transitionDelivery(c *gin.Context, to string, roles ...string) {
	actor := common.MustActor(c)
	if !access.Require(c, roles...) {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("deliveryId"), "deliveryId")
	if !ok {
		return
	}
	var body struct {
		Comments string `json:"comments"`
	}
	_ = c.ShouldBindJSON(&body)
	ctx := c.Request.Context()
	var from string
	if err := s.pool.QueryRow(ctx, `SELECT status FROM delivery_records WHERE id=$1 AND company_id=$2`, id, companyID).Scan(&from); err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Delivery not found.", nil)
		return
	}
	allowed := map[string]string{"DRAFT": "SUBMITTED", "SUBMITTED": "VERIFIED", "REJECTED": "VERIFIED"}
	if to == "SUBMITTED" && from != "DRAFT" {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Only draft deliveries can be submitted.", nil)
		return
	}
	if (to == "VERIFIED" || to == "REJECTED") && from != "SUBMITTED" && from != "REJECTED" {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Delivery must be submitted before verification.", nil)
		return
	}
	if to == "REJECTED" && allowed[from] == "" {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Delivery cannot be rejected from its current status.", nil)
		return
	}
	var verifiedBy interface{}
	var verifiedAt interface{}
	if to == "VERIFIED" {
		verifiedBy = actor.UserID
		verifiedAt = time.Now().UTC()
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE delivery_records SET status=$3, verified_by=$4, verified_at=$5,
			comments=CASE WHEN NULLIF($6,'') IS NULL THEN comments ELSE $6 END, updated_at=NOW()
		WHERE id=$1 AND company_id=$2
	`, id, companyID, to, verifiedBy, verifiedAt, body.Comments)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update delivery status.", nil)
		return
	}
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "delivery." + strings.ToLower(to), EntityType: "delivery_record", EntityID: &id, IPAddress: c.ClientIP(),
		Metadata: map[string]interface{}{"from": from, "comments": body.Comments}})
	common.OK(c, http.StatusOK, "Delivery status updated.", map[string]interface{}{"id": id, "status": to, "previous_status": from})
}

func (s *Service) SubmitDelivery(c *gin.Context) {
	s.transitionDelivery(c, "SUBMITTED", "DELIVERY_OFFICER", "COMPANY_ADMIN")
}
func (s *Service) VerifyDelivery(c *gin.Context) {
	s.transitionDelivery(c, "VERIFIED", "DELIVERY_OFFICER", "COMPANY_ADMIN", "FINANCE_MANAGER")
}
func (s *Service) RejectDelivery(c *gin.Context) {
	s.transitionDelivery(c, "REJECTED", "DELIVERY_OFFICER", "COMPANY_ADMIN")
}

type correctionValues struct {
	DeliveryDate     string `json:"delivery_date,omitempty"`
	GrossQuantity    string `json:"gross_quantity,omitempty"`
	RejectedQuantity string `json:"rejected_quantity,omitempty"`
	UnitOfMeasure    string `json:"unit_of_measure,omitempty"`
	LocationID       string `json:"location_id,omitempty"`
	QualityGrade     string `json:"quality_grade,omitempty"`
}

func (s *Service) RequestCorrection(c *gin.Context) {
	actor := common.MustActor(c)
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("deliveryId"), "deliveryId")
	if !ok {
		return
	}
	var req struct {
		Reason          string           `json:"reason"`
		CorrectedValues correctionValues `json:"corrected_values"`
	}
	if c.ShouldBindJSON(&req) != nil || strings.TrimSpace(req.Reason) == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "reason is required.", nil)
		return
	}
	ctx := c.Request.Context()
	var current deliveryView
	row := s.pool.QueryRow(ctx, deliverySelect+` WHERE d.company_id=$1 AND d.id=$2`, companyID, id)
	current, err := scanDelivery(row)
	if err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Delivery not found.", nil)
		return
	}
	if current.Status == "CANCELLED" {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Cancelled deliveries cannot be corrected.", nil)
		return
	}
	previous, _ := json.Marshal(map[string]interface{}{
		"delivery_date": current.DeliveryDate.Format(time.RFC3339), "gross_quantity": current.GrossQuantity,
		"rejected_quantity": current.RejectedQuantity, "unit_of_measure": current.UnitOfMeasure,
		"location_id": current.LocationID, "quality_grade": current.QualityGrade,
	})
	corrected, _ := json.Marshal(req.CorrectedValues)
	var corrID uuid.UUID
	err = s.pool.QueryRow(ctx, `
		INSERT INTO delivery_corrections (company_id, delivery_id, previous_values, corrected_values, reason, requested_by)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id
	`, companyID, id, previous, corrected, strings.TrimSpace(req.Reason), actor.UserID).Scan(&corrID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to request correction.", nil)
		return
	}
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "delivery.correction_requested", EntityType: "delivery_correction", EntityID: &corrID, IPAddress: c.ClientIP(), After: req})
	common.OK(c, http.StatusCreated, "Correction requested.", map[string]interface{}{"id": corrID, "status": "PENDING"})
}

func (s *Service) ListCorrections(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("deliveryId"), "deliveryId")
	if !ok {
		return
	}
	rows, err := s.pool.Query(c.Request.Context(), `
		SELECT id, reason, status, previous_values, corrected_values, requested_by, approved_by, approved_at, created_at
		FROM delivery_corrections WHERE company_id=$1 AND delivery_id=$2 ORDER BY created_at DESC
	`, companyID, id)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list corrections.", nil)
		return
	}
	defer rows.Close()
	out := []map[string]interface{}{}
	for rows.Next() {
		var cid uuid.UUID
		var reason, status string
		var prev, corrected []byte
		var requestedBy uuid.UUID
		var approvedBy *uuid.UUID
		var approvedAt *time.Time
		var created time.Time
		if err := rows.Scan(&cid, &reason, &status, &prev, &corrected, &requestedBy, &approvedBy, &approvedAt, &created); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read corrections.", nil)
			return
		}
		out = append(out, map[string]interface{}{"id": cid, "reason": reason, "status": status,
			"previous_values": json.RawMessage(prev), "corrected_values": json.RawMessage(corrected),
			"requested_by": requestedBy, "approved_by": approvedBy, "approved_at": approvedAt, "created_at": created})
	}
	common.OK(c, http.StatusOK, "ok", out)
}

func (s *Service) ApproveCorrection(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "COMPANY_ADMIN", "FINANCE_MANAGER") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("deliveryId"), "deliveryId")
	if !ok {
		return
	}
	corrID, ok := parseUUID(c, c.Param("correctionId"), "correctionId")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to start transaction.", nil)
		return
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var raw []byte
	var status string
	if err := tx.QueryRow(ctx, `SELECT corrected_values, status FROM delivery_corrections WHERE id=$1 AND company_id=$2 AND delivery_id=$3`, corrID, companyID, id).Scan(&raw, &status); err != nil {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Correction not found.", nil)
		return
	}
	if status != "PENDING" {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Correction is not pending.", nil)
		return
	}
	var vals correctionValues
	if err := json.Unmarshal(raw, &vals); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Invalid correction data.", nil)
		return
	}
	date := vals.DeliveryDate
	gross := vals.GrossQuantity
	rejected := vals.RejectedQuantity
	unit := strings.ToUpper(strings.TrimSpace(vals.UnitOfMeasure))
	locationID := vals.LocationID
	grade := vals.QualityGrade
	var net string
	if gross != "" || rejected != "" {
		if gross == "" || rejected == "" {
			common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "gross_quantity and rejected_quantity must be corrected together.", nil)
			return
		}
		g, err := money.ParseQuantity(gross)
		if err != nil {
			common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid corrected gross quantity.", nil)
			return
		}
		r, err := money.ParseQuantity(rejected)
		if err != nil {
			common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid corrected rejected quantity.", nil)
			return
		}
		n := new(big.Rat).Sub(g, r)
		if n.Sign() < 0 {
			common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Corrected rejected quantity exceeds gross quantity.", nil)
			return
		}
		net = money.FormatQuantity(n)
		gross, rejected = money.FormatQuantity(g), money.FormatQuantity(r)
	}
	var location interface{}
	if locationID != "" {
		lid, ok := parseUUID(c, locationID, "location_id")
		if !ok {
			return
		}
		var exists bool
		_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM company_locations WHERE id=$1 AND company_id=$2 AND is_active=true)`, lid, companyID).Scan(&exists)
		if !exists {
			common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Corrected location does not belong to this company.", nil)
			return
		}
		location = lid
	}
	_, err = tx.Exec(ctx, `
		UPDATE delivery_records SET
			delivery_date=COALESCE(NULLIF($3,''), delivery_date),
			gross_quantity=COALESCE(NULLIF($4,''), gross_quantity)::numeric,
			rejected_quantity=COALESCE(NULLIF($5,''), rejected_quantity)::numeric,
			net_quantity=COALESCE(NULLIF($6,''), net_quantity)::numeric,
			unit_of_measure=COALESCE(NULLIF($7,''), unit_of_measure),
			location_id=COALESCE($8, location_id),
			quality_grade=COALESCE(NULLIF($9,''), quality_grade),
			status='SUBMITTED', verified_by=NULL, verified_at=NULL, updated_at=NOW()
		WHERE id=$1 AND company_id=$2
	`, id, companyID, date, gross, rejected, net, unit, location, grade)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to apply correction.", nil)
		return
	}
	if _, err := tx.Exec(ctx, `UPDATE delivery_corrections SET status='APPROVED', approved_by=$3, approved_at=NOW() WHERE id=$1 AND company_id=$2`, corrID, companyID, actor.UserID); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to approve correction.", nil)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to commit.", nil)
		return
	}
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "delivery.correction_approved", EntityType: "delivery_correction", EntityID: &corrID, IPAddress: c.ClientIP()})
	common.OK(c, http.StatusOK, "Correction approved; delivery requires re-verification.", map[string]interface{}{"id": id, "correction_id": corrID, "status": "SUBMITTED"})
}

func (s *Service) OpenDispute(c *gin.Context) {
	actor := common.MustActor(c)
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("deliveryId"), "deliveryId")
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if c.ShouldBindJSON(&req) != nil || strings.TrimSpace(req.Reason) == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "reason is required.", nil)
		return
	}
	var disputeID uuid.UUID
	err := s.pool.QueryRow(c.Request.Context(), `
		INSERT INTO delivery_disputes (company_id, delivery_id, raised_by, reason)
		VALUES ($1,$2,$3,$4) RETURNING id
	`, companyID, id, actor.UserID, strings.TrimSpace(req.Reason)).Scan(&disputeID)
	if err != nil {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Failed to open dispute.", map[string]string{"db": dbErr(err)})
		return
	}
	common.OK(c, http.StatusCreated, "Dispute opened.", map[string]interface{}{"id": disputeID, "status": "OPEN"})
}

func (s *Service) ResolveDispute(c *gin.Context) {
	actor := common.MustActor(c)
	if !access.Require(c, "COMPANY_ADMIN", "FINANCE_MANAGER") {
		return
	}
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, c.Param("deliveryId"), "deliveryId")
	if !ok {
		return
	}
	disputeID, ok := parseUUID(c, c.Param("disputeId"), "disputeId")
	if !ok {
		return
	}
	var req struct {
		Resolution string `json:"resolution"`
	}
	_ = c.ShouldBindJSON(&req)
	tag, err := s.pool.Exec(c.Request.Context(), `
		UPDATE delivery_disputes SET status='RESOLVED', resolved_by=$4, resolved_at=NOW()
		WHERE id=$1 AND company_id=$2 AND delivery_id=$3 AND status='OPEN'
	`, disputeID, companyID, id, actor.UserID)
	if err != nil || tag.RowsAffected() == 0 {
		common.Fail(c, http.StatusNotFound, "NOT_FOUND", "Open dispute not found.", nil)
		return
	}
	_ = audit.Record(c.Request.Context(), s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role,
		Action: "delivery.dispute_resolved", EntityType: "delivery_dispute", EntityID: &disputeID, IPAddress: c.ClientIP(), After: req})
	common.OK(c, http.StatusOK, "Dispute resolved.", map[string]interface{}{"id": disputeID, "status": "RESOLVED"})
}

func (s *Service) DeliverySummary(c *gin.Context) {
	companyID, ok := companyFromContext(c)
	if !ok {
		return
	}
	rows, err := s.pool.Query(c.Request.Context(), `
		SELECT status, COUNT(*), COALESCE(SUM(net_quantity),0)::text
		FROM delivery_records WHERE company_id=$1 GROUP BY status ORDER BY status
	`, companyID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to build delivery summary.", nil)
		return
	}
	defer rows.Close()
	out := []map[string]interface{}{}
	for rows.Next() {
		var status, qty string
		var count int64
		if err := rows.Scan(&status, &count, &qty); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read delivery summary.", nil)
			return
		}
		out = append(out, map[string]interface{}{"status": status, "count": count, "total_net_quantity": qty})
	}
	common.OK(c, http.StatusOK, "ok", out)
}
