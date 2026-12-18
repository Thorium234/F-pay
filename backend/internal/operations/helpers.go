package operations

import (
	"net/http"

	"github.com/f-pay/backend/internal/common"
	"github.com/f-pay/backend/internal/tenancy"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func companyFromContext(c *gin.Context) (uuid.UUID, bool) {
	id, ok := tenancy.CompanyIDFromContext(c)
	if !ok {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Missing company context.", nil)
	}
	return id, ok
}

func parseUUID(c *gin.Context, value, field string) (uuid.UUID, bool) {
	id, err := uuid.Parse(value)
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid "+field+".", map[string]string{field: "invalid uuid"})
		return uuid.Nil, false
	}
	return id, true
}

func dbErr(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if len(msg) > 240 {
		msg = msg[:240] + "..."
	}
	return msg
}
