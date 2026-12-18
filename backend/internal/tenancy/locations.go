package tenancy

import (
	"net/http"
	"strings"
	"time"

	"github.com/f-pay/backend/internal/audit"
	"github.com/f-pay/backend/internal/common"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type createLocationRequest struct {
	Name         string `json:"name"`
	LocationCode string `json:"location_code"`
	LocationType string `json:"location_type"`
	Address      string `json:"address"`
	County       string `json:"county"`
}

func (s *Service) CreateLocation(c *gin.Context) {
	actor := common.MustActor(c)
	companyID, ok := CompanyIDFromContext(c)
	if !ok {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Missing company context.", nil)
		return
	}
	var req createLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.", nil)
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.LocationCode = strings.TrimSpace(req.LocationCode)
	req.LocationType = strings.ToUpper(strings.TrimSpace(req.LocationType))
	if req.Name == "" || req.LocationCode == "" {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "name and location_code are required.", nil)
		return
	}
	if req.LocationType == "" {
		req.LocationType = "FACTORY"
	}
	ctx := c.Request.Context()
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		INSERT INTO company_locations (company_id, name, location_code, location_type, address, county)
		VALUES ($1,$2,$3,$4,NULLIF($5,''),NULLIF($6,''))
		RETURNING id
	`, companyID, req.Name, req.LocationCode, req.LocationType, req.Address, req.County).Scan(&id)
	if err != nil {
		common.Fail(c, http.StatusConflict, "CONFLICT", "Failed to create location.", map[string]string{"db": err.Error()})
		return
	}
	data := map[string]interface{}{"id": id, "company_id": companyID, "name": req.Name, "location_code": req.LocationCode, "location_type": req.LocationType, "is_active": true}
	_ = audit.Record(ctx, s.pool, audit.Event{CompanyID: &companyID, ActorID: &actor.UserID, ActorRole: actor.Role, Action: "location.created", EntityType: "company_location", EntityID: &id, IPAddress: c.ClientIP(), After: data})
	common.OK(c, http.StatusCreated, "Location created.", data)
}

func (s *Service) ListLocations(c *gin.Context) {
	companyID, ok := CompanyIDFromContext(c)
	if !ok {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Missing company context.", nil)
		return
	}
	ctx := c.Request.Context()
	rows, err := s.pool.Query(ctx, `
		SELECT id, company_id, name, location_code, location_type, COALESCE(address,''), COALESCE(county,''), is_active, created_at, updated_at
		FROM company_locations WHERE company_id=$1 ORDER BY name ASC LIMIT 200
	`, companyID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list locations.", nil)
		return
	}
	defer rows.Close()
	type loc struct {
		ID           uuid.UUID `json:"id"`
		CompanyID    uuid.UUID `json:"company_id"`
		Name         string    `json:"name"`
		LocationCode string    `json:"location_code"`
		LocationType string    `json:"location_type"`
		Address      string    `json:"address"`
		County       string    `json:"county"`
		IsActive     bool      `json:"is_active"`
		CreatedAt    time.Time `json:"created_at"`
		UpdatedAt    time.Time `json:"updated_at"`
	}
	out := []loc{}
	for rows.Next() {
		var l loc
		if err := rows.Scan(&l.ID, &l.CompanyID, &l.Name, &l.LocationCode, &l.LocationType, &l.Address, &l.County, &l.IsActive, &l.CreatedAt, &l.UpdatedAt); err != nil {
			common.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to read locations.", nil)
			return
		}
		out = append(out, l)
	}
	common.OK(c, http.StatusOK, "ok", out)
}


