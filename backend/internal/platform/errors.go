// Package platform implements platform administrator company approval.
package platform

import (
	"net/http"

	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

var (
	// ErrCompanyNotFound is returned when a company does not exist.
	ErrCompanyNotFound = httpx.NewError(http.StatusNotFound, "COMPANY_NOT_FOUND", "Company not found.", nil)
	// ErrInvalidCompanyStatus is returned when a company is not in a pending state.
	ErrInvalidCompanyStatus = httpx.NewError(http.StatusConflict, "INVALID_COMPANY_STATUS", "Only pending companies can be approved or rejected.", nil)
)
