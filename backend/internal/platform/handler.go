package platform

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Thorium234/F-pay/backend/internal/auth"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

// Handler exposes platform administrator endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates the platform HTTP handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register attaches platform routes. Every route requires authentication and
// platform administrator access; a company context is not required.
func (h *Handler) Register(rg *gin.RouterGroup, authMW, requirePlatformAdmin gin.HandlerFunc) {
	p := rg.Group("/platform", authMW, requirePlatformAdmin)
	p.GET("/companies", h.listCompanies)
	p.POST("/companies/:id/approve", h.approve)
	p.POST("/companies/:id/reject", h.reject)
}

type companyDTO struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	RegistrationNumber *string `json:"registration_number"`
	Email              *string `json:"email"`
	Phone              *string `json:"phone"`
	County             *string `json:"county"`
	ContactPerson      *string `json:"contact_person"`
	Status             string  `json:"status"`
	RejectionReason    *string `json:"rejection_reason"`
	AdminName          *string `json:"admin_name"`
	AdminEmail         *string `json:"admin_email"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
}

func toCompanyDTO(c Company) companyDTO {
	return companyDTO{
		ID:                 c.ID,
		Name:               c.Name,
		RegistrationNumber: c.RegistrationNumber,
		Email:              c.Email,
		Phone:              c.Phone,
		County:             c.County,
		ContactPerson:      c.ContactPerson,
		Status:             c.Status,
		RejectionReason:    c.RejectionReason,
		AdminName:          c.AdminName,
		AdminEmail:         c.AdminEmail,
		CreatedAt:          c.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:          c.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func parsePageQuery(c *gin.Context) (int, int) {
	page := 0
	limit := 0
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			page = v
		} else {
			page = -1
		}
	}
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			limit = v
		} else {
			limit = -1
		}
	}
	return page, limit
}

func paginationValidation(page, limit int) error {
	details := map[string]string{}
	if page < 0 {
		details["page"] = "Page must be a number."
	}
	if limit < 0 {
		details["limit"] = "Limit must be a number."
	}
	if len(details) > 0 {
		return httpx.Validation(details)
	}
	return nil
}

func (h *Handler) listCompanies(c *gin.Context) {
	page, limit := parsePageQuery(c)
	if err := paginationValidation(page, limit); err != nil {
		httpx.FailError(c, err)
		return
	}
	items, total, page, limit, err := h.svc.List(c.Request.Context(), page, limit, c.Query("q"), c.Query("status"))
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	data := make([]companyDTO, 0, len(items))
	for _, item := range items {
		data = append(data, toCompanyDTO(item))
	}
	httpx.OKList(c, data, page, limit, total)
}

type decisionRequest struct {
	Reason string `json:"reason"`
}

func bindOptionalDecision(c *gin.Context) (decisionRequest, error) {
	var req decisionRequest
	if c.Request.ContentLength == 0 {
		return req, nil
	}
	err := c.ShouldBindJSON(&req)
	if errors.Is(err, io.EOF) {
		return decisionRequest{}, nil
	}
	return req, err
}

func (h *Handler) approve(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	req, err := bindOptionalDecision(c)
	if err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	company, err := h.svc.Approve(c.Request.Context(), p.UserID, httpx.RequestID(c), c.Param("id"), req.Reason)
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Company approved.", toCompanyDTO(company))
}

func (h *Handler) reject(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req decisionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	company, err := h.svc.Reject(c.Request.Context(), p.UserID, httpx.RequestID(c), c.Param("id"), req.Reason)
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Company rejected.", toCompanyDTO(company))
}
