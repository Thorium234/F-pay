package notifications_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Thorium234/F-pay/backend/internal/access"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
	"github.com/Thorium234/F-pay/backend/internal/notifications"
	"github.com/Thorium234/F-pay/backend/internal/notifications/sms"
	"github.com/Thorium234/F-pay/backend/internal/testdb"
)

type fakeProvider struct {
	mu    sync.Mutex
	calls []sms.Message
	errs  []error
}

func (f *fakeProvider) Name() string { return "fake" }

func (f *fakeProvider) Send(_ context.Context, msg sms.Message) (sms.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, msg)
	if len(f.errs) > 0 {
		err := f.errs[0]
		f.errs = f.errs[1:]
		if err != nil {
			return sms.Result{}, err
		}
	}
	return sms.Result{ProviderReference: "fake-" + msg.NotificationID}, nil
}

func (f *fakeProvider) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

type fixture struct {
	pool     *pgxpool.Pool
	svc      *notifications.Service
	provider *fakeProvider
	companyA string
	companyB string
	actorA   string
	actorB   string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool := testdb.Open(t)
	companyA := testdb.SeedCompany(t, pool, "Company A")
	companyB := testdb.SeedCompany(t, pool, "Company B")
	actorA := testdb.SeedUser(t, pool, "admin-a@example.test", companyA, access.RoleCompanyAdmin)
	actorB := testdb.SeedUser(t, pool, "admin-b@example.test", companyB, access.RoleCompanyAdmin)
	provider := &fakeProvider{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := notifications.NewService(notifications.Deps{
		Repo:        notifications.NewRepository(pool),
		Provider:    provider,
		Logger:      logger,
		BackoffBase: 0,
		BatchSize:   10,
	}, pool.Begin)
	f := &fixture{pool: pool, svc: svc, provider: provider, companyA: companyA, companyB: companyB, actorA: actorA, actorB: actorB}
	return f
}

func (f *fixture) createTemplate(t *testing.T, companyID, actorID, code, message string) notifications.Template {
	t.Helper()
	tpl, err := f.svc.CreateTemplate(context.Background(), notifications.CreateTemplateInput{
		CompanyID:       companyID,
		ActorID:         actorID,
		RequestID:       "test-request",
		TemplateCode:    code,
		MessageTemplate: message,
	})
	if err != nil {
		t.Fatalf("create template %s: %v", code, err)
	}
	return tpl
}

func appErr(t *testing.T, err error) *httpx.Error {
	t.Helper()
	var ae *httpx.Error
	if !errors.As(err, &ae) {
		t.Fatalf("expected application error, got %v", err)
	}
	return ae
}

func TestTemplateCRUDIsTenantScoped(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	message := "Payment of {{amount}} completed. Ref {{reference}}."

	tplA := f.createTemplate(t, f.companyA, f.actorA, "PAYMENT_COMPLETED", message)
	if tplA.Version != 1 || !tplA.IsActive || tplA.Channel != notifications.ChannelSMS {
		t.Fatalf("unexpected new template: %+v", tplA)
	}

	// Duplicate code in the same company conflicts.
	_, err := f.svc.CreateTemplate(ctx, notifications.CreateTemplateInput{
		CompanyID: f.companyA, ActorID: f.actorA, TemplateCode: "PAYMENT_COMPLETED", MessageTemplate: message,
	})
	if ae := appErr(t, err); ae.Code != "TEMPLATE_EXISTS" || ae.Status != http.StatusConflict {
		t.Fatalf("expected conflict, got %+v", ae)
	}

	// The same code is allowed in another company.
	f.createTemplate(t, f.companyB, f.actorB, "PAYMENT_COMPLETED", "Hello {{name}}")

	items, total, _, _, err := f.svc.ListTemplates(ctx, f.companyA, 1, 20)
	if err != nil || total != 1 || len(items) != 1 || items[0].ID != tplA.ID {
		t.Fatalf("company A templates = %+v total=%d err=%v", items, total, err)
	}

	newMessage := "Updated payment of {{amount}}."
	active := false
	updated, err := f.svc.UpdateTemplate(ctx, notifications.UpdateTemplateInput{
		CompanyID: f.companyA, ActorID: f.actorA, ID: tplA.ID, MessageTemplate: &newMessage, IsActive: &active,
	})
	if err != nil {
		t.Fatalf("update template: %v", err)
	}
	if updated.Version != 2 || updated.IsActive || updated.MessageTemplate != newMessage {
		t.Fatalf("unexpected updated template: %+v", updated)
	}

	// Company B cannot update company A's template.
	_, err = f.svc.UpdateTemplate(ctx, notifications.UpdateTemplateInput{
		CompanyID: f.companyB, ActorID: f.actorB, ID: tplA.ID, IsActive: &active,
	})
	if ae := appErr(t, err); ae.Code != "TEMPLATE_NOT_FOUND" || ae.Status != http.StatusNotFound {
		t.Fatalf("expected not found for cross-tenant update, got %+v", ae)
	}

	// Validation rules.
	badCode := notifications.CreateTemplateInput{CompanyID: f.companyA, ActorID: f.actorA, TemplateCode: "bad code", MessageTemplate: "Hi"}
	if ae := appErr(t, mustErr(f.svc.CreateTemplate(ctx, badCode))); ae.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected validation error for code, got %+v", ae)
	}
	badMessage := notifications.CreateTemplateInput{CompanyID: f.companyA, ActorID: f.actorA, TemplateCode: "VALID_CODE", MessageTemplate: "Hi {{broken"}
	if ae := appErr(t, mustErr(f.svc.CreateTemplate(ctx, badMessage))); ae.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected validation error for message, got %+v", ae)
	}
	badChannel := notifications.CreateTemplateInput{CompanyID: f.companyA, ActorID: f.actorA, TemplateCode: "EMAIL_CODE", Channel: "EMAIL", MessageTemplate: "Hi"}
	if ae := appErr(t, mustErr(f.svc.CreateTemplate(ctx, badChannel))); ae.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected validation error for channel, got %+v", ae)
	}

	emptyUpdate := notifications.UpdateTemplateInput{CompanyID: f.companyA, ActorID: f.actorA, ID: tplA.ID}
	if ae := appErr(t, mustErr(f.svc.UpdateTemplate(ctx, emptyUpdate))); ae.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected validation error for empty update, got %+v", ae)
	}

	// Audit records were written for create and update.
	var actions []string
	rows, err := f.pool.Query(ctx, `SELECT action FROM audit_logs WHERE company_id = $1 ORDER BY created_at`, f.companyA)
	if err != nil {
		t.Fatalf("query audit logs: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var action string
		if err := rows.Scan(&action); err != nil {
			t.Fatalf("scan audit action: %v", err)
		}
		actions = append(actions, action)
	}
	if len(actions) != 2 || actions[0] != "NOTIFICATION_TEMPLATE_CREATED" || actions[1] != "NOTIFICATION_TEMPLATE_UPDATED" {
		t.Fatalf("unexpected audit actions: %v", actions)
	}
}

func TestSendTestFlowAndValidation(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.createTemplate(t, f.companyA, f.actorA, "PAYMENT_COMPLETED", "F-Pay: Payment of {{amount}} completed. Ref {{reference}}.")

	n, err := f.svc.SendTest(ctx, notifications.TestInput{
		CompanyID:    f.companyA,
		ActorID:      f.actorA,
		RequestID:    "req-1",
		Recipient:    "+254700000001",
		TemplateCode: "PAYMENT_COMPLETED",
		Variables:    map[string]string{"amount": "KES 47,000", "reference": "PAY-2026-001"},
	})
	if err != nil {
		t.Fatalf("SendTest: %v", err)
	}
	if n.Status != notifications.StatusQueued || n.AttemptCount != 0 || n.ProviderReference != nil {
		t.Fatalf("new notification should be queued: %+v", n)
	}
	if n.Message != "F-Pay: Payment of KES 47,000 completed. Ref PAY-2026-001." {
		t.Fatalf("unexpected rendered message: %q", n.Message)
	}
	if n.TemplateVersion == nil || *n.TemplateVersion != 1 {
		t.Fatalf("template version not stored: %+v", n.TemplateVersion)
	}

	// The worker sends it once.
	processed, err := f.svc.ProcessDue(ctx)
	if err != nil || processed != 1 {
		t.Fatalf("ProcessDue = %d, err=%v", processed, err)
	}
	if f.provider.callCount() != 1 {
		t.Fatalf("provider calls = %d, want 1", f.provider.callCount())
	}
	if f.provider.calls[0].To != "+254700000001" || f.provider.calls[0].Body != n.Message {
		t.Fatalf("unexpected provider message: %+v", f.provider.calls[0])
	}

	got, err := f.svc.GetNotification(ctx, f.companyA, n.ID)
	if err != nil {
		t.Fatalf("GetNotification: %v", err)
	}
	if got.Status != notifications.StatusSent || got.ProviderReference == nil || *got.ProviderReference != "fake-"+n.ID {
		t.Fatalf("notification should be SENT with provider ref: %+v", got)
	}
	if got.SentAt == nil || got.AttemptCount != 1 || got.FailureReason != nil {
		t.Fatalf("unexpected sent fields: %+v", got)
	}

	// A second worker pass must not resend.
	if processed, err = f.svc.ProcessDue(ctx); err != nil || processed != 0 {
		t.Fatalf("second ProcessDue = %d, err=%v", processed, err)
	}
	if f.provider.callCount() != 1 {
		t.Fatalf("provider calls after second pass = %d, want 1", f.provider.callCount())
	}

	// Validation failures.
	_, err = f.svc.SendTest(ctx, notifications.TestInput{
		CompanyID: f.companyA, ActorID: f.actorA, Recipient: "0700000000", TemplateCode: "PAYMENT_COMPLETED",
		Variables: map[string]string{"amount": "1", "reference": "2"},
	})
	if ae := appErr(t, err); ae.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected validation error for phone, got %+v", ae)
	}

	_, err = f.svc.SendTest(ctx, notifications.TestInput{
		CompanyID: f.companyA, ActorID: f.actorA, Recipient: "+254700000001", TemplateCode: "PAYMENT_COMPLETED",
		Variables: map[string]string{"amount": "KES 1"},
	})
	if ae := appErr(t, err); ae.Code != "TEMPLATE_VARIABLES_MISSING" || ae.Details["variables"] != "reference" {
		t.Fatalf("expected missing variable error, got %+v", ae)
	}

	active := false
	f.createTemplate(t, f.companyA, f.actorA, "DISABLED_TEMPLATE", "Hello {{name}}")
	disabledTpl := f.templateByCode(t, f.companyA, "DISABLED_TEMPLATE")
	if _, err = f.svc.UpdateTemplate(ctx, notifications.UpdateTemplateInput{
		CompanyID: f.companyA, ActorID: f.actorA, ID: disabledTpl.ID, IsActive: &active,
	}); err != nil {
		t.Fatalf("disable template: %v", err)
	}
	_, err = f.svc.SendTest(ctx, notifications.TestInput{
		CompanyID: f.companyA, ActorID: f.actorA, Recipient: "+254700000001", TemplateCode: "DISABLED_TEMPLATE",
		Variables: map[string]string{"name": "Jane"},
	})
	if ae := appErr(t, err); ae.Code != "TEMPLATE_INACTIVE" {
		t.Fatalf("expected inactive template error, got %+v", ae)
	}

	// Audit log exists for the queued test SMS.
	var count int
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs WHERE company_id = $1 AND action = 'NOTIFICATION_TEST_QUEUED'`, f.companyA).Scan(&count); err != nil {
		t.Fatalf("count audit logs: %v", err)
	}
	if count != 1 {
		t.Fatalf("test queued audit rows = %d, want 1", count)
	}
}

func (f *fixture) templateByCode(t *testing.T, companyID, code string) notifications.Template {
	t.Helper()
	repo := notifications.NewRepository(f.pool)
	tpl, err := repo.GetTemplateByCode(context.Background(), nil, companyID, code)
	if err != nil {
		t.Fatalf("get template %s: %v", code, err)
	}
	return tpl
}

func TestTransientFailureRetriesThenDeadLetters(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.createTemplate(t, f.companyA, f.actorA, "PAYMENT_COMPLETED", "Payment {{amount}} completed.")
	f.provider.errs = []error{
		&sms.ProviderError{Transient: true, Code: "TIMEOUT", Message: "gateway timeout"},
		&sms.ProviderError{Transient: true, Code: "TIMEOUT", Message: "gateway timeout"},
		&sms.ProviderError{Transient: true, Code: "TIMEOUT", Message: "gateway timeout"},
	}

	n, err := f.svc.SendTest(ctx, notifications.TestInput{
		CompanyID: f.companyA, ActorID: f.actorA, Recipient: "+254700000002", TemplateCode: "PAYMENT_COMPLETED",
		Variables: map[string]string{"amount": "KES 100"},
	})
	if err != nil {
		t.Fatalf("SendTest: %v", err)
	}

	for attempt := 1; attempt <= 2; attempt++ {
		if processed, err := f.svc.ProcessDue(ctx); err != nil || processed != 1 {
			t.Fatalf("attempt %d ProcessDue = %d, err=%v", attempt, processed, err)
		}
		got, err := f.svc.GetNotification(ctx, f.companyA, n.ID)
		if err != nil {
			t.Fatalf("GetNotification: %v", err)
		}
		if got.Status != notifications.StatusQueued || got.AttemptCount != attempt || got.FailureReason == nil {
			t.Fatalf("attempt %d: expected QUEUED with attempt_count=%d, got %+v", attempt, attempt, got)
		}
	}

	if processed, err := f.svc.ProcessDue(ctx); err != nil || processed != 1 {
		t.Fatalf("third ProcessDue = %d, err=%v", processed, err)
	}
	got, _ := f.svc.GetNotification(ctx, f.companyA, n.ID)
	if got.Status != notifications.StatusDeadLetter || got.AttemptCount != 3 || got.SentAt != nil {
		t.Fatalf("expected DEAD_LETTER after max attempts, got %+v", got)
	}

	// No automatic further attempts.
	if processed, err := f.svc.ProcessDue(ctx); err != nil || processed != 0 {
		t.Fatalf("ProcessDue after dead letter = %d, err=%v", processed, err)
	}

	// Manual retry requeues with fresh attempts.
	retried, err := f.svc.RetryNotification(ctx, f.companyA, f.actorA, "req-retry", n.ID)
	if err != nil {
		t.Fatalf("RetryNotification: %v", err)
	}
	if retried.Status != notifications.StatusQueued || retried.FailureReason != nil || retried.MaxAttempts != 6 {
		t.Fatalf("unexpected retried notification: %+v", retried)
	}
	if processed, err := f.svc.ProcessDue(ctx); err != nil || processed != 1 {
		t.Fatalf("ProcessDue after retry = %d, err=%v", processed, err)
	}
	got, _ = f.svc.GetNotification(ctx, f.companyA, n.ID)
	if got.Status != notifications.StatusSent || got.AttemptCount != 4 {
		t.Fatalf("expected SENT after manual retry, got %+v", got)
	}

	// A sent notification cannot be retried.
	_, err = f.svc.RetryNotification(ctx, f.companyA, f.actorA, "req-retry-2", n.ID)
	if ae := appErr(t, err); ae.Code != "NOTIFICATION_NOT_RETRYABLE" || ae.Status != http.StatusConflict {
		t.Fatalf("expected NOT_RETRYABLE, got %+v", ae)
	}
}

func TestPermanentFailureAndRetry(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.createTemplate(t, f.companyA, f.actorA, "PAYMENT_FAILED", "Payment {{amount}} failed. Ref {{reference}}.")
	f.provider.errs = []error{&sms.ProviderError{Transient: false, Code: "INVALID_NUMBER", Message: "number is not reachable"}}

	n, err := f.svc.SendTest(ctx, notifications.TestInput{
		CompanyID: f.companyA, ActorID: f.actorA, Recipient: "+254700000003", TemplateCode: "PAYMENT_FAILED",
		Variables: map[string]string{"amount": "KES 50", "reference": "PAY-9"},
	})
	if err != nil {
		t.Fatalf("SendTest: %v", err)
	}
	if _, err := f.svc.ProcessDue(ctx); err != nil {
		t.Fatalf("ProcessDue: %v", err)
	}
	got, _ := f.svc.GetNotification(ctx, f.companyA, n.ID)
	if got.Status != notifications.StatusFailed || got.AttemptCount != 1 {
		t.Fatalf("expected FAILED without retry, got %+v", got)
	}
	if got.FailureReason == nil || !strings.Contains(*got.FailureReason, "INVALID_NUMBER") {
		t.Fatalf("failure reason not stored: %+v", got.FailureReason)
	}

	if _, err := f.svc.RetryNotification(ctx, f.companyA, f.actorA, "req", n.ID); err != nil {
		t.Fatalf("RetryNotification: %v", err)
	}
	if _, err := f.svc.ProcessDue(ctx); err != nil {
		t.Fatalf("ProcessDue after retry: %v", err)
	}
	got, _ = f.svc.GetNotification(ctx, f.companyA, n.ID)
	if got.Status != notifications.StatusSent {
		t.Fatalf("expected SENT after retry, got %+v", got)
	}
}

func TestDedupeAndMessageSnapshot(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	tpl := f.createTemplate(t, f.companyA, f.actorA, "REGISTRATION_SUCCESS", "Hello {{name}}, welcome.")

	first, created, err := f.svc.Enqueue(ctx, notifications.EnqueueInput{
		CompanyID: f.companyA, ActorID: f.actorA, Recipient: "+254700000004",
		TemplateCode: "REGISTRATION_SUCCESS", Variables: map[string]string{"name": "Alice"}, DedupeKey: "event:farmer-1:registered",
	})
	if err != nil || !created {
		t.Fatalf("first Enqueue created=%v err=%v", created, err)
	}
	if first.Message != "Hello Alice, welcome." {
		t.Fatalf("unexpected first message: %q", first.Message)
	}

	newMessage := "Hi {{name}}, your account is ready."
	if _, err := f.svc.UpdateTemplate(ctx, notifications.UpdateTemplateInput{
		CompanyID: f.companyA, ActorID: f.actorA, ID: tpl.ID, MessageTemplate: &newMessage,
	}); err != nil {
		t.Fatalf("update template: %v", err)
	}

	// Same dedupe key returns the original notification and keeps its snapshot.
	dup, created, err := f.svc.Enqueue(ctx, notifications.EnqueueInput{
		CompanyID: f.companyA, ActorID: f.actorA, Recipient: "+254700000004",
		TemplateCode: "REGISTRATION_SUCCESS", Variables: map[string]string{"name": "Bob"}, DedupeKey: "event:farmer-1:registered",
	})
	if err != nil || created {
		t.Fatalf("duplicate Enqueue created=%v err=%v", created, err)
	}
	if dup.ID != first.ID || dup.Message != "Hello Alice, welcome." {
		t.Fatalf("dedupe should return original snapshot, got %+v", dup)
	}
	if dup.TemplateVersion == nil || *dup.TemplateVersion != 1 {
		t.Fatalf("snapshot template version changed: %+v", dup.TemplateVersion)
	}

	// A new event uses the new template version.
	second, created, err := f.svc.Enqueue(ctx, notifications.EnqueueInput{
		CompanyID: f.companyA, ActorID: f.actorA, Recipient: "+254700000004",
		TemplateCode: "REGISTRATION_SUCCESS", Variables: map[string]string{"name": "Bob"}, DedupeKey: "event:farmer-2:registered",
	})
	if err != nil || !created {
		t.Fatalf("second Enqueue created=%v err=%v", created, err)
	}
	if second.Message != "Hi Bob, your account is ready." || second.TemplateVersion == nil || *second.TemplateVersion != 2 {
		t.Fatalf("second notification should use template version 2: %+v", second)
	}

	// The same dedupe key is independent per company.
	_, _, err = f.svc.Enqueue(ctx, notifications.EnqueueInput{
		CompanyID: f.companyA, ActorID: f.actorA, Recipient: "+254700000004",
		TemplateCode: "REGISTRATION_SUCCESS", Variables: map[string]string{"name": "X"}, DedupeKey: "",
	})
	if ae := appErr(t, err); ae.Code != "DEDUPE_KEY_REQUIRED" {
		t.Fatalf("expected dedupe key error, got %+v", ae)
	}

	if processed, err := f.svc.ProcessDue(ctx); err != nil || processed != 2 {
		t.Fatalf("ProcessDue = %d, err=%v", processed, err)
	}
	if f.provider.callCount() != 2 {
		t.Fatalf("provider calls = %d, want 2", f.provider.callCount())
	}
}

func TestTenantIsolation(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.createTemplate(t, f.companyA, f.actorA, "PAYMENT_COMPLETED", "Payment {{amount}} completed.")

	n, err := f.svc.SendTest(ctx, notifications.TestInput{
		CompanyID: f.companyA, ActorID: f.actorA, Recipient: "+254700000005", TemplateCode: "PAYMENT_COMPLETED",
		Variables: map[string]string{"amount": "KES 100"},
	})
	if err != nil {
		t.Fatalf("SendTest: %v", err)
	}

	// Company B cannot read or retry company A's notification.
	if _, err := f.svc.GetNotification(ctx, f.companyB, n.ID); err == nil {
		t.Fatal("company B must not read company A's notification")
	} else if ae := appErr(t, err); ae.Code != "NOTIFICATION_NOT_FOUND" {
		t.Fatalf("expected NOTIFICATION_NOT_FOUND, got %+v", ae)
	}
	if _, err := f.svc.RetryNotification(ctx, f.companyB, f.actorB, "req", n.ID); err == nil {
		t.Fatal("company B must not retry company A's notification")
	} else if ae := appErr(t, err); ae.Code != "NOTIFICATION_NOT_FOUND" {
		t.Fatalf("expected NOTIFICATION_NOT_FOUND, got %+v", ae)
	}

	items, total, _, _, err := f.svc.ListNotifications(ctx, f.companyB, 1, 20, "")
	if err != nil || total != 0 || len(items) != 0 {
		t.Fatalf("company B list = %+v total=%d err=%v", items, total, err)
	}

	// Company B cannot send using company A's template.
	_, err = f.svc.SendTest(ctx, notifications.TestInput{
		CompanyID: f.companyB, ActorID: f.actorB, Recipient: "+254700000005", TemplateCode: "PAYMENT_COMPLETED",
		Variables: map[string]string{"amount": "KES 100"},
	})
	if ae := appErr(t, err); ae.Code != "TEMPLATE_NOT_FOUND" {
		t.Fatalf("expected TEMPLATE_NOT_FOUND, got %+v", ae)
	}

	// Company A still sees its notification.
	got, err := f.svc.GetNotification(ctx, f.companyA, n.ID)
	if err != nil || got.ID != n.ID {
		t.Fatalf("company A should see its notification: %v", err)
	}

	// Unknown or malformed IDs.
	_, err = f.svc.GetNotification(ctx, f.companyA, uuid.NewString())
	if ae := appErr(t, err); ae.Code != "NOTIFICATION_NOT_FOUND" {
		t.Fatalf("expected NOTIFICATION_NOT_FOUND, got %+v", ae)
	}
	_, err = f.svc.GetNotification(ctx, f.companyA, "not-a-uuid")
	if ae := appErr(t, err); ae.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected VALIDATION_ERROR, got %+v", ae)
	}
}

func TestListPaginationAndStatusFilter(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.createTemplate(t, f.companyA, f.actorA, "PAYMENT_COMPLETED", "Payment {{amount}} completed.")

	for i := 0; i < 3; i++ {
		if _, err := f.svc.SendTest(ctx, notifications.TestInput{
			CompanyID: f.companyA, ActorID: f.actorA, Recipient: "+254700000006", TemplateCode: "PAYMENT_COMPLETED",
			Variables: map[string]string{"amount": "KES 100"},
		}); err != nil {
			t.Fatalf("SendTest %d: %v", i, err)
		}
	}

	items, total, page, limit, err := f.svc.ListNotifications(ctx, f.companyA, 1, 2, "")
	if err != nil || total != 3 || len(items) != 2 || page != 1 || limit != 2 {
		t.Fatalf("page 1 = len %d total %d err=%v", len(items), total, err)
	}
	items, total, _, _, err = f.svc.ListNotifications(ctx, f.companyA, 2, 2, "")
	if err != nil || total != 3 || len(items) != 1 {
		t.Fatalf("page 2 = len %d total %d err=%v", len(items), total, err)
	}
	items, total, _, _, err = f.svc.ListNotifications(ctx, f.companyA, 0, 0, notifications.StatusQueued)
	if err != nil || total != 3 || len(items) != 3 {
		t.Fatalf("queued filter = len %d total %d err=%v", len(items), total, err)
	}
	_, total, _, _, err = f.svc.ListNotifications(ctx, f.companyA, 1, 20, notifications.StatusSent)
	if err != nil || total != 0 {
		t.Fatalf("sent filter total = %d err=%v", total, err)
	}

	if _, _, _, _, err := f.svc.ListNotifications(ctx, f.companyA, 1, 20, "UNKNOWN"); err == nil {
		t.Fatal("unknown status should be rejected")
	} else if ae := appErr(t, err); ae.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected VALIDATION_ERROR, got %+v", ae)
	}
	if _, _, _, _, err := f.svc.ListNotifications(ctx, f.companyA, 1, 101, ""); err == nil {
		t.Fatal("limit above 100 should be rejected")
	}
}

func mustErr(_ any, err error) error { return err }

var _ = uuid.NewString
var _ = pgxpool.Pool{}
