package auth

import "testing"

func TestPasswordHashVerify(t *testing.T) {
	hash, err := HashPassword("SecurePass123!")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if hash == "SecurePass123!" {
		t.Fatal("password stored in plain text")
	}
	if err := CheckPassword(hash, "SecurePass123!"); err != nil {
		t.Fatalf("verify correct password: %v", err)
	}
	if err := CheckPassword(hash, "wrong-password"); err == nil {
		t.Fatal("wrong password unexpectedly verified")
	}
}

func TestHashPasswordRejectsShortPassword(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("expected error for short password")
	}
}
