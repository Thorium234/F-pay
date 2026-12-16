package notifications

import "time"

// Notification channels supported by this module.
const (
	ChannelSMS = "SMS"
)

// Notification lifecycle statuses.
//
// QUEUED       stored, waiting for the worker
// PROCESSING   claimed by the worker and being sent
// SENT         provider accepted the message (not proof of delivery)
// DELIVERED    delivery receipt confirmed (reserved for receipt callbacks)
// FAILED       permanent provider failure
// DEAD_LETTER  retries exhausted or interrupted; needs manual review
const (
	StatusQueued     = "QUEUED"
	StatusProcessing = "PROCESSING"
	StatusSent       = "SENT"
	StatusDelivered  = "DELIVERED"
	StatusFailed     = "FAILED"
	StatusDeadLetter = "DEAD_LETTER"
)

// DefaultMaxAttempts is the default number of send attempts per notification.
const DefaultMaxAttempts = 3

// ValidStatus reports whether status is a supported notification status.
func ValidStatus(status string) bool {
	switch status {
	case StatusQueued, StatusProcessing, StatusSent, StatusDelivered, StatusFailed, StatusDeadLetter:
		return true
	default:
		return false
	}
}

// Template is a company-scoped, versioned notification template.
type Template struct {
	ID              string
	CompanyID       string
	TemplateCode    string
	Channel         string
	MessageTemplate string
	IsActive        bool
	Version         int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Notification is one stored notification intent and its delivery state.
type Notification struct {
	ID                string
	CompanyID         string
	TemplateID        *string
	TemplateCode      *string
	TemplateVersion   *int
	DedupeKey         *string
	Channel           string
	Recipient         string
	Message           string
	ProviderReference *string
	Status            string
	AttemptCount      int
	MaxAttempts       int
	NextAttemptAt     time.Time
	FailureReason     *string
	SentAt            *time.Time
	DeliveredAt       *time.Time
	CreatedBy         *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// NotificationFilter limits a notification list query.
type NotificationFilter struct {
	Status string
	Page   int
	Limit  int
}
