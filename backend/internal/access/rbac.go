package access

import (
	"net/http"

	"github.com/f-pay/backend/internal/common"
	"github.com/gin-gonic/gin"
)

const PlatformAdmin = "PLATFORM_ADMIN"

// HasRole reports whether the actor may perform an operation restricted to roles.
// Platform admins are allowed for all company-scoped operations.
func HasRole(actor common.Actor, roles ...string) bool {
	if actor.Role == PlatformAdmin {
		return true
	}
	for _, r := range roles {
		if actor.Role == r {
			return true
		}
	}
	return false
}

// Deny writes the standard forbidden response and aborts the request.
func Deny(c *gin.Context) {
	common.Fail(c, http.StatusForbidden, "FORBIDDEN", "You are not authorized to perform this action.", nil)
	c.Abort()
}

// Require writes a 403 and returns false when the actor lacks one of roles.
func Require(c *gin.Context, roles ...string) bool {
	actor, err := common.GetActor(c)
	if err != nil || !HasRole(actor, roles...) {
		Deny(c)
		return false
	}
	return true
}
