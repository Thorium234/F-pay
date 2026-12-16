package auth

import (
	"testing"
	"time"
)

func testTokenManager(now time.Time) *tokenManager {
	return &tokenManager{
		secret:   []byte("test-secret-that-is-at-least-32-bytes-long!!"),
		issuer:   "fpay-api",
		audience: "fpay",
		ttl:      15 * time.Minute,
		now:      func() time.Time { return now },
	}
}

func TestTokenIssueAndParse(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	tm := testTokenManager(now)

	token, err := tm.issue("user-1", "company-1")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	claims, err := tm.parse(token)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.Subject != "user-1" || claims.CompanyID != "company-1" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestTokenParseRejectsExpired(t *testing.T) {
	issuedAt := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	issuer := testTokenManager(issuedAt)
	token, err := issuer.issue("user-1", "")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	verifier := testTokenManager(issuedAt.Add(16 * time.Minute))
	if _, err := verifier.parse(token); err == nil {
		t.Fatal("expired token should be rejected")
	}
}

func TestTokenParseRejectsWrongSecretAndAudience(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	issuer := testTokenManager(now)
	token, err := issuer.issue("user-1", "")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}

	wrongSecret := testTokenManager(now)
	wrongSecret.secret = []byte("another-secret-that-is-at-least-32-bytes-long")
	if _, err := wrongSecret.parse(token); err == nil {
		t.Fatal("token signed with another secret should be rejected")
	}

	wrongAudience := testTokenManager(now)
	wrongAudience.audience = "another-service"
	if _, err := wrongAudience.parse(token); err == nil {
		t.Fatal("token for another audience should be rejected")
	}

	tampered := token[:len(token)-1] + "x"
	if _, err := issuer.parse(tampered); err == nil {
		t.Fatal("tampered token should be rejected")
	}
}

func TestRefreshTokenHash(t *testing.T) {
	plain, hash, err := newRefreshToken()
	if err != nil {
		t.Fatalf("newRefreshToken: %v", err)
	}
	if len(plain) < 32 {
		t.Fatalf("refresh token too short: %d", len(plain))
	}
	if hash != hashRefreshToken(plain) {
		t.Fatal("hash does not match token")
	}
	if hash == plain {
		t.Fatal("hash must not equal plain token")
	}
	plain2, _, err := newRefreshToken()
	if err != nil {
		t.Fatalf("newRefreshToken: %v", err)
	}
	if plain == plain2 {
		t.Fatal("refresh tokens must be unique")
	}
}
