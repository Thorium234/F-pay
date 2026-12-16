// Package httpx defines the shared HTTP response envelope and error helpers.
package httpx

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ErrorBody is the stable error object returned to clients.
type ErrorBody struct {
	Code      string            `json:"code"`
	Details   map[string]string `json:"details,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}

// Pagination describes list pagination metadata.
type Pagination struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// Envelope is the standard response shape for every API response.
type Envelope struct {
	Success    bool        `json:"success"`
	Message    string      `json:"message,omitempty"`
	Data       any         `json:"data,omitempty"`
	Error      *ErrorBody  `json:"error,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

// Error is a typed application error with an HTTP status and stable code.
type Error struct {
	Status  int
	Code    string
	Message string
	Details map[string]string
	Cause   error
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return e.Code + ": " + e.Message + ": " + e.Cause.Error()
	}
	return e.Code + ": " + e.Message
}

func (e *Error) Unwrap() error { return e.Cause }

// NewError builds an application error.
func NewError(status int, code, message string, details map[string]string) *Error {
	return &Error{Status: status, Code: code, Message: message, Details: details}
}

// Validation builds a 422 validation error with field details.
func Validation(details map[string]string) *Error {
	return NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Validation failed.", details)
}

const requestIDKey = "request_id"

// RequestID returns the request ID stored for the current request, creating one if absent.
func RequestID(c *gin.Context) string {
	if v, ok := c.Get(requestIDKey); ok {
		if id, ok := v.(string); ok && id != "" {
			return id
		}
	}
	id := uuid.NewString()
	c.Set(requestIDKey, id)
	return id
}

// SetRequestID stores the request ID for the current request.
func SetRequestID(c *gin.Context, id string) { c.Set(requestIDKey, id) }

// OK writes a success envelope.
func OK(c *gin.Context, status int, message string, data any) {
	c.JSON(status, Envelope{Success: true, Message: message, Data: data})
}

// OKList writes a paginated success envelope.
func OKList(c *gin.Context, data any, page, limit, total int) {
	totalPages := 0
	if limit > 0 && total > 0 {
		totalPages = (total + limit - 1) / limit
	}
	c.JSON(http.StatusOK, Envelope{
		Success:    true,
		Data:       data,
		Pagination: &Pagination{Page: page, Limit: limit, Total: total, TotalPages: totalPages},
	})
}

// Fail writes an error envelope without exposing internal details.
func Fail(c *gin.Context, status int, code, message string, details map[string]string) {
	body := &ErrorBody{Code: code, Details: details}
	if status >= http.StatusInternalServerError {
		body.RequestID = RequestID(c)
	}
	c.AbortWithStatusJSON(status, Envelope{Success: false, Message: message, Error: body})
}

// FailError maps an application error to its HTTP response. Unknown errors become 500.
func FailError(c *gin.Context, err error) {
	var appErr *Error
	if errors.As(err, &appErr) {
		Fail(c, appErr.Status, appErr.Code, appErr.Message, appErr.Details)
		return
	}
	Fail(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "An unexpected error occurred.", nil)
}
