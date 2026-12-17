package farmers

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

// Handler exposes the farmer HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates the farmers HTTP handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register attaches farmer routes. Every route requires authentication, a
// company context, and the matching role permission.
func (h *Handler) Register(
	rg *gin.RouterGroup,
	authMW gin.HandlerFunc,
	requireCompany gin.HandlerFunc,
	requireView gin.HandlerFunc,
	requireManage gin.HandlerFunc,
	requireBankView gin.HandlerFunc,
	requireBankManage gin.HandlerFunc,
) {
	f := rg.Group("/farmers", authMW, requireCompany)
	f.GET("", requireView, h.list)
	f.POST("", requireManage, h.register)
	f.POST("/check-duplicate", requireManage, h.checkDuplicate)
	f.GET("/:id", requireView, h.get)
	f.PATCH("/:id", requireManage, h.update)
	f.POST("/:id/deactivate", requireManage, h.deactivate)
	f.GET("/:id/bank-accounts", requireBankView, h.listBankAccounts)
	f.POST("/:id/bank-accounts", requireBankManage, h.addBankAccount)
	f.PATCH("/:id/bank-accounts/:accountId", requireBankManage, h.updateBankAccount)
	f.POST("/:id/bank-accounts/:accountId/verify", requireBankManage, h.verifyBankAccount)
	f.POST("/:id/bank-accounts/:accountId/set-primary", requireBankManage, h.setPrimaryBankAccount)
}

type farmerDTO struct {
	FarmerID          string  `json:"farmer_id"`
	CompanyFarmerID   string  `json:"company_farmer_id"`
	FarmerNumber      string  `json:"farmer_number"`
	FirstName         string  `json:"first_name"`
	MiddleName        *string `json:"middle_name"`
	LastName          string  `json:"last_name"`
	FullName          string  `json:"full_name"`
	PrimaryPhone      *string `json:"primary_phone"`
	SecondaryPhone    *string `json:"secondary_phone"`
	DateOfBirth       *string `json:"date_of_birth"`
	Gender            *string `json:"gender"`
	Status            string  `json:"status"`
	RegistrationDate  string  `json:"registration_date"`
	AssignedOfficerID *string `json:"assigned_officer_id"`
	CreatedAt         string  `json:"created_at"`
	UpdatedAt         string  `json:"updated_at"`
}

func toFarmerDTO(v FarmerView) farmerDTO {
	fullName := v.FirstName
	if v.MiddleName != nil && strings.TrimSpace(*v.MiddleName) != "" {
		fullName += " " + strings.TrimSpace(*v.MiddleName)
	}
	fullName += " " + v.LastName
	return farmerDTO{
		FarmerID:          v.FarmerID,
		CompanyFarmerID:   v.CompanyFarmerID,
		FarmerNumber:      v.FarmerNumber,
		FirstName:         v.FirstName,
		MiddleName:        v.MiddleName,
		LastName:          v.LastName,
		FullName:          fullName,
		PrimaryPhone:      v.PrimaryPhone,
		SecondaryPhone:    v.SecondaryPhone,
		DateOfBirth:       formatDate(v.DateOfBirth),
		Gender:            v.Gender,
		Status:            v.Status,
		RegistrationDate:  v.RegistrationDate.UTC().Format("2006-01-02"),
		AssignedOfficerID: v.AssignedOfficerID,
		CreatedAt:         v.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:         v.UpdatedAt.UTC().Format(time.RFC3339),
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

func (h *Handler) list(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	page, limit := parsePageQuery(c)
	if err := paginationValidation(page, limit); err != nil {
		httpx.FailError(c, err)
		return
	}
	items, total, page, limit, err := h.svc.List(c.Request.Context(), p.CompanyID, page, limit, c.Query("q"), c.Query("status"))
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	data := make([]farmerDTO, 0, len(items))
	for _, v := range items {
		data = append(data, toFarmerDTO(v))
	}
	httpx.OKList(c, data, page, limit, total)
}

func (h *Handler) get(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	v, err := h.svc.Get(c.Request.Context(), p.CompanyID, c.Param("id"))
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "", toFarmerDTO(v))
}

type registerRequest struct {
	FirstName      string `json:"first_name"`
	MiddleName     string `json:"middle_name"`
	LastName       string `json:"last_name"`
	PrimaryPhone   string `json:"primary_phone"`
	SecondaryPhone string `json:"secondary_phone"`
	DateOfBirth    string `json:"date_of_birth"`
	Gender         string `json:"gender"`
	FarmerNumber   string `json:"farmer_number"`
}

func (h *Handler) register(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	v, err := h.svc.Register(c.Request.Context(), RegisterInput{
		CompanyID:      p.CompanyID,
		ActorID:        p.UserID,
		RequestID:      httpx.RequestID(c),
		FirstName:      req.FirstName,
		MiddleName:     req.MiddleName,
		LastName:       req.LastName,
		PrimaryPhone:   req.PrimaryPhone,
		SecondaryPhone: req.SecondaryPhone,
		DateOfBirth:    req.DateOfBirth,
		Gender:         req.Gender,
		FarmerNumber:   req.FarmerNumber,
	})
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusCreated, "Farmer registered.", toFarmerDTO(v))
}

type updateRequest struct {
	FirstName      *string `json:"first_name"`
	MiddleName     *string `json:"middle_name"`
	LastName       *string `json:"last_name"`
	PrimaryPhone   *string `json:"primary_phone"`
	SecondaryPhone *string `json:"secondary_phone"`
	DateOfBirth    *string `json:"date_of_birth"`
	Gender         *string `json:"gender"`
	Reason         string  `json:"reason"`
}

func (h *Handler) update(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req updateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	v, err := h.svc.Update(c.Request.Context(), UpdateInput{
		CompanyID:      p.CompanyID,
		ActorID:        p.UserID,
		RequestID:      httpx.RequestID(c),
		ID:             c.Param("id"),
		FirstName:      req.FirstName,
		MiddleName:     req.MiddleName,
		LastName:       req.LastName,
		PrimaryPhone:   req.PrimaryPhone,
		SecondaryPhone: req.SecondaryPhone,
		DateOfBirth:    req.DateOfBirth,
		Gender:         req.Gender,
		Reason:         req.Reason,
	})
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Farmer updated.", toFarmerDTO(v))
}

type deactivateRequest struct {
	Reason string `json:"reason"`
}

func (h *Handler) deactivate(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req deactivateRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	v, err := h.svc.Deactivate(c.Request.Context(), p.CompanyID, p.UserID, httpx.RequestID(c), c.Param("id"), req.Reason)
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Farmer deactivated.", toFarmerDTO(v))
}

type checkDuplicateRequest struct {
	PrimaryPhone string `json:"primary_phone"`
}

type checkDuplicateResponse struct {
	HasDuplicate bool        `json:"has_duplicate"`
	Matches      []farmerDTO `json:"matches"`
}

func (h *Handler) checkDuplicate(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req checkDuplicateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	matches, err := h.svc.CheckDuplicate(c.Request.Context(), p.CompanyID, req.PrimaryPhone)
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	data := make([]farmerDTO, 0, len(matches))
	for _, v := range matches {
		data = append(data, toFarmerDTO(v))
	}
	httpx.OK(c, http.StatusOK, "", checkDuplicateResponse{HasDuplicate: len(data) > 0, Matches: data})
}
