package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"auth/domain"
	"auth/token"
)

type memoryUsers struct{ byEmail map[string]domain.User }

func (m *memoryUsers) Create(_ context.Context, u domain.User) error {
	if m.byEmail == nil {
		m.byEmail = map[string]domain.User{}
	}
	if _, ok := m.byEmail[u.Email]; ok {
		return domain.ErrEmailTaken
	}
	u.CreatedAt = time.Now()
	m.byEmail[u.Email] = u
	return nil
}
func (m *memoryUsers) ByEmail(_ context.Context, email string) (domain.User, error) {
	u, ok := m.byEmail[email]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}
func TestRegisterAndLogin(t *testing.T) {
	repo := &memoryUsers{byEmail: map[string]domain.User{}}
	secret := strings.Repeat("z", 40)
	app := New(repo, secret, time.Hour)
	registered, err := app.Register(context.Background(), "Vadim@example.com", "long-password-123")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := token.Verify(registered.AccessToken, secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if claims.Email != "vadim@example.com" {
		t.Fatalf("email was not normalized: %s", claims.Email)
	}
	loggedIn, err := app.Login(context.Background(), "VADIM@example.com", "long-password-123")
	if err != nil {
		t.Fatal(err)
	}
	if loggedIn.AccessToken == "" {
		t.Fatal("expected access token")
	}
}
func TestRegisterValidationAndDuplicate(t *testing.T) {
	repo := &memoryUsers{byEmail: map[string]domain.User{}}
	app := New(repo, strings.Repeat("z", 40), time.Hour)
	if _, err := app.Register(context.Background(), "not-an-email", "short"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
	if _, err := app.Register(context.Background(), "user@example.com", "long-password-123"); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Register(context.Background(), "user@example.com", "long-password-123"); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("expected duplicate email, got %v", err)
	}
}
func TestLoginHidesUnknownUserAndWrongPassword(t *testing.T) {
	app := New(&memoryUsers{byEmail: map[string]domain.User{}}, "secret", time.Hour)
	if _, err := app.Login(context.Background(), "missing@example.com", "wrong"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected generic auth error, got %v", err)
	}
}
