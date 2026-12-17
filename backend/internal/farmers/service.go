package farmers

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Thorium234/F-pay/backend/internal/audit"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
	"github.com/Thorium234/F-pay/backend/internal/secure"
)

// BeginFunc starts a database transaction.
type BeginFunc func(ctx context.Context) (pgx.Tx, error)

// Service contains farmer management business rules.
type Service struct {
	repo   *Repository
	begin  BeginFunc
	cipher *secure.FieldCipher
	now    func() time.Time
}

// NewService creates the farmers service.
func NewService(repo *Repository, begin BeginFunc, cipher *secure.FieldCipher) *Service {
	return &Service{repo: repo, begin: begin, cipher: cipher, now: time.Now}
}

var phoneRe = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

// RegisterInput is the request to register a farmer in the current company.
type RegisterInput struct {
	CompanyID      string
	ActorID        string
	RequestID      string
	FirstName      string
	MiddleName     string
	LastName       string
	PrimaryPhone   string
	SecondaryPhone string
	DateOfBirth    string
	Gender         string
	FarmerNumber   string
}

// UpdateInput is the request to change farmer details.
type UpdateInput struct {
	CompanyID      string
	ActorID        string
	RequestID      string
	ID             string
	FirstName      *string
	MiddleName     *string
	LastName       *string
	PrimaryPhone   *string
	SecondaryPhone *string
	DateOfBirth    *string
	Gender         *string
	Reason         string
}

// Register creates a global farmer identity and a company relationship.
func (s *Service) Register(ctx context.Context, in RegisterInput) (FarmerView, error) {
	details := map[string]string{}
	firstName := requiredText(details, "first_name", in.FirstName, 100)
	lastName := requiredText(details, "last_name", in.LastName, 100)
	middleName := optionalText(details, "middle_name", in.MiddleName, 100)
	farmerNumber := strings.TrimSpace(in.FarmerNumber)
	if farmerNumber == "" {
		details["farmer_number"] = "Farmer number is required."
	} else if utf8.RuneCountInString(farmerNumber) > 100 {
		details["farmer_number"] = "Farmer number must be 100 characters or fewer."
	}
	primaryPhone := optionalPhone(details, "primary_phone", in.PrimaryPhone)
	secondaryPhone := optionalPhone(details, "secondary_phone", in.SecondaryPhone)
	gender := optionalText(details, "gender", in.Gender, 30)
	dateOfBirth := parseDateOfBirth(details, "date_of_birth", in.DateOfBirth, s.now())
	if len(details) > 0 {
		return FarmerView{}, httpx.Validation(details)
	}

	if primaryPhone != nil {
		exists, err := s.repo.PhoneExistsInCompany(ctx, nil, in.CompanyID, *primaryPhone, "")
		if err != nil {
			return FarmerView{}, err
		}
		if exists {
			return FarmerView{}, ErrFarmerPhoneExists
		}
	}

	tx, err := s.begin(ctx)
	if err != nil {
		return FarmerView{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	farmer, err := s.repo.InsertFarmer(ctx, tx, Farmer{
		FirstName:      firstName,
		MiddleName:     middleName,
		LastName:       lastName,
		DateOfBirth:    dateOfBirth,
		PrimaryPhone:   primaryPhone,
		SecondaryPhone: secondaryPhone,
		Gender:         gender,
		Status:         StatusActive,
	})
	if err != nil {
		return FarmerView{}, err
	}
	cf, err := s.repo.InsertCompanyFarmer(ctx, tx, CompanyFarmer{
		CompanyID:        in.CompanyID,
		FarmerID:         farmer.ID,
		FarmerNumber:     farmerNumber,
		RegistrationDate: dateOnly(s.now()),
		Status:           StatusActive,
	})
	if err != nil {
		return FarmerView{}, err
	}
	view, err := s.repo.GetView(ctx, tx, in.CompanyID, cf.ID, false)
	if err != nil {
		return FarmerView{}, err
	}
	var actorID *string
	if in.ActorID != "" {
		actorID = &in.ActorID
	}
	companyID := in.CompanyID
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &companyID,
		ActorID:    actorID,
		Action:     "FARMER_REGISTERED",
		EntityType: "farmers",
		EntityID:   &view.FarmerID,
		Next:       auditView(view),
		RequestID:  in.RequestID,
	}); err != nil {
		return FarmerView{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return FarmerView{}, err
	}
	return view, nil
}

// List returns company farmers with search, status filter and pagination.
func (s *Service) List(ctx context.Context, companyID string, page, limit int, query, status string) ([]FarmerView, int, int, int, error) {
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
		details["status"] = "Unsupported farmer status."
	}
	q := strings.TrimSpace(query)
	if utf8.RuneCountInString(q) > 100 {
		details["q"] = "Search text must be 100 characters or fewer."
	}
	if len(details) > 0 {
		return nil, 0, 0, 0, httpx.Validation(details)
	}
	items, total, err := s.repo.ListFarmers(ctx, companyID, ListFilter{Query: q, Status: status, Page: page, Limit: limit})
	if err != nil {
		return nil, 0, 0, 0, err
	}
	return items, total, page, limit, nil
}

// Get returns one farmer relationship from the current company.
func (s *Service) Get(ctx context.Context, companyID, id string) (FarmerView, error) {
	id = strings.TrimSpace(id)
	if _, err := uuid.Parse(id); err != nil {
		return FarmerView{}, httpx.Validation(map[string]string{"id": "Farmer ID is invalid."})
	}
	return s.repo.GetView(ctx, nil, companyID, id, false)
}

// Update changes farmer identity details. A reason is required and audit recorded.
func (s *Service) Update(ctx context.Context, in UpdateInput) (FarmerView, error) {
	id := strings.TrimSpace(in.ID)
	if _, err := uuid.Parse(id); err != nil {
		return FarmerView{}, httpx.Validation(map[string]string{"id": "Farmer ID is invalid."})
	}
	if in.FirstName == nil && in.MiddleName == nil && in.LastName == nil &&
		in.PrimaryPhone == nil && in.SecondaryPhone == nil && in.DateOfBirth == nil && in.Gender == nil {
		return FarmerView{}, httpx.Validation(map[string]string{"body": "Provide at least one field to update."})
	}

	details := map[string]string{}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		details["reason"] = "A reason is required to change farmer details."
	} else if utf8.RuneCountInString(reason) > 500 {
		details["reason"] = "Reason must be 500 characters or fewer."
	}

	var firstName, lastName string
	var middleName, primaryPhone, secondaryPhone, gender *string
	var dateOfBirth *time.Time
	if in.FirstName != nil {
		firstName = requiredText(details, "first_name", *in.FirstName, 100)
	}
	if in.LastName != nil {
		lastName = requiredText(details, "last_name", *in.LastName, 100)
	}
	if in.MiddleName != nil {
		middleName = optionalText(details, "middle_name", *in.MiddleName, 100)
	}
	if in.PrimaryPhone != nil {
		primaryPhone = optionalPhone(details, "primary_phone", *in.PrimaryPhone)
	}
	if in.SecondaryPhone != nil {
		secondaryPhone = optionalPhone(details, "secondary_phone", *in.SecondaryPhone)
	}
	if in.DateOfBirth != nil {
		dateOfBirth = parseDateOfBirth(details, "date_of_birth", *in.DateOfBirth, s.now())
	}
	if in.Gender != nil {
		gender = optionalText(details, "gender", *in.Gender, 30)
	}
	if len(details) > 0 {
		return FarmerView{}, httpx.Validation(details)
	}

	tx, err := s.begin(ctx)
	if err != nil {
		return FarmerView{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	previous, err := s.repo.GetView(ctx, tx, in.CompanyID, id, true)
	if err != nil {
		return FarmerView{}, err
	}
	if primaryPhone != nil {
		exists, err := s.repo.PhoneExistsInCompany(ctx, tx, in.CompanyID, *primaryPhone, id)
		if err != nil {
			return FarmerView{}, err
		}
		if exists {
			return FarmerView{}, ErrFarmerPhoneExists
		}
	}
	updatedFarmer := Farmer{
		ID:             previous.FarmerID,
		FirstName:      previous.FirstName,
		MiddleName:     previous.MiddleName,
		LastName:       previous.LastName,
		DateOfBirth:    previous.DateOfBirth,
		PrimaryPhone:   previous.PrimaryPhone,
		SecondaryPhone: previous.SecondaryPhone,
		Gender:         previous.Gender,
	}
	if in.FirstName != nil {
		updatedFarmer.FirstName = firstName
	}
	if in.MiddleName != nil {
		updatedFarmer.MiddleName = middleName
	}
	if in.LastName != nil {
		updatedFarmer.LastName = lastName
	}
	if in.DateOfBirth != nil {
		updatedFarmer.DateOfBirth = dateOfBirth
	}
	if in.PrimaryPhone != nil {
		updatedFarmer.PrimaryPhone = primaryPhone
	}
	if in.SecondaryPhone != nil {
		updatedFarmer.SecondaryPhone = secondaryPhone
	}
	if in.Gender != nil {
		updatedFarmer.Gender = gender
	}
	if err := s.repo.UpdateFarmerInCompany(ctx, tx, in.CompanyID, id, previous.FarmerID, updatedFarmer); err != nil {
		return FarmerView{}, err
	}
	updated, err := s.repo.GetView(ctx, tx, in.CompanyID, id, false)
	if err != nil {
		return FarmerView{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &in.CompanyID,
		ActorID:    &in.ActorID,
		Action:     "FARMER_UPDATED",
		EntityType: "farmers",
		EntityID:   &updated.FarmerID,
		Previous:   auditView(previous),
		Next:       auditView(updated),
		Reason:     reason,
		RequestID:  in.RequestID,
	}); err != nil {
		return FarmerView{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return FarmerView{}, err
	}
	return updated, nil
}

// Deactivate sets the company-farmer relationship status to INACTIVE.
func (s *Service) Deactivate(ctx context.Context, companyID, actorID, requestID, id, reason string) (FarmerView, error) {
	id = strings.TrimSpace(id)
	if _, err := uuid.Parse(id); err != nil {
		return FarmerView{}, httpx.Validation(map[string]string{"id": "Farmer ID is invalid."})
	}
	reason = strings.TrimSpace(reason)
	if utf8.RuneCountInString(reason) > 500 {
		return FarmerView{}, httpx.Validation(map[string]string{"reason": "Reason must be 500 characters or fewer."})
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return FarmerView{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	previous, err := s.repo.GetView(ctx, tx, companyID, id, true)
	if err != nil {
		return FarmerView{}, err
	}
	if previous.Status == StatusInactive {
		return FarmerView{}, ErrFarmerInactive
	}
	if err := s.repo.Deactivate(ctx, tx, companyID, id); err != nil {
		return FarmerView{}, err
	}
	updated, err := s.repo.GetView(ctx, tx, companyID, id, false)
	if err != nil {
		return FarmerView{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &companyID,
		ActorID:    &actorID,
		Action:     "FARMER_DEACTIVATED",
		EntityType: "farmers",
		EntityID:   &updated.FarmerID,
		Previous:   auditView(previous),
		Next:       auditView(updated),
		Reason:     reason,
		RequestID:  requestID,
	}); err != nil {
		return FarmerView{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return FarmerView{}, err
	}
	return updated, nil
}

// CheckDuplicate returns farmers in the current company that use phone as primary phone.
// It never looks at other companies.
func (s *Service) CheckDuplicate(ctx context.Context, companyID, phone string) ([]FarmerView, error) {
	details := map[string]string{}
	raw := strings.TrimSpace(phone)
	if raw == "" {
		details["primary_phone"] = "Phone number is required."
	}
	normalized := optionalPhone(details, "primary_phone", raw)
	if len(details) > 0 {
		return nil, httpx.Validation(details)
	}
	return s.repo.FindMatchesByPhone(ctx, nil, companyID, *normalized, "")
}

func requiredText(details map[string]string, field, value string, max int) string {
	v := strings.TrimSpace(value)
	if v == "" {
		details[field] = "This field is required."
		return ""
	}
	if utf8.RuneCountInString(v) > max {
		details[field] = fmt.Sprintf("Must be %d characters or fewer.", max)
	}
	return v
}

func optionalText(details map[string]string, field, value string, max int) *string {
	v := strings.TrimSpace(value)
	if v == "" {
		return nil
	}
	if utf8.RuneCountInString(v) > max {
		details[field] = fmt.Sprintf("Must be %d characters or fewer.", max)
		return nil
	}
	return &v
}

func optionalPhone(details map[string]string, field, value string) *string {
	v := strings.TrimSpace(value)
	if v == "" {
		return nil
	}
	if !phoneRe.MatchString(v) {
		details[field] = "Phone number must be in international format, for example +254700000000."
		return nil
	}
	return &v
}

func parseDateOfBirth(details map[string]string, field, raw string, now time.Time) *time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parsed, err := time.Parse("2006-01-02", raw)
	if err != nil {
		details[field] = "Date of birth must be a valid date in YYYY-MM-DD format."
		return nil
	}
	if parsed.After(now.UTC()) {
		details[field] = "Date of birth cannot be in the future."
		return nil
	}
	return &parsed
}

func dateOnly(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

func maskPhone(p *string) *string {
	if p == nil || *p == "" {
		return nil
	}
	v := *p
	n := len(v)
	masked := strings.Repeat("*", n)
	if n > 7 {
		masked = v[:5] + strings.Repeat("*", n-7) + v[n-2:]
	}
	return &masked
}

func formatDate(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format("2006-01-02")
	return &s
}

func auditView(v FarmerView) map[string]any {
	return map[string]any{
		"farmer_id":         v.FarmerID,
		"company_farmer_id": v.CompanyFarmerID,
		"farmer_number":     v.FarmerNumber,
		"first_name":        v.FirstName,
		"middle_name":       v.MiddleName,
		"last_name":         v.LastName,
		"primary_phone":     maskPhone(v.PrimaryPhone),
		"secondary_phone":   maskPhone(v.SecondaryPhone),
		"date_of_birth":     formatDate(v.DateOfBirth),
		"gender":            v.Gender,
		"status":            v.Status,
	}
}
