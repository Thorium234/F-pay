// Package sms defines the SMS provider abstraction and the development log adapter.
package sms

import (
	"context"
	"fmt"
	"log/slog"
)

// Message is one outbound SMS handed to a provider.
type Message struct {
	NotificationID string
	To             string
	Body           string
}

// Result is returned when a provider accepts a message for delivery.
type Result struct {
	ProviderReference string
}

// ProviderError describes a provider failure. Transient failures may be retried.
type ProviderError struct {
	Transient bool
	Code      string
	Message   string
}

func (e *ProviderError) Error() string {
	kind := "permanent"
	if e.Transient {
		kind = "transient"
	}
	return fmt.Sprintf("sms provider %s error %s: %s", kind, e.Code, e.Message)
}

// Provider is implemented by each SMS gateway adapter.
type Provider interface {
	Name() string
	Send(ctx context.Context, msg Message) (Result, error)
}

// LogProvider is a development adapter. It accepts every message and records a
// deterministic provider reference without sending real SMS.
type LogProvider struct {
	logger *slog.Logger
}

// NewLogProvider creates the development log adapter.
func NewLogProvider(logger *slog.Logger) *LogProvider {
	return &LogProvider{logger: logger}
}

// Name returns the adapter name.
func (p *LogProvider) Name() string { return "log" }

// Send accepts the message and returns a reference based on the notification ID.
// The recipient is not logged to avoid exposing personal data.
func (p *LogProvider) Send(ctx context.Context, msg Message) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, &ProviderError{Transient: true, Code: "CONTEXT_CANCELLED", Message: err.Error()}
	}
	ref := "log-" + msg.NotificationID
	p.logger.Info("sms accepted by log adapter (no real message sent)",
		"provider", "log",
		"notification_id", msg.NotificationID,
		"provider_reference", ref,
	)
	return Result{ProviderReference: ref}, nil
}
