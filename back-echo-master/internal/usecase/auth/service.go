package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/security"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type Service struct {
	users    repo.UserRepository
	sessions repo.SessionRepository
	tokens   *security.TokenManager
}

type DeviceMetadata struct {
	UserAgent string
	IPAddress string
}

type Tokens struct {
	AccessToken     string
	AccessTokenExp  time.Time
	RefreshToken    string
	RefreshTokenExp time.Time
	Principal       entity.Principal
}

func NewService(users repo.UserRepository, sessions repo.SessionRepository, tokens *security.TokenManager) *Service {
	return &Service{
		users:    users,
		sessions: sessions,
		tokens:   tokens,
	}
}

func (s *Service) Login(ctx context.Context, email, password string, metadata DeviceMetadata) (Tokens, error) {
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return Tokens{}, ErrInvalidCredentials
	}
	if err := security.ComparePasswordHash(password, user.PasswordHash); err != nil {
		return Tokens{}, ErrInvalidCredentials
	}

	return s.issueTokens(ctx, user, metadata)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string, metadata DeviceMetadata) (Tokens, error) {
	tokenHash := security.HashRefreshToken(refreshToken)

	session, err := s.sessions.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return Tokens{}, ErrInvalidCredentials
	}
	if session.RevokedAt != nil || session.ExpiresAt.Before(time.Now().UTC()) {
		return Tokens{}, ErrInvalidCredentials
	}

	user, err := s.users.GetByID(ctx, session.UserID)
	if err != nil {
		return Tokens{}, ErrInvalidCredentials
	}

	if err := s.sessions.RevokeByID(ctx, session.ID); err != nil {
		return Tokens{}, err
	}

	return s.issueTokens(ctx, user, metadata)
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := security.HashRefreshToken(refreshToken)

	session, err := s.sessions.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return ErrInvalidCredentials
	}

	return s.sessions.RevokeByID(ctx, session.ID)
}

func (s *Service) Me(ctx context.Context, principal entity.Principal) (entity.Principal, error) {
	user, err := s.users.GetByID(ctx, principal.UserID)
	if err != nil {
		return entity.Principal{}, err
	}

	return entity.Principal{
		UserID:      user.ID,
		Email:       user.Email,
		DisplayName: user.DisplayName,
	}, nil
}

func (s *Service) issueTokens(ctx context.Context, user entity.User, metadata DeviceMetadata) (Tokens, error) {
	principal := entity.Principal{
		UserID:      user.ID,
		Email:       user.Email,
		DisplayName: user.DisplayName,
	}

	accessToken, accessExp, err := s.tokens.GenerateAccessToken(principal)
	if err != nil {
		return Tokens{}, err
	}

	refreshToken, refreshHash, refreshExp, err := s.tokens.GenerateRefreshToken(ctx)
	if err != nil {
		return Tokens{}, err
	}

	_, err = s.sessions.Create(ctx, repo.CreateSessionParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: refreshHash,
		UserAgent: metadata.UserAgent,
		IPAddress: metadata.IPAddress,
		ExpiresAt: refreshExp.Unix(),
	})
	if err != nil {
		return Tokens{}, err
	}

	return Tokens{
		AccessToken:     accessToken,
		AccessTokenExp:  accessExp,
		RefreshToken:    refreshToken,
		RefreshTokenExp: refreshExp,
		Principal:       principal,
	}, nil
}
