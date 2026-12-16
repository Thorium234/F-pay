package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/Thorium234/F-pay/backend/internal/access"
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
		User:         UserDTO{ID: user.ID, FullName: user.FullName, Email: user.Email},
		Companies:    companies,
		AccessToken:  accessToken,
		RefreshToken: refreshPlain,
		ExpiresIn:    int(s.tokens.ttl.Seconds()),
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
	p := Principal{UserID: user.ID, FullName: user.FullName, Email: user.Email}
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
		User:      UserDTO{ID: p.UserID, FullName: p.FullName, Email: p.Email},
		Companies: companies,
	}
	if p.CompanyID != "" {
		out.CurrentCompany = &CompanyDTO{ID: p.CompanyID, Name: p.CompanyName}
		out.Role = p.Role
	}
	return out, nil
}
