package notifications

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Thorium234/F-pay/backend/internal/audit"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
	"github.com/Thorium234/F-pay/backend/internal/notifications/sms"
)

// BeginFunc starts a database transaction.
type BeginFunc func(ctx context.Context) (pgx.Tx, error)

// Deps are the collaborators of the notifications service.
type Deps struct {
	Repo        *Repository
	Provider    sms.Provider
	Logger      *slog.Logger
	BackoffBase time.Duration
	BatchSize   int
}

// Service contains SMS notification business rules.
type Service struct {
	repo        *Repository
	provider    sms.Provider
	logger      *slog.Logger
	backoffBase time.Duration
	batchSize   int
	begin       BeginFunc
	now         func() time.Time
}

// NewService creates the notifications service.
func NewService(d Deps, begin BeginFunc) *Service {
	return &Service{
		repo:        d.Repo,
		provider:    d.Provider,
		logger:      d.Logger,
		backoffBase: d.BackoffBase,
		batchSize:   d.BatchSize,
		begin:       begin,
		now:         time.Now,
	}
}

func normalizePagination(page, limit int) (int, int, error) {
	if page == 0 {
		page = 1
	}
	if limit == 0 {
		limit = 20
	}
	details := map[string]string{}
	if page < 1 {
		details["page"] = "Page must be 1 or greater."
	}
	if limit < 1 || limit > 100 {
		details["limit"] = "Limit must be between 1 and 100."
	}
	if len(details) > 0 {
		return 0, 0, httpx.Validation(details)
	}
	return page, limit, nil
}

// ListNotifications returns company notifications with pagination.
func (s *Service) ListNotifications(ctx context.Context, companyID string, page, limit int, status string) ([]Notification, int, int, int, error) {
	page, limit, err := normalizePagination(page, limit)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	status = strings.TrimSpace(status)
	if status != "" && !ValidStatus(status) {
		return nil, 0, 0, 0, httpx.Validation(map[string]string{"status": "Unsupported notification status."})
	}
	items, total, err := s.repo.ListNotifications(ctx, companyID, NotificationFilter{Status: status, Page: page, Limit: limit})
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return items, total, page, limit, nil
}

// GetNotification returns one company notification.
func (s *Service) GetNotification(ctx context.Context, companyID, id string) (Notification, error) {
	id = strings.TrimSpace(id)
	if _, err := uuid.Parse(id); err != nil {
		return Notification{}, httpx.Validation(map[string]string{"id": "Notification ID is invalid."})
	}
	return s.repo.GetNotification(ctx, companyID, id)
}

// TestInput is the request to queue a test SMS from a template.
type TestInput struct {
	CompanyID    string
	ActorID      string
	RequestID    string
	Recipient    string
	TemplateCode string
	Variables    map[string]string
}

// EnqueueInput queues an event-driven notification with a dedupe key.
type EnqueueInput struct {
	CompanyID    string
	ActorID      string
	RequestID    string
	Recipient    string
	TemplateCode string
	Variables    map[string]string
	DedupeKey    string
}

// SendTest queues a test SMS using an active template of the company.
func (s *Service) SendTest(ctx context.Context, in TestInput) (Notification, error) {
	n, _, err := s.queue(ctx, queueParams{
		companyID:    in.CompanyID,
		actorID:      in.ActorID,
		requestID:    in.RequestID,
		recipient:    in.Recipient,
		templateCode: in.TemplateCode,
		variables:    in.Variables,
		action:       "NOTIFICATION_TEST_QUEUED",
	})
	return n, err
}

// Enqueue queues a business-event notification. Repeated calls with the same
// company and dedupe key return the original notification without a new row.
func (s *Service) Enqueue(ctx context.Context, in EnqueueInput) (Notification, bool, error) {
	if strings.TrimSpace(in.DedupeKey) == "" {
		return Notification{}, false, ErrDedupeKeyRequired
	}
	key := strings.TrimSpace(in.DedupeKey)
	return s.queue(ctx, queueParams{
		companyID:    in.CompanyID,
		actorID:      in.ActorID,
		requestID:    in.RequestID,
		recipient:    in.Recipient,
		templateCode: in.TemplateCode,
		variables:    in.Variables,
		dedupeKey:    &key,
		action:       "NOTIFICATION_QUEUED",
	})
}

type queueParams struct {
	companyID    string
	actorID      string
	requestID    string
	recipient    string
	templateCode string
	variables    map[string]string
	dedupeKey    *string
	action       string
}

func (s *Service) queue(ctx context.Context, p queueParams) (Notification, bool, error) {
	phone, err := NormalizePhone(p.recipient)
	if err != nil {
		return Notification{}, false, err
	}
	code := strings.TrimSpace(p.templateCode)
	if code == "" {
		return Notification{}, false, httpx.Validation(map[string]string{"template_code": "Template is required."})
	}
	if err := ValidateTemplateCode(code); err != nil {
		return Notification{}, false, err
	}
	tpl, err := s.repo.GetTemplateByCode(ctx, nil, p.companyID, code)
	if err != nil {
		return Notification{}, false, err
	}
	if !tpl.IsActive {
		return Notification{}, false, ErrTemplateInactive
	}
	message, err := RenderTemplate(tpl.MessageTemplate, p.variables)
	if err != nil {
		return Notification{}, false, err
	}

	tx, err := s.begin(ctx)
	if err != nil {
		return Notification{}, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tplID := tpl.ID
	tplCode := tpl.TemplateCode
	tplVersion := tpl.Version
	var createdBy *string
	if p.actorID != "" {
		createdBy = &p.actorID
	}
	in := Notification{
		CompanyID:       p.companyID,
		TemplateID:      &tplID,
		TemplateCode:    &tplCode,
		TemplateVersion: &tplVersion,
		DedupeKey:       p.dedupeKey,
		Channel:         ChannelSMS,
		Recipient:       phone,
		Message:         message,
		MaxAttempts:     DefaultMaxAttempts,
		NextAttemptAt:   s.now().UTC(),
		CreatedBy:       createdBy,
	}
	n, created, err := s.repo.InsertNotification(ctx, tx, in)
	if err != nil {
		return Notification{}, false, err
	}
	if created {
		var actorID *string
		if p.actorID != "" {
			actorID = &p.actorID
		}
		companyID := p.companyID
		if err := audit.Record(ctx, tx, audit.Entry{
			CompanyID:  &companyID,
			ActorID:    actorID,
			Action:     p.action,
			EntityType: "notifications",
			EntityID:   &n.ID,
			Next: map[string]any{
				"channel":        n.Channel,
				"template_code":  tplCode,
				"recipient_mask": MaskPhone(n.Recipient),
				"status":         n.Status,
			},
			RequestID: p.requestID,
		}); err != nil {
			return Notification{}, false, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Notification{}, false, err
	}
	return n, created, nil
}

// RetryNotification requeues a failed notification for more attempts.
func (s *Service) RetryNotification(ctx context.Context, companyID, actorID, requestID, id string) (Notification, error) {
	id = strings.TrimSpace(id)
	if _, err := uuid.Parse(id); err != nil {
		return Notification{}, httpx.Validation(map[string]string{"id": "Notification ID is invalid."})
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return Notification{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	n, err := s.repo.MarkForRetry(ctx, tx, companyID, id)
	if err != nil {
		return Notification{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &companyID,
		ActorID:    &actorID,
		Action:     "NOTIFICATION_RETRY_REQUESTED",
		EntityType: "notifications",
		EntityID:   &n.ID,
		Next: map[string]any{
			"status":       n.Status,
			"max_attempts": n.MaxAttempts,
		},
		RequestID: requestID,
	}); err != nil {
		return Notification{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Notification{}, err
	}
	return n, nil
}

// ListTemplates returns company templates with pagination.
func (s *Service) ListTemplates(ctx context.Context, companyID string, page, limit int) ([]Template, int, int, int, error) {
	page, limit, err := normalizePagination(page, limit)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	items, total, err := s.repo.ListTemplates(ctx, companyID, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return items, total, page, limit, nil
}

// CreateTemplateInput describes a new template.
type CreateTemplateInput struct {
	CompanyID       string
	ActorID         string
	RequestID       string
	TemplateCode    string
	Channel         string
	MessageTemplate string
	IsActive        *bool
}

// CreateTemplate validates and stores a new company template.
func (s *Service) CreateTemplate(ctx context.Context, in CreateTemplateInput) (Template, error) {
	code := strings.TrimSpace(in.TemplateCode)
	if err := ValidateTemplateCode(code); err != nil {
		return Template{}, err
	}
	channel := strings.TrimSpace(in.Channel)
	if channel == "" {
		channel = ChannelSMS
	}
	if channel != ChannelSMS {
		return Template{}, httpx.Validation(map[string]string{"channel": "Only SMS templates are supported."})
	}
	if err := ValidateTemplateMessage(in.MessageTemplate); err != nil {
		return Template{}, err
	}
	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}
	message := strings.TrimSpace(in.MessageTemplate)

	tx, err := s.begin(ctx)
	if err != nil {
		return Template{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	created, err := s.repo.CreateTemplate(ctx, tx, Template{
		CompanyID:       in.CompanyID,
		TemplateCode:    code,
		Channel:         channel,
		MessageTemplate: message,
		IsActive:        active,
	})
	if err != nil {
		return Template{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &in.CompanyID,
		ActorID:    &in.ActorID,
		Action:     "NOTIFICATION_TEMPLATE_CREATED",
		EntityType: "notification_templates",
		EntityID:   &created.ID,
		Next:       templateAuditView(created),
		RequestID:  in.RequestID,
	}); err != nil {
		return Template{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Template{}, err
	}
	return created, nil
}

// UpdateTemplateInput describes a template update.
type UpdateTemplateInput struct {
	CompanyID       string
	ActorID         string
	RequestID       string
	ID              string
	MessageTemplate *string
	IsActive        *bool
}

// UpdateTemplate validates and updates a company template.
func (s *Service) UpdateTemplate(ctx context.Context, in UpdateTemplateInput) (Template, error) {
	id := strings.TrimSpace(in.ID)
	if _, err := uuid.Parse(id); err != nil {
		return Template{}, httpx.Validation(map[string]string{"id": "Template ID is invalid."})
	}
	if in.MessageTemplate == nil && in.IsActive == nil {
		return Template{}, httpx.Validation(map[string]string{"body": "Provide message_template or is_active."})
	}
	var message *string
	if in.MessageTemplate != nil {
		if err := ValidateTemplateMessage(*in.MessageTemplate); err != nil {
			return Template{}, err
		}
		trimmed := strings.TrimSpace(*in.MessageTemplate)
		message = &trimmed
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return Template{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	previous, err := s.repo.GetTemplateByID(ctx, tx, in.CompanyID, id)
	if err != nil {
		return Template{}, err
	}
	updated, err := s.repo.UpdateTemplate(ctx, tx, in.CompanyID, id, message, in.IsActive)
	if err != nil {
		return Template{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &in.CompanyID,
		ActorID:    &in.ActorID,
		Action:     "NOTIFICATION_TEMPLATE_UPDATED",
		EntityType: "notification_templates",
		EntityID:   &updated.ID,
		Previous:   templateAuditView(previous),
		Next:       templateAuditView(updated),
		RequestID:  in.RequestID,
	}); err != nil {
		return Template{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Template{}, err
	}
	return updated, nil
}

func templateAuditView(t Template) map[string]any {
	return map[string]any{
		"template_code":    t.TemplateCode,
		"channel":          t.Channel,
		"message_template": t.MessageTemplate,
		"is_active":        t.IsActive,
		"version":          t.Version,
	}
}

// IsNotFound reports whether err is a not-found application error.
func IsNotFound(err error) bool {
	var appErr *httpx.Error
	return errors.As(err, &appErr) && appErr.Status == 404
}
