package agriculture

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Thorium234/F-pay/backend/internal/auth"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

// Handler exposes agriculture setup HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates the agriculture HTTP handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register attaches setup routes. All routes require a company context.
func (h *Handler) Register(
	rg *gin.RouterGroup,
	authMW gin.HandlerFunc,
	requireCompany gin.HandlerFunc,
	requireView gin.HandlerFunc,
	requireManage gin.HandlerFunc,
) {
	g := rg.Group("", authMW, requireCompany)
	g.GET("/sectors", requireView, h.listSectors)
	g.GET("/crops", requireView, h.listCrops)
	g.GET("/company/sectors", requireView, h.listCompanySectors)
	g.POST("/company/sectors", requireManage, h.enableSector)
	g.GET("/company/crops", requireView, h.listCompanyCrops)
	g.POST("/company/crops", requireManage, h.configureCrop)
	g.GET("/company/locations", requireView, h.listLocations)
	g.POST("/company/locations", requireManage, h.createLocation)
	g.GET("/company/locations/:id", requireView, h.getLocation)
	g.PATCH("/company/locations/:id", requireManage, h.updateLocation)
	g.POST("/company/locations/:id/deactivate", requireManage, h.deactivateLocation)
}

type sectorDTO struct {
	ID      string `json:"id"`
	Code    string `json:"code"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

func toSectorDTO(s Sector) sectorDTO {
	return sectorDTO{ID: s.ID, Code: s.Code, Name: s.Name, Enabled: s.Enabled}
}

func (h *Handler) listSectors(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	items, err := h.svc.ListSectors(c.Request.Context(), p.CompanyID)
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	data := make([]sectorDTO, 0, len(items))
	for _, item := range items {
		data = append(data, toSectorDTO(item))
	}
	httpx.OK(c, http.StatusOK, "", data)
}

type cropCatalogDTO struct {
	ID          string `json:"id"`
	SectorID    string `json:"sector_id"`
	SectorCode  string `json:"sector_code"`
	SectorName  string `json:"sector_name"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	DefaultUnit string `json:"default_unit"`
	Enabled     bool   `json:"enabled"`
}

func (h *Handler) listCrops(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	items, err := h.svc.ListCrops(c.Request.Context(), p.CompanyID, c.Query("sector_id"))
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	data := make([]cropCatalogDTO, 0, len(items))
	for _, item := range items {
		data = append(data, cropCatalogDTO{
			ID: item.ID, SectorID: item.SectorID, SectorCode: item.SectorCode, SectorName: item.SectorName,
			Code: item.Code, Name: item.Name, DefaultUnit: item.DefaultUnit, Enabled: item.Enabled,
		})
	}
	httpx.OK(c, http.StatusOK, "", data)
}

type enableSectorRequest struct {
	SectorID string `json:"sector_id"`
}

func (h *Handler) enableSector(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req enableSectorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	sector, err := h.svc.EnableSector(c.Request.Context(), EnableSectorInput{
		CompanyID: p.CompanyID, ActorID: p.UserID, RequestID: httpx.RequestID(c), SectorID: req.SectorID,
	})
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusCreated, "Sector enabled.", toSectorDTO(sector))
}

type companySectorDTO struct {
	SectorID  string `json:"sector_id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

func (h *Handler) listCompanySectors(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	items, err := h.svc.ListCompanySectors(c.Request.Context(), p.CompanyID)
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	data := make([]companySectorDTO, 0, len(items))
	for _, item := range items {
		data = append(data, companySectorDTO{
			SectorID: item.SectorID, Code: item.Code, Name: item.Name,
			CreatedAt: item.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	httpx.OK(c, http.StatusOK, "", data)
}

type configureCropRequest struct {
	CropID        string `json:"crop_id"`
	LocalName     string `json:"local_name"`
	UnitOfMeasure string `json:"unit_of_measure"`
}

type companyCropDTO struct {
	ID            string  `json:"id"`
	CropID        string  `json:"crop_id"`
	SectorID      string  `json:"sector_id"`
	SectorCode    string  `json:"sector_code"`
	Code          string  `json:"code"`
	Name          string  `json:"name"`
	LocalName     *string `json:"local_name"`
	DisplayName   string  `json:"display_name"`
	UnitOfMeasure string  `json:"unit_of_measure"`
	IsActive      bool    `json:"is_active"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

func toCompanyCropDTO(c CompanyCrop) companyCropDTO {
	display := c.Name
	if c.LocalName != nil && strings.TrimSpace(*c.LocalName) != "" {
		display = strings.TrimSpace(*c.LocalName)
	}
	return companyCropDTO{
		ID: c.ID, CropID: c.CropID, SectorID: c.SectorID, SectorCode: c.SectorCode,
		Code: c.Code, Name: c.Name, LocalName: c.LocalName, DisplayName: display,
		UnitOfMeasure: c.UnitOfMeasure, IsActive: c.IsActive,
		CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: c.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (h *Handler) configureCrop(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req configureCropRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	view, err := h.svc.ConfigureCrop(c.Request.Context(), ConfigureCropInput{
		CompanyID: p.CompanyID, ActorID: p.UserID, RequestID: httpx.RequestID(c),
		CropID: req.CropID, LocalName: req.LocalName, UnitOfMeasure: req.UnitOfMeasure,
	})
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusCreated, "Crop configured.", toCompanyCropDTO(view))
}

func (h *Handler) listCompanyCrops(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	items, err := h.svc.ListCompanyCrops(c.Request.Context(), p.CompanyID)
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	data := make([]companyCropDTO, 0, len(items))
	for _, item := range items {
		data = append(data, toCompanyCropDTO(item))
	}
	httpx.OK(c, http.StatusOK, "", data)
}

type locationDTO struct {
	ID           string  `json:"id"`
	ParentID     *string `json:"parent_id"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	LocationType string  `json:"location_type"`
	County       *string `json:"county"`
	Address      *string `json:"address"`
	IsActive     bool    `json:"is_active"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
}

func toLocationDTO(l Location) locationDTO {
	return locationDTO{
		ID: l.ID, ParentID: l.ParentID, Code: l.Code, Name: l.Name, LocationType: l.LocationType,
		County: l.County, Address: l.Address, IsActive: l.IsActive,
		CreatedAt: l.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: l.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (h *Handler) listLocations(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	onlyActive := strings.EqualFold(strings.TrimSpace(c.Query("active_only")), "true")
	items, err := h.svc.ListLocations(c.Request.Context(), p.CompanyID, onlyActive)
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	data := make([]locationDTO, 0, len(items))
	for _, item := range items {
		data = append(data, toLocationDTO(item))
	}
	httpx.OK(c, http.StatusOK, "", data)
}

func (h *Handler) getLocation(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	item, err := h.svc.GetLocation(c.Request.Context(), p.CompanyID, c.Param("id"))
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "", toLocationDTO(item))
}

type createLocationRequest struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	LocationType string `json:"location_type"`
	ParentID     string `json:"parent_id"`
	County       string `json:"county"`
	Address      string `json:"address"`
}

func (h *Handler) createLocation(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req createLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	view, err := h.svc.CreateLocation(c.Request.Context(), CreateLocationInput{
		CompanyID: p.CompanyID, ActorID: p.UserID, RequestID: httpx.RequestID(c),
		Code: req.Code, Name: req.Name, LocationType: req.LocationType,
		ParentID: req.ParentID, County: req.County, Address: req.Address,
	})
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusCreated, "Location created.", toLocationDTO(view))
}

type updateLocationRequest struct {
	Code         *string `json:"code"`
	Name         *string `json:"name"`
	LocationType *string `json:"location_type"`
	ParentID     *string `json:"parent_id"`
	County       *string `json:"county"`
	Address      *string `json:"address"`
}

func (h *Handler) updateLocation(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req updateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	view, err := h.svc.UpdateLocation(c.Request.Context(), UpdateLocationInput{
		CompanyID: p.CompanyID, ActorID: p.UserID, RequestID: httpx.RequestID(c), ID: c.Param("id"),
		Code: req.Code, Name: req.Name, LocationType: req.LocationType,
		ParentID: req.ParentID, County: req.County, Address: req.Address,
	})
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Location updated.", toLocationDTO(view))
}

func (h *Handler) deactivateLocation(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	view, err := h.svc.DeactivateLocation(c.Request.Context(), p.CompanyID, p.UserID, httpx.RequestID(c), c.Param("id"))
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Location deactivated.", toLocationDTO(view))
}
