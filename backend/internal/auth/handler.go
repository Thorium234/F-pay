package auth

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Thorium234/F-pay/backend/internal/config"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

// Handler exposes the HTTP auth endpoints.
type Handler struct {
	svc     *Service
	limiter *RateLimiter
}

// NewHandler creates the auth HTTP handler.
func NewHandler(svc *Service, cfg config.Config) *Handler {
	return &Handler{svc: svc, limiter: NewRateLimiter(cfg.LoginRateLimitPerMin, time.Minute)}
}

// Register attaches the auth routes. Public routes need no token; protected
// routes use the auth middleware.
func (h *Handler) Register(public, protected *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	public.POST("/auth/login", h.login)
	public.POST("/auth/register-company", h.registerCompany)
	public.POST("/auth/refresh", h.refresh)
	public.POST("/auth/logout", h.logout)
	protected.POST("/auth/select-company", authMiddleware, h.selectCompany)
	protected.GET("/auth/me", authMiddleware, h.me)
	protected.GET("/auth/me/permissions", authMiddleware, h.permissions)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) login(c *gin.Context) {
	if !h.limiter.Allow("login:" + c.ClientIP()) {
		httpx.Fail(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many login attempts. Try again shortly.", nil)
		return
	}
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	result, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Login successful.", result)
}

type registerCompanyRequest struct {
	CompanyName        string `json:"company_name"`
	RegistrationNumber string `json:"registration_number"`
	County             string `json:"county"`
	ContactPerson      string `json:"contact_person"`
	CompanyEmail       string `json:"company_email"`
	CompanyPhone       string `json:"company_phone"`
	FullName           string `json:"full_name"`
	Email              string `json:"email"`
	Password           string `json:"password"`
}

func (h *Handler) registerCompany(c *gin.Context) {
	if !h.limiter.Allow("register:" + c.ClientIP()) {
		httpx.Fail(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many registration attempts. Try again shortly.", nil)
		return
	}
	var req registerCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	result, err := h.svc.RegisterCompany(c.Request.Context(), RegisterCompanyInput{
		CompanyName:        req.CompanyName,
		RegistrationNumber: req.RegistrationNumber,
		County:             req.County,
		ContactPerson:      req.ContactPerson,
		CompanyEmail:       req.CompanyEmail,
		CompanyPhone:       req.CompanyPhone,
		FullName:           req.FullName,
		Email:              req.Email,
		Password:           req.Password,
		RequestID:          httpx.RequestID(c),
	})
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusCreated, "Company registered. It is waiting for approval.", result)
}

type selectCompanyRequest struct {
	CompanyID    string `json:"company_id"`
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) selectCompany(c *gin.Context) {
	p, _ := PrincipalFrom(c)
	var req selectCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	result, err := h.svc.SelectCompany(c.Request.Context(), p.UserID, req.CompanyID, req.RefreshToken)
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Company selected.", result)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	pair, err := h.svc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Session refreshed.", pair)
}

func (h *Handler) logout(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailError(c, httpx.Validation(map[string]string{"body": "Request body must be valid JSON."}))
		return
	}
	if err := h.svc.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "Logged out.", nil)
}

func (h *Handler) me(c *gin.Context) {
	p, _ := PrincipalFrom(c)
	result, err := h.svc.Me(c.Request.Context(), p)
	if err != nil {
		httpx.FailError(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, "", result)
}

func (h *Handler) permissions(c *gin.Context) {
	p, _ := PrincipalFrom(c)
	if p.CompanyID == "" {
		httpx.FailError(c, httpx.NewError(http.StatusForbidden, "COMPANY_CONTEXT_REQUIRED", "Select a company before using this endpoint.", nil))
		return
	}
	httpx.OK(c, http.StatusOK, "", PermissionsResult{
		CompanyID:   p.CompanyID,
		Roles:       []string{p.Role},
		Permissions: permissionsOrEmpty(p.Permissions),
	})
}

func permissionsOrEmpty(p []string) []string {
	if p == nil {
		return []string{}
	}
	return p
}

// BearerToken extracts a bearer token from an Authorization header value.
func BearerToken(header string) string {
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
