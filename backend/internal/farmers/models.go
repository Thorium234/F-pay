// Package farmers implements farmer registration, search and company-farmer relationships.
package farmers

import "time"

// Company-farmer relationship statuses.
const (
	StatusActive        = "ACTIVE"
	StatusInactive      = "INACTIVE"
	StatusSuspended     = "SUSPENDED"
	StatusPendingVerify = "PENDING_VERIFICATION"
)

// ValidStatus reports whether status is a supported farmer status.
func ValidStatus(status string) bool {
	switch status {
	case StatusActive, StatusInactive, StatusSuspended, StatusPendingVerify:
		return true
	default:
		return false
	}
}

// Farmer is the global farmer identity row.
type Farmer struct {
	ID             string
	FirstName      string
	MiddleName     *string
	LastName       string
	DateOfBirth    *time.Time
	PrimaryPhone   *string
	SecondaryPhone *string
	Gender         *string
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// CompanyFarmer connects a global farmer identity to one company.
type CompanyFarmer struct {
	ID                string
	CompanyID         string
	FarmerID          string
	FarmerNumber      string
	RegistrationDate  time.Time
	AssignedOfficerID *string
	Status            string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// FarmerView is the company-scoped view of a farmer and their relationship.
type FarmerView struct {
	CompanyFarmerID   string
	FarmerID          string
	FarmerNumber      string
	FirstName         string
	MiddleName        *string
	LastName          string
	PrimaryPhone      *string
	SecondaryPhone    *string
	DateOfBirth       *time.Time
	Gender            *string
	Status            string
	RegistrationDate  time.Time
	AssignedOfficerID *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// ListFilter limits a company farmer list query.
type ListFilter struct {
	Query  string
	Status string
	Page   int
	Limit  int
}
