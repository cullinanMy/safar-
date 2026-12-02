package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/sqlc"
)

type AvailabilityRepository struct {
	queries *sqlc.Queries
}

func NewAvailabilityRepository(queries *sqlc.Queries) *AvailabilityRepository {
	return &AvailabilityRepository{queries: queries}
}

func mapAvailability(a sqlc.DriverAvailability) entity.Availability {
	return entity.Availability{ProfileID: a.ProfileID, Region: a.Region, District: a.District, Seats: int(a.Seats), Until: a.Until.Time, CreatedAt: a.CreatedAt.Time}
}

func (r *AvailabilityRepository) Set(ctx context.Context, a entity.Availability) (entity.Availability, error) {
	row, err := r.queries.UpsertAvailability(ctx, sqlc.UpsertAvailabilityParams{ProfileID: a.ProfileID, Region: a.Region, District: a.District, Seats: int32(a.Seats), Until: timestamptz(a.Until)})
	if err != nil {
		return entity.Availability{}, err
	}
	return mapAvailability(row), nil
}

func (r *AvailabilityRepository) Get(ctx context.Context, profileID uuid.UUID) (entity.Availability, error) {
	row, err := r.queries.GetAvailability(ctx, profileID)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Availability{}, repo.ErrNotFound
	}
	if err != nil {
		return entity.Availability{}, err
	}
	return mapAvailability(row), nil
}

func (r *AvailabilityRepository) Clear(ctx context.Context, profileID uuid.UUID) (bool, error) {
	n, err := r.queries.DeleteAvailability(ctx, profileID)
	return n > 0, err
}

func (r *AvailabilityRepository) ListInRegion(ctx context.Context, region string, now time.Time, viewer uuid.UUID) ([]entity.AvailableDriver, error) {
	rows, err := r.queries.ListAvailableDrivers(ctx, sqlc.ListAvailableDriversParams{Region: region, Now: timestamptz(now), Viewer: viewer})
	if err != nil {
		return nil, err
	}
	out := make([]entity.AvailableDriver, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.AvailableDriver{
			Availability: entity.Availability{ProfileID: row.ProfileID, Region: row.Region, District: row.District, Seats: int(row.Seats), Until: row.Until.Time, CreatedAt: row.CreatedAt.Time},
			FirstName:    row.FirstName, Phone: row.Phone, Username: row.Username, CarBrand: row.CarBrand, CarModel: row.CarModel,
			Gender: entity.Gender(row.Gender), Verified: row.Verified, AvatarID: uuidPtr(row.AvatarID), Rating: row.Rating, RatingCount: row.RatingCount,
		})
	}
	return out, nil
}

func (r *AvailabilityRepository) Recipients(ctx context.Context, region string, now time.Time, ownerID uuid.UUID) ([]entity.AvailableRecipient, error) {
	rows, err := r.queries.AvailableDriversToNotify(ctx, sqlc.AvailableDriversToNotifyParams{Region: region, Now: timestamptz(now), OwnerID: ownerID})
	if err != nil {
		return nil, err
	}
	out := make([]entity.AvailableRecipient, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.AvailableRecipient{ProfileID: row.ID, TelegramID: row.TelegramID, LanguageCode: row.LanguageCode})
	}
	return out, nil
}

func (r *AvailabilityRepository) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	return r.queries.DeleteExpiredAvailability(ctx, timestamptz(before))
}

func (r *AvailabilityRepository) Log(ctx context.Context, profileID uuid.UUID, region string, hours int) error {
	return r.queries.LogAvailability(ctx, sqlc.LogAvailabilityParams{ProfileID: profileID, Region: region, Hours: int32(hours)})
}
