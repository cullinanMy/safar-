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

// TripRepository: follow-ups after departure, contacts and ratings.
type TripRepository struct {
	queries *sqlc.Queries
}

func NewTripRepository(queries *sqlc.Queries) *TripRepository {
	return &TripRepository{queries: queries}
}

func (r *TripRepository) FollowupDue(ctx context.Context, departedBefore, notOlderThan time.Time) ([]entity.FollowupDue, error) {
	rows, err := r.queries.ListFollowupDue(ctx, sqlc.ListFollowupDueParams{Before: timestamptz(departedBefore), NotOlderThan: timestamptz(notOlderThan)})
	if err != nil {
		return nil, err
	}
	out := make([]entity.FollowupDue, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.FollowupDue{
			ID: row.ID, OwnerID: row.OwnerID, Kind: entity.ListingKind(row.Kind), FromRegion: row.FromRegion, ToRegion: row.ToRegion,
			DepartsAt: row.DepartsAt.Time, OwnerTelegram: row.OwnerTelegramID, OwnerLanguage: row.OwnerLanguageCode,
		})
	}
	return out, nil
}

func (r *TripRepository) MarkFollowupSent(ctx context.Context, listingID uuid.UUID) error {
	return r.queries.MarkFollowupSent(ctx, listingID)
}

func (r *TripRepository) Expire(ctx context.Context, before time.Time) ([]entity.Listing, error) {
	rows, err := r.queries.ExpireListings(ctx, timestamptz(before))
	if err != nil {
		return nil, err
	}
	out := make([]entity.Listing, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.Listing{ID: row.ID, Status: entity.ListingClosed, CloseReason: entity.CloseExpired, ChannelMessageID: int8Ptr(row.ChannelMessageID)})
	}
	return out, nil
}

func (r *TripRepository) RecordContact(ctx context.Context, listingID, viewerID uuid.UUID) (bool, error) {
	n, err := r.queries.UpsertContact(ctx, sqlc.UpsertContactParams{ListingID: listingID, ViewerID: viewerID})
	return n > 0, err
}

func (r *TripRepository) Counterparts(ctx context.Context, listingID, ownerID uuid.UUID, from, to time.Time) ([]entity.Counterpart, error) {
	rows, err := r.queries.ListTripCounterparts(ctx, sqlc.ListTripCounterpartsParams{OwnerID: ownerID, FromAt: timestamptz(from), ToAt: timestamptz(to), ListingID: listingID})
	if err != nil {
		return nil, err
	}
	out := make([]entity.Counterpart, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.Counterpart{ProfileID: row.ProfileID, FirstName: row.FirstName, CarBrand: row.CarBrand, CarModel: row.CarModel, Role: entity.Role(row.Role)})
	}
	return out, nil
}

func (r *TripRepository) Rate(ctx context.Context, in entity.Rating) (entity.Rating, error) {
	listing := pgtype.UUID{}
	if in.ListingID != nil {
		listing = pgtype.UUID{Bytes: *in.ListingID, Valid: true}
	}
	row, err := r.queries.UpsertRating(ctx, sqlc.UpsertRatingParams{
		ID: in.ID, FromProfileID: in.FromProfileID, ToProfileID: in.ToProfileID, ListingID: listing, Stars: int16(in.Stars), Comment: in.Comment, Tags: nonNil(in.Tags),
	})
	if err != nil {
		return entity.Rating{}, err
	}
	out := entity.Rating{ID: row.ID, FromProfileID: row.FromProfileID, ToProfileID: row.ToProfileID, Stars: int(row.Stars), Comment: row.Comment, Tags: nonNil(row.Tags), CreatedAt: row.CreatedAt.Time}
	if row.ListingID.Valid {
		id := uuid.UUID(row.ListingID.Bytes)
		out.ListingID = &id
	}
	return out, nil
}

func (r *TripRepository) ProfileRating(ctx context.Context, profileID uuid.UUID) (float64, int64, error) {
	row, err := r.queries.GetProfileRating(ctx, profileID)
	if err != nil {
		return 0, 0, err
	}
	return row.Avg, row.Total, nil
}

// ReportRepository stores complaints about users.
type ReportRepository struct {
	queries *sqlc.Queries
}

func NewReportRepository(queries *sqlc.Queries) *ReportRepository {
	return &ReportRepository{queries: queries}
}

func (r *ReportRepository) Create(ctx context.Context, in entity.Report) (entity.Report, error) {
	listing := pgtype.UUID{}
	if in.ListingID != nil {
		listing = pgtype.UUID{Bytes: *in.ListingID, Valid: true}
	}
	row, err := r.queries.CreateReport(ctx, sqlc.CreateReportParams{
		ID: in.ID, ReporterID: in.ReporterID, TargetID: in.TargetID, ListingID: listing, Reason: string(in.Reason), Comment: in.Comment,
	})
	if err != nil {
		return entity.Report{}, err
	}
	return mapReport(row), nil
}

func (r *ReportRepository) RecentByReporter(ctx context.Context, reporterID uuid.UUID) (int64, error) {
	return r.queries.CountOpenReportsBy(ctx, reporterID)
}

func mapReport(row sqlc.Report) entity.Report {
	out := entity.Report{
		ID: row.ID, ReporterID: row.ReporterID, TargetID: row.TargetID, Reason: entity.ReportReason(row.Reason),
		Comment: row.Comment, Status: row.Status, CreatedAt: row.CreatedAt.Time, ResolvedAt: timePtr(row.ResolvedAt),
	}
	if row.ListingID.Valid {
		id := uuid.UUID(row.ListingID.Bytes)
		out.ListingID = &id
	}
	return out
}

func (r *TripRepository) PublicProfile(ctx context.Context, profileID uuid.UUID) (entity.PublicProfile, error) {
	row, err := r.queries.GetPublicProfile(ctx, profileID)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.PublicProfile{}, repo.ErrNotFound
	}
	if err != nil {
		return entity.PublicProfile{}, err
	}
	return entity.PublicProfile{Profile: mapProfile(row.Profile), Rating: row.Rating, RatingCount: row.RatingCount, Trips: row.Trips}, nil
}

func (r *TripRepository) RatingTags(ctx context.Context, profileID uuid.UUID) ([]entity.TagCount, error) {
	rows, err := r.queries.ProfileRatingTags(ctx, profileID)
	if err != nil {
		return nil, err
	}
	out := make([]entity.TagCount, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.TagCount{Tag: row.Tag, Total: row.Total})
	}
	return out, nil
}

// Audience: for the listing's owner (the service checks ownership).
func (r *TripRepository) Audience(ctx context.Context, listingID uuid.UUID) (entity.ListingAudience, error) {
	return loadAudience(ctx, r.queries, listingID)
}

// loadAudience: who opened the listing and who tapped call/write (admin panel and the owner share it).
func loadAudience(ctx context.Context, q *sqlc.Queries, listingID uuid.UUID) (entity.ListingAudience, error) {
	totals, err := q.AdminListingAudienceTotals(ctx, listingID)
	if err != nil {
		return entity.ListingAudience{}, err
	}
	viewers, err := q.AdminListingViewers(ctx, listingID)
	if err != nil {
		return entity.ListingAudience{}, err
	}
	contacts, err := q.AdminListingContacts(ctx, listingID)
	if err != nil {
		return entity.ListingAudience{}, err
	}
	out := entity.ListingAudience{
		ViewersTotal: totals.Viewers, Opens: totals.Opens, ContactsTotal: totals.Contacts,
		Viewers: make([]entity.AudienceEntry, 0, len(viewers)), Contacts: make([]entity.AudienceEntry, 0, len(contacts)),
	}
	for _, v := range viewers {
		out.Viewers = append(out.Viewers, entity.AudienceEntry{
			ProfileID: v.ProfileID, FirstName: v.FirstName, LastName: v.LastName, Username: v.Username,
			TelegramID: v.TelegramID, At: v.At.Time, Count: int(v.Views),
		})
	}
	for _, c := range contacts {
		out.Contacts = append(out.Contacts, entity.AudienceEntry{
			ProfileID: c.ProfileID, FirstName: c.FirstName, LastName: c.LastName, Username: c.Username,
			TelegramID: c.TelegramID, At: c.At.Time, Count: 1,
		})
	}
	return out, nil
}

func (r *TripRepository) RecordView(ctx context.Context, listingID, viewerID uuid.UUID) error {
	return r.queries.UpsertListingView(ctx, sqlc.UpsertListingViewParams{ListingID: listingID, ViewerID: viewerID})
}

func (r *TripRepository) RecordShare(ctx context.Context, listingID, profileID uuid.UUID) error {
	return r.queries.CreateListingShare(ctx, sqlc.CreateListingShareParams{ListingID: listingID, ProfileID: profileID})
}
