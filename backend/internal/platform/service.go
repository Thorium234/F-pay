package platform

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Thorium234/F-pay/backend/internal/audit"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

// BeginFunc starts a database transaction.
type BeginFunc func(ctx context.Context) (pgx.Tx, error)

// Service contains platform administrator approval rules.
type Service struct {
	repo  *Repository
	begin BeginFunc
	now   func() time.Time
}

// NewService creates the platform service.
func NewService(repo *Repository, begin BeginFunc) *Service {
	return &Service{repo: repo, begin: begin, now: time.Now}
}

// List returns companies for platform administrators.
func (s *Service) List(ctx context.Context, page, limit int, query, status string) ([]Company, int, int, int, error) {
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
	status = strings.ToUpper(strings.TrimSpace(status))
	if status != "" && !ValidStatus(status) {
		details["status"] = "Unsupported company status."
	}
	q := strings.TrimSpace(query)
	if utf8.RuneCountInString(q) > 100 {
		details["q"] = "Search text must be 100 characters or fewer."
	}
	if len(details) > 0 {
		return nil, 0, 0, 0, httpx.Validation(details)
	}
	items, total, err := s.repo.ListCompanies(ctx, ListFilter{Status: status, Query: q, Page: page, Limit: limit})
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return items, total, page, limit, nil
}

// Approve activates a pending company.
func (s *Service) Approve(ctx context.Context, actorID, requestID, id, reason string) (Company, error) {
	return s.decide(ctx, decision{
		actorID: actorID, requestID: requestID, id: id, reason: reason,
		action: "COMPANY_APPROVED", nextStatus: StatusActive, requireReason: false,
	})
}

// Reject marks a pending company as inactive with a reason.
func (s *Service) Reject(ctx context.Context, actorID, requestID, id, reason string) (Company, error) {
	return s.decide(ctx, decision{
		actorID: actorID, requestID: requestID, id: id, reason: reason,
		action: "COMPANY_REJECTED", nextStatus: StatusInactive, requireReason: true,
	})
}

type decision struct {
	actorID       string
	requestID     string
	id            string
	reason        string
	action        string
	nextStatus    string
	requireReason bool
}

func (s *Service) decide(ctx context.Context, d decision) (Company, error) {
	id := strings.TrimSpace(d.id)
	if _, err := uuid.Parse(id); err != nil {
		return Company{}, httpx.Validation(map[string]string{"id": "Company ID is invalid."})
	}
	reason := strings.TrimSpace(d.reason)
	if utf8.RuneCountInString(reason) > 500 {
		return Company{}, httpx.Validation(map[string]string{"reason": "Reason must be 500 characters or fewer."})
	}
	if d.requireReason && reason == "" {
		return Company{}, httpx.Validation(map[string]string{"reason": "A reason is required to reject a company."})
	}

	tx, err := s.begin(ctx)
	if err != nil {
		return Company{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	previous, err := s.repo.GetCompany(ctx, tx, id, true)
	if err != nil {
		return Company{}, err
	}
	if previous.Status != StatusPending {
		return Company{}, ErrInvalidCompanyStatus
	}
	var rejectionReason *string
	if d.nextStatus == StatusInactive && reason != "" {
		rejectionReason = &reason
	}
	if err := s.repo.UpdateCompanyStatus(ctx, tx, id, d.nextStatus, rejectionReason); err != nil {
		return Company{}, err
	}
	updated, err := s.repo.GetCompany(ctx, tx, id, false)
	if err != nil {
		return Company{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &updated.ID,
		ActorID:    &d.actorID,
		Action:     d.action,
		EntityType: "companies",
		EntityID:   &updated.ID,
		Previous:   auditView(previous),
		Next:       auditView(updated),
		Reason:     reason,
		RequestID:  d.requestID,
	}); err != nil {
		return Company{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Company{}, err
	}
	return updated, nil
}

func auditView(c Company) map[string]any {
	return map[string]any{
		"name":           c.Name,
		"status":         c.Status,
		"admin_email":    c.AdminEmail,
		"county":         c.County,
		"contact_person": c.ContactPerson,
	}
}
