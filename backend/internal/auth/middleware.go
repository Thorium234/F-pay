package auth

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Thorium234/F-pay/backend/internal/access"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

const principalKey = "auth_principal"

// Authenticate is middleware that requires a valid access token.
func (s *Service) AuthenticateMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			httpx.FailError(c, ErrUnauthorized)
			return
		}
		principal, err := s.Authenticate(c.Request.Context(), strings.TrimSpace(parts[1]))
		if err != nil {
			httpx.FailError(c, err)
			return
		}
		c.Set(principalKey, principal)
		c.Next()
	}
}

// RequireCompany rejects tokens that do not carry a company context.
func RequireCompany() gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := PrincipalFrom(c)
		if !ok || p.CompanyID == "" {
			httpx.FailError(c, httpx.NewError(403, "COMPANY_CONTEXT_REQUIRED", "Select a company before using this endpoint.", nil))
			return
		}
		c.Next()
	}
}

// RequirePermission checks the role permission loaded from the database.
func RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := PrincipalFrom(c)
		if !ok || p.CompanyID == "" {
			httpx.FailError(c, ErrUnauthorized)
			return
		}
		if !access.HasPermission(p.Role, permission) {
			httpx.FailError(c, ErrForbidden)
			return
		}
		c.Next()
	}
}

// RequirePlatformAdmin rejects callers that are not platform administrators.
func RequirePlatformAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := PrincipalFrom(c)
		if !ok {
			httpx.FailError(c, ErrUnauthorized)
			return
		}
		if !p.IsPlatformAdmin {
			httpx.FailError(c, ErrForbidden)
			return
		}
		c.Next()
	}
}

// PrincipalFrom returns the authenticated principal stored in the Gin context.
func PrincipalFrom(c *gin.Context) (Principal, bool) {
	v, ok := c.Get(principalKey)
	if !ok {
		return Principal{}, false
	}
	p, ok := v.(Principal)
	return p, ok
}

// WithPrincipal attaches a principal to a context (used by tests).
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalCtxKey{}, p)
}

type principalCtxKey struct{}
