package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/security"
)

type userRepoStub struct {
	user entity.User
	err  error
}

func (r userRepoStub) GetByEmail(context.Context, string) (entity.User, error) {
	return r.user, r.err
}

func (r userRepoStub) GetByID(context.Context, uuid.UUID) (entity.User, error) {
	return r.user, r.err
}

type sessionRepoStub struct {
	session entity.Session
	err     error
	created bool
}

func (r *sessionRepoStub) Create(context.Context, repo.CreateSessionParams) (entity.Session, error) {
	r.created = true
	return r.session, r.err
}

func (r *sessionRepoStub) GetByTokenHash(context.Context, string) (entity.Session, error) {
	return r.session, r.err
}

func (r *sessionRepoStub) RevokeByID(context.Context, uuid.UUID) error {
	return r.err
}

func TestLoginCreatesSession(t *testing.T) {
	hash, err := security.HashPassword("changeme123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	sessions := &sessionRepoStub{
		session: entity.Session{ID: uuid.New(), ExpiresAt: time.Now().Add(time.Hour)},
	}
	service := NewService(userRepoStub{
		user: entity.User{
			ID:           uuid.New(),
			Email:        "admin@example.com",
			DisplayName:  "Admin",
			PasswordHash: hash,
		},
	}, sessions, security.NewTokenManager("issuer", "secret", time.Minute, time.Hour))

	tokens, err := service.Login(context.Background(), "admin@example.com", "changeme123", DeviceMetadata{})
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	if !sessions.created {
		t.Fatal("expected session creation")
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" {
		t.Fatal("expected issued tokens")
	}
}

func TestLoginRejectsInvalidPassword(t *testing.T) {
	hash, err := security.HashPassword("changeme123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	service := NewService(userRepoStub{
		user: entity.User{
			ID:           uuid.New(),
			Email:        "admin@example.com",
			DisplayName:  "Admin",
			PasswordHash: hash,
		},
	}, &sessionRepoStub{}, security.NewTokenManager("issuer", "secret", time.Minute, time.Hour))

	_, err = service.Login(context.Background(), "admin@example.com", "wrong-pass", DeviceMetadata{})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials, got %v", err)
	}
}
