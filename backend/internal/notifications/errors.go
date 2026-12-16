// Package notifications implements the SMS notification outbox, templates and delivery worker.
package notifications

import (
	"net/http"

	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

var (
	// ErrTemplateNotFound is returned when a template does not exist in the company.
	ErrTemplateNotFound = httpx.NewError(http.StatusNotFound, "TEMPLATE_NOT_FOUND", "Notification template not found.", nil)
	// ErrTemplateConflict is returned when a template code already exists in the company.
	ErrTemplateConflict = httpx.NewError(http.StatusConflict, "TEMPLATE_EXISTS", "A template with this code already exists.", nil)
	// ErrTemplateInactive is returned when a notification references an inactive template.
	ErrTemplateInactive = httpx.NewError(http.StatusUnprocessableEntity, "TEMPLATE_INACTIVE", "This notification template is inactive.", nil)
	// ErrNotificationNotFound is returned when a notification does not exist in the company.
	ErrNotificationNotFound = httpx.NewError(http.StatusNotFound, "NOTIFICATION_NOT_FOUND", "Notification not found.", nil)
	// ErrNotRetryable is returned when a notification is not in a retryable state.
	ErrNotRetryable = httpx.NewError(http.StatusConflict, "NOTIFICATION_NOT_RETRYABLE", "Only failed notifications can be retried.", nil)
	// ErrDedupeKeyRequired is returned when an internal enqueue call has no dedupe key.
	ErrDedupeKeyRequired = httpx.NewError(http.StatusBadRequest, "DEDUPE_KEY_REQUIRED", "A dedupe key is required for event notifications.", nil)
)
