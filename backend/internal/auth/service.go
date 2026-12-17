package auth

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/Thorium234/F-pay/backend/internal/access"
	"github.com/Thorium234/F-pay/backend/internal/audit"
	"github.com/Thorium234/F-pay/backend/internal/config"
	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

// BeginFunc starts a database transaction.
type BeginFunc func(ctx context.Context) (pgx.Tx, error)

// Service contains authentication and session business rules.
type Service struct {
	repo       *Repository
	tokens     *tokenManager
	refreshTTL time.Duration
	dummyHash  []byte
	begin      BeginFunc
	now        func() time.Time
}

// NewService creates the auth service.
func NewService(repo *Repository, cfg config.Config, begin BeginFunc) (*Service, error) {
	dummy, err := bcrypt.GenerateFromPassword([]byte("fpay-dummy-password-for-timing"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &Service{
		repo: repo,
		tokens: &tokenManager{
			secret:   []byte(cfg.JWTSecret),
			issuer:   cfg.JWTIssuer,
			audience: cfg.JWTAudience,
			ttl:      cfg.AccessTokenTTL,
			now:      time.Now,
		},
		refreshTTL: cfg.RefreshTokenTTL,
		dummyHash:  dummy,
		begin:      begin,
		now:        time.Now,
	}, nil
}

// Login verifies credentials and returns tokens without a company context.
func (s *Service) Login(ctx context.Context, email, password string) (LoginResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	details := map[string]string{}
	if email == "" {
		details["email"] = "Email is required."
	}
	if password == "" {
		details["password"] = "Password is required."
	}
	if len(details) > 0 {
		return LoginResult{}, httpx.Validation(details)
	}
	user, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			// Equalize password comparison timing for unknown accounts.
			_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
			return LoginResult{}, ErrInvalidCredentials
		}
		return LoginResult{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return LoginResult{}, ErrInvalidCredentials
	}
	if !user.IsActive {
		return LoginResult{}, ErrAccountInactive
	}
	memberships, err := s.repo.ListMemberships(ctx, user.ID)
	if err != nil {
		return LoginResult{}, err
	}
	if len(memberships) == 0 && !user.IsPlatformAdmin {
		pending, err := s.repo.HasPendingMembership(ctx, user.ID)
		if err != nil {
			return LoginResult{}, err
		}
		if pending {
			return LoginResult{}, ErrCompanyPendingApproval
		}
		return LoginResult{}, ErrNoActiveCompany
	}
	accessToken, err := s.tokens.issue(user.ID, "")
	if err != nil {
		return LoginResult{}, err
	}
	refreshPlain, refreshHash, err := newRefreshToken()
	if err != nil {
		return LoginResult{}, err
	}
	if _, err := s.repo.CreateRefreshToken(ctx, nil, user.ID, nil, refreshHash, s.now().Add(s.refreshTTL)); err != nil {
		return LoginResult{}, err
	}
	companies := make([]CompanyDTO, 0, len(memberships))
	for _, m := range memberships {
		companies = append(companies, CompanyDTO{ID: m.CompanyID, Name: m.CompanyName})
	}
	return LoginResult{
		User:            UserDTO{ID: user.ID, FullName: user.FullName, Email: user.Email},
		Companies:       companies,
		IsPlatformAdmin: user.IsPlatformAdmin,
		AccessToken:     accessToken,
		RefreshToken:    refreshPlain,
		ExpiresIn:       int(s.tokens.ttl.Seconds()),
	}, nil
}

// SelectCompany issues a company-scoped session after verifying membership.
func (s *Service) SelectCompany(ctx context.Context, userID, companyID, oldRefreshToken string) (SelectCompanyResult, error) {
	companyID = strings.TrimSpace(companyID)
	if companyID == "" {
		return SelectCompanyResult{}, httpx.Validation(map[string]string{"company_id": "Company is required."})
	}
	if _, err := uuid.Parse(companyID); err != nil {
		return SelectCompanyResult{}, httpx.Validation(map[string]string{"company_id": "Company ID is invalid."})
	}
	membership, err := s.repo.GetMembership(ctx, userID, companyID)
	if err != nil {
		return SelectCompanyResult{}, err
	}
	accessToken, err := s.tokens.issue(userID, membership.CompanyID)
	if err != nil {
		return SelectCompanyResult{}, err
	}
	refreshPlain, refreshHash, err := newRefreshToken()
	if err != nil {
		return SelectCompanyResult{}, err
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return SelectCompanyResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if oldRefreshToken != "" {
		if err := s.repo.RevokeUserRefreshToken(ctx, tx, userID, hashRefreshToken(oldRefreshToken)); err != nil {
			return SelectCompanyResult{}, err
		}
	}
	if _, err := s.repo.CreateRefreshToken(ctx, tx, userID, &membership.CompanyID, refreshHash, s.now().Add(s.refreshTTL)); err != nil {
		return SelectCompanyResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return SelectCompanyResult{}, err
	}
	return SelectCompanyResult{
		Company:      CompanyDTO{ID: membership.CompanyID, Name: membership.CompanyName},
		AccessToken:  accessToken,
		RefreshToken: refreshPlain,
		ExpiresIn:    int(s.tokens.ttl.Seconds()),
	}, nil
}

// Refresh rotates a refresh token and returns a new token pair.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return TokenPair{}, ErrInvalidToken
	}
	plain, hash, err := newRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}
	newID := uuid.NewString()
	tx, err := s.begin(ctx)
	if err != nil {
		return TokenPair{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rec, err := s.repo.RotateRefreshToken(ctx, tx, hashRefreshToken(refreshToken), hash, newID, s.now().Add(s.refreshTTL))
	if err != nil {
		// Reuse detection must persist its family revocation, so commit when the
		// transaction still holds changes.
		if errors.Is(err, ErrInvalidToken) {
			_ = tx.Commit(ctx)
		}
		return TokenPair{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TokenPair{}, err
	}
	companyID := ""
	if rec.CompanyID != nil {
		companyID = *rec.CompanyID
	}
	accessToken, err := s.tokens.issue(rec.UserID, companyID)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: accessToken, RefreshToken: plain, ExpiresIn: int(s.tokens.ttl.Seconds())}, nil
}

// Logout revokes a refresh token. Unknown tokens are ignored.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if strings.TrimSpace(refreshToken) == "" {
		return nil
	}
	return s.repo.RevokeRefreshToken(ctx, hashRefreshToken(refreshToken))
}

// Authenticate verifies an access token and loads the authoritative user and company role.
func (s *Service) Authenticate(ctx context.Context, accessToken string) (Principal, error) {
	claims, err := s.tokens.parse(accessToken)
	if err != nil {
		return Principal{}, ErrUnauthorized
	}
	user, err := s.repo.GetUserAuthz(ctx, claims.Subject)
	if err != nil {
		if errors.Is(err, ErrUnauthorized) {
			return Principal{}, ErrUnauthorized
		}
		return Principal{}, err
	}
	if !user.IsActive {
		return Principal{}, ErrUnauthorized
	}
	p := Principal{UserID: user.ID, FullName: user.FullName, Email: user.Email, IsPlatformAdmin: user.IsPlatformAdmin}
	if claims.CompanyID != "" {
		membership, err := s.repo.GetMembership(ctx, user.ID, claims.CompanyID)
		if err != nil {
			if errors.Is(err, ErrCompanyNotFound) {
				return Principal{}, ErrForbidden
			}
			return Principal{}, err
		}
		p.CompanyID = membership.CompanyID
		p.CompanyName = membership.CompanyName
		p.Role = membership.Role
		p.Permissions = access.PermissionsForRole(membership.Role)
	}
	return p, nil
}

// Me returns the current user, their companies and current company context.
func (s *Service) Me(ctx context.Context, p Principal) (MeResult, error) {
	memberships, err := s.repo.ListMemberships(ctx, p.UserID)
	if err != nil {
		return MeResult{}, err
	}
	companies := make([]CompanyDTO, 0, len(memberships))
	for _, m := range memberships {
		companies = append(companies, CompanyDTO{ID: m.CompanyID, Name: m.CompanyName})
	}
	out := MeResult{
		User:            UserDTO{ID: p.UserID, FullName: p.FullName, Email: p.Email},
		Companies:       companies,
		IsPlatformAdmin: p.IsPlatformAdmin,
	}
	if p.CompanyID != "" {
		out.CurrentCompany = &CompanyDTO{ID: p.CompanyID, Name: p.CompanyName}
		out.Role = p.Role
	}
	return out, nil
}

// RegisterCompanyInput is a public company registration request.
type RegisterCompanyInput struct {
	CompanyName        string
	RegistrationNumber string
	County             string
	ContactPerson      string
	CompanyEmail       string
	CompanyPhone       string
	FullName           string
	Email              string
	Password           string
	RequestID          string
}

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// RegisterCompany creates a PENDING company and its COMPANY_ADMIN user.
// The company cannot be used until a platform administrator approves it.
func (s *Service) RegisterCompany(ctx context.Context, in RegisterCompanyInput) (RegisterCompanyResult, error) {
	details := map[string]string{}
	companyName := strings.TrimSpace(in.CompanyName)
	if companyName == "" {
		details["company_name"] = "Company name is required."
	} else if utf8.RuneCountInString(companyName) > 200 {
		details["company_name"] = "Company name must be 200 characters or fewer."
	}
	fullName := strings.TrimSpace(in.FullName)
	if fullName == "" {
		details["full_name"] = "Full name is required."
	} else if utf8.RuneCountInString(fullName) > 200 {
		details["full_name"] = "Full name must be 200 characters or fewer."
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email == "" {
		details["email"] = "Email is required."
	} else if len(email) > 255 || !emailRe.MatchString(email) {
		details["email"] = "Enter a valid email address."
	}
	if in.Password == "" {
		details["password"] = "Password is required."
	} else if len(in.Password) < 8 || len([]byte(in.Password)) > 72 {
		details["password"] = "Password must be between 8 and 72 characters."
	}
	optional := func(field, value string, max int) *string {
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
	registrationNumber := optional("registration_number", in.RegistrationNumber, 100)
	county := optional("county", in.County, 100)
	contactPerson := optional("contact_person", in.ContactPerson, 200)
	companyEmail := optional("company_email", in.CompanyEmail, 255)
	if companyEmail != nil && !emailRe.MatchString(strings.ToLower(*companyEmail)) {
		details["company_email"] = "Enter a valid email address."
	}
	companyPhone := optional("company_phone", in.CompanyPhone, 30)
	if len(details) > 0 {
		return RegisterCompanyResult{}, httpx.Validation(details)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return RegisterCompanyResult{}, fmt.Errorf("hash password: %w", err)
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return RegisterCompanyResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	companyID, err := s.repo.InsertCompany(ctx, tx, NewCompany{
		Name:               companyName,
		RegistrationNumber: registrationNumber,
		Email:              companyEmail,
		Phone:              companyPhone,
		County:             county,
		ContactPerson:      contactPerson,
	})
	if err != nil {
		return RegisterCompanyResult{}, err
	}
	userID, err := s.repo.InsertUser(ctx, tx, fullName, email, "", string(hash))
	if err != nil {
		return RegisterCompanyResult{}, err
	}
	if err := s.repo.InsertMembership(ctx, tx, companyID, userID, access.RoleCompanyAdmin); err != nil {
		return RegisterCompanyResult{}, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		CompanyID:  &companyID,
		ActorID:    &userID,
		Action:     "COMPANY_REGISTERED",
		EntityType: "companies",
		EntityID:   &companyID,
		Next: map[string]any{
			"company_name": companyName,
			"status":       "PENDING",
			"admin_email":  email,
			"county":       county,
		},
		RequestID: in.RequestID,
	}); err != nil {
		return RegisterCompanyResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return RegisterCompanyResult{}, err
	}
	return RegisterCompanyResult{
		CompanyID:   companyID,
		CompanyName: companyName,
		Status:      "PENDING",
		AdminEmail:  email,
	}, nil
}
