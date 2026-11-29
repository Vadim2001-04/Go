package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"auth/domain"
	"auth/token"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid email or password")
var ErrInvalidInput = errors.New("invalid registration data")

type UserRepository interface {
	Create(context.Context, domain.User) error
	ByEmail(context.Context, string) (domain.User, error)
}
type Service struct {
	users  UserRepository
	secret string
	ttl    time.Duration
}
type AuthResult struct {
	AccessToken string
	ExpiresIn   int64
}

func New(users UserRepository, secret string, ttl time.Duration) *Service {
	return &Service{users: users, secret: secret, ttl: ttl}
}

func (s *Service) Register(ctx context.Context, email, password string) (AuthResult, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 || len(password) < 10 || len(password) > 72 {
		return AuthResult{}, ErrInvalidInput
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, fmt.Errorf("hash password: %w", err)
	}
	id, err := newID()
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate user id: %w", err)
	}
	user := domain.User{ID: id, Email: email, PasswordHash: string(hash)}
	if err := s.users.Create(ctx, user); err != nil {
		return AuthResult{}, err
	}
	return s.issue(user)
}
func (s *Service) Login(ctx context.Context, email, password string) (AuthResult, error) {
	user, err := s.users.ByEmail(ctx, strings.TrimSpace(strings.ToLower(email)))
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return AuthResult{}, ErrInvalidCredentials
		}
		return AuthResult{}, fmt.Errorf("lookup user: %w", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return AuthResult{}, ErrInvalidCredentials
	}
	return s.issue(user)
}
func (s *Service) issue(user domain.User) (AuthResult, error) {
	raw, expires, err := token.Issue(user.ID, user.Email, s.secret, s.ttl)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{AccessToken: raw, ExpiresIn: int64(time.Until(expires).Seconds())}, nil
}
func newID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}
