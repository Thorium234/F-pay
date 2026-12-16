package auth

import (
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	limiter := NewRateLimiter(2, time.Minute)
	limiter.now = func() time.Time { return now }

	if !limiter.Allow("login:1.2.3.4") || !limiter.Allow("login:1.2.3.4") {
		t.Fatal("first two attempts should be allowed")
	}
	if limiter.Allow("login:1.2.3.4") {
		t.Fatal("third attempt inside the window should be blocked")
	}
	if !limiter.Allow("login:5.6.7.8") {
		t.Fatal("a different key should be allowed")
	}
	now = now.Add(time.Minute)
	if !limiter.Allow("login:1.2.3.4") {
		t.Fatal("attempt after the window should be allowed")
	}
}
