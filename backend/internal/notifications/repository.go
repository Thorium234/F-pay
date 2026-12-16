package notifications

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DBTX is satisfied by *pgxpool.Pool and pgx.Tx.
type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Repository wraps tenant-scoped notification and template SQL queries.
type Repository struct {
	db DBTX
}

// NewRepository creates a notifications repository.
func NewRepository(db DBTX) *Repository { return &Repository{db: db} }

const templateColumns = `id, company_id, template_code, channel, message_template, is_active, version, created_at, updated_at`

func scanTemplate(row interface{ Scan(dest ...any) error }) (Template, error) {
	var t Template
	err := row.Scan(&t.ID, &t.CompanyID, &t.TemplateCode, &t.Channel, &t.MessageTemplate, &t.IsActive, &t.Version, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

// ListTemplates returns company templates ordered by code with pagination.
func (r *Repository) ListTemplates(ctx context.Context, companyID string, limit, offset int) ([]Template, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM notification_templates
		WHERE company_id = $1 AND channel = 'SMS'`, companyID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count notification templates: %w", err)
	}
	rows, err := r.db.Query(ctx, `
		SELECT `+templateColumns+`
		FROM notification_templates
		WHERE company_id = $1 AND channel = 'SMS'
		ORDER BY template_code
		LIMIT $2 OFFSET $3`, companyID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list notification templates: %w", err)
	}
	defer rows.Close()
	out := make([]Template, 0)
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan notification template: %w", err)
		}
		out = append(out, t)
	}
	return out, total, rows.Err()
}

// GetTemplateByCode returns a company template by code and channel SMS.
func (r *Repository) GetTemplateByCode(ctx context.Context, q DBTX, companyID, code string) (Template, error) {
	if q == nil {
		q = r.db
	}
	t, err := scanTemplate(q.QueryRow(ctx, `
		SELECT `+templateColumns+`
		FROM notification_templates
		WHERE company_id = $1 AND template_code = $2 AND channel = 'SMS'`, companyID, code))
	if errors.Is(err, pgx.ErrNoRows) {
		return Template{}, ErrTemplateNotFound
	}
	if err != nil {
		return Template{}, fmt.Errorf("get notification template: %w", err)
	}
	return t, nil
}

// GetTemplateByID returns a company template by ID.
func (r *Repository) GetTemplateByID(ctx context.Context, q DBTX, companyID, id string) (Template, error) {
	if q == nil {
		q = r.db
	}
	t, err := scanTemplate(q.QueryRow(ctx, `
		SELECT `+templateColumns+`
		FROM notification_templates
		WHERE company_id = $1 AND id = $2 AND channel = 'SMS'`, companyID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Template{}, ErrTemplateNotFound
	}
	if err != nil {
		return Template{}, fmt.Errorf("get notification template by id: %w", err)
	}
	return t, nil
}

// CreateTemplate inserts a company template.
func (r *Repository) CreateTemplate(ctx context.Context, tx DBTX, t Template) (Template, error) {
	created, err := scanTemplate(tx.QueryRow(ctx, `
		INSERT INTO notification_templates (company_id, template_code, channel, message_template, is_active, version)
		VALUES ($1, $2, $3, $4, $5, 1)
		RETURNING `+templateColumns,
		t.CompanyID, t.TemplateCode, t.Channel, t.MessageTemplate, t.IsActive))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Template{}, ErrTemplateConflict
		}
		return Template{}, fmt.Errorf("create notification template: %w", err)
	}
	return created, nil
}

// UpdateTemplate updates message and/or active state and increments the version.
func (r *Repository) UpdateTemplate(ctx context.Context, tx DBTX, companyID, id string, message *string, isActive *bool) (Template, error) {
	var msgArg any
	if message != nil {
		msgArg = *message
	}
	var activeArg any
	if isActive != nil {
		activeArg = *isActive
	}
	updated, err := scanTemplate(tx.QueryRow(ctx, `
		UPDATE notification_templates
		SET message_template = COALESCE($3, message_template),
		    is_active = COALESCE($4, is_active),
		    version = version + 1,
		    updated_at = now()
		WHERE company_id = $1 AND id = $2 AND channel = 'SMS'
		RETURNING `+templateColumns, companyID, id, msgArg, activeArg))
	if errors.Is(err, pgx.ErrNoRows) {
		return Template{}, ErrTemplateNotFound
	}
	if err != nil {
		return Template{}, fmt.Errorf("update notification template: %w", err)
	}
	return updated, nil
}

const notificationColumns = `id, company_id, template_id, template_code, template_version, dedupe_key, channel, recipient, message, provider_reference, status, attempt_count, max_attempts, next_attempt_at, failure_reason, sent_at, delivered_at, created_by, created_at, updated_at`

const notificationColumnsPrefixed = `n.id, n.company_id, n.template_id, n.template_code, n.template_version, n.dedupe_key, n.channel, n.recipient, n.message, n.provider_reference, n.status, n.attempt_count, n.max_attempts, n.next_attempt_at, n.failure_reason, n.sent_at, n.delivered_at, n.created_by, n.created_at, n.updated_at`

func scanNotification(row interface{ Scan(dest ...any) error }) (Notification, error) {
	var n Notification
	err := row.Scan(&n.ID, &n.CompanyID, &n.TemplateID, &n.TemplateCode, &n.TemplateVersion, &n.DedupeKey,
		&n.Channel, &n.Recipient, &n.Message, &n.ProviderReference, &n.Status, &n.AttemptCount, &n.MaxAttempts,
		&n.NextAttemptAt, &n.FailureReason, &n.SentAt, &n.DeliveredAt, &n.CreatedBy, &n.CreatedAt, &n.UpdatedAt)
	return n, err
}

// InsertNotification stores a notification intent. With a dedupe key, an
// existing notification for the same company and key is returned instead.
func (r *Repository) InsertNotification(ctx context.Context, q DBTX, n Notification) (Notification, bool, error) {
	created, err := scanNotification(q.QueryRow(ctx, `
		INSERT INTO notifications (
			company_id, template_id, template_code, template_version, dedupe_key,
			channel, recipient, message, status, attempt_count, max_attempts, next_attempt_at, created_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 0, $10, $11, $12)
		ON CONFLICT (company_id, dedupe_key) WHERE dedupe_key IS NOT NULL DO NOTHING
		RETURNING `+notificationColumns,
		n.CompanyID, n.TemplateID, n.TemplateCode, n.TemplateVersion, n.DedupeKey,
		n.Channel, n.Recipient, n.Message, StatusQueued, n.MaxAttempts, n.NextAttemptAt, n.CreatedBy))
	if err == nil {
		return created, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Notification{}, false, fmt.Errorf("insert notification: %w", err)
	}
	if n.DedupeKey == nil {
		return Notification{}, false, fmt.Errorf("insert notification: no row returned")
	}
	existing, err := scanNotification(q.QueryRow(ctx, `
		SELECT `+notificationColumns+`
		FROM notifications
		WHERE company_id = $1 AND dedupe_key = $2`, n.CompanyID, *n.DedupeKey))
	if err != nil {
		return Notification{}, false, fmt.Errorf("load deduplicated notification: %w", err)
	}
	return existing, false, nil
}

// GetNotification returns one notification scoped to companyID.
func (r *Repository) GetNotification(ctx context.Context, companyID, id string) (Notification, error) {
	n, err := scanNotification(r.db.QueryRow(ctx, `
		SELECT `+notificationColumns+`
		FROM notifications WHERE company_id = $1 AND id = $2`, companyID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Notification{}, ErrNotificationNotFound
	}
	if err != nil {
		return Notification{}, fmt.Errorf("get notification: %w", err)
	}
	return n, nil
}

// ListNotifications returns company notifications with optional status filter and pagination.
func (r *Repository) ListNotifications(ctx context.Context, companyID string, filter NotificationFilter) ([]Notification, int, error) {
	var total int
	var err error
	if filter.Status != "" {
		err = r.db.QueryRow(ctx, `
			SELECT COUNT(*) FROM notifications WHERE company_id = $1 AND status = $2`, companyID, filter.Status).Scan(&total)
	} else {
		err = r.db.QueryRow(ctx, `
			SELECT COUNT(*) FROM notifications WHERE company_id = $1`, companyID).Scan(&total)
	}
	if err != nil {
		return nil, 0, fmt.Errorf("count notifications: %w", err)
	}

	offset := (filter.Page - 1) * filter.Limit
	var rows pgx.Rows
	if filter.Status != "" {
		rows, err = r.db.Query(ctx, `
			SELECT `+notificationColumns+`
			FROM notifications
			WHERE company_id = $1 AND status = $2
			ORDER BY created_at DESC, id DESC
			LIMIT $3 OFFSET $4`, companyID, filter.Status, filter.Limit, offset)
	} else {
		rows, err = r.db.Query(ctx, `
			SELECT `+notificationColumns+`
			FROM notifications
			WHERE company_id = $1
			ORDER BY created_at DESC, id DESC
			LIMIT $2 OFFSET $3`, companyID, filter.Limit, offset)
	}
	if err != nil {
		return nil, 0, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()
	out := make([]Notification, 0)
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan notification: %w", err)
		}
		out = append(out, n)
	}
	return out, total, rows.Err()
}

// MarkForRetry requeues a failed notification for another series of attempts.
func (r *Repository) MarkForRetry(ctx context.Context, tx DBTX, companyID, id string) (Notification, error) {
	n, err := scanNotification(tx.QueryRow(ctx, `
		UPDATE notifications
		SET status = 'QUEUED',
		    next_attempt_at = now(),
		    failure_reason = NULL,
		    max_attempts = GREATEST(max_attempts, attempt_count + 3),
		    updated_at = now()
		WHERE company_id = $1 AND id = $2 AND status IN ('FAILED', 'DEAD_LETTER')
		RETURNING `+notificationColumns, companyID, id))
	if err == nil {
		return n, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Notification{}, fmt.Errorf("mark notification for retry: %w", err)
	}
	var status string
	lookupErr := tx.QueryRow(ctx, `
		SELECT status FROM notifications WHERE company_id = $1 AND id = $2`, companyID, id).Scan(&status)
	if errors.Is(lookupErr, pgx.ErrNoRows) {
		return Notification{}, ErrNotificationNotFound
	}
	if lookupErr != nil {
		return Notification{}, fmt.Errorf("check notification status: %w", lookupErr)
	}
	return Notification{}, ErrNotRetryable
}

// ClaimDue atomically claims queued notifications that are due for sending.
func (r *Repository) ClaimDue(ctx context.Context, limit int) ([]Notification, error) {
	rows, err := r.db.Query(ctx, `
		UPDATE notifications n
		SET status = 'PROCESSING', updated_at = now()
		FROM (
			SELECT id FROM notifications
			WHERE status = 'QUEUED' AND next_attempt_at <= now()
			ORDER BY next_attempt_at, created_at
			FOR UPDATE SKIP LOCKED
			LIMIT $1
		) due
		WHERE n.id = due.id
		RETURNING `+notificationColumnsPrefixed, limit)
	if err != nil {
		return nil, fmt.Errorf("claim due notifications: %w", err)
	}
	defer rows.Close()
	out := make([]Notification, 0)
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return nil, fmt.Errorf("scan claimed notification: %w", err)
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// RequeueStale moves notifications stuck in PROCESSING back to QUEUED, or to
// DEAD_LETTER when no attempts remain. This runs once when the worker starts.
func (r *Repository) RequeueStale(ctx context.Context) (int64, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE notifications
		SET attempt_count = attempt_count + 1,
		    status = CASE WHEN attempt_count + 1 >= max_attempts THEN 'DEAD_LETTER' ELSE 'QUEUED' END,
		    failure_reason = CASE WHEN attempt_count + 1 >= max_attempts
		                          THEN 'Worker interrupted during send.'
		                          ELSE failure_reason END,
		    next_attempt_at = now(),
		    updated_at = now()
		WHERE status = 'PROCESSING' AND updated_at < now() - interval '2 minutes'`)
	if err != nil {
		return 0, fmt.Errorf("requeue stale notifications: %w", err)
	}
	return tag.RowsAffected(), nil
}

// MarkSent records provider acceptance for a claimed notification.
func (r *Repository) MarkSent(ctx context.Context, id, providerReference string, sentAt time.Time) error {
	_, err := r.db.Exec(ctx, `
		UPDATE notifications
		SET status = 'SENT', provider_reference = $2, failure_reason = NULL,
		    attempt_count = attempt_count + 1, sent_at = $3, updated_at = now()
		WHERE id = $1 AND status = 'PROCESSING'`, id, providerReference, sentAt)
	if err != nil {
		return fmt.Errorf("mark notification sent: %w", err)
	}
	return nil
}

// MarkTransientFailure records a retryable failure and requeues or dead-letters the notification.
func (r *Repository) MarkTransientFailure(ctx context.Context, id, reason string, maxAttempts int, nextAttemptAt time.Time) error {
	_, err := r.db.Exec(ctx, `
		UPDATE notifications
		SET attempt_count = attempt_count + 1,
		    status = CASE WHEN attempt_count + 1 >= $2 THEN 'DEAD_LETTER' ELSE 'QUEUED' END,
		    failure_reason = $3,
		    next_attempt_at = $4,
		    updated_at = now()
		WHERE id = $1 AND status = 'PROCESSING'`, id, maxAttempts, reason, nextAttemptAt)
	if err != nil {
		return fmt.Errorf("mark notification transient failure: %w", err)
	}
	return nil
}

// MarkPermanentFailure records a non-retryable provider failure.
func (r *Repository) MarkPermanentFailure(ctx context.Context, id, reason string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE notifications
		SET attempt_count = attempt_count + 1, status = 'FAILED', failure_reason = $2, updated_at = now()
		WHERE id = $1 AND status = 'PROCESSING'`, id, reason)
	if err != nil {
		return fmt.Errorf("mark notification failed: %w", err)
	}
	return nil
}
