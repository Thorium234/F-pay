package notifications

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Thorium234/F-pay/backend/internal/auth"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

// Handler exposes the notification HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates the notifications HTTP handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register attaches notification routes. Every route requires authentication,
// a company context, and the matching role permission.
func (h *Handler) Register(
	rg *gin.RouterGroup,
	authMW gin.HandlerFunc,
	requireCompany gin.HandlerFunc,
	requireView gin.HandlerFunc,
	requireManage gin.HandlerFunc,
) {
	n := rg.Group("/notifications", authMW, requireCompany)
	n.GET("", requireView, h.listNotifications)
	n.GET("/:id", requireView, h.getNotification)
	n.POST("/test", requireManage, h.sendTest)
	n.POST("/:id/retry", requireManage, h.retryNotification)

	t := rg.Group("/notification-templates", authMW, requireCompany)
	t.GET("", requireView, h.listTemplates)
	t.POST("", requireManage, h.createTemplate)
	t.PATCH("/:id", requireManage, h.updateTemplate)
}

type notificationDTO struct {
	ID                string  `json:"id"`
	TemplateCode      *string `json:"template_code"`
	TemplateVersion   *int    `json:"template_version"`
	Channel           string  `json:"channel"`
	RecipientMasked   string  `json:"recipient_masked"`
	Message           string  `json:"message"`
	Status            string  `json:"status"`
	AttemptCount      int     `json:"attempt_count"`
	MaxAttempts       int     `json:"max_attempts"`
	FailureReason     *string `json:"failure_reason"`
	ProviderReference *string `json:"provider_reference"`
	NextAttemptAt     string  `json:"next_attempt_at"`
	SentAt            *string `json:"sent_at"`
	DeliveredAt       *string `json:"delivered_at"`
	CreatedAt         string  `json:"created_at"`
	UpdatedAt         string  `json:"updated_at"`
}

type templateDTO struct {
	ID              string `json:"id"`
	TemplateCode    string `json:"template_code"`
	Channel         string `json:"channel"`
	MessageTemplate string `json:"message_template"`
	IsActive        bool   `json:"is_active"`
	Version         int    `json:"version"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

func toNotificationDTO(n Notification) notificationDTO {
	return notificationDTO{
		ID:                n.ID,
		TemplateCode:      n.TemplateCode,
		TemplateVersion:   n.TemplateVersion,
		Channel:           n.Channel,
		RecipientMasked:   MaskPhone(n.Recipient),
		Message:           n.Message,
		Status:            n.Status,
		AttemptCount:      n.AttemptCount,
		MaxAttempts:       n.MaxAttempts,
		FailureReason:     n.FailureReason,
		ProviderReference: n.ProviderReference,
		NextAttemptAt:     n.NextAttemptAt.UTC().Format(time.RFC3339),
		SentAt:            formatTimePtr(n.SentAt),
		DeliveredAt:       formatTimePtr(n.DeliveredAt),
		CreatedAt:         n.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:         n.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toTemplateDTO(t Template) templateDTO {
	return templateDTO{
		ID:              t.ID,
		TemplateCode:    t.TemplateCode,
		Channel:         t.Channel,
		MessageTemplate: t.MessageTemplate,
		IsActive:        t.IsActive,
		Version:         t.Version,
		CreatedAt:       t.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:       t.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func formatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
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

func (h *Handler) listNotifications(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	page, limit := parsePageQuery(c)
	if err := paginationValidation(page, limit); err != nil {
		httpx.FailError(c, err)
		return
	}
	items, total, page, limit, err := h.svc.ListNotifications(c.Request.Context(), p.CompanyID, page, limit, c.Query("status"))
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	data := make([]notificationDTO, 0, len(items))
	for _, n := range items {
		data = append(data, toNotificationDTO(n))
	}
	httpx.OKList(c, data, page, limit, total)
}

func (h *Handler) getNotification(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	n, err := h.svc.GetNotification(c.Request.Context(), p.CompanyID, c.Param("id"))
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "", toNotificationDTO(n))
}

type sendTestRequest struct {
	Recipient    string            `json:"recipient"`
	TemplateCode string            `json:"template_code"`
	Variables    map[string]string `json:"variables"`
}

func (h *Handler) sendTest(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req sendTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	n, err := h.svc.SendTest(c.Request.Context(), TestInput{
		CompanyID:    p.CompanyID,
		ActorID:      p.UserID,
		RequestID:    httpx.RequestID(c),
		Recipient:    req.Recipient,
		TemplateCode: req.TemplateCode,
		Variables:    req.Variables,
	})
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusAccepted, "Test notification queued.", toNotificationDTO(n))
}

func (h *Handler) retryNotification(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	n, err := h.svc.RetryNotification(c.Request.Context(), p.CompanyID, p.UserID, httpx.RequestID(c), c.Param("id"))
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Notification queued for retry.", toNotificationDTO(n))
}

func (h *Handler) listTemplates(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	page, limit := parsePageQuery(c)
	if err := paginationValidation(page, limit); err != nil {
		httpx.FailError(c, err)
		return
	}
	items, total, page, limit, err := h.svc.ListTemplates(c.Request.Context(), p.CompanyID, page, limit)
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	data := make([]templateDTO, 0, len(items))
	for _, t := range items {
		data = append(data, toTemplateDTO(t))
	}
	httpx.OKList(c, data, page, limit, total)
}

type createTemplateRequest struct {
	TemplateCode    string `json:"template_code"`
	Channel         string `json:"channel"`
	MessageTemplate string `json:"message_template"`
	IsActive        *bool  `json:"is_active"`
}

func (h *Handler) createTemplate(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req createTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	t, err := h.svc.CreateTemplate(c.Request.Context(), CreateTemplateInput{
		CompanyID:       p.CompanyID,
		ActorID:         p.UserID,
		RequestID:       httpx.RequestID(c),
		TemplateCode:    req.TemplateCode,
		Channel:         req.Channel,
		MessageTemplate: req.MessageTemplate,
		IsActive:        req.IsActive,
	})
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusCreated, "Template created.", toTemplateDTO(t))
}

type updateTemplateRequest struct {
	MessageTemplate *string `json:"message_template"`
	IsActive        *bool   `json:"is_active"`
}

func (h *Handler) updateTemplate(c *gin.Context) {
	p, _ := auth.PrincipalFrom(c)
	var req updateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	t, err := h.svc.UpdateTemplate(c.Request.Context(), UpdateTemplateInput{
		CompanyID:       p.CompanyID,
		ActorID:         p.UserID,
		RequestID:       httpx.RequestID(c),
		ID:              c.Param("id"),
		MessageTemplate: req.MessageTemplate,
		IsActive:        req.IsActive,
	})
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Template updated.", toTemplateDTO(t))
}
