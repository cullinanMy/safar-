package http

import (
	"context"
	"errors"
	stdhttp "net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/availability"
)

type availabilityDTO struct {
	Region   string    `json:"region"`
	District string    `json:"district"`
	Seats    int       `json:"seats"`
	Until    time.Time `json:"until"`
}

type availableDriverDTO struct {
	ProfileID   string    `json:"profile_id"`
	FirstName   string    `json:"first_name"`
	Phone       string    `json:"phone"`
	Username    string    `json:"username"`
	CarBrand    string    `json:"car_brand"`
	CarModel    string    `json:"car_model"`
	Gender      string    `json:"gender" enum:",male,female"`
	Verified    bool      `json:"verified"`
	AvatarURL   string    `json:"avatar_url"`
	Rating      float64   `json:"rating"`
	RatingCount int64     `json:"rating_count"`
	District    string    `json:"district"`
	Seats       int       `json:"seats"`
	Until       time.Time `json:"until"`
}

// "Hozir bo'shman": yo'nalishsiz bo'sh haydovchi.
func registerAvailability(api huma.API, svc *availability.Service) {
	tags := []string{"availability"}

	type AvailabilityMineOutput struct {
		Body struct {
			Active bool             `json:"active"`
			Item   *availabilityDTO `json:"item,omitempty"`
			Max    int              `json:"max_hours"`
		}
	}
	toOut := func(a entity.Availability, ok bool) *AvailabilityMineOutput {
		out := &AvailabilityMineOutput{}
		out.Body.Max = availability.MaxHours
		out.Body.Active = ok
		if ok {
			out.Body.Item = &availabilityDTO{Region: a.Region, District: a.District, Seats: a.Seats, Until: a.Until.UTC()}
		}
		return out
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "availability-mine", Method: stdhttp.MethodGet, Path: "/me/availability", Summary: "Am I marked as free right now", Tags: tags,
	}), func(ctx context.Context, _ *struct{}) (*AvailabilityMineOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		a, ok, err := svc.Mine(ctx, p)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load")
		}
		return toOut(a, ok), nil
	})

	type AvailabilitySetInput struct {
		Body struct {
			Region   string `json:"region"`
			District string `json:"district,omitempty"`
			Seats    int    `json:"seats" minimum:"1" maximum:"8"`
			Hours    int    `json:"hours" minimum:"1" maximum:"24" doc:"How long you stay free from now"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "availability-set", Method: stdhttp.MethodPost, Path: "/me/availability", Summary: "Mark myself free in a region (drivers)", Tags: tags,
	}), func(ctx context.Context, in *AvailabilitySetInput) (*AvailabilityMineOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		a, err := svc.Set(ctx, p, availability.SetInput{Region: in.Body.Region, District: in.Body.District, Seats: in.Body.Seats, Hours: in.Body.Hours})
		switch {
		case errors.Is(err, availability.ErrNotDriver):
			return nil, huma.Error403Forbidden(codeDriverOnly)
		case errors.Is(err, availability.ErrBlocked):
			return nil, huma.Error403Forbidden(codeBlocked)
		case errors.Is(err, availability.ErrNoPhone):
			return nil, huma.Error409Conflict(codePhoneRequired)
		case errors.Is(err, availability.ErrBadRegion), errors.Is(err, availability.ErrBadHours), errors.Is(err, availability.ErrBadSeats):
			return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body", Message: err.Error()})
		case err != nil:
			return nil, huma.Error500InternalServerError("failed to save")
		}
		return toOut(a, true), nil
	})

	Register(api, TelegramOperation(huma.Operation{
		OperationID: "availability-clear", Method: stdhttp.MethodDelete, Path: "/me/availability", Summary: "I am busy now", Tags: tags, DefaultStatus: stdhttp.StatusNoContent,
	}), func(ctx context.Context, _ *struct{}) (*struct{}, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		if err := svc.Clear(ctx, p); err != nil {
			return nil, huma.Error500InternalServerError("failed to clear")
		}
		return nil, nil
	})

	type AvailableListInput struct {
		Region string `query:"region"`
	}
	type AvailableListOutput struct {
		Body struct {
			Items []availableDriverDTO `json:"items"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "available-drivers", Method: stdhttp.MethodGet, Path: "/available-drivers", Summary: "Drivers free right now in a region (passengers call them)", Tags: tags,
	}), func(ctx context.Context, in *AvailableListInput) (*AvailableListOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		items, err := svc.InRegion(ctx, p, in.Region)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load")
		}
		out := &AvailableListOutput{}
		out.Body.Items = make([]availableDriverDTO, 0, len(items))
		for _, d := range items {
			out.Body.Items = append(out.Body.Items, availableDriverDTO{
				ProfileID: d.ProfileID.String(), FirstName: d.FirstName, Phone: d.Phone, Username: d.Username, CarBrand: d.CarBrand, CarModel: d.CarModel,
				Gender: string(d.Gender), Verified: d.Verified, AvatarURL: mediaURL(d.AvatarID), Rating: d.Rating, RatingCount: d.RatingCount,
				District: d.District, Seats: d.Seats, Until: d.Until.UTC(),
			})
		}
		return out, nil
	})
}
