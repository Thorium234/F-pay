// Package auth implements authentication, session tokens and company authorization.
package auth

import (
	"net/http"

	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

var (
	// ErrInvalidCredentials is returned when email or password does not match.
	ErrInvalidCredentials = httpx.NewError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password.", nil)
	// ErrAccountInactive is returned when the user account is disabled.
	ErrAccountInactive = httpx.NewError(http.StatusForbidden, "ACCOUNT_INACTIVE", "This account is inactive.", nil)
	// ErrUnauthorized is returned when a token or session is missing or invalid.
	ErrUnauthorized = httpx.NewError(http.StatusUnauthorized, "UNAUTHORIZED", "Authentication is required.", nil)
	// ErrInvalidToken is returned when a refresh token cannot be used.
	ErrInvalidToken = httpx.NewError(http.StatusUnauthorized, "INVALID_REFRESH_TOKEN", "Your session has expired. Please sign in again.", nil)
	// ErrForbidden is returned when the user cannot access the requested company.
	ErrForbidden = httpx.NewError(http.StatusForbidden, "FORBIDDEN", "You are not authorized to perform this action.", nil)
	// ErrCompanyNotFound is returned when a requested company is not available to the user.
	ErrCompanyNotFound = httpx.NewError(http.StatusForbidden, "COMPANY_ACCESS_DENIED", "You do not have access to this company.", nil)
)
