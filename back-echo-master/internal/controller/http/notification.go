package http

import (
	"context"
	stdhttp "net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/notification"
)

type notificationDTO struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind" enum:"match,subscription,contact,followup,rating,verification,broadcast,blocked,referral,recurring"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	URL       string     `json:"url" doc:"In-app path to open; empty = nothing"`
	Read      bool       `json:"read"`
	CreatedAt time.Time  `json:"created_at"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
}

func registerNotifications(api huma.API, svc *notification.Service) {
	tags := []string{"notifications"}

	type ListInput struct {
		Page  int `query:"page" minimum:"1" default:"1"`
		Limit int `query:"limit" minimum:"1" maximum:"100" default:"30"`
	}
	type NotifListOutput struct {
		Body struct {
			Items  []notificationDTO `json:"items"`
			Unread int64             `json:"unread"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "notifications-list", Method: stdhttp.MethodGet, Path: "/notifications", Summary: "In-app bell items", Tags: tags,
	}), func(ctx context.Context, in *ListInput) (*NotifListOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		items, unread, err := svc.List(ctx, p, in.Page, in.Limit)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load notifications")
		}
		out := &NotifListOutput{}
		out.Body.Unread = unread
		out.Body.Items = make([]notificationDTO, 0, len(items))
		for _, n := range items {
			out.Body.Items = append(out.Body.Items, notificationDTO{
				ID: n.ID.String(), Kind: string(n.Kind), Title: n.Title, Body: n.Body, URL: n.URL, Read: n.ReadAt != nil, CreatedAt: n.CreatedAt.UTC(), ReadAt: n.ReadAt,
			})
		}
		return out, nil
	})

	type UnreadOutput struct {
		Body struct {
			Unread int64 `json:"unread"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "notifications-unread", Method: stdhttp.MethodGet, Path: "/notifications/unread", Summary: "Badge count", Tags: tags,
	}), func(ctx context.Context, _ *struct{}) (*UnreadOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		n, err := svc.Unread(ctx, p)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to count")
		}
		out := &UnreadOutput{}
		out.Body.Unread = n
		return out, nil
	})

	type ReadInput struct {
		ID string `path:"id" format:"uuid"`
	}
	type ReadOutput struct {
		Body struct {
			OK bool `json:"ok"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "notifications-read", Method: stdhttp.MethodPost, Path: "/notifications/{id}/read", Summary: "Mark one as read", Tags: tags,
	}), func(ctx context.Context, in *ReadInput) (*ReadOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		if err := svc.Read(ctx, p, id); err != nil {
			return nil, huma.Error500InternalServerError("failed to mark read")
		}
		out := &ReadOutput{}
		out.Body.OK = true
		return out, nil
	})

	type ReadAllOutput struct {
		Body struct {
			Marked int64 `json:"marked"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "notifications-read-all", Method: stdhttp.MethodPost, Path: "/notifications/read-all", Summary: "Mark everything as read", Tags: tags,
	}), func(ctx context.Context, _ *struct{}) (*ReadAllOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		n, err := svc.ReadAll(ctx, p)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to mark read")
		}
		out := &ReadAllOutput{}
		out.Body.Marked = n
		return out, nil
	})
}
