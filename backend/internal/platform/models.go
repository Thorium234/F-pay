package platform

import "time"

// Company statuses.
const (
	StatusPending   = "PENDING"
	StatusActive    = "ACTIVE"
	StatusSuspended = "SUSPENDED"
	StatusInactive  = "INACTIVE"
)

// ValidStatus reports whether status is a supported company status.
func ValidStatus(status string) bool {
	switch status {
	case StatusPending, StatusActive, StatusSuspended, StatusInactive:
		return true
	default:
		return false
	}
}

// Company is a platform-level view of a registered company.
type Company struct {
	ID                 string
	Name               string
	RegistrationNumber *string
	Email              *string
	Phone              *string
	County             *string
	ContactPerson      *string
	Status             string
	RejectionReason    *string
	AdminName          *string
	AdminEmail         *string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// ListFilter limits a platform company list query.
type ListFilter struct {
	Status string
	Query  string
	Page   int
	Limit  int
}
