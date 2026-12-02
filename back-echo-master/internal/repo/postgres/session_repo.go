package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/sqlc"
)

type SessionRepository struct {
	queries *sqlc.Queries
}

func NewSessionRepository(queries *sqlc.Queries) *SessionRepository {
	return &SessionRepository{queries: queries}
}

func (r *SessionRepository) Create(ctx context.Context, params repo.CreateSessionParams) (entity.Session, error) {
	session, err := r.queries.CreateSession(ctx, sqlc.CreateSessionParams{
		ID:        params.ID,
		UserID:    params.UserID,
		TokenHash: params.TokenHash,
		UserAgent: params.UserAgent,
		IpAddress: params.IPAddress,
		ExpiresAt: pgtype.Timestamptz{
			Time:  time.Unix(params.ExpiresAt, 0).UTC(),
			Valid: true,
		},
	})
	if err != nil {
		return entity.Session{}, err
	}
	return mapSession(session), nil
}

func (r *SessionRepository) GetByTokenHash(ctx context.Context, tokenHash string) (entity.Session, error) {
	session, err := r.queries.GetSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		return entity.Session{}, err
	}
	return mapSession(session), nil
}

func (r *SessionRepository) RevokeByID(ctx context.Context, id uuid.UUID) error {
	return r.queries.RevokeSession(ctx, id)
}

func mapSession(session sqlc.AuthSession) entity.Session {
	var revokedAt *time.Time
	if session.RevokedAt.Valid {
		revokedAt = &session.RevokedAt.Time
	}

	return entity.Session{
		ID:        session.ID,
		UserID:    session.UserID,
		TokenHash: session.TokenHash,
		UserAgent: session.UserAgent,
		IPAddress: session.IpAddress,
		ExpiresAt: session.ExpiresAt.Time,
		RevokedAt: revokedAt,
		CreatedAt: session.CreatedAt.Time,
	}
}
