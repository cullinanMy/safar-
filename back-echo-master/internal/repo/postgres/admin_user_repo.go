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

// UserDetail: one user for the admin panel — profile, counters, who rated him, his listings, reports against him.
func (r *AdminRepository) UserDetail(ctx context.Context, id uuid.UUID, limit int) (entity.AdminUserDetail, error) {
	p, err := r.queries.GetProfileByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.AdminUserDetail{}, repo.ErrNotFound
	}
	if err != nil {
		return entity.AdminUserDetail{}, err
	}
	d := entity.AdminUserDetail{Profile: mapProfile(p), Ratings: []entity.AdminUserRating{}, Listings: []entity.AdminUserListing{}, Reports: []entity.AdminUserReport{}}

	st, err := r.queries.AdminUserStats(ctx, id)
	if err != nil {
		return d, err
	}
	d.Stats = entity.AdminUserStats{
		ListingsTotal: st.ListingsTotal, ListingsActive: st.ListingsActive, FoundViaSafar: st.FoundViaSafar,
		ContactsReceived: st.ContactsReceived, ContactsMade: st.ContactsMade,
		Rating: st.Rating, RatingCount: st.RatingCount, RatingsGiven: st.RatingsGiven, NoShows: st.NoShows,
		ReportsAgainst: st.ReportsAgainst, ReportsBy: st.ReportsBy, Invited: st.Invited, Shares: st.Shares, Messages: st.Messages,
	}

	if inv, err := r.queries.AdminUserInviter(ctx, id); err == nil {
		d.Inviter = &entity.PersonRef{ID: inv.ID, FirstName: inv.FirstName, Username: inv.Username, TelegramID: inv.TelegramID}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return d, err
	}

	lim := int32(limit)
	ratings, err := r.queries.AdminUserRatings(ctx, sqlc.AdminUserRatingsParams{ToProfileID: id, Limit: lim})
	if err != nil {
		return d, err
	}
	for _, x := range ratings {
		item := entity.AdminUserRating{
			ID: x.ID, Stars: int(x.Stars), Tags: x.Tags, Comment: x.Comment, CreatedAt: x.CreatedAt.Time,
			From:       entity.PersonRef{ID: x.FromID, FirstName: x.FromName, Username: x.FromUsername, TelegramID: x.FromTelegramID, Role: entity.Role(x.FromRole)},
			FromRegion: x.FromRegion.String, ToRegion: x.ToRegion.String,
		}
		if item.Tags == nil {
			item.Tags = []string{}
		}
		if x.DepartsAt.Valid {
			t := x.DepartsAt.Time
			item.DepartsAt = &t
		}
		d.Ratings = append(d.Ratings, item)
	}

	listings, err := r.queries.AdminUserListings(ctx, sqlc.AdminUserListingsParams{OwnerID: id, Limit: lim})
	if err != nil {
		return d, err
	}
	for _, x := range listings {
		d.Listings = append(d.Listings, entity.AdminUserListing{
			ID: x.ID, Kind: entity.ListingKind(x.Kind), FromRegion: x.FromRegion, ToRegion: x.ToRegion, FromDistrict: x.FromDistrict, ToDistrict: x.ToDistrict,
			DepartsAt: x.DepartsAt.Time, Seats: int(x.Seats), Price: x.Price, Status: entity.ListingStatus(x.Status), CloseReason: x.CloseReason, CreatedAt: x.CreatedAt.Time,
		})
	}

	reports, err := r.queries.AdminUserReports(ctx, sqlc.AdminUserReportsParams{TargetID: id, Limit: lim})
	if err != nil {
		return d, err
	}
	for _, x := range reports {
		d.Reports = append(d.Reports, entity.AdminUserReport{
			ID: x.ID, Reason: entity.ReportReason(x.Reason), Comment: x.Comment, Status: x.Status, CreatedAt: x.CreatedAt.Time,
			Reporter: entity.PersonRef{ID: x.ReporterID, FirstName: x.ReporterName, Username: x.ReporterUsername, TelegramID: x.ReporterTelegramID},
		})
	}
	return d, nil
}
