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
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/photo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/trip"
)

type tagCountDTO struct {
	Tag       string `json:"tag"`
	Total     int64  `json:"total"`
	Complaint bool   `json:"complaint"`
}

// Haydovchi/yo'lovchi sahifasi: telefon va Telegram id yo'q.
func registerPublicProfiles(api huma.API, trips *trip.Service, photos *photo.Service) {
	type PublicInput struct {
		ID string `path:"id" format:"uuid"`
	}
	type PublicOutput struct {
		Body struct {
			ID          string        `json:"id"`
			FirstName   string        `json:"first_name"`
			Role        string        `json:"role" enum:",driver,passenger"`
			Gender      string        `json:"gender" enum:",male,female"`
			Verified    bool          `json:"verified"`
			Licensed    bool          `json:"licensed"`
			AvatarURL   string        `json:"avatar_url"`
			CarBrand    string        `json:"car_brand"`
			CarModel    string        `json:"car_model"`
			CarPhotos   []string      `json:"car_photos"`
			Rating      float64       `json:"rating"`
			RatingCount int64         `json:"rating_count"`
			Trips       int64         `json:"trips" doc:"Listings closed as found through Safar"`
			Tags        []tagCountDTO `json:"tags"`
			MemberSince time.Time     `json:"member_since"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "profile-public", Method: stdhttp.MethodGet, Path: "/profiles/{id}", Summary: "Public driver/passenger page", Tags: []string{"profile"},
	}), func(ctx context.Context, in *PublicInput) (*PublicOutput, error) {
		if _, err := currentProfile(ctx); err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		pp, err := trips.PublicProfile(ctx, id)
		if errors.Is(err, trip.ErrNotFound) {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load profile")
		}
		p := pp.Profile
		out := &PublicOutput{}
		b := &out.Body
		b.ID, b.FirstName, b.Role, b.Gender, b.Verified, b.Licensed = p.ID.String(), p.FirstName, string(p.Role), string(p.Gender), p.Verified, p.Licensed
		b.AvatarURL, b.Rating, b.RatingCount, b.Trips, b.MemberSince = mediaURL(p.AvatarID), pp.Rating, pp.RatingCount, pp.Trips, p.CreatedAt.UTC()
		b.CarPhotos = []string{}
		if p.Role == entity.RoleDriver {
			b.CarBrand, b.CarModel = p.CarBrand, p.CarModel
			if photos != nil {
				if list, err := photos.List(ctx, p.ID); err == nil {
					for _, ph := range list {
						if ph.Kind == entity.PhotoCar {
							id := ph.ID
							b.CarPhotos = append(b.CarPhotos, mediaURL(&id))
						}
					}
				}
			}
		}
		b.Tags = make([]tagCountDTO, 0, len(pp.Tags))
		for _, t := range pp.Tags {
			b.Tags = append(b.Tags, tagCountDTO{Tag: t.Tag, Total: t.Total, Complaint: entity.IsComplaintTag(t.Tag)})
		}
		return out, nil
	})
}

func registerAdminShares(api huma.API, svc *admin.Service) {
	type SharesInput struct {
		Days int `query:"days" minimum:"1" maximum:"365" default:"7"`
	}
	type SharedDTO struct {
		ListingID  string `json:"listing_id"`
		Kind       string `json:"kind"`
		FromRegion string `json:"from_region"`
		ToRegion   string `json:"to_region"`
		OwnerName  string `json:"owner_name"`
		OwnerUser  string `json:"owner_username"`
		Shares     int64  `json:"shares"`
	}
	type SharesOutput struct {
		Body struct {
			Total   int64       `json:"total" doc:"All time"`
			Recent  int64       `json:"recent" doc:"In the last N days"`
			Sharers int64       `json:"sharers" doc:"People who shared at least once"`
			Top     []SharedDTO `json:"top"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-shares", Method: stdhttp.MethodGet, Path: "/admin/shares", Summary: "How often listings are shared", Tags: []string{"admin"},
	}), func(ctx context.Context, in *SharesInput) (*SharesOutput, error) {
		st, err := svc.Shares(ctx, in.Days)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load")
		}
		out := &SharesOutput{}
		out.Body.Total, out.Body.Recent, out.Body.Sharers = st.Total, st.Recent, st.Sharers
		out.Body.Top = make([]SharedDTO, 0, len(st.Top))
		for _, x := range st.Top {
			out.Body.Top = append(out.Body.Top, SharedDTO{ListingID: x.ListingID.String(), Kind: string(x.Kind), FromRegion: x.FromRegion, ToRegion: x.ToRegion, OwnerName: x.OwnerName, OwnerUser: x.OwnerUser, Shares: x.Shares})
		}
		return out, nil
	})
}

func registerAdminFreeDrivers(api huma.API, svc *admin.Service) {
	type FreeInput struct {
		Days int `query:"days" minimum:"1" maximum:"365" default:"7"`
	}
	type RegionDTO struct {
		Region string `json:"region"`
		Total  int64  `json:"total"`
	}
	type FreeOutput struct {
		Body struct {
			FreeNow       int64       `json:"free_now"`
			MarksRecent   int64       `json:"marks_recent" doc:"\"I am free\" taps in the last N days"`
			DriversRecent int64       `json:"drivers_recent" doc:"Distinct drivers in the last N days"`
			MarksTotal    int64       `json:"marks_total"`
			ByRegion      []RegionDTO `json:"by_region" doc:"Free right now, per region"`
			// "Band bo'ldim" javoblari va bo'sh haydovchilarga qo'ng'iroqlar (oxirgi N kun)
			FoundSafarRecent int64 `json:"found_safar_recent"`
			FoundOtherRecent int64 `json:"found_other_recent"`
			BusyRecent       int64 `json:"busy_recent"`
			CallsRecent      int64 `json:"calls_recent" doc:"Passengers' call taps on free drivers"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-free-drivers", Method: stdhttp.MethodGet, Path: "/admin/free-drivers", Summary: "\"I am free now\" statistics", Tags: []string{"admin"},
	}), func(ctx context.Context, in *FreeInput) (*FreeOutput, error) {
		st, err := svc.FreeDrivers(ctx, in.Days)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load")
		}
		out := &FreeOutput{}
		out.Body.FreeNow, out.Body.MarksRecent, out.Body.DriversRecent, out.Body.MarksTotal = st.FreeNow, st.MarksRecent, st.DriversRecent, st.MarksTotal
		out.Body.FoundSafarRecent, out.Body.FoundOtherRecent, out.Body.BusyRecent, out.Body.CallsRecent = st.FoundSafarRecent, st.FoundOtherRecent, st.BusyRecent, st.CallsRecent
		out.Body.ByRegion = make([]RegionDTO, 0, len(st.ByRegion))
		for _, x := range st.ByRegion {
			out.Body.ByRegion = append(out.Body.ByRegion, RegionDTO{Region: x.Region, Total: x.Total})
		}
		return out, nil
	})
}

func registerAdminNoShows(api huma.API, svc *admin.Service) {
	type NoShowInput struct {
		Days int `query:"days" minimum:"1" maximum:"365" default:"30"`
	}
	type NoShowDTO struct {
		ProfileID string `json:"profile_id"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Username  string `json:"username"`
		Role      string `json:"role"`
		Total     int64  `json:"total"`
	}
	type NoShowOutput struct {
		Body struct {
			Items []NoShowDTO `json:"items"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-no-shows", Method: stdhttp.MethodGet, Path: "/admin/no-shows",
		Summary: "People marked \"did not show up\" several times", Tags: []string{"admin"},
	}), func(ctx context.Context, in *NoShowInput) (*NoShowOutput, error) {
		items, err := svc.NoShows(ctx, in.Days)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load")
		}
		out := &NoShowOutput{}
		out.Body.Items = make([]NoShowDTO, 0, len(items))
		for _, x := range items {
			out.Body.Items = append(out.Body.Items, NoShowDTO{ProfileID: x.ProfileID.String(), FirstName: x.FirstName, LastName: x.LastName, Username: x.Username, Role: string(x.Role), Total: x.Total})
		}
		return out, nil
	})
}
