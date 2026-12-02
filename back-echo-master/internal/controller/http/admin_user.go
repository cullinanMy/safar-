package http

import (
	"context"
	"errors"
	stdhttp "net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/admin"
)

// Admin panel: bitta foydalanuvchi sahifasi — profil, sanoqlar, kim baho bergan, e'lonlari, shikoyatlar.
func registerAdminUserDetail(api huma.API, svc *admin.Service, toUser func(entity.AdminUser) adminUserDTO) {
	type PersonDTO struct {
		ID         string `json:"id"`
		FirstName  string `json:"first_name"`
		Username   string `json:"username"`
		TelegramID int64  `json:"telegram_id"`
		Role       string `json:"role"`
	}
	person := func(p entity.PersonRef) PersonDTO {
		return PersonDTO{ID: p.ID.String(), FirstName: p.FirstName, Username: p.Username, TelegramID: p.TelegramID, Role: string(p.Role)}
	}
	type StatsDTO struct {
		ListingsTotal    int64   `json:"listings_total"`
		ListingsActive   int64   `json:"listings_active"`
		FoundViaSafar    int64   `json:"found_via_safar"`
		ContactsReceived int64   `json:"contacts_received"`
		ContactsMade     int64   `json:"contacts_made"`
		Rating           float64 `json:"rating"`
		RatingCount      int64   `json:"rating_count"`
		RatingsGiven     int64   `json:"ratings_given"`
		NoShows          int64   `json:"no_shows"`
		ReportsAgainst   int64   `json:"reports_against"`
		ReportsBy        int64   `json:"reports_by"`
		Invited          int64   `json:"invited"`
		Shares           int64   `json:"shares"`
		Messages         int64   `json:"messages"`
	}
	type RatingDTO struct {
		ID         string     `json:"id"`
		Stars      int        `json:"stars"`
		Tags       []string   `json:"tags"`
		Comment    string     `json:"comment"`
		CreatedAt  time.Time  `json:"created_at"`
		From       PersonDTO  `json:"from"`
		FromRegion string     `json:"from_region"`
		ToRegion   string     `json:"to_region"`
		DepartsAt  *time.Time `json:"departs_at,omitempty"`
	}
	type UserListingDTO struct {
		ID           string    `json:"id"`
		Kind         string    `json:"kind"`
		FromRegion   string    `json:"from_region"`
		ToRegion     string    `json:"to_region"`
		FromDistrict string    `json:"from_district"`
		ToDistrict   string    `json:"to_district"`
		DepartsAt    time.Time `json:"departs_at"`
		Seats        int       `json:"seats"`
		Price        int64     `json:"price"`
		Status       string    `json:"status"`
		CloseReason  string    `json:"close_reason"`
		CreatedAt    time.Time `json:"created_at"`
	}
	type UserReportDTO struct {
		ID        string    `json:"id"`
		Reason    string    `json:"reason"`
		Comment   string    `json:"comment"`
		Status    string    `json:"status"`
		CreatedAt time.Time `json:"created_at"`
		Reporter  PersonDTO `json:"reporter"`
	}
	type DetailInput struct {
		ID string `path:"id" format:"uuid"`
	}
	type DetailOutput struct {
		Body struct {
			User     adminUserDTO     `json:"user"`
			Stats    StatsDTO         `json:"stats"`
			Inviter  *PersonDTO       `json:"inviter,omitempty"`
			Ratings  []RatingDTO      `json:"ratings"`
			Listings []UserListingDTO `json:"listings"`
			Reports  []UserReportDTO  `json:"reports"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-user", Method: stdhttp.MethodGet, Path: "/admin/users/{id}", Summary: "One user: stats, ratings received, listings, reports", Tags: []string{"admin"},
	}), func(ctx context.Context, in *DetailInput) (*DetailOutput, error) {
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		d, err := svc.User(ctx, id)
		if errors.Is(err, admin.ErrNotFound) {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load user")
		}
		out := &DetailOutput{}
		b := &out.Body
		b.User = toUser(entity.AdminUser{Profile: d.Profile, ListingsCount: d.Stats.ListingsTotal})
		b.Stats = StatsDTO(d.Stats)
		if d.Inviter != nil {
			p := person(*d.Inviter)
			b.Inviter = &p
		}
		b.Ratings = make([]RatingDTO, 0, len(d.Ratings))
		for _, x := range d.Ratings {
			r := RatingDTO{ID: x.ID.String(), Stars: x.Stars, Tags: x.Tags, Comment: x.Comment, CreatedAt: x.CreatedAt.UTC(), From: person(x.From), FromRegion: x.FromRegion, ToRegion: x.ToRegion}
			if x.DepartsAt != nil {
				t := x.DepartsAt.UTC()
				r.DepartsAt = &t
			}
			b.Ratings = append(b.Ratings, r)
		}
		b.Listings = make([]UserListingDTO, 0, len(d.Listings))
		for _, x := range d.Listings {
			b.Listings = append(b.Listings, UserListingDTO{ID: x.ID.String(), Kind: string(x.Kind), FromRegion: x.FromRegion, ToRegion: x.ToRegion, FromDistrict: x.FromDistrict, ToDistrict: x.ToDistrict,
				DepartsAt: x.DepartsAt.UTC(), Seats: x.Seats, Price: x.Price, Status: string(x.Status), CloseReason: x.CloseReason, CreatedAt: x.CreatedAt.UTC()})
		}
		b.Reports = make([]UserReportDTO, 0, len(d.Reports))
		for _, x := range d.Reports {
			b.Reports = append(b.Reports, UserReportDTO{ID: x.ID.String(), Reason: string(x.Reason), Comment: x.Comment, Status: x.Status, CreatedAt: x.CreatedAt.UTC(), Reporter: person(x.Reporter)})
		}
		return out, nil
	})
}
