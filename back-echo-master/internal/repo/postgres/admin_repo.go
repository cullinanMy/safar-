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

type AdminRepository struct {
	queries *sqlc.Queries
}

func NewAdminRepository(queries *sqlc.Queries) *AdminRepository {
	return &AdminRepository{queries: queries}
}

func (r *AdminRepository) Stats(ctx context.Context, since, departsAfter time.Time) (entity.AdminStats, error) {
	row, err := r.queries.AdminStats(ctx, sqlc.AdminStatsParams{Since: timestamptz(since), DepartsAfter: timestamptz(departsAfter)})
	if err != nil {
		return entity.AdminStats{}, err
	}
	// Top routes over the last 30 days
	routes, err := r.queries.AdminTopRoutes(ctx, timestamptz(since.AddDate(0, 0, -30)))
	if err != nil {
		return entity.AdminStats{}, err
	}
	stats := entity.AdminStats{
		UsersTotal: row.UsersTotal, Drivers: row.Drivers, Passengers: row.Passengers, UsersNew: row.UsersNew,
		UsersBlocked: row.UsersBlocked, ListingsTotal: row.ListingsTotal, OffersActive: row.OffersActive,
		RequestsActive: row.RequestsActive, ListingsNew: row.ListingsNew,
		FoundViaSafar: row.FoundViaSafar, FeedbackTotal: row.FeedbackTotal, RatingAvg: row.RatingAvg, ReportsOpen: row.ReportsOpen, VerificationsPending: row.VerificationsPending,
		TopRoutes: make([]entity.RouteCount, 0, len(routes)),
	}
	for _, rt := range routes {
		stats.TopRoutes = append(stats.TopRoutes, entity.RouteCount{FromRegion: rt.FromRegion, ToRegion: rt.ToRegion, Total: rt.Total})
	}
	return stats, nil
}

func (r *AdminRepository) Daily(ctx context.Context, from, to, departsAfter time.Time) (entity.DailyStats, error) {
	row, err := r.queries.AdminDaily(ctx, sqlc.AdminDailyParams{FromAt: timestamptz(from), ToAt: timestamptz(to), DepartsAfter: timestamptz(departsAfter)})
	if err != nil {
		return entity.DailyStats{}, err
	}
	return entity.DailyStats{
		From: from, To: to,
		UsersNew: row.UsersNew, DriversNew: row.DriversNew, PassengersNew: row.PassengersNew,
		OffersNew: row.OffersNew, RequestsNew: row.RequestsNew, Contacts: row.Contacts,
		FoundViaSafar: row.FoundViaSafar, Ratings: row.Ratings, Misses: row.Misses,
		UsersTotal: row.UsersTotal, Drivers: row.Drivers, Passengers: row.Passengers,
		OffersActive: row.OffersActive, RequestsActive: row.RequestsActive,
		VerificationsPending: row.VerificationsPending, ReportsOpen: row.ReportsOpen,
	}, nil
}

func (r *AdminRepository) ListUsers(ctx context.Context, f repo.AdminUserFilter) ([]entity.AdminUser, int64, error) {
	total, err := r.queries.AdminCountProfiles(ctx, sqlc.AdminCountProfilesParams{Role: f.Role, Search: f.Search, OnlyBlocked: f.OnlyBlocked})
	if err != nil || total == 0 {
		return []entity.AdminUser{}, total, err
	}
	rows, err := r.queries.AdminListProfiles(ctx, sqlc.AdminListProfilesParams{
		Role: f.Role, Search: f.Search, OnlyBlocked: f.OnlyBlocked, RowLimit: int32(f.Limit), RowOffset: int32(f.Offset),
	})
	if err != nil {
		return nil, 0, err
	}
	items := make([]entity.AdminUser, 0, len(rows))
	for _, row := range rows {
		items = append(items, entity.AdminUser{
			Profile:       mapProfile(row.Profile),
			ListingsCount: row.ListingsCount,
		})
	}
	return items, total, nil
}

func (r *AdminRepository) SetBlocked(ctx context.Context, profileID uuid.UUID, blocked bool, reason string) (entity.Profile, error) {
	p, err := r.queries.SetProfileBlocked(ctx, sqlc.SetProfileBlockedParams{Blocked: blocked, Reason: reason, ID: profileID})
	if err != nil {
		return entity.Profile{}, mapNotFound(err)
	}
	return mapProfile(p), nil
}

func (r *AdminRepository) ListListings(ctx context.Context, f repo.AdminListingFilter) ([]entity.AdminListing, int64, error) {
	from, to := time.Unix(0, 0).UTC(), time.Unix(0, 0).UTC()
	if !f.DayFrom.IsZero() {
		from, to = f.DayFrom, f.DayTo
	}
	total, err := r.queries.AdminCountListings(ctx, sqlc.AdminCountListingsParams{Kind: f.Kind, Status: f.Status, Search: f.Search, DayFrom: timestamptz(from), DayTo: timestamptz(to)})
	if err != nil || total == 0 {
		return []entity.AdminListing{}, total, err
	}
	rows, err := r.queries.AdminListListings(ctx, sqlc.AdminListListingsParams{
		Kind: f.Kind, Status: f.Status, Search: f.Search, DayFrom: timestamptz(from), DayTo: timestamptz(to), RowLimit: int32(f.Limit), RowOffset: int32(f.Offset),
	})
	if err != nil {
		return nil, 0, err
	}
	items := make([]entity.AdminListing, 0, len(rows))
	for _, row := range rows {
		l := listingFromColumns(row.Listing, ownerOf(row.OwnerFirstName, row.OwnerUsername, row.OwnerCarModel, row.OwnerCarBrand, row.OwnerTelegramID, row.OwnerLanguageCode, row.OwnerGender, row.OwnerVerified, row.OwnerLicensed, row.OwnerRating, row.OwnerRatingCount))
		items = append(items, entity.AdminListing{Listing: l, OwnerBlocked: row.OwnerBlocked})
	}
	return items, total, nil
}

func (r *AdminRepository) ListingAudience(ctx context.Context, listingID uuid.UUID) (entity.ListingAudience, error) {
	totals, err := r.queries.AdminListingAudienceTotals(ctx, listingID)
	if err != nil {
		return entity.ListingAudience{}, err
	}
	viewers, err := r.queries.AdminListingViewers(ctx, listingID)
	if err != nil {
		return entity.ListingAudience{}, err
	}
	contacts, err := r.queries.AdminListingContacts(ctx, listingID)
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

func (r *AdminRepository) CloseListing(ctx context.Context, id uuid.UUID) (bool, error) {
	n, err := r.queries.AdminCloseListing(ctx, id)
	return n > 0, err
}

func (r *AdminRepository) Recipients(ctx context.Context, role string) ([]entity.BroadcastRecipient, error) {
	rows, err := r.queries.ListBroadcastRecipients(ctx, role)
	if err != nil {
		return nil, err
	}
	out := make([]entity.BroadcastRecipient, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.BroadcastRecipient{ProfileID: row.ID, TelegramID: row.TelegramID, LanguageCode: row.LanguageCode})
	}
	return out, nil
}

func (r *AdminRepository) ListFeedback(ctx context.Context, rating, limit, offset int) ([]entity.AdminFeedback, int64, error) {
	total, err := r.queries.AdminCountFeedback(ctx, int32(rating))
	if err != nil || total == 0 {
		return []entity.AdminFeedback{}, total, err
	}
	rows, err := r.queries.AdminListFeedback(ctx, sqlc.AdminListFeedbackParams{Rating: int32(rating), RowLimit: int32(limit), RowOffset: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	out := make([]entity.AdminFeedback, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.AdminFeedback{
			Feedback:   mapFeedback(row.Feedback),
			AuthorName: row.AuthorFirstName, AuthorUsername: row.AuthorUsername,
			AuthorTelegramID: row.AuthorTelegramID, AuthorRole: entity.Role(row.AuthorRole),
		})
	}
	return out, total, nil
}

func (r *AdminRepository) SearchMisses(ctx context.Context, since time.Time) ([]entity.SearchMiss, error) {
	rows, err := r.queries.AdminSearchMisses(ctx, timestamptz(since))
	if err != nil {
		return nil, err
	}
	out := make([]entity.SearchMiss, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.SearchMiss{
			Kind: entity.ListingKind(row.Kind), FromRegion: row.FromRegion, ToRegion: row.ToRegion,
			Searches: row.Searches, People: row.People, Upcoming: row.Upcoming, LastAt: row.LastAt.Time,
		})
	}
	return out, nil
}

func (r *AdminRepository) Reports(ctx context.Context, status string, limit, offset int) ([]entity.AdminReport, int64, error) {
	total, err := r.queries.AdminCountReports(ctx, status)
	if err != nil || total == 0 {
		return []entity.AdminReport{}, total, err
	}
	rows, err := r.queries.AdminListReports(ctx, sqlc.AdminListReportsParams{Status: status, RowLimit: int32(limit), RowOffset: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	out := make([]entity.AdminReport, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.AdminReport{
			Report: mapReport(row.Report), ReporterName: row.ReporterName, ReporterTelegramID: row.ReporterTelegramID,
			TargetName: row.TargetName, TargetUsername: row.TargetUsername, TargetTelegramID: row.TargetTelegramID,
			TargetPhone: row.TargetPhone, TargetRole: entity.Role(row.TargetRole), TargetBlocked: row.TargetBlocked, TargetReports: row.TargetReports,
		})
	}
	return out, total, nil
}

func (r *AdminRepository) ResolveReport(ctx context.Context, id uuid.UUID) (bool, error) {
	n, err := r.queries.AdminResolveReport(ctx, id)
	return n > 0, err
}

type FeedbackRepository struct {
	queries *sqlc.Queries
}

func NewFeedbackRepository(queries *sqlc.Queries) *FeedbackRepository {
	return &FeedbackRepository{queries: queries}
}

func (r *FeedbackRepository) Create(ctx context.Context, p repo.CreateFeedbackParams) (entity.Feedback, error) {
	listingID := pgtype.UUID{}
	if p.ListingID != nil {
		listingID = pgtype.UUID{Bytes: *p.ListingID, Valid: true}
	}
	row, err := r.queries.CreateFeedback(ctx, sqlc.CreateFeedbackParams{
		ID: p.ID, ProfileID: p.ProfileID, ListingID: listingID, Rating: int16(p.Rating), Comment: p.Comment,
	})
	if err != nil {
		return entity.Feedback{}, err
	}
	return mapFeedback(row), nil
}

func mapFeedback(f sqlc.Feedback) entity.Feedback {
	out := entity.Feedback{ID: f.ID, ProfileID: f.ProfileID, Rating: int(f.Rating), Comment: f.Comment, CreatedAt: f.CreatedAt.Time}
	if f.ListingID.Valid {
		id := uuid.UUID(f.ListingID.Bytes)
		out.ListingID = &id
	}
	return out
}

type SettingsRepository struct {
	queries *sqlc.Queries
}

func NewSettingsRepository(queries *sqlc.Queries) *SettingsRepository {
	return &SettingsRepository{queries: queries}
}

func (r *SettingsRepository) Get(ctx context.Context, key string) ([]byte, error) {
	v, err := r.queries.GetSetting(ctx, key)
	if err != nil {
		return nil, mapNotFound(err)
	}
	return v, nil
}

func (r *SettingsRepository) Set(ctx context.Context, key string, value []byte) error {
	return r.queries.UpsertSetting(ctx, sqlc.UpsertSettingParams{Key: key, Value: value})
}

func (r *AdminRepository) Verifications(ctx context.Context, status entity.VerificationStatus, limit, offset int) ([]entity.AdminVerification, int64, error) {
	rows, err := r.queries.AdminListVerifications(ctx, sqlc.AdminListVerificationsParams{Status: string(status), Limit: int32(limit), Offset: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.AdminCountVerifications(ctx, string(status))
	if err != nil {
		return nil, 0, err
	}
	out := make([]entity.AdminVerification, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.AdminVerification{
			Verification: mapVerification(sqlc.Verification{
				ID: row.ID, ProfileID: row.ProfileID, Status: row.Status, FileIds: row.FileIds, PhotosCount: row.PhotosCount, RejectReason: row.RejectReason,
				CreatedAt: row.CreatedAt, SubmittedAt: row.SubmittedAt, ReviewedAt: row.ReviewedAt,
			}),
			FirstName: row.FirstName, LastName: row.LastName, Username: row.Username, TelegramID: row.TelegramID,
			Phone: row.Phone, CarBrand: row.CarBrand, CarModel: row.CarModel, Verified: row.Verified, Licensed: row.Licensed,
		})
	}
	return out, total, nil
}

func (r *AdminRepository) NoShows(ctx context.Context, since time.Time, minCount int64) ([]entity.NoShowAlert, error) {
	rows, err := r.queries.AdminNoShows(ctx, sqlc.AdminNoShowsParams{Since: timestamptz(since), MinCount: minCount})
	if err != nil {
		return nil, err
	}
	out := make([]entity.NoShowAlert, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.NoShowAlert{ProfileID: row.ID, FirstName: row.FirstName, LastName: row.LastName, Username: row.Username, Role: entity.Role(row.Role), Total: row.Total})
	}
	return out, nil
}

func (r *AdminRepository) Shares(ctx context.Context, since time.Time) (entity.ShareStats, error) {
	row, err := r.queries.AdminShareStats(ctx, timestamptz(since))
	if err != nil {
		return entity.ShareStats{}, err
	}
	top, err := r.queries.AdminTopSharedListings(ctx, timestamptz(since))
	if err != nil {
		return entity.ShareStats{}, err
	}
	st := entity.ShareStats{Total: row.Total, Recent: row.Recent, Sharers: row.Sharers, Top: make([]entity.SharedListing, 0, len(top))}
	for _, t := range top {
		st.Top = append(st.Top, entity.SharedListing{ListingID: t.ID, Kind: entity.ListingKind(t.Kind), FromRegion: t.FromRegion, ToRegion: t.ToRegion, OwnerName: t.FirstName, OwnerUser: t.Username, Shares: t.Shares})
	}
	return st, nil
}

func (r *AdminRepository) SharesInRange(ctx context.Context, from, to time.Time) (int64, error) {
	return r.queries.AdminSharesInRange(ctx, sqlc.AdminSharesInRangeParams{FromAt: timestamptz(from), ToAt: timestamptz(to)})
}

func (r *AdminRepository) FreeDrivers(ctx context.Context, now, since time.Time) (entity.FreeDriverStats, error) {
	row, err := r.queries.AdminAvailabilityStats(ctx, sqlc.AdminAvailabilityStatsParams{Now: timestamptz(now), Since: timestamptz(since)})
	if err != nil {
		return entity.FreeDriverStats{}, err
	}
	regions, err := r.queries.AdminAvailabilityByRegion(ctx, timestamptz(now))
	if err != nil {
		return entity.FreeDriverStats{}, err
	}
	st := entity.FreeDriverStats{FreeNow: row.FreeNow, MarksRecent: row.MarksRecent, DriversRecent: row.DriversRecent, MarksTotal: row.MarksTotal, ByRegion: make([]entity.RegionCount, 0, len(regions))}
	for _, x := range regions {
		st.ByRegion = append(st.ByRegion, entity.RegionCount{Region: x.Region, Total: x.Total})
	}
	return st, nil
}

func (r *AdminRepository) FreeDriversInRange(ctx context.Context, from, to time.Time) (int64, int64, error) {
	row, err := r.queries.AdminAvailabilityInRange(ctx, sqlc.AdminAvailabilityInRangeParams{FromAt: timestamptz(from), ToAt: timestamptz(to)})
	if err != nil {
		return 0, 0, err
	}
	return row.Marks, row.Drivers, nil
}
