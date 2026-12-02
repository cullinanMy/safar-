package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/sqlc"
)

// ReferralRepository: invite codes and who brought whom.
type ReferralRepository struct {
	queries *sqlc.Queries
}

func NewReferralRepository(queries *sqlc.Queries) *ReferralRepository {
	return &ReferralRepository{queries: queries}
}

func (r *ReferralRepository) CodeOf(ctx context.Context, profileID uuid.UUID) (string, error) {
	code, err := r.queries.GetReferralCode(ctx, profileID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", repo.ErrNotFound
	}
	return code, err
}

func (r *ReferralRepository) CreateCode(ctx context.Context, profileID uuid.UUID, code string) error {
	return r.queries.CreateReferralCode(ctx, sqlc.CreateReferralCodeParams{ProfileID: profileID, Code: code})
}

func (r *ReferralRepository) InviterByCode(ctx context.Context, code string) (uuid.UUID, error) {
	id, err := r.queries.ReferralInviterByCode(ctx, code)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, repo.ErrNotFound
	}
	return id, err
}

func (r *ReferralRepository) Claim(ctx context.Context, inviteeID, inviterID uuid.UUID) (bool, error) {
	n, err := r.queries.CreateReferral(ctx, sqlc.CreateReferralParams{InviteeID: inviteeID, InviterID: inviterID})
	return n > 0, err
}

func (r *ReferralRepository) CountInvited(ctx context.Context, inviterID uuid.UUID) (int64, error) {
	return r.queries.CountReferrals(ctx, inviterID)
}

func (r *ReferralRepository) TopInviters(ctx context.Context, limit int) ([]entity.Inviter, error) {
	rows, err := r.queries.AdminTopInviters(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	out := make([]entity.Inviter, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.Inviter{ProfileID: row.ID, FirstName: row.FirstName, LastName: row.LastName,
			Username: row.Username, Role: entity.Role(row.Role), Invited: row.Invited})
	}
	return out, nil
}
