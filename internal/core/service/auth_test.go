package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

func TestDeletedUserCannotLogin(t *testing.T) {
	deletedAt := time.Date(2026, time.September, 4, 12, 0, 0, 0, time.UTC)
	user := domain.User{
		ID: "user-1", Login: "deleted", Email: "deleted@example.test",
		PasswordHash: "hash:ValidPass1", Role: domain.RoleUser,
		Active: true, DeletedAt: &deletedAt,
	}
	users := deletedAuthUserRepository{user: user}
	sessions := &deletedAuthSessionRepository{}
	auth := NewAuth(users, sessions, nil, deletedAuthHasher{}, nil, nil, deletedAuthClock{}, time.Hour)

	_, err := auth.Login(context.Background(), LoginInput{
		Login: "deleted", Password: "ValidPass1",
	})
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("Login() error = %v, want unauthorized", err)
	}
	if sessions.createCalls != 0 {
		t.Fatalf("CreateSession() calls = %d, want 0", sessions.createCalls)
	}
}

func TestDeletedUserStaleSessionDoesNotAuthenticate(t *testing.T) {
	deletedAt := time.Date(2026, time.September, 4, 12, 0, 0, 0, time.UTC)
	sessions := &deletedAuthSessionRepository{user: domain.User{
		ID: "user-1", Login: "deleted", Role: domain.RoleUser,
		Active: true, DeletedAt: &deletedAt,
	}}
	auth := NewAuth(
		deletedAuthUserRepository{}, sessions, nil, nil,
		deletedAuthTokens{}, nil, deletedAuthClock{}, time.Hour,
	)

	_, err := auth.Authenticate(context.Background(), "stale-token")
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("Authenticate() error = %v, want unauthorized", err)
	}
	if sessions.lookupCalls != 1 {
		t.Fatalf("UserBySession() calls = %d, want 1", sessions.lookupCalls)
	}
}

type deletedAuthUserRepository struct {
	ports.UserRepository
	user domain.User
}

func (r deletedAuthUserRepository) UserByLoginOrEmail(context.Context, string) (domain.User, error) {
	if r.user.ID == "" {
		return domain.User{}, domain.ErrNotFound
	}
	return r.user, nil
}

type deletedAuthSessionRepository struct {
	ports.SessionRepository
	user        domain.User
	createCalls int
	lookupCalls int
}

func (r *deletedAuthSessionRepository) CreateSession(context.Context, domain.Session) error {
	r.createCalls++
	return nil
}

func (r *deletedAuthSessionRepository) UserBySession(context.Context, []byte, time.Time) (domain.User, error) {
	r.lookupCalls++
	if r.user.ID == "" {
		return domain.User{}, domain.ErrNotFound
	}
	return r.user, nil
}

type deletedAuthHasher struct{}

func (deletedAuthHasher) Hash(password string) (string, error) { return "hash:" + password, nil }
func (deletedAuthHasher) Compare(hash, password string) error {
	if hash == "hash:"+password {
		return nil
	}
	return errors.New("password mismatch")
}

type deletedAuthTokens struct{}

func (deletedAuthTokens) New() (string, []byte, error) { return "token", []byte("token"), nil }
func (deletedAuthTokens) Hash(token string) []byte     { return []byte(token) }

type deletedAuthClock struct{}

func (deletedAuthClock) Now() time.Time {
	return time.Date(2026, time.September, 4, 12, 0, 0, 0, time.UTC)
}
