package http

import (
	"context"
	"errors"
	stdhttp "net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/inbox"
)

const (
	codeNotDelivered = "not_delivered" // Telegram boshqa sabab bilan qabul qilmadi
	codeBotBlocked   = "bot_blocked"   // odam botni bloklagan yoki akkauntini öçirgan
	codeNotStarted   = "not_started"   // odam botni hech oçmagan (Start bosmagan) — bot birinçi yoza olmaydi
)

type supportMessageDTO struct {
	ID        int64     `json:"id"`
	Direction string    `json:"direction" enum:"in,out"`
	Text      string    `json:"text"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"created_at"`
}

func toSupportMessage(m entity.SupportMessage) supportMessageDTO {
	return supportMessageDTO{ID: m.ID, Direction: string(m.Direction), Text: m.Text, Read: m.ReadAt != nil, CreatedAt: m.CreatedAt.UTC()}
}

// Admin panel "Xabarlar": botga yozganlar ro'yxati, bitta suhbat, javob.
func registerAdminInbox(api huma.API, svc *inbox.Service) {
	type ThreadDTO struct {
		TelegramID    int64     `json:"telegram_id"`
		ProfileID     string    `json:"profile_id" doc:"Empty when the person never opened the Mini App"`
		FirstName     string    `json:"first_name"`
		LastName      string    `json:"last_name"`
		Username      string    `json:"username"`
		Phone         string    `json:"phone"`
		Role          string    `json:"role"`
		Blocked       bool      `json:"blocked"`
		LastText      string    `json:"last_text"`
		LastDirection string    `json:"last_direction" enum:"in,out"`
		LastAt        time.Time `json:"last_at"`
		Unread        int64     `json:"unread"`
	}
	type InboxOutput struct {
		Body struct {
			Items  []ThreadDTO `json:"items"`
			Unread int64       `json:"unread" doc:"Unanswered incoming messages, all threads"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-inbox", Method: stdhttp.MethodGet, Path: "/admin/inbox", Summary: "People who wrote to the bot", Tags: []string{"admin"},
	}), func(ctx context.Context, _ *struct{}) (*InboxOutput, error) {
		items, unread, err := svc.Threads(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load")
		}
		out := &InboxOutput{}
		out.Body.Unread = unread
		out.Body.Items = make([]ThreadDTO, 0, len(items))
		for _, x := range items {
			d := ThreadDTO{TelegramID: x.TelegramID, FirstName: x.FirstName, LastName: x.LastName, Username: x.Username, Phone: x.Phone, Role: string(x.Role), Blocked: x.Blocked,
				LastText: x.LastText, LastDirection: string(x.LastDirection), LastAt: x.LastAt.UTC(), Unread: x.Unread}
			if x.ProfileID != nil {
				d.ProfileID = x.ProfileID.String()
			}
			out.Body.Items = append(out.Body.Items, d)
		}
		return out, nil
	})

	type ThreadInput struct {
		TelegramID int64 `path:"telegram_id" minimum:"1"`
	}
	type ThreadOutput struct {
		Body struct {
			Items []supportMessageDTO `json:"items"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-inbox-thread", Method: stdhttp.MethodGet, Path: "/admin/inbox/{telegram_id}", Summary: "One chat (marks it read)", Tags: []string{"admin"},
	}), func(ctx context.Context, in *ThreadInput) (*ThreadOutput, error) {
		items, err := svc.Messages(ctx, in.TelegramID)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load")
		}
		out := &ThreadOutput{}
		out.Body.Items = make([]supportMessageDTO, 0, len(items))
		for _, m := range items {
			out.Body.Items = append(out.Body.Items, toSupportMessage(m))
		}
		return out, nil
	})

	type ReplyInput struct {
		TelegramID int64 `path:"telegram_id" minimum:"1"`
		Body       struct {
			Text string `json:"text" minLength:"1" maxLength:"2000"`
		}
	}
	type ReplyOutput struct {
		Body supportMessageDTO
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-inbox-reply", Method: stdhttp.MethodPost, Path: "/admin/inbox/{telegram_id}/reply", Summary: "Answer through the bot", Tags: []string{"admin"},
	}), func(ctx context.Context, in *ReplyInput) (*ReplyOutput, error) {
		admin, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		m, err := svc.Reply(ctx, admin, in.TelegramID, in.Body.Text)
		switch {
		case errors.Is(err, inbox.ErrEmpty), errors.Is(err, inbox.ErrTooLong):
			return nil, huma.Error422UnprocessableEntity(codeValidation)
		case errors.Is(err, inbox.ErrNoBot):
			return nil, huma.Error400BadRequest(codeNoBot)
		case errors.Is(err, inbox.ErrBotBlocked):
			return nil, huma.Error400BadRequest(codeBotBlocked)
		case errors.Is(err, inbox.ErrNotStarted):
			return nil, huma.Error400BadRequest(codeNotStarted)
		case errors.Is(err, inbox.ErrNotDelivered):
			return nil, huma.Error400BadRequest(codeNotDelivered)
		case err != nil:
			return nil, huma.Error500InternalServerError("failed to send")
		}
		return &ReplyOutput{Body: toSupportMessage(m)}, nil
	})

	// Username ham, ochiq telefon ham yo'q odamni Telegram'da ochish: bot adminga ismini tg://user?id= havola
	// qilib yuboradi — u odam botni ishlatgan, shuning uchun Telegram profilni ochadi.
	type MentionInput struct {
		TelegramID int64 `path:"telegram_id" minimum:"1"`
		Body       struct {
			Name string `json:"name" maxLength:"128"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-inbox-mention", Method: stdhttp.MethodPost, Path: "/admin/inbox/{telegram_id}/mention",
		Summary: "Bot sends the admin a link that opens this user's Telegram profile", Tags: []string{"admin"}, DefaultStatus: stdhttp.StatusNoContent,
	}), func(ctx context.Context, in *MentionInput) (*struct{}, error) {
		admin, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		err = svc.MentionToAdmin(ctx, admin, in.TelegramID, in.Body.Name)
		switch {
		case errors.Is(err, inbox.ErrNoBot):
			return nil, huma.Error400BadRequest(codeNoBot)
		case errors.Is(err, inbox.ErrNotDelivered):
			return nil, huma.Error400BadRequest(codeNotDelivered)
		case err != nil:
			return nil, huma.Error500InternalServerError("failed to send")
		}
		return nil, nil
	})
}
