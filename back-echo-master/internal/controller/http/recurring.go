package http

import (
	"context"
	"errors"
	stdhttp "net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/listing"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/recurring"
)

const (
	codeTooManyRecurring = "too_many_recurring"
	codeBadWeekdays      = "bad_weekdays"
)

type recurringDTO struct {
	ID           string    `json:"id"`
	Kind         string    `json:"kind" enum:"offer,request"`
	FromRegion   string    `json:"from_region"`
	FromDistrict string    `json:"from_district"`
	FromPlace    string    `json:"from_place"`
	ToRegion     string    `json:"to_region"`
	ToDistrict   string    `json:"to_district"`
	ToPlace      string    `json:"to_place"`
	DepartTime   string    `json:"depart_time" doc:"HH:MM, Tashkent"`
	Weekdays     int       `json:"weekdays" doc:"Bit mask: Monday = 1 ... Sunday = 64"`
	Seats        int       `json:"seats"`
	Price        int64     `json:"price"`
	Parcel       bool      `json:"parcel"`
	Active       bool      `json:"active"`
	PostedFor    string    `json:"posted_for,omitempty" doc:"Last day a listing was posted (YYYY-MM-DD)"`
	CreatedAt    time.Time `json:"created_at"`
}

func toRecurringDTO(t entity.RecurringTrip) recurringDTO {
	d := recurringDTO{ID: t.ID.String(), Kind: string(t.Kind), FromRegion: t.FromRegion, FromDistrict: t.FromDistrict, FromPlace: t.FromPlace,
		ToRegion: t.ToRegion, ToDistrict: t.ToDistrict, ToPlace: t.ToPlace, DepartTime: t.DepartTime, Weekdays: t.Weekdays,
		Seats: t.Seats, Price: t.Price, Parcel: t.Parcel, Active: t.Active, CreatedAt: t.CreatedAt.UTC()}
	if t.PostedFor != nil {
		d.PostedFor = t.PostedFor.Format(time.DateOnly)
	}
	return d
}

// Doimiy reys: bir marta kiritiladi, bot har kuni kechqurun so'raydi.
func registerRecurring(api huma.API, svc *recurring.Service) {
	tags := []string{"recurring"}

	type RecurringListOutput struct {
		Body struct {
			Items []recurringDTO `json:"items"`
			Max   int            `json:"max"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "recurring-list", Method: stdhttp.MethodGet, Path: "/recurring", Summary: "My regular trips", Tags: tags,
	}), func(ctx context.Context, _ *struct{}) (*RecurringListOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		items, err := svc.List(ctx, p)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load regular trips")
		}
		out := &RecurringListOutput{}
		out.Body.Max = recurring.MaxPerUser
		out.Body.Items = make([]recurringDTO, 0, len(items))
		for _, t := range items {
			out.Body.Items = append(out.Body.Items, toRecurringDTO(t))
		}
		return out, nil
	})

	type RecurringCreateInput struct {
		Body struct {
			Kind          string   `json:"kind" enum:"offer,request"`
			FromRegion    string   `json:"from_region"`
			FromPlace     string   `json:"from_place,omitempty" maxLength:"80"`
			ToRegion      string   `json:"to_region"`
			ToPlace       string   `json:"to_place,omitempty" maxLength:"80"`
			FromDistrict  string   `json:"from_district,omitempty"`
			ToDistrict    string   `json:"to_district,omitempty"`
			DepartTime    string   `json:"depart_time" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" example:"07:00"`
			Weekdays      int      `json:"weekdays" minimum:"1" maximum:"127" doc:"Monday = 1 ... Sunday = 64; 127 = every day"`
			Seats         int      `json:"seats" minimum:"1" maximum:"8"`
			Price         int64    `json:"price,omitempty" minimum:"0"`
			Comment       string   `json:"comment,omitempty" maxLength:"500"`
			Amenities     []string `json:"amenities,omitempty" maxItems:"16"`
			Parcel        bool     `json:"parcel,omitempty"`
			CarBrands     []string `json:"car_brands,omitempty" maxItems:"30"`
			PickupLat     *float64 `json:"pickup_lat,omitempty"`
			PickupLng     *float64 `json:"pickup_lng,omitempty"`
			PickupAddress string   `json:"pickup_address,omitempty" maxLength:"160"`
		}
	}
	type RecurringOutput struct {
		Body recurringDTO
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "recurring-create", Method: stdhttp.MethodPost, Path: "/recurring", Summary: "Save a regular trip",
		DefaultStatus: stdhttp.StatusCreated, Tags: tags,
	}), func(ctx context.Context, in *RecurringCreateInput) (*RecurringOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		b := in.Body
		t, err := svc.Create(ctx, p, recurring.Input{
			Listing: listing.CreateInput{
				Kind: entity.ListingKind(b.Kind), FromRegion: b.FromRegion, FromPlace: b.FromPlace, ToRegion: b.ToRegion, ToPlace: b.ToPlace,
				FromDistrict: b.FromDistrict, ToDistrict: b.ToDistrict, Seats: b.Seats, Price: b.Price, Comment: b.Comment,
				Amenities: b.Amenities, Parcel: b.Parcel, CarBrands: b.CarBrands, PickupLat: b.PickupLat, PickupLng: b.PickupLng, PickupAddress: b.PickupAddress,
			},
			DepartTime: b.DepartTime,
			Weekdays:   b.Weekdays,
		})
		if err != nil {
			return nil, recurringError(err)
		}
		return &RecurringOutput{Body: toRecurringDTO(t)}, nil
	})

	type ActiveInput struct {
		ID   string `path:"id" format:"uuid"`
		Body struct {
			Active bool `json:"active"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "recurring-active", Method: stdhttp.MethodPost, Path: "/recurring/{id}/active", Summary: "Pause or resume a regular trip", Tags: tags,
	}), func(ctx context.Context, in *ActiveInput) (*RecurringOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		t, err := svc.SetActive(ctx, p, id, in.Body.Active)
		if err != nil {
			return nil, recurringError(err)
		}
		return &RecurringOutput{Body: toRecurringDTO(t)}, nil
	})

	type DeleteInput struct {
		ID string `path:"id" format:"uuid"`
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "recurring-delete", Method: stdhttp.MethodDelete, Path: "/recurring/{id}", Summary: "Delete a regular trip",
		DefaultStatus: stdhttp.StatusNoContent, Tags: tags,
	}), func(ctx context.Context, in *DeleteInput) (*struct{}, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		if err := svc.Delete(ctx, p, id); err != nil {
			return nil, recurringError(err)
		}
		return nil, nil
	})
}

func recurringError(err error) error {
	switch {
	case errors.Is(err, recurring.ErrNotFound):
		return huma.Error404NotFound(codeNotFound)
	case errors.Is(err, recurring.ErrTooMany):
		return huma.Error409Conflict(codeTooManyRecurring)
	case errors.Is(err, recurring.ErrBadWeekdays):
		return huma.Error422UnprocessableEntity(codeBadWeekdays)
	case errors.Is(err, recurring.ErrBadTime):
		return huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body.depart_time", Message: "must be HH:MM"})
	}
	return listingError(err)
}
