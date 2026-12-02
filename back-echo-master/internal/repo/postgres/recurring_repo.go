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

// RecurringTripRepository: doimiy reyslar.
type RecurringTripRepository struct {
	queries *sqlc.Queries
}

func NewRecurringTripRepository(queries *sqlc.Queries) *RecurringTripRepository {
	return &RecurringTripRepository{queries: queries}
}

func pgDate(t time.Time) pgtype.Date {
	y, m, d := t.Date()
	return pgtype.Date{Time: time.Date(y, m, d, 0, 0, 0, 0, time.UTC), Valid: true}
}

func datePtr(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	v := d.Time
	return &v
}

func mapRecurring(r sqlc.RecurringTrip) entity.RecurringTrip {
	return entity.RecurringTrip{
		ID: r.ID, OwnerID: r.OwnerID, Kind: entity.ListingKind(r.Kind),
		FromRegion: r.FromRegion, FromDistrict: r.FromDistrict, FromPlace: r.FromPlace,
		ToRegion: r.ToRegion, ToDistrict: r.ToDistrict, ToPlace: r.ToPlace,
		DepartTime: r.DepartTime, Weekdays: int(r.Weekdays), Seats: int(r.Seats), Price: r.Price, Comment: r.Comment,
		Amenities: nonNil(r.Amenities), Parcel: r.Parcel, CarBrands: nonNil(r.CarBrands),
		PickupLat: floatPtr(r.PickupLat), PickupLng: floatPtr(r.PickupLng), PickupAddress: r.PickupAddress,
		Active: r.Active, AskedFor: datePtr(r.AskedFor), ConfirmedFor: datePtr(r.ConfirmedFor), PostedFor: datePtr(r.PostedFor),
		CreatedAt: r.CreatedAt.Time,
	}
}

func (r *RecurringTripRepository) Create(ctx context.Context, t entity.RecurringTrip) (entity.RecurringTrip, error) {
	row, err := r.queries.CreateRecurringTrip(ctx, sqlc.CreateRecurringTripParams{
		ID: t.ID, OwnerID: t.OwnerID, Kind: string(t.Kind),
		FromRegion: t.FromRegion, FromDistrict: t.FromDistrict, FromPlace: t.FromPlace,
		ToRegion: t.ToRegion, ToDistrict: t.ToDistrict, ToPlace: t.ToPlace,
		DepartTime: t.DepartTime, Weekdays: int16(t.Weekdays), Seats: int32(t.Seats), Price: t.Price, Comment: t.Comment,
		Amenities: nonNil(t.Amenities), Parcel: t.Parcel, CarBrands: nonNil(t.CarBrands),
		PickupLat: float8(t.PickupLat), PickupLng: float8(t.PickupLng), PickupAddress: t.PickupAddress,
	})
	if err != nil {
		return entity.RecurringTrip{}, err
	}
	return mapRecurring(row), nil
}

func (r *RecurringTripRepository) ListByOwner(ctx context.Context, ownerID uuid.UUID) ([]entity.RecurringTrip, error) {
	rows, err := r.queries.ListRecurringTripsByOwner(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	out := make([]entity.RecurringTrip, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapRecurring(row))
	}
	return out, nil
}

func (r *RecurringTripRepository) Get(ctx context.Context, id uuid.UUID) (entity.RecurringTrip, error) {
	row, err := r.queries.GetRecurringTrip(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.RecurringTrip{}, repo.ErrNotFound
	}
	if err != nil {
		return entity.RecurringTrip{}, err
	}
	return mapRecurring(row), nil
}

func (r *RecurringTripRepository) CountByOwner(ctx context.Context, ownerID uuid.UUID) (int64, error) {
	return r.queries.CountRecurringTripsByOwner(ctx, ownerID)
}

func (r *RecurringTripRepository) SetActive(ctx context.Context, id, ownerID uuid.UUID, active bool) (entity.RecurringTrip, error) {
	row, err := r.queries.SetRecurringTripActive(ctx, sqlc.SetRecurringTripActiveParams{ID: id, OwnerID: ownerID, Active: active})
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.RecurringTrip{}, repo.ErrNotFound
	}
	if err != nil {
		return entity.RecurringTrip{}, err
	}
	return mapRecurring(row), nil
}

func (r *RecurringTripRepository) Delete(ctx context.Context, id, ownerID uuid.UUID) (bool, error) {
	n, err := r.queries.DeleteRecurringTrip(ctx, sqlc.DeleteRecurringTripParams{ID: id, OwnerID: ownerID})
	return n > 0, err
}

func (r *RecurringTripRepository) ToAsk(ctx context.Context, tripDate time.Time, weekdayBit int) ([]entity.RecurringAsk, error) {
	rows, err := r.queries.RecurringTripsToAsk(ctx, sqlc.RecurringTripsToAskParams{WeekdayBit: int16(weekdayBit), TripDate: pgDate(tripDate)})
	if err != nil {
		return nil, err
	}
	out := make([]entity.RecurringAsk, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.RecurringAsk{ID: row.ID, TelegramID: row.TelegramID, LanguageCode: row.LanguageCode})
	}
	return out, nil
}

func (r *RecurringTripRepository) MarkAsked(ctx context.Context, id uuid.UUID, tripDate time.Time) (bool, error) {
	n, err := r.queries.MarkRecurringTripAsked(ctx, sqlc.MarkRecurringTripAskedParams{ID: id, TripDate: pgDate(tripDate)})
	return n > 0, err
}

func (r *RecurringTripRepository) Confirm(ctx context.Context, id, ownerID uuid.UUID, tripDate time.Time) (bool, error) {
	n, err := r.queries.ConfirmRecurringTrip(ctx, sqlc.ConfirmRecurringTripParams{ID: id, OwnerID: ownerID, TripDate: pgDate(tripDate)})
	return n > 0, err
}

func (r *RecurringTripRepository) ToPost(ctx context.Context) ([]entity.RecurringTrip, error) {
	rows, err := r.queries.RecurringTripsToPost(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]entity.RecurringTrip, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapRecurring(row))
	}
	return out, nil
}

func (r *RecurringTripRepository) MarkPosted(ctx context.Context, id uuid.UUID, tripDate time.Time) (bool, error) {
	n, err := r.queries.MarkRecurringTripPosted(ctx, sqlc.MarkRecurringTripPostedParams{ID: id, TripDate: pgDate(tripDate)})
	return n > 0, err
}
