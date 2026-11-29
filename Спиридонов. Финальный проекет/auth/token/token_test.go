package token

import (
	"strings"
	"testing"
	"time"
)

func TestIssueAndVerify(t *testing.T) {
	secret := strings.Repeat("s", 40)
	raw, expires, err := Issue("user-1", "vadim@example.com", secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := Verify(raw, secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != "user-1" || claims.Email != "vadim@example.com" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if !expires.After(time.Now()) {
		t.Fatal("expected a future expiry")
	}
}
func TestVerifyRejectsTamperingAndExpiry(t *testing.T) {
	secret := strings.Repeat("s", 40)
	raw, _, err := Issue("user-1", "user@example.com", secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(raw, ".")
	parts[1] = parts[1] + "x"
	if _, err := Verify(strings.Join(parts, "."), secret, time.Now()); err == nil {
		t.Fatal("expected invalid signature")
	}
	raw, _, err = Issue("user-1", "user@example.com", secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(raw, secret, time.Now().Add(2*time.Minute)); err == nil {
		t.Fatal("expected expired-token error")
	}
}
func TestVerifyRejectsShortSecret(t *testing.T) {
	if _, err := Verify("a.b.c", "short", time.Now()); err == nil {
		t.Fatal("expected short-secret error")
	}
}
