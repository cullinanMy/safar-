package http

import (
	"context"
	"errors"
	"io"
	stdhttp "net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/subscription"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/verification"
)

const (
	codeTooManySubs = "too_many_subscriptions"
	codeSameRegions = "same_regions"
	codeNotPending  = "not_pending"
	codeReasonLong  = "reason_too_long"
)

// ---- driver side: where do I stand ---------------------------------------

type verificationStateDTO struct {
	Verified     bool   `json:"verified"`
	Status       string `json:"status" enum:",draft,pending,approved,rejected" doc:"Empty = never applied"`
	RejectReason string `json:"reject_reason"`
	Photos       int    `json:"photos"`
	BotLink      string `json:"bot_link" doc:"Open this to send documents to the bot"`
	MinPhotos    int    `json:"min_photos"`
	MaxPhotos    int    `json:"max_photos"`
}

func toVerificationState(st verification.State) verificationStateDTO {
	return verificationStateDTO{Verified: st.Verified, Status: string(st.Status), RejectReason: st.RejectReason, Photos: st.Photos, BotLink: st.BotLink,
		MinPhotos: verification.MinPhotos, MaxPhotos: verification.MaxPhotos}
}

func verificationError(err error) error {
	switch {
	case errors.Is(err, verification.ErrNotDriver):
		return huma.Error403Forbidden(codeDriverOnly)
	case errors.Is(err, verification.ErrAlready):
		return huma.Error409Conflict("already_verified")
	case errors.Is(err, verification.ErrPending):
		return huma.Error409Conflict("verification_pending")
	case errors.Is(err, verification.ErrNoDraft):
		return huma.Error409Conflict("no_draft")
	case errors.Is(err, verification.ErrTooFewPhotos):
		return huma.Error422UnprocessableEntity("too_few_photos")
	case errors.Is(err, verification.ErrTooManyPhotos):
		return huma.Error422UnprocessableEntity("too_many_photos")
	case errors.Is(err, verification.ErrBadImage):
		return huma.Error422UnprocessableEntity("bad_image")
	case errors.Is(err, verification.ErrTooBig):
		return huma.NewError(stdhttp.StatusRequestEntityTooLarge, codeFileTooBig)
	case errors.Is(err, verification.ErrNoPhoto):
		return huma.Error404NotFound(codeNotFound)
	case errors.Is(err, verification.ErrBlocked):
		return huma.Error403Forbidden(codeBlocked)
	}
	return huma.Error500InternalServerError("verification failed")
}

func registerVerification(api huma.API, svc *verification.Service) {
	type StateOutput struct {
		Body verificationStateDTO
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "me-verification", Method: stdhttp.MethodGet, Path: "/me/verification", Summary: "Driver verification status", Tags: []string{"profile"},
	}), func(ctx context.Context, _ *struct{}) (*StateOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		st, err := svc.StateFor(ctx, p)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load verification")
		}
		return &StateOutput{Body: toVerificationState(st)}, nil
	})

	type UploadForm struct {
		File huma.FormFile `form:"file" required:"true" doc:"Document photo (jpg/png/webp, up to 6 MB)"`
	}
	type UploadInput struct {
		RawBody huma.MultipartFormFiles[UploadForm]
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "me-verification-upload", Method: stdhttp.MethodPost, Path: "/me/verification/photos", Summary: "Add a document photo", Tags: []string{"profile"},
		MaxBodyBytes: verification.MaxUploadBytes + 1<<20,
	}), func(ctx context.Context, in *UploadInput) (*StateOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		form := in.RawBody.Data()
		if !form.File.IsSet {
			return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body.file", Message: "file is required"})
		}
		if form.File.Size > verification.MaxUploadBytes {
			return nil, huma.NewError(stdhttp.StatusRequestEntityTooLarge, codeFileTooBig)
		}
		data, err := io.ReadAll(io.LimitReader(form.File, verification.MaxUploadBytes+1))
		if err != nil {
			return nil, huma.Error400BadRequest("failed to read file")
		}
		contentType := form.File.ContentType
		if contentType == "" || contentType == "application/octet-stream" {
			contentType = stdhttp.DetectContentType(data)
		}
		st, err := svc.Upload(ctx, p, contentType, data)
		if err != nil {
			return nil, verificationError(err)
		}
		return &StateOutput{Body: toVerificationState(st)}, nil
	})

	type OwnPhotoInput struct {
		N int `path:"n" minimum:"0" maximum:"9"`
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "me-verification-photo-delete", Method: stdhttp.MethodDelete, Path: "/me/verification/photos/{n}", Summary: "Remove a photo from the draft", Tags: []string{"profile"},
	}), func(ctx context.Context, in *OwnPhotoInput) (*StateOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		st, err := svc.RemovePhoto(ctx, p, in.N)
		if err != nil {
			return nil, verificationError(err)
		}
		return &StateOutput{Body: toVerificationState(st)}, nil
	})
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "me-verification-photo", Method: stdhttp.MethodGet, Path: "/me/verification/photos/{n}", Summary: "My document photo (preview)", Tags: []string{"profile"},
		Responses: map[string]*huma.Response{"200": {Description: "Image bytes", Content: map[string]*huma.MediaType{"image/jpeg": {}}}},
	}), func(ctx context.Context, in *OwnPhotoInput) (*huma.StreamResponse, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		data, contentType, err := svc.OwnPhoto(ctx, p, in.N)
		if err != nil {
			if errors.Is(err, verification.ErrNoPhoto) {
				return nil, huma.Error404NotFound(codeNotFound)
			}
			return nil, huma.Error502BadGateway("failed to fetch photo")
		}
		return imageStream(data, contentType), nil
	})
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "me-verification-submit", Method: stdhttp.MethodPost, Path: "/me/verification/submit", Summary: "Send the documents to the admins", Tags: []string{"profile"},
	}), func(ctx context.Context, _ *struct{}) (*StateOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		st, err := svc.Submit(ctx, p)
		if err != nil {
			return nil, verificationError(err)
		}
		return &StateOutput{Body: toVerificationState(st)}, nil
	})
}

func imageStream(data []byte, contentType string) *huma.StreamResponse {
	return &huma.StreamResponse{Body: func(hctx huma.Context) {
		hctx.SetHeader("Content-Type", contentType)
		hctx.SetHeader("Content-Length", strconv.Itoa(len(data)))
		// Documents: never cache on disk, not even in the admin's browser
		hctx.SetHeader("Cache-Control", "no-store")
		_, _ = hctx.BodyWriter().Write(data)
	}}
}

// ---- admin side -----------------------------------------------------------

func registerAdminVerifications(api huma.API, svc *verification.Service) {
	tags := []string{"admin"}
	type ListInput struct {
		Status string `query:"status" enum:",pending,approved,rejected" default:"pending"`
		Page   int    `query:"page" minimum:"1" default:"1"`
		Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"20"`
	}
	type VerificationDTO struct {
		ID           string     `json:"id"`
		ProfileID    string     `json:"profile_id"`
		Status       string     `json:"status"`
		Photos       int        `json:"photos" doc:"Count; fetch each with /admin/verifications/{id}/photos/{n}"`
		RejectReason string     `json:"reject_reason"`
		CreatedAt    time.Time  `json:"created_at"`
		SubmittedAt  *time.Time `json:"submitted_at,omitempty"`
		ReviewedAt   *time.Time `json:"reviewed_at,omitempty"`
		FirstName    string     `json:"first_name"`
		LastName     string     `json:"last_name"`
		Username     string     `json:"username"`
		TelegramID   int64      `json:"telegram_id"`
		Phone        string     `json:"phone"`
		CarBrand     string     `json:"car_brand"`
		CarModel     string     `json:"car_model"`
		Verified     bool       `json:"verified" doc:"Current badge state of the driver"`
		Licensed     bool       `json:"licensed" doc:"Taxi licence confirmed"`
	}
	type VerificationListOutput struct {
		Body struct {
			Items []VerificationDTO `json:"items"`
			Total int64             `json:"total"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-verifications", Method: stdhttp.MethodGet, Path: "/admin/verifications", Summary: "Driver document checks", Tags: tags,
	}), func(ctx context.Context, in *ListInput) (*VerificationListOutput, error) {
		items, total, err := svc.List(ctx, entity.VerificationStatus(in.Status), in.Page, in.Limit)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load verifications")
		}
		out := &VerificationListOutput{}
		out.Body.Total = total
		out.Body.Items = make([]VerificationDTO, 0, len(items))
		for _, v := range items {
			out.Body.Items = append(out.Body.Items, VerificationDTO{
				ID: v.ID.String(), ProfileID: v.ProfileID.String(), Status: string(v.Status), Photos: max(len(v.FileIDs), v.PhotosCount), RejectReason: v.RejectReason,
				CreatedAt: v.CreatedAt.UTC(), SubmittedAt: v.SubmittedAt, ReviewedAt: v.ReviewedAt,
				FirstName: v.FirstName, LastName: v.LastName, Username: v.Username, TelegramID: v.TelegramID, Phone: v.Phone,
				CarBrand: v.CarBrand, CarModel: v.CarModel, Verified: v.Verified, Licensed: v.Licensed,
			})
		}
		return out, nil
	})

	type PhotoInput struct {
		ID string `path:"id" format:"uuid"`
		N  int    `path:"n" minimum:"0" maximum:"9"`
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-verification-photo", Method: stdhttp.MethodGet, Path: "/admin/verifications/{id}/photos/{n}",
		Summary: "One document photo (proxied from Telegram)", Tags: tags,
		Responses: map[string]*huma.Response{"200": {Description: "Image bytes", Content: map[string]*huma.MediaType{"image/jpeg": {}}}},
	}), func(ctx context.Context, in *PhotoInput) (*huma.StreamResponse, error) {
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		data, contentType, err := svc.Photo(ctx, id, in.N)
		if err != nil {
			if errors.Is(err, verification.ErrNotFound) || errors.Is(err, verification.ErrNoPhoto) {
				return nil, huma.Error404NotFound(codeNotFound)
			}
			return nil, huma.Error502BadGateway("failed to fetch photo from Telegram")
		}
		return imageStream(data, contentType), nil
	})

	type DecisionInput struct {
		ID   string `path:"id" format:"uuid"`
		Body struct {
			Reason string `json:"reason,omitempty" maxLength:"300" doc:"Shown to the driver when rejecting"`
		}
	}
	type DecisionOutput struct {
		Body struct {
			OK     bool   `json:"ok"`
			Status string `json:"status"`
		}
	}
	decide := func(approve bool) func(ctx context.Context, in *DecisionInput) (*DecisionOutput, error) {
		return func(ctx context.Context, in *DecisionInput) (*DecisionOutput, error) {
			id, err := uuid.Parse(in.ID)
			if err != nil {
				return nil, huma.Error404NotFound(codeNotFound)
			}
			var v entity.Verification
			if approve {
				v, err = svc.Approve(ctx, id, true) // tasdiqlash = litsenziya bilan (alohida rejim yo'q)
			} else {
				v, err = svc.Reject(ctx, id, in.Body.Reason)
			}
			switch {
			case err == nil:
			case errors.Is(err, verification.ErrNotFound):
				return nil, huma.Error404NotFound(codeNotFound)
			case errors.Is(err, verification.ErrNotPending):
				return nil, huma.Error409Conflict(codeNotPending)
			case errors.Is(err, verification.ErrReasonLong):
				return nil, huma.Error422UnprocessableEntity(codeReasonLong)
			default:
				return nil, huma.Error500InternalServerError("failed to review")
			}
			out := &DecisionOutput{}
			out.Body.OK, out.Body.Status = true, string(v.Status)
			return out, nil
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-verification-approve", Method: stdhttp.MethodPost, Path: "/admin/verifications/{id}/approve", Summary: "Approve: driver gets the badge", Tags: tags,
	}), decide(true))
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-verification-reject", Method: stdhttp.MethodPost, Path: "/admin/verifications/{id}/reject", Summary: "Reject with a reason", Tags: tags,
	}), decide(false))

	type RevokeInput struct {
		ID string `path:"id" format:"uuid" doc:"Profile id"`
	}
	type RevokeOutput struct {
		Body struct {
			OK bool `json:"ok"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-verification-revoke", Method: stdhttp.MethodPost, Path: "/admin/users/{id}/unverify", Summary: "Take the verified badge away", Tags: tags,
	}), func(ctx context.Context, in *RevokeInput) (*RevokeOutput, error) {
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		if err := svc.Revoke(ctx, id); err != nil {
			return nil, huma.Error500InternalServerError("failed to revoke")
		}
		out := &RevokeOutput{}
		out.Body.OK = true
		return out, nil
	})
}

// ---- subscriptions ----------------------------------------------------------

type subscriptionDTO struct {
	ID           string    `json:"id"`
	Kind         string    `json:"kind" enum:"offer,request"`
	FromRegion   string    `json:"from_region"`
	ToRegion     string    `json:"to_region"`
	FromDistrict string    `json:"from_district"`
	ToDistrict   string    `json:"to_district"`
	CreatedAt    time.Time `json:"created_at"`
}

func toSubscriptionDTO(s entity.Subscription) subscriptionDTO {
	return subscriptionDTO{ID: s.ID.String(), Kind: string(s.Kind), FromRegion: s.FromRegion, ToRegion: s.ToRegion, FromDistrict: s.FromDistrict, ToDistrict: s.ToDistrict, CreatedAt: s.CreatedAt.UTC()}
}

func registerSubscriptions(api huma.API, svc *subscription.Service) {
	tags := []string{"subscriptions"}
	type SubsOutput struct {
		Body struct {
			Items []subscriptionDTO `json:"items"`
			Max   int               `json:"max"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "subscriptions-list", Method: stdhttp.MethodGet, Path: "/subscriptions", Summary: "My route subscriptions", Tags: tags,
	}), func(ctx context.Context, _ *struct{}) (*SubsOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		items, err := svc.List(ctx, p)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load subscriptions")
		}
		out := &SubsOutput{}
		out.Body.Max = subscription.MaxPerUser
		out.Body.Items = make([]subscriptionDTO, 0, len(items))
		for _, s := range items {
			out.Body.Items = append(out.Body.Items, toSubscriptionDTO(s))
		}
		return out, nil
	})

	type SubCreateInput struct {
		Body struct {
			Kind         string `json:"kind" enum:"offer,request" doc:"Which listings to get alerts about"`
			FromRegion   string `json:"from_region"`
			ToRegion     string `json:"to_region"`
			FromDistrict string `json:"from_district,omitempty"`
			ToDistrict   string `json:"to_district,omitempty"`
		}
	}
	type SubCreateOutput struct {
		Body subscriptionDTO
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "subscriptions-create", Method: stdhttp.MethodPost, Path: "/subscriptions", Summary: "Subscribe to a route", Tags: tags, DefaultStatus: 201,
	}), func(ctx context.Context, in *SubCreateInput) (*SubCreateOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		s, err := svc.Create(ctx, p, subscription.CreateInput{Kind: entity.ListingKind(in.Body.Kind), FromRegion: in.Body.FromRegion, ToRegion: in.Body.ToRegion, FromDistrict: in.Body.FromDistrict, ToDistrict: in.Body.ToDistrict})
		switch {
		case err == nil:
		case errors.Is(err, subscription.ErrTooMany):
			return nil, huma.Error422UnprocessableEntity(codeTooManySubs)
		case errors.Is(err, subscription.ErrSameRegions):
			return nil, huma.Error422UnprocessableEntity(codeSameRegions)
		case errors.Is(err, subscription.ErrWrongRole):
			return nil, huma.Error422UnprocessableEntity(codeWrongRole)
		case errors.Is(err, subscription.ErrBadRoute), errors.Is(err, subscription.ErrBadKind):
			return nil, huma.Error422UnprocessableEntity(codeValidation)
		default:
			return nil, huma.Error500InternalServerError("failed to subscribe")
		}
		return &SubCreateOutput{Body: toSubscriptionDTO(s)}, nil
	})

	type SubDeleteInput struct {
		ID string `path:"id" format:"uuid"`
	}
	type SubDeleteOutput struct {
		Body struct {
			OK bool `json:"ok"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "subscriptions-delete", Method: stdhttp.MethodDelete, Path: "/subscriptions/{id}", Summary: "Unsubscribe", Tags: tags,
	}), func(ctx context.Context, in *SubDeleteInput) (*SubDeleteOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		if err := svc.Delete(ctx, p, id); err != nil {
			if errors.Is(err, subscription.ErrNotFound) {
				return nil, huma.Error404NotFound(codeNotFound)
			}
			return nil, huma.Error500InternalServerError("failed to unsubscribe")
		}
		out := &SubDeleteOutput{}
		out.Body.OK = true
		return out, nil
	})
}
