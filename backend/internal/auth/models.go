package auth

import "time"

// User is an authenticated platform user.
type User struct {
	ID              string
	FullName        string
	Email           string
	Phone           *string
	PasswordHash    string
	IsActive        bool
	IsPlatformAdmin bool
}

// Membership links a user to a company with a role.
type Membership struct {
	CompanyID   string
	CompanyName string
	Role        string
}

// RefreshRecord is a stored refresh token.
type RefreshRecord struct {
	ID         string
	UserID     string
	CompanyID  *string
	TokenHash  string
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	ReplacedBy *string
}

// Principal is the authenticated caller resolved from an access token.
type Principal struct {
	UserID          string
	FullName        string
	Email           string
	IsPlatformAdmin bool
	CompanyID       string
	CompanyName     string
	Role            string
	Permissions     []string
}

// UserDTO is the public user shape returned by the API.
type UserDTO struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
}

// CompanyDTO is the public company shape returned by the API.
type CompanyDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// LoginResult is returned by a successful login.
type LoginResult struct {
	User            UserDTO      `json:"user"`
	Companies       []CompanyDTO `json:"companies"`
	IsPlatformAdmin bool         `json:"is_platform_admin"`
	AccessToken     string       `json:"access_token"`
	RefreshToken    string       `json:"refresh_token"`
	ExpiresIn       int          `json:"expires_in"`
}

// SelectCompanyResult is returned when a company context is selected.
type SelectCompanyResult struct {
	Company      CompanyDTO `json:"company"`
	AccessToken  string     `json:"access_token"`
	RefreshToken string     `json:"refresh_token"`
	ExpiresIn    int        `json:"expires_in"`
}

// TokenPair is returned when a refresh token is rotated.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// MeResult describes the current user and company context.
type MeResult struct {
	User            UserDTO      `json:"user"`
	Companies       []CompanyDTO `json:"companies"`
	IsPlatformAdmin bool         `json:"is_platform_admin"`
	CurrentCompany  *CompanyDTO  `json:"current_company,omitempty"`
	Role            string       `json:"role,omitempty"`
}

// RegisterCompanyResult is returned when a company submits a registration.
type RegisterCompanyResult struct {
	CompanyID   string `json:"company_id"`
	CompanyName string `json:"company_name"`
	Status      string `json:"status"`
	AdminEmail  string `json:"admin_email"`
}

// PermissionsResult is returned by GET /auth/me/permissions.
type PermissionsResult struct {
	CompanyID   string   `json:"company_id"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}
