package auth

import "testing"

func TestSignVerify(t *testing.T) {
	secret := "test-secret"
	token, err := Sign(secret, "user-1", 60)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	uid, err := Verify(secret, token)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if uid != "user-1" {
		t.Fatalf("expected user-1, got %s", uid)
	}
}

func TestVerifyWrongSecret(t *testing.T) {
	token, _ := Sign("a", "user-1", 60)
	if _, err := Verify("b", token); err == nil {
		t.Fatal("expected error with wrong secret")
	}
}

func TestVerifyInvalidToken(t *testing.T) {
	if _, err := Verify("secret", "not-a-jwt"); err == nil {
		t.Fatal("expected error for invalid token")
	}
}

func TestPasswordHash(t *testing.T) {
	h, err := HashPassword("ValidPassword123!")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if !VerifyPassword(h, "ValidPassword123!") {
		t.Fatal("expected match")
	}
	if VerifyPassword(h, "wrong") {
		t.Fatal("expected mismatch")
	}
}
