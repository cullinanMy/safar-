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

type ListingRepository struct {
	queries *sqlc.Queries
}

func NewListingRepository(queries *sqlc.Queries) *ListingRepository {
	return &ListingRepository{queries: queries}
}

func (r *ListingRepository) Create(ctx context.Context, params repo.CreateListingParams) (entity.Listing, error) {
	row, err := r.queries.CreateListing(ctx, sqlc.CreateListingParams{
		ID:            params.ID,
		OwnerID:       params.OwnerID,
		Kind:          string(params.Kind),
		FromRegion:    params.FromRegion,
		FromPlace:     params.FromPlace,
		ToRegion:      params.ToRegion,
		ToPlace:       params.ToPlace,
		DepartsAt:     timestamptz(params.DepartsAt),
		Seats:         int16(params.Seats),
		Price:         params.Price,
		Comment:       params.Comment,
		Phone:         params.Phone,
		Amenities:     nonNil(params.Amenities),
		FromDistrict:  params.FromDistrict,
		ToDistrict:    params.ToDistrict,
		Parcel:        params.Parcel,
		CarBrands:     nonNil(params.CarBrands),
		PickupLat:     float8(params.PickupLat),
		PickupLng:     float8(params.PickupLng),
		PickupAddress: params.PickupAddress,
	})
	if err != nil {
		return entity.Listing{}, err
	}
	// Owner details are filled by the caller; return what was stored.
	return listingFromColumns(row, entity.ListingOwner{}), nil
}

func (r *ListingRepository) GetByID(ctx context.Context, id uuid.UUID) (entity.Listing, error) {
	row, err := r.queries.GetListingByID(ctx, id)
	if err != nil {
		return entity.Listing{}, mapNotFound(err)
	}
	return listingFromColumns(row.Listing, withAvatar(ownerOf(row.OwnerFirstName, row.OwnerUsername, row.OwnerCarModel, row.OwnerCarBrand, row.OwnerTelegramID, row.OwnerLanguageCode, row.OwnerGender, row.OwnerVerified, row.OwnerLicensed, row.OwnerRating, row.OwnerRatingCount), row.OwnerAvatarID)), nil
}

func (r *ListingRepository) ListActive(ctx context.Context, filter repo.ListingFilter) ([]entity.Listing, int64, error) {
	departsBefore := pgtype.Timestamptz{}
	if filter.DepartsBefore != nil {
		departsBefore = timestamptz(*filter.DepartsBefore)
	}
	parcel := pgtype.Bool{}
	if filter.Parcel != nil {
		parcel = pgtype.Bool{Bool: *filter.Parcel, Valid: true}
	}
	fromRegion := optionalText(filter.FromRegion)
	toRegion := optionalText(filter.ToRegion)

	total, err := r.queries.CountActiveListings(ctx, sqlc.CountActiveListingsParams{
		Kind:          string(filter.Kind),
		DepartsAfter:  timestamptz(filter.DepartsAfter),
		FromRegion:    fromRegion,
		ToRegion:      toRegion,
		DepartsBefore: departsBefore,
		Amenities:     nonNil(filter.Amenities),
		FromDistrict:  filter.FromDistrict,
		ToDistrict:    filter.ToDistrict,
		CarBrands:     nonNil(filter.CarBrands),
		Parcel:        parcel,
		TimeFrom:      clock(filter.TimeFrom),
		TimeTo:        clock(filter.TimeTo),
		Gender:        string(filter.Gender),
		VerifiedOnly:  filter.VerifiedOnly,
	})
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []entity.Listing{}, 0, nil
	}

	rows, err := r.queries.ListActiveListings(ctx, sqlc.ListActiveListingsParams{
		Kind:          string(filter.Kind),
		DepartsAfter:  timestamptz(filter.DepartsAfter),
		FromRegion:    fromRegion,
		ToRegion:      toRegion,
		DepartsBefore: departsBefore,
		Amenities:     nonNil(filter.Amenities),
		FromDistrict:  filter.FromDistrict,
		ToDistrict:    filter.ToDistrict,
		CarBrands:     nonNil(filter.CarBrands),
		Parcel:        parcel,
		TimeFrom:      clock(filter.TimeFrom),
		TimeTo:        clock(filter.TimeTo),
		Gender:        string(filter.Gender),
		VerifiedOnly:  filter.VerifiedOnly,
		RowLimit:      int32(filter.Limit),
		RowOffset:     int32(filter.Offset),
	})
	if err != nil {
		return nil, 0, err
	}

	items := make([]entity.Listing, 0, len(rows))
	for _, row := range rows {
		items = append(items, listingFromColumns(row.Listing, withAvatar(ownerOf(row.OwnerFirstName, row.OwnerUsername, row.OwnerCarModel, row.OwnerCarBrand, row.OwnerTelegramID, row.OwnerLanguageCode, row.OwnerGender, row.OwnerVerified, row.OwnerLicensed, row.OwnerRating, row.OwnerRatingCount), row.OwnerAvatarID)))
	}
	return items, total, nil
}

func (r *ListingRepository) ListByOwner(ctx context.Context, ownerID uuid.UUID, kind entity.ListingKind) ([]entity.Listing, error) {
	rows, err := r.queries.ListListingsByOwner(ctx, sqlc.ListListingsByOwnerParams{OwnerID: ownerID, Kind: string(kind)})
	if err != nil {
		return nil, err
	}
	items := make([]entity.Listing, 0, len(rows))
	for _, row := range rows {
		items = append(items, listingFromColumns(row.Listing, withAvatar(ownerOf(row.OwnerFirstName, row.OwnerUsername, row.OwnerCarModel, row.OwnerCarBrand, row.OwnerTelegramID, row.OwnerLanguageCode, row.OwnerGender, row.OwnerVerified, row.OwnerLicensed, row.OwnerRating, row.OwnerRatingCount), row.OwnerAvatarID)))
	}
	return items, nil
}

func (r *ListingRepository) CountOpenByOwner(ctx context.Context, ownerID uuid.UUID, departsAfter time.Time) (int64, error) {
	return r.queries.CountOpenListingsByOwner(ctx, sqlc.CountOpenListingsByOwnerParams{
		OwnerID:   ownerID,
		DepartsAt: timestamptz(departsAfter),
	})
}

func (r *ListingRepository) FindMatches(ctx context.Context, f repo.MatchFilter) ([]entity.Listing, error) {
	offerCar := pgtype.Text{}
	if f.OfferCar != nil {
		offerCar = pgtype.Text{String: *f.OfferCar, Valid: true}
	}
	rows, err := r.queries.FindMatchingListings(ctx, sqlc.FindMatchingListingsParams{
		Kind:         string(f.Kind),
		FromRegion:   f.FromRegion,
		ToRegion:     f.ToRegion,
		DepartsFrom:  timestamptz(f.DepartsFrom),
		DepartsTo:    timestamptz(f.DepartsTo),
		ExcludeOwner: f.ExcludeOwner,
		MinSeats:     int16(f.MinSeats),
		MaxSeats:     int16(f.MaxSeats),
		MustHave:     nonNil(f.MustHave),
		Within:       f.Within, // nil stays NULL = no upper bound
		WantedCars:   nonNil(f.WantedCars),
		OfferCar:     offerCar,
	})
	if err != nil {
		return nil, err
	}
	items := make([]entity.Listing, 0, len(rows))
	for _, row := range rows {
		items = append(items, listingFromColumns(row.Listing, withAvatar(ownerOf(row.OwnerFirstName, row.OwnerUsername, row.OwnerCarModel, row.OwnerCarBrand, row.OwnerTelegramID, row.OwnerLanguageCode, row.OwnerGender, row.OwnerVerified, row.OwnerLicensed, row.OwnerRating, row.OwnerRatingCount), row.OwnerAvatarID)))
	}
	return items, nil
}

func (r *ListingRepository) Close(ctx context.Context, id, ownerID uuid.UUID, reason entity.CloseReason) (bool, error) {
	affected, err := r.queries.CloseListing(ctx, sqlc.CloseListingParams{ID: id, OwnerID: ownerID, CloseReason: string(reason)})
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

func (r *ListingRepository) CloseAs(ctx context.Context, id, ownerID uuid.UUID, reason entity.CloseReason) (bool, error) {
	n, err := r.queries.CloseListingAs(ctx, sqlc.CloseListingAsParams{ID: id, OwnerID: ownerID, CloseReason: string(reason)})
	return n > 0, err
}

func (r *ListingRepository) UpdatePhone(ctx context.Context, ownerID uuid.UUID, phone string) error {
	return r.queries.UpdateOpenListingsPhone(ctx, sqlc.UpdateOpenListingsPhoneParams{OwnerID: ownerID, Phone: phone})
}

func (r *ListingRepository) SetChannelMessage(ctx context.Context, id uuid.UUID, messageID int64) error {
	return r.queries.SetListingChannelMessage(ctx, sqlc.SetListingChannelMessageParams{ID: id, ChannelMessageID: pgtype.Int8{Int64: messageID, Valid: true}})
}

// SearchMissRepository stores empty searches (demand without supply).
type SearchMissRepository struct {
	queries *sqlc.Queries
}

func NewSearchMissRepository(queries *sqlc.Queries) *SearchMissRepository {
	return &SearchMissRepository{queries: queries}
}

func (r *SearchMissRepository) Record(ctx context.Context, m repo.SearchMiss) error {
	date := pgtype.Date{}
	if m.Date != nil {
		date = pgtype.Date{Time: *m.Date, Valid: true}
	}
	profile := pgtype.UUID{}
	if m.ProfileID != uuid.Nil {
		profile = pgtype.UUID{Bytes: m.ProfileID, Valid: true}
	}
	return r.queries.CreateSearchMiss(ctx, sqlc.CreateSearchMissParams{
		ProfileID: profile, Kind: string(m.Kind), FromRegion: m.FromRegion, ToRegion: m.ToRegion,
		FromDistrict: m.FromDistrict, ToDistrict: m.ToDistrict, Date: date,
	})
}

func ownerOf(firstName, username, carModel, carBrand string, telegramID int64, lang, gender string, verified, licensed bool, rating float64, ratingCount int64) entity.ListingOwner {
	return entity.ListingOwner{FirstName: firstName, Username: username, CarModel: carModel, CarBrand: carBrand, TelegramID: telegramID, LanguageCode: lang,
		Gender: entity.Gender(gender), Verified: verified, Licensed: licensed, Rating: rating, RatingCount: ratingCount}
}

func withAvatar(o entity.ListingOwner, avatar pgtype.UUID) entity.ListingOwner {
	o.AvatarID = uuidPtr(avatar)
	return o
}

func uuidPtr(u pgtype.UUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	v := uuid.UUID(u.Bytes)
	return &v
}

func listingFromColumns(l sqlc.Listing, owner entity.ListingOwner) entity.Listing {
	return entity.Listing{
		ID:               l.ID,
		OwnerID:          l.OwnerID,
		Kind:             entity.ListingKind(l.Kind),
		FromRegion:       l.FromRegion,
		FromPlace:        l.FromPlace,
		ToRegion:         l.ToRegion,
		ToPlace:          l.ToPlace,
		DepartsAt:        l.DepartsAt.Time,
		Seats:            int(l.Seats),
		Price:            l.Price,
		Comment:          l.Comment,
		Phone:            l.Phone,
		Status:           entity.ListingStatus(l.Status),
		Amenities:        nonNil(l.Amenities),
		FromDistrict:     l.FromDistrict,
		ToDistrict:       l.ToDistrict,
		Parcel:           l.Parcel,
		CarBrands:        nonNil(l.CarBrands),
		PickupLat:        floatPtr(l.PickupLat),
		PickupLng:        floatPtr(l.PickupLng),
		PickupAddress:    l.PickupAddress,
		CloseReason:      entity.CloseReason(l.CloseReason),
		ChannelMessageID: int8Ptr(l.ChannelMessageID),
		FollowupSentAt:   timePtr(l.FollowupSentAt),
		CreatedAt:        l.CreatedAt.Time,
		UpdatedAt:        l.UpdatedAt.Time,
		Owner:            owner,
	}
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

func optionalText(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func float8(v *float64) pgtype.Float8 {
	if v == nil {
		return pgtype.Float8{}
	}
	return pgtype.Float8{Float64: *v, Valid: true}
}

func int8Ptr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	n := v.Int64
	return &n
}

func floatPtr(v pgtype.Float8) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}

// clock converts minutes from midnight to a Postgres time (nil = NULL).
func clock(minutes *int) pgtype.Time {
	if minutes == nil {
		return pgtype.Time{}
	}
	return pgtype.Time{Microseconds: int64(*minutes) * 60_000_000, Valid: true}
}
