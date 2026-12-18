package middleware

import (
	"net/http"
	"strings"

	"github.com/f-pay/backend/internal/auth"
	"github.com/f-pay/backend/internal/common"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func RequireAuth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			common.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Missing or invalid authorization header.", nil)
			c.Abort()
			return
		}
		claims, err := auth.ParseToken(jwtSecret, strings.TrimPrefix(h, "Bearer "))
		if err != nil {
			common.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired token.", nil)
			c.Abort()
			return
		}
		uid, err := uuid.Parse(claims.UserID)
		if err != nil {
			common.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject.", nil)
			c.Abort()
			return
		}
		var cid *uuid.UUID
		if claims.CompanyID != nil && *claims.CompanyID != "" {
			id, err := uuid.Parse(*claims.CompanyID)
			if err != nil {
				common.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token company scope.", nil)
				c.Abort()
				return
			}
			cid = &id
		}
		common.SetActor(c, common.Actor{UserID: uid, CompanyID: cid, Role: claims.Role, Email: claims.Email})
		c.Next()
	}
}

func RequirePlatformAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		a, err := common.GetActor(c)
		if err != nil || a.Role != "PLATFORM_ADMIN" {
			common.Fail(c, http.StatusForbidden, "FORBIDDEN", "Platform administrator access required.", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}
