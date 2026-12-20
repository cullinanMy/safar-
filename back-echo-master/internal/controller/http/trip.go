package http

import (
	"context"
	"errors"
	stdhttp "net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/report"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/trip"
)

const (
	codeSelfRating    = "self_rating"
	codeUnrelated     = "unrelated_listing"
	codeTooManyReport = "too_many_reports"
)

type counterpartDTO struct {
	ProfileID string `json:"profile_id"`
	FirstName string `json:"first_name"`
	CarBrand  string `json:"car_brand"`
	CarModel  string `json:"car_model"`
	Role      string `json:"role" enum:",driver,passenger"`
}

func registerTrips(api huma.API, svc *trip.Service, isAdmin func(int64) bool) {
	tags := []string{"trips"}
	type IDInput struct {
		ID string `path:"id" format:"uuid"`
	}

	type ContactOutput struct {
		Body struct {
			OK bool `json:"ok"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "listing-contact", Method: stdhttp.MethodPost, Path: "/listings/{id}/contact",
		Summary: "Remember that the viewer called/wrote to this listing's owner (for after-trip rating)", Tags: tags,
	}), func(ctx context.Context, in *IDInput) (*ContactOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		if err := svc.RecordContact(ctx, p, id); err != nil {
			if errors.Is(err, trip.ErrNotFound) {
				return nil, huma.Error404NotFound(codeNotFound)
			}
			return nil, huma.Error500InternalServerError("failed to record contact")
		}
		out := &ContactOutput{}
		out.Body.OK = true
		return out, nil
	})

	type ViewOutput struct {
		Body struct {
			OK bool `json:"ok"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "listing-view", Method: stdhttp.MethodPost, Path: "/listings/{id}/view",
		Summary: "The viewer opened this listing (admin panel: who saw it). Owner is ignored", Tags: tags,
	}), func(ctx context.Context, in *IDInput) (*ViewOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		if isAdmin != nil && isAdmin(p.TelegramID) { // adminlar tekşirib körganda «Körganlar»ga yozilmaydi
			out := &ViewOutput{}
			out.Body.OK = true
			return out, nil
		}
		if err := svc.RecordView(ctx, p, id); err != nil {
			if errors.Is(err, trip.ErrNotFound) {
				return nil, huma.Error404NotFound(codeNotFound)
			}
			return nil, huma.Error500InternalServerError("failed to record view")
		}
		out := &ViewOutput{}
		out.Body.OK = true
		return out, nil
	})

	type OwnerAudienceOutput struct{ Body audienceDTO }
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "listing-audience", Method: stdhttp.MethodGet, Path: "/listings/{id}/audience",
		Summary: "Owner only: who opened my listing and who tapped call/write", Tags: tags,
	}), func(ctx context.Context, in *IDInput) (*OwnerAudienceOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		a, err := svc.Audience(ctx, p, id)
		switch {
		case errors.Is(err, trip.ErrNotFound):
			return nil, huma.Error404NotFound(codeNotFound)
		case errors.Is(err, trip.ErrForbidden):
			return nil, huma.Error403Forbidden(codeForbidden)
		case err != nil:
			return nil, huma.Error500InternalServerError("failed to load audience")
		}
		out := &OwnerAudienceOutput{}
		out.Body = audienceDTO{
			ViewersTotal: a.ViewersTotal, Opens: a.Opens, ContactsTotal: a.ContactsTotal,
			Viewers: toAudienceDTO(a.Viewers), Contacts: toAudienceDTO(a.Contacts),
		}
		return out, nil
	})

	type ShareOutput struct {
		Body struct {
			OK bool `json:"ok"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "listing-share", Method: stdhttp.MethodPost, Path: "/listings/{id}/share",
		Summary: "Count a \"Share\" tap on this listing (statistics)", Tags: tags,
	}), func(ctx context.Context, in *IDInput) (*ShareOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		if err := svc.RecordShare(ctx, p, id); err != nil {
			if errors.Is(err, trip.ErrNotFound) {
				return nil, huma.Error404NotFound(codeNotFound)
			}
			return nil, huma.Error500InternalServerError("failed to record share")
		}
		out := &ShareOutput{}
		out.Body.OK = true
		return out, nil
	})

	type CounterpartsInput struct {
		ID string `path:"id" format:"uuid"`
	}
	type CounterpartsOutput struct {
		Body struct {
			Items []counterpartDTO `json:"items"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "listing-counterparts", Method: stdhttp.MethodGet, Path: "/listings/{id}/counterparts",
		Summary: "People the owner was in touch with around this trip (who did you ride with?)", Tags: tags,
	}), func(ctx context.Context, in *CounterpartsInput) (*CounterpartsOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		items, err := svc.Counterparts(ctx, p, id)
		switch {
		case errors.Is(err, trip.ErrNotFound):
			return nil, huma.Error404NotFound(codeNotFound)
		case errors.Is(err, trip.ErrForbidden):
			return nil, huma.Error403Forbidden(codeForbidden)
		case err != nil:
			return nil, huma.Error500InternalServerError("failed to load counterparts")
		}
		out := &CounterpartsOutput{}
		out.Body.Items = make([]counterpartDTO, 0, len(items))
		for _, c := range items {
			out.Body.Items = append(out.Body.Items, counterpartDTO{ProfileID: c.ProfileID.String(), FirstName: c.FirstName, CarBrand: c.CarBrand, CarModel: c.CarModel, Role: string(c.Role)})
		}
		return out, nil
	})

	type RateInput struct {
		Body struct {
			ToProfileID string   `json:"to_profile_id" format:"uuid"`
			ListingID   string   `json:"listing_id" format:"uuid" doc:"The trip this is about: your listing or theirs"`
			Stars       int      `json:"stars" minimum:"1" maximum:"5"`
			Comment     string   `json:"comment,omitempty" maxLength:"500"`
			Tags        []string `json:"tags,omitempty" maxItems:"6" doc:"Ready-made praise (4–5 stars) or complaints (1–3): on_time, clean_car, careful, polite, fair_price, kept_deal, late, fast_driving, dirty_car, raised_price, rude, no_show, haggled"`
		}
	}
	type RateOutput struct {
		Body struct {
			ID          string  `json:"id"`
			Rating      float64 `json:"rating" doc:"The rated user's new average"`
			RatingCount int64   `json:"rating_count"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "rate-user", Method: stdhttp.MethodPost, Path: "/ratings", Summary: "Rate a driver or passenger after a trip",
		Tags: tags, DefaultStatus: stdhttp.StatusCreated,
	}), func(ctx context.Context, in *RateInput) (*RateOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		to, err1 := uuid.Parse(in.Body.ToProfileID)
		lid, err2 := uuid.Parse(in.Body.ListingID)
		if err1 != nil || err2 != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		r, err := svc.Rate(ctx, p, trip.RateInput{ToProfileID: to, ListingID: lid, Stars: in.Body.Stars, Comment: in.Body.Comment, Tags: in.Body.Tags})
		switch {
		case errors.Is(err, trip.ErrNotFound):
			return nil, huma.Error404NotFound(codeNotFound)
		case errors.Is(err, trip.ErrSelfRating):
			return nil, huma.Error422UnprocessableEntity(codeSelfRating)
		case errors.Is(err, trip.ErrUnrelated):
			return nil, huma.Error422UnprocessableEntity(codeUnrelated)
		case errors.Is(err, trip.ErrInvalidStars), errors.Is(err, trip.ErrCommentLong), errors.Is(err, trip.ErrBadTags):
			return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body", Message: err.Error()})
		case err != nil:
			return nil, huma.Error500InternalServerError("failed to save rating")
		}
		avg, total, _ := svc.ProfileRating(ctx, to)
		out := &RateOutput{}
		out.Body.ID, out.Body.Rating, out.Body.RatingCount = r.ID.String(), avg, total
		return out, nil
	})
}

func registerReports(api huma.API, svc *report.Service) {
	type ReportInput struct {
		Body struct {
			ListingID string `json:"listing_id,omitempty" format:"uuid" doc:"Complaint about a listing (its owner is the target)"`
			TargetID  string `json:"target_id,omitempty" format:"uuid" doc:"Complaint about a person (when no listing)"`
			Reason    string `json:"reason" enum:"fake,wrong_phone,rude,no_show,other"`
			Comment   string `json:"comment,omitempty" maxLength:"500"`
		}
	}
	type ReportOutput struct {
		Body struct {
			ID string `json:"id"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "send-report", Method: stdhttp.MethodPost, Path: "/reports", Summary: "Report a listing or a user to the admins",
		Tags: []string{"reports"}, DefaultStatus: stdhttp.StatusCreated,
	}), func(ctx context.Context, in *ReportInput) (*ReportOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		input := report.Input{Reason: entity.ReportReason(in.Body.Reason), Comment: in.Body.Comment}
		if in.Body.ListingID != "" {
			id, err := uuid.Parse(in.Body.ListingID)
			if err != nil {
				return nil, huma.Error404NotFound(codeNotFound)
			}
			input.ListingID = &id
		} else {
			id, err := uuid.Parse(in.Body.TargetID)
			if err != nil {
				return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body.target_id", Message: "listing_id or target_id is required"})
			}
			input.TargetID = id
		}
		r, err := svc.Create(ctx, p, input)
		switch {
		case errors.Is(err, report.ErrNotFound):
			return nil, huma.Error404NotFound(codeNotFound)
		case errors.Is(err, report.ErrTooMany):
			return nil, huma.Error429TooManyRequests(codeTooManyReport)
		case errors.Is(err, report.ErrSelf), errors.Is(err, report.ErrInvalidReason), errors.Is(err, report.ErrCommentLong):
			return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body", Message: err.Error()})
		case err != nil:
			return nil, huma.Error500InternalServerError("failed to save report")
		}
		out := &ReportOutput{}
		out.Body.ID = r.ID.String()
		return out, nil
	})
}
