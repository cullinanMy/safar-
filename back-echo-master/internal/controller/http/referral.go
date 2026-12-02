package http

import (
	"context"
	stdhttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/referral"
)

// "Do'stlarni taklif qilish": shaxsiy havola, nechta odam olib kelgani, yangi odamni bog'lash.
func registerReferrals(api huma.API, svc *referral.Service) {
	tags := []string{"referrals"}

	type ReferralOutput struct {
		Body struct {
			Code    string `json:"code"`
			Link    string `json:"link" doc:"t.me/<bot>?start=r_<code>; empty when the bot username is unknown"`
			Invited int64  `json:"invited" doc:"How many people joined through this link"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "referral-get", Method: stdhttp.MethodGet, Path: "/me/referral", Summary: "Personal invite link and count", Tags: tags,
	}), func(ctx context.Context, _ *struct{}) (*ReferralOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		sum, err := svc.Summary(ctx, p)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load referral")
		}
		out := &ReferralOutput{}
		out.Body.Code, out.Body.Link, out.Body.Invited = sum.Code, sum.Link, sum.Invited
		return out, nil
	})

	type ClaimInput struct {
		Body struct {
			Code string `json:"code" maxLength:"32"`
		}
	}
	type ClaimOutput struct {
		Body struct {
			Claimed bool `json:"claimed" doc:"false: already claimed, own code, unknown code or not a new user"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "referral-claim", Method: stdhttp.MethodPost, Path: "/me/referral/claim",
		Summary: "Credit the current (new) user to the owner of the invite code", Tags: tags,
	}), func(ctx context.Context, in *ClaimInput) (*ClaimOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		ok, err := svc.Claim(ctx, p, in.Body.Code)
		out := &ClaimOutput{}
		if err != nil {
			// noto'g'ri/eski kod — foydalanuvchiga xato ko'rsatmaymiz, shunchaki hisoblanmaydi
			return out, nil
		}
		out.Body.Claimed = ok
		return out, nil
	})
}

func registerAdminReferrals(api huma.API, svc *referral.Service) {
	type TopInput struct {
		Limit int `query:"limit" minimum:"1" maximum:"100" default:"20"`
	}
	type InviterDTO struct {
		ProfileID string `json:"profile_id"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Username  string `json:"username"`
		Role      string `json:"role"`
		Invited   int64  `json:"invited"`
	}
	type TopOutput struct {
		Body struct {
			Items []InviterDTO `json:"items"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-referrals", Method: stdhttp.MethodGet, Path: "/admin/referrals",
		Summary: "Who brought the most people", Tags: []string{"admin"},
	}), func(ctx context.Context, in *TopInput) (*TopOutput, error) {
		items, err := svc.TopInviters(ctx, in.Limit)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load inviters")
		}
		out := &TopOutput{}
		out.Body.Items = make([]InviterDTO, 0, len(items))
		for _, x := range items {
			out.Body.Items = append(out.Body.Items, InviterDTO{ProfileID: x.ProfileID.String(), FirstName: x.FirstName, LastName: x.LastName,
				Username: x.Username, Role: string(x.Role), Invited: x.Invited})
		}
		return out, nil
	})
}
