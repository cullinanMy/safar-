package postgres

import (
	"context"
	"errors"

	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/sqlc"
)

type ProfileRepository struct {
	queries *sqlc.Queries
}

func NewProfileRepository(queries *sqlc.Queries) *ProfileRepository {
	return &ProfileRepository{queries: queries}
}

func (r *ProfileRepository) GetByTelegramID(ctx context.Context, telegramID int64) (entity.Profile, error) {
	profile, err := r.queries.GetProfileByTelegramID(ctx, telegramID)
	if err != nil {
		return entity.Profile{}, mapNotFound(err)
	}
	return mapProfile(profile), nil
}

func (r *ProfileRepository) GetByID(ctx context.Context, id uuid.UUID) (entity.Profile, error) {
	profile, err := r.queries.GetProfileByID(ctx, id)
	if err != nil {
		return entity.Profile{}, mapNotFound(err)
	}
	return mapProfile(profile), nil
}

func (r *ProfileRepository) UpsertIdentity(ctx context.Context, id uuid.UUID, identity entity.TelegramIdentity) (entity.Profile, error) {
	profile, err := r.queries.UpsertProfileIdentity(ctx, sqlc.UpsertProfileIdentityParams{
		ID:           id,
		TelegramID:   identity.ID,
		FirstName:    identity.FirstName,
		LastName:     identity.LastName,
		Username:     identity.Username,
		LanguageCode: identity.LanguageCode,
	})
	if err != nil {
		return entity.Profile{}, err
	}
	return mapProfile(profile), nil
}

func (r *ProfileRepository) UpdateDetails(ctx context.Context, params repo.UpdateProfileParams) (entity.Profile, error) {
	profile, err := r.queries.UpdateProfileDetails(ctx, sqlc.UpdateProfileDetailsParams{
		ID:        params.ID,
		Role:      string(params.Role),
		Phone:     params.Phone,
		CarModel:  params.CarModel,
		CarBrand:  params.CarBrand,
		Amenities: nonNil(params.Amenities),
		Gender:    string(params.Gender),
	})
	if err != nil {
		return entity.Profile{}, mapNotFound(err)
	}
	return mapProfile(profile), nil
}

func (r *ProfileRepository) UpdateName(ctx context.Context, id uuid.UUID, name string) (entity.Profile, error) {
	profile, err := r.queries.UpdateProfileName(ctx, sqlc.UpdateProfileNameParams{ID: id, FirstName: name})
	if err != nil {
		return entity.Profile{}, mapNotFound(err)
	}
	return mapProfile(profile), nil
}

func (r *ProfileRepository) SetVerified(ctx context.Context, id uuid.UUID, verified, licensed bool) (entity.Profile, error) {
	profile, err := r.queries.SetProfileVerified(ctx, sqlc.SetProfileVerifiedParams{ID: id, Verified: verified, Licensed: licensed})
	if err != nil {
		return entity.Profile{}, mapNotFound(err)
	}
	return mapProfile(profile), nil
}

func mapProfile(p sqlc.Profile) entity.Profile {
	return entity.Profile{
		ID:            p.ID,
		TelegramID:    p.TelegramID,
		FirstName:     p.FirstName,
		LastName:      p.LastName,
		Username:      p.Username,
		LanguageCode:  p.LanguageCode,
		Role:          entity.Role(p.Role),
		Phone:         p.Phone,
		CarModel:      p.CarModel,
		CarBrand:      p.CarBrand,
		Amenities:     nonNil(p.Amenities),
		Gender:        entity.Gender(p.Gender),
		BlockedAt:     timePtr(p.BlockedAt),
		BlockedReason: p.BlockedReason,
		NameLocked:    p.NameLocked,
		Verified:      p.Verified,
		Licensed:      p.Licensed,
		VerifiedAt:    timePtr(p.VerifiedAt),
		AvatarID:      uuidPtr(p.AvatarID),
		CreatedAt:     p.CreatedAt.Time,
		UpdatedAt:     p.UpdatedAt.Time,
	}
}

func timePtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

// nonNil keeps empty arrays as '{}' (NULL would break NOT NULL columns and filters).
func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func mapNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return repo.ErrNotFound
	}
	return err
}
