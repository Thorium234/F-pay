// Package middleware contains shared Gin middleware for request IDs, logging and recovery.
package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

// RequestID assigns a request ID from the X-Request-ID header when valid, or a new UUID.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if _, err := uuid.Parse(id); err != nil {
			id = uuid.NewString()
		}
		httpx.SetRequestID(c, id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

// Logger logs one structured line per request without bodies or tokens.
func Logger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info("http request",
			"request_id", httpx.RequestID(c),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}
}

// Recovery converts a panic into a standard 500 response without leaking details.
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic recovered", "request_id", httpx.RequestID(c), "panic", rec)
				httpx.Fail(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "An unexpected error occurred.", nil)
			}
		}()
		c.Next()
	}
}

// NoRoute returns the standard error envelope for unknown routes.
func NoRoute() gin.HandlerFunc {
	return func(c *gin.Context) {
		httpx.Fail(c, http.StatusNotFound, "NOT_FOUND", "The requested endpoint was not found.", nil)
	}
}
