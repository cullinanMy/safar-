package http

import (
	"context"
	"errors"
	"io"
	stdhttp "net/http"
	"path/filepath"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/admin"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/support"
)

const (
	codeAdminOnly     = "admin_only"
	codeBlocked       = "blocked"
	codeCannotBlock   = "cannot_block_admin"
	codeInvalidCard   = "invalid_card"
	codeBroadcastBusy = "broadcast_busy"
	codeNoBot         = "bot_not_configured"
	codeFileTooBig    = "file_too_big"
)

// RequireAdmin must run after RequireTelegram: only Telegram ids listed in ADMIN_TELEGRAM_IDS pass.
func RequireAdmin(isAdmin func(int64) bool) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		p, ok := ProfileFromContext(ctx.Context())
		if !ok || !isAdmin(p.TelegramID) {
			ctx.SetStatus(stdhttp.StatusForbidden)
			ctx.SetHeader("Content-Type", "application/problem+json")
			_, _ = ctx.BodyWriter().Write([]byte(`{"title":"Forbidden","status":403,"detail":"` + codeAdminOnly + `"}`))
			return
		}
		next(ctx)
	}
}

type supportCardDTO struct {
	Enabled    bool   `json:"enabled"`
	CardNumber string `json:"card_number" doc:"16 digits"`
	Network    string `json:"network" doc:"Humo / Uzcard / Visa / Mastercard (by prefix)"`
	Holder     string `json:"holder"`
	Bank       string `json:"bank"`
	Note       string `json:"note"`
}

func toSupportDTO(c entity.SupportCard) supportCardDTO {
	return supportCardDTO{
		Enabled: c.Enabled, CardNumber: c.CardNumber, Network: support.CardNetwork(c.CardNumber),
		Holder: c.Holder, Bank: c.Bank, Note: c.Note,
	}
}

func registerSupportPublic(api huma.API, svc *support.Service) {
	type Output struct{ Body supportCardDTO }
	Register(api, huma.Operation{
		OperationID: "get-support-card",
		Method:      stdhttp.MethodGet,
		Path:        "/support",
		Summary:     "Card for supporting the project (enabled=false when hidden)",
		Tags:        []string{"support"},
	}, func(ctx context.Context, _ *struct{}) (*Output, error) {
		card, ok, err := svc.Public(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load support card")
		}
		if !ok {
			return &Output{Body: supportCardDTO{}}, nil
		}
		return &Output{Body: toSupportDTO(card)}, nil
	})
}

// adminUserDTO repeats profileDTO's fields instead of embedding it: huma's $schema link
// transformer drops embedded fields when the struct is a top-level response body.
type audiencePersonDTO struct {
	ProfileID  string    `json:"profile_id"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	Username   string    `json:"username"`
	TelegramID int64     `json:"telegram_id"`
	At         time.Time `json:"at" doc:"Last view / the call-write tap"`
	Count      int       `json:"count" doc:"How many times opened (contacts: always 1)"`
}

type audienceDTO struct {
	Viewers       []audiencePersonDTO `json:"viewers" doc:"Newest first, at most 200"`
	Contacts      []audiencePersonDTO `json:"contacts" doc:"Newest first, at most 200"`
	ViewersTotal  int64               `json:"viewers_total"`
	Opens         int64               `json:"opens" doc:"All openings (one person may open many times)"`
	ContactsTotal int64               `json:"contacts_total"`
}

func toAudienceDTO(items []entity.AudienceEntry) []audiencePersonDTO {
	out := make([]audiencePersonDTO, 0, len(items))
	for _, e := range items {
		out = append(out, audiencePersonDTO{
			ProfileID: e.ProfileID.String(), FirstName: e.FirstName, LastName: e.LastName, Username: e.Username,
			TelegramID: e.TelegramID, At: e.At, Count: e.Count,
		})
	}
	return out
}

type adminUserDTO struct {
	ID            string     `json:"id"`
	TelegramID    int64      `json:"telegram_id"`
	FirstName     string     `json:"first_name"`
	LastName      string     `json:"last_name"`
	Username      string     `json:"username"`
	Role          string     `json:"role" enum:",driver,passenger"`
	Gender        string     `json:"gender"`
	Phone         string     `json:"phone"`
	CarModel      string     `json:"car_model"`
	CarBrand      string     `json:"car_brand"`
	Amenities     []string   `json:"amenities"`
	Onboarded     bool       `json:"onboarded"`
	Blocked       bool       `json:"blocked"`
	BlockedReason string     `json:"blocked_reason"`
	IsAdmin       bool       `json:"is_admin"`
	Verified      bool       `json:"verified"`
	Licensed      bool       `json:"licensed"`
	AvatarURL     string     `json:"avatar_url"`
	LanguageCode  string     `json:"language_code"`
	BlockedAt     *time.Time `json:"blocked_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	ListingsCount int64      `json:"listings_count"`
}

type adminListingDTO struct {
	listingDTO
	OwnerID         string `json:"owner_id"`
	OwnerTelegramID int64  `json:"owner_telegram_id"`
	OwnerBlocked    bool   `json:"owner_blocked"`
}

func registerAdmin(api huma.API, svc *admin.Service, supportSvc *support.Service, isAdmin func(int64) bool) {
	tags := []string{"admin"}

	type StatsOutput struct {
		Body struct {
			UsersTotal           int64   `json:"users_total"`
			Drivers              int64   `json:"drivers"`
			Passengers           int64   `json:"passengers"`
			UsersNewToday        int64   `json:"users_new_today"`
			UsersBlocked         int64   `json:"users_blocked"`
			ListingsTotal        int64   `json:"listings_total"`
			ListingsToday        int64   `json:"listings_new_today"`
			OffersActive         int64   `json:"offers_active"`
			RequestsActive       int64   `json:"requests_active"`
			FoundViaSafar        int64   `json:"found_via_safar" doc:"Listings closed as found through Safar"`
			FeedbackTotal        int64   `json:"feedback_total"`
			RatingAvg            float64 `json:"rating_avg" doc:"Average app rating 1..5 (0 = none yet)"`
			ReportsOpen          int64   `json:"reports_open"`
			VerificationsPending int64   `json:"verifications_pending"`
			TopRoutes            []struct {
				From  string `json:"from_region"`
				To    string `json:"to_region"`
				Total int64  `json:"total"`
			} `json:"top_routes"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-stats", Method: stdhttp.MethodGet, Path: "/admin/stats", Summary: "Dashboard numbers", Tags: tags,
	}), func(ctx context.Context, _ *struct{}) (*StatsOutput, error) {
		st, err := svc.Stats(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load stats")
		}
		out := &StatsOutput{}
		b := &out.Body
		b.UsersTotal, b.Drivers, b.Passengers, b.UsersNewToday, b.UsersBlocked = st.UsersTotal, st.Drivers, st.Passengers, st.UsersNew, st.UsersBlocked
		b.ListingsTotal, b.ListingsToday, b.OffersActive, b.RequestsActive = st.ListingsTotal, st.ListingsNew, st.OffersActive, st.RequestsActive
		b.FoundViaSafar, b.FeedbackTotal, b.RatingAvg, b.ReportsOpen = st.FoundViaSafar, st.FeedbackTotal, st.RatingAvg, st.ReportsOpen
		b.VerificationsPending = st.VerificationsPending
		for _, r := range st.TopRoutes {
			b.TopRoutes = append(b.TopRoutes, struct {
				From  string `json:"from_region"`
				To    string `json:"to_region"`
				Total int64  `json:"total"`
			}{r.FromRegion, r.ToRegion, r.Total})
		}
		if b.TopRoutes == nil {
			b.TopRoutes = []struct {
				From  string `json:"from_region"`
				To    string `json:"to_region"`
				Total int64  `json:"total"`
			}{}
		}
		return out, nil
	})

	type UsersInput struct {
		Role    string `query:"role" enum:",driver,passenger"`
		Search  string `query:"search" maxLength:"64"`
		Blocked bool   `query:"blocked" doc:"Only blocked users"`
		Page    int    `query:"page" minimum:"1" default:"1"`
		Limit   int    `query:"limit" minimum:"1" maximum:"100" default:"20"`
	}
	type UsersOutput struct {
		Body struct {
			Items []adminUserDTO `json:"items"`
			Total int64          `json:"total"`
		}
	}
	toUser := func(u entity.AdminUser) adminUserDTO {
		p := toProfileDTO(u.Profile)
		return adminUserDTO{
			ID: p.ID, TelegramID: p.TelegramID, FirstName: p.FirstName, LastName: p.LastName, Username: p.Username,
			Role: p.Role, Gender: p.Gender, Phone: p.Phone, CarModel: p.CarModel, CarBrand: p.CarBrand, Amenities: p.Amenities,
			Onboarded: p.Onboarded, Blocked: p.Blocked, BlockedReason: p.BlockedReason, IsAdmin: isAdmin(u.TelegramID), Verified: p.Verified,
			Licensed: p.Licensed, AvatarURL: p.AvatarURL, LanguageCode: u.LanguageCode,
			BlockedAt: u.BlockedAt, CreatedAt: u.CreatedAt.UTC(), ListingsCount: u.ListingsCount,
		}
	}
	registerAdminUserDetail(api, svc, toUser)
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-users", Method: stdhttp.MethodGet, Path: "/admin/users", Summary: "Search users", Tags: tags,
	}), func(ctx context.Context, in *UsersInput) (*UsersOutput, error) {
		items, total, err := svc.Users(ctx, in.Role, in.Search, in.Blocked, in.Page, in.Limit)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load users")
		}
		out := &UsersOutput{}
		out.Body.Items = make([]adminUserDTO, 0, len(items))
		for _, u := range items {
			out.Body.Items = append(out.Body.Items, toUser(u))
		}
		out.Body.Total = total
		return out, nil
	})

	type IDInput struct {
		ID string `path:"id" format:"uuid"`
	}
	type UserOutput struct{ Body adminUserDTO }
	type BlockInput struct {
		ID   string `path:"id" format:"uuid"`
		Body *struct {
			Reason string `json:"reason,omitempty" maxLength:"300" doc:"Shown to the user and sent by the bot"`
		}
	}
	block := func(blocked bool) func(context.Context, *BlockInput) (*UserOutput, error) {
		return func(ctx context.Context, in *BlockInput) (*UserOutput, error) {
			id, err := uuid.Parse(in.ID)
			if err != nil {
				return nil, huma.Error404NotFound(codeNotFound)
			}
			reason := ""
			if in.Body != nil {
				reason = in.Body.Reason
			}
			p, err := svc.SetBlocked(ctx, id, blocked, reason)
			switch {
			case errors.Is(err, admin.ErrNotFound):
				return nil, huma.Error404NotFound(codeNotFound)
			case errors.Is(err, admin.ErrCannotBlock):
				return nil, huma.Error409Conflict(codeCannotBlock)
			case errors.Is(err, admin.ErrReasonTooLong):
				return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body.reason", Message: err.Error()})
			case err != nil:
				return nil, huma.Error500InternalServerError("failed to update user")
			}
			return &UserOutput{Body: toUser(entity.AdminUser{Profile: p})}, nil
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-block-user", Method: stdhttp.MethodPost, Path: "/admin/users/{id}/block",
		Summary: "Block user: no new listings, existing ones hidden", Tags: tags,
	}), block(true))
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-unblock-user", Method: stdhttp.MethodPost, Path: "/admin/users/{id}/unblock", Summary: "Unblock user", Tags: tags,
	}), block(false))

	type ListingsInput struct {
		Kind   string `query:"kind" enum:",offer,request"`
		Status string `query:"status" enum:",active,closed,closed:found_safar,closed:found_other,closed:cancelled,closed:expired,closed:admin" doc:"closed:<reason> — yopilish sababi böyiça"`
		Search string `query:"search" maxLength:"64"`
		Day    string `query:"day" pattern:"^\\d{4}-\\d{2}-\\d{2}$" doc:"Trips departing on this day (Tashkent), past days included"`
		Page   int    `query:"page" minimum:"1" default:"1"`
		Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"20"`
	}
	type ListingsOutput struct {
		Body struct {
			Items []adminListingDTO `json:"items"`
			Total int64             `json:"total"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-listings", Method: stdhttp.MethodGet, Path: "/admin/listings", Summary: "All listings", Tags: tags,
	}), func(ctx context.Context, in *ListingsInput) (*ListingsOutput, error) {
		items, total, err := svc.Listings(ctx, in.Kind, in.Status, in.Search, in.Day, in.Page, in.Limit)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load listings")
		}
		out := &ListingsOutput{}
		out.Body.Items = make([]adminListingDTO, 0, len(items))
		for _, l := range items {
			out.Body.Items = append(out.Body.Items, adminListingDTO{
				listingDTO: toListingDTO(l.Listing, uuid.Nil), OwnerID: l.OwnerID.String(),
				OwnerTelegramID: l.Owner.TelegramID, OwnerBlocked: l.OwnerBlocked,
			})
		}
		out.Body.Total = total
		return out, nil
	})

	type OKOutput struct {
		Body struct {
			OK bool `json:"ok"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-close-listing", Method: stdhttp.MethodPost, Path: "/admin/listings/{id}/close", Summary: "Close any listing", Tags: tags,
	}), func(ctx context.Context, in *IDInput) (*OKOutput, error) {
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		if err := svc.CloseListing(ctx, id); errors.Is(err, admin.ErrNotFound) {
			return nil, huma.Error409Conflict(codeAlreadyClosed)
		} else if err != nil {
			return nil, huma.Error500InternalServerError("failed to close listing")
		}
		out := &OKOutput{}
		out.Body.OK = true
		return out, nil
	})

	type AudienceOutput struct{ Body audienceDTO }
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-listing-audience", Method: stdhttp.MethodGet, Path: "/admin/listings/{id}/audience",
		Summary: "Who opened the listing and who tapped call/write on it", Tags: tags,
	}), func(ctx context.Context, in *IDInput) (*AudienceOutput, error) {
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		a, err := svc.ListingAudience(ctx, id)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load audience")
		}
		out := &AudienceOutput{}
		out.Body = audienceDTO{
			ViewersTotal: a.ViewersTotal, Opens: a.Opens, ContactsTotal: a.ContactsTotal,
			Viewers: toAudienceDTO(a.Viewers), Contacts: toAudienceDTO(a.Contacts),
		}
		return out, nil
	})

	type SupportOutput struct{ Body supportCardDTO }
	type SupportInput struct {
		Body struct {
			Enabled    bool   `json:"enabled"`
			CardNumber string `json:"card_number" maxLength:"32" example:"9860 1701 0489 9548"`
			Holder     string `json:"holder,omitempty" maxLength:"60"`
			Bank       string `json:"bank,omitempty" maxLength:"40"`
			Note       string `json:"note,omitempty" maxLength:"300"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-get-support", Method: stdhttp.MethodGet, Path: "/admin/support", Summary: "Support card settings", Tags: tags,
	}), func(ctx context.Context, _ *struct{}) (*SupportOutput, error) {
		card, err := supportSvc.Card(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load support card")
		}
		return &SupportOutput{Body: toSupportDTO(card)}, nil
	})
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-update-support", Method: stdhttp.MethodPut, Path: "/admin/support", Summary: "Update support card", Tags: tags,
	}), func(ctx context.Context, in *SupportInput) (*SupportOutput, error) {
		p, _ := ProfileFromContext(ctx)
		card, err := supportSvc.Update(ctx, entity.SupportCard{
			Enabled: in.Body.Enabled, CardNumber: in.Body.CardNumber, Holder: in.Body.Holder, Bank: in.Body.Bank, Note: in.Body.Note,
		}, p.TelegramID)
		if errors.Is(err, support.ErrInvalidCard) {
			return nil, huma.Error422UnprocessableEntity(codeInvalidCard, &huma.ErrorDetail{Location: "body.card_number", Message: err.Error()})
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to save support card")
		}
		return &SupportOutput{Body: toSupportDTO(card)}, nil
	})

	type BroadcastInput struct {
		Body struct {
			Audience string `json:"audience" enum:"all,driver,passenger" default:"all"`
			Text     string `json:"text" minLength:"1" maxLength:"3500"`
		}
	}
	type BroadcastStatus struct {
		Body struct {
			Audience  string     `json:"audience"`
			MediaKind string     `json:"media_kind,omitempty" enum:",photo,video,document"`
			Total     int        `json:"total"`
			Sent      int        `json:"sent"`
			Failed    int        `json:"failed"`
			Running   bool       `json:"running"`
			StartedAt *time.Time `json:"started_at,omitempty"`
			EndedAt   *time.Time `json:"ended_at,omitempty"`
		}
	}
	status := func() *BroadcastStatus {
		r := svc.LastBroadcast()
		out := &BroadcastStatus{}
		out.Body.Audience, out.Body.Total, out.Body.Sent, out.Body.Failed, out.Body.Running = r.Audience, r.Total, r.Sent, r.Failed, r.Running
		out.Body.MediaKind = string(r.MediaKind)
		if !r.StartedAt.IsZero() {
			t := r.StartedAt.UTC()
			out.Body.StartedAt = &t
		}
		if !r.EndedAt.IsZero() {
			t := r.EndedAt.UTC()
			out.Body.EndedAt = &t
		}
		return out
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-broadcast", Method: stdhttp.MethodPost, Path: "/admin/broadcast",
		Summary: "Send a bot message to all users, drivers or passengers", Tags: tags, DefaultStatus: stdhttp.StatusAccepted,
	}), func(ctx context.Context, in *BroadcastInput) (*BroadcastStatus, error) {
		_, err := svc.Broadcast(ctx, in.Body.Audience, in.Body.Text, nil)
		if err != nil {
			return nil, broadcastError(err)
		}
		return status(), nil
	})

	type MediaForm struct {
		File     huma.FormFile `form:"file" required:"true" doc:"Photo (jpg/png/webp, 10 MB), video (mp4, 50 MB) or any file (50 MB)"`
		Audience string        `form:"audience" enum:"all,driver,passenger" default:"all"`
		Text     string        `form:"text" maxLength:"1000" doc:"Caption"`
	}
	type MediaInput struct {
		RawBody huma.MultipartFormFiles[MediaForm]
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-broadcast-media", Method: stdhttp.MethodPost, Path: "/admin/broadcast/media",
		Summary: "Broadcast a photo, video or file with a caption", Tags: tags, DefaultStatus: stdhttp.StatusAccepted,
		MaxBodyBytes: admin.MaxMediaBytes + 1<<20,
	}), func(ctx context.Context, in *MediaInput) (*BroadcastStatus, error) {
		form := in.RawBody.Data()
		if !form.File.IsSet {
			return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body.file", Message: "file is required"})
		}
		if form.File.Size > admin.MaxMediaBytes {
			return nil, huma.NewError(stdhttp.StatusRequestEntityTooLarge, codeFileTooBig)
		}
		data, err := io.ReadAll(io.LimitReader(form.File, admin.MaxMediaBytes+1))
		if err != nil {
			return nil, huma.Error400BadRequest("failed to read file")
		}
		media := &admin.Media{Kind: admin.MediaKindFor(form.File.ContentType), Filename: filepath.Base(form.File.Filename), Data: data}
		if _, err := svc.Broadcast(ctx, form.Audience, form.Text, media); err != nil {
			return nil, broadcastError(err)
		}
		return status(), nil
	})
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-broadcast-status", Method: stdhttp.MethodGet, Path: "/admin/broadcast", Summary: "Progress of the last broadcast", Tags: tags,
	}), func(context.Context, *struct{}) (*BroadcastStatus, error) {
		return status(), nil
	})

	type FeedbackInput struct {
		Rating int `query:"rating" minimum:"0" maximum:"5" default:"0" doc:"0 = all"`
		Page   int `query:"page" minimum:"1" default:"1"`
		Limit  int `query:"limit" minimum:"1" maximum:"100" default:"20"`
	}
	type FeedbackDTO struct {
		ID         string    `json:"id"`
		Rating     int       `json:"rating"`
		Comment    string    `json:"comment"`
		ListingID  string    `json:"listing_id,omitempty"`
		CreatedAt  time.Time `json:"created_at"`
		AuthorName string    `json:"author_name"`
		Username   string    `json:"author_username"`
		TelegramID int64     `json:"author_telegram_id"`
		Role       string    `json:"author_role"`
	}
	type FeedbackOutput struct {
		Body struct {
			Items []FeedbackDTO `json:"items"`
			Total int64         `json:"total"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-feedback", Method: stdhttp.MethodGet, Path: "/admin/feedback", Summary: "App ratings and comments", Tags: tags,
	}), func(ctx context.Context, in *FeedbackInput) (*FeedbackOutput, error) {
		items, total, err := svc.Feedback(ctx, in.Rating, in.Page, in.Limit)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load feedback")
		}
		out := &FeedbackOutput{}
		out.Body.Total = total
		out.Body.Items = make([]FeedbackDTO, 0, len(items))
		for _, f := range items {
			dto := FeedbackDTO{
				ID: f.ID.String(), Rating: f.Rating, Comment: f.Comment, CreatedAt: f.CreatedAt.UTC(),
				AuthorName: f.AuthorName, Username: f.AuthorUsername, TelegramID: f.AuthorTelegramID, Role: string(f.AuthorRole),
			}
			if f.ListingID != nil {
				dto.ListingID = f.ListingID.String()
			}
			out.Body.Items = append(out.Body.Items, dto)
		}
		return out, nil
	})
}

func registerAdminReports(api huma.API, svc *admin.Service) {
	type ListInput struct {
		Status string `query:"status" enum:",open,resolved" default:"open"`
		Page   int    `query:"page" minimum:"1" default:"1"`
		Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"20"`
	}
	type ReportDTO struct {
		ID                 string     `json:"id"`
		Reason             string     `json:"reason"`
		Comment            string     `json:"comment"`
		Status             string     `json:"status"`
		ListingID          string     `json:"listing_id,omitempty"`
		CreatedAt          time.Time  `json:"created_at"`
		ResolvedAt         *time.Time `json:"resolved_at,omitempty"`
		ReporterName       string     `json:"reporter_name"`
		ReporterTelegramID int64      `json:"reporter_telegram_id"`
		TargetID           string     `json:"target_id"`
		TargetName         string     `json:"target_name"`
		TargetUsername     string     `json:"target_username"`
		TargetTelegramID   int64      `json:"target_telegram_id"`
		TargetPhone        string     `json:"target_phone"`
		TargetRole         string     `json:"target_role"`
		TargetBlocked      bool       `json:"target_blocked"`
		TargetReports      int64      `json:"target_reports" doc:"How many reports this person has in total"`
	}
	type ListOutput struct {
		Body struct {
			Items []ReportDTO `json:"items"`
			Total int64       `json:"total"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-reports", Method: stdhttp.MethodGet, Path: "/admin/reports", Summary: "User complaints", Tags: []string{"admin"},
	}), func(ctx context.Context, in *ListInput) (*ListOutput, error) {
		items, total, err := svc.Reports(ctx, in.Status, in.Page, in.Limit)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load reports")
		}
		out := &ListOutput{}
		out.Body.Total = total
		out.Body.Items = make([]ReportDTO, 0, len(items))
		for _, r := range items {
			dto := ReportDTO{
				ID: r.ID.String(), Reason: string(r.Reason), Comment: r.Comment, Status: r.Status, CreatedAt: r.CreatedAt.UTC(), ResolvedAt: r.ResolvedAt,
				ReporterName: r.ReporterName, ReporterTelegramID: r.ReporterTelegramID, TargetID: r.TargetID.String(), TargetName: r.TargetName,
				TargetUsername: r.TargetUsername, TargetTelegramID: r.TargetTelegramID, TargetPhone: r.TargetPhone, TargetRole: string(r.TargetRole),
				TargetBlocked: r.TargetBlocked, TargetReports: r.TargetReports,
			}
			if r.ListingID != nil {
				dto.ListingID = r.ListingID.String()
			}
			out.Body.Items = append(out.Body.Items, dto)
		}
		return out, nil
	})

	type ResolveInput struct {
		ID string `path:"id" format:"uuid"`
	}
	type ResolveOutput struct {
		Body struct {
			OK bool `json:"ok"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-report-resolve", Method: stdhttp.MethodPost, Path: "/admin/reports/{id}/resolve", Summary: "Mark a complaint as handled", Tags: []string{"admin"},
	}), func(ctx context.Context, in *ResolveInput) (*ResolveOutput, error) {
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		if err := svc.ResolveReport(ctx, id); err != nil {
			if errors.Is(err, admin.ErrNotFound) {
				return nil, huma.Error404NotFound(codeNotFound)
			}
			return nil, huma.Error500InternalServerError("failed to resolve report")
		}
		out := &ResolveOutput{}
		out.Body.OK = true
		return out, nil
	})
}

func registerAdminDemand(api huma.API, svc *admin.Service) {
	type DemandInput struct {
		Days int `query:"days" minimum:"1" maximum:"90" default:"7"`
	}
	type MissDTO struct {
		Kind       string `json:"kind" enum:"offer,request" doc:"What was searched: offer = passengers looking for drivers"`
		FromRegion string `json:"from_region"`
		ToRegion   string `json:"to_region"`
		// "" — butun viloyat (tuman tanlanmagan)
		FromDistrict string    `json:"from_district"`
		ToDistrict   string    `json:"to_district"`
		Searches     int64     `json:"searches"`
		People       int64     `json:"people"`
		Upcoming     int64     `json:"upcoming" doc:"Searches for today or a later date"`
		LastAt       time.Time `json:"last_at"`
	}
	type DemandOutput struct {
		Body struct {
			Items []MissDTO `json:"items"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-search-misses", Method: stdhttp.MethodGet, Path: "/admin/search-misses",
		Summary: "Routes people searched and found nothing (demand without supply)", Tags: []string{"admin"},
	}), func(ctx context.Context, in *DemandInput) (*DemandOutput, error) {
		items, err := svc.SearchMisses(ctx, in.Days)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load search misses")
		}
		out := &DemandOutput{}
		out.Body.Items = make([]MissDTO, 0, len(items))
		for _, m := range items {
			out.Body.Items = append(out.Body.Items, MissDTO{Kind: string(m.Kind), FromRegion: m.FromRegion, ToRegion: m.ToRegion, FromDistrict: m.FromDistrict, ToDistrict: m.ToDistrict,
				Searches: m.Searches, People: m.People, Upcoming: m.Upcoming, LastAt: m.LastAt.UTC()})
		}
		return out, nil
	})
}

func broadcastError(err error) error {
	switch {
	case errors.Is(err, admin.ErrBusy):
		return huma.Error409Conflict(codeBroadcastBusy)
	case errors.Is(err, admin.ErrNoMessenger):
		return huma.Error409Conflict(codeNoBot)
	case errors.Is(err, admin.ErrFileTooBig):
		return huma.NewError(stdhttp.StatusRequestEntityTooLarge, codeFileTooBig)
	case errors.Is(err, admin.ErrEmptyMessage), errors.Is(err, admin.ErrMessageTooLong),
		errors.Is(err, admin.ErrCaptionTooLong), errors.Is(err, admin.ErrBadAudience):
		return huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body", Message: err.Error()})
	default:
		return huma.Error500InternalServerError("failed to start broadcast")
	}
}
