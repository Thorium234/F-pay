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
	// ErrCompanyPendingApproval is returned when the user's company is waiting for approval.
	ErrCompanyPendingApproval = httpx.NewError(http.StatusForbidden, "COMPANY_PENDING_APPROVAL", "Your company registration is waiting for approval. Sign in after the platform administrator approves it.", nil)
	// ErrNoActiveCompany is returned when a user has no active company and is not a platform admin.
	ErrNoActiveCompany = httpx.NewError(http.StatusForbidden, "NO_ACTIVE_COMPANY", "Your account has no active company. Contact your platform administrator.", nil)
	// ErrEmailExists is returned when a registration email already has an account.
	ErrEmailExists = httpx.NewError(http.StatusConflict, "EMAIL_EXISTS", "An account with this email already exists. Sign in instead.", nil)
	// ErrRegistrationNumberExists is returned when a company registration number is already used.
	ErrRegistrationNumberExists = httpx.NewError(http.StatusConflict, "REGISTRATION_NUMBER_EXISTS", "A company with this registration number already exists.", nil)
)
