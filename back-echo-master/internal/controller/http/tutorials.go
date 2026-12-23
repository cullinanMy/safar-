package http

import (
	"context"
	"errors"
	stdhttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/tutorial"
)

const codeNoVideos = "no_videos"

// registerTutorials: the Mini App's "Video qo'llanmalar" — the bot sends the chosen video to the user's chat.
func registerTutorials(api huma.API, svc *tutorial.Service) {
	tags := []string{"Safar"}

	type TutorialListOutput struct {
		Body struct {
			Enabled bool     `json:"enabled" doc:"Videos are configured on the server"`
			Items   []string `json:"items" doc:"driver_login, passenger_login, finding_passenger, finding_driver"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "tutorials-list", Method: stdhttp.MethodGet, Path: "/tutorials",
		Summary: "How-to videos available in the bot", Tags: tags,
	}), func(_ context.Context, _ *struct{}) (*TutorialListOutput, error) {
		out := &TutorialListOutput{}
		out.Body.Enabled = svc.Enabled()
		out.Body.Items = make([]string, 0, len(tutorial.All))
		for _, n := range tutorial.All {
			out.Body.Items = append(out.Body.Items, string(n))
		}
		return out, nil
	})

	type TutorialSendInput struct {
		Name string `path:"name" enum:"driver_login,passenger_login,finding_passenger,finding_driver"`
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "tutorial-send", Method: stdhttp.MethodPost, Path: "/tutorials/{name}/send",
		Summary: "The bot sends this video to my Telegram chat", Tags: tags, DefaultStatus: stdhttp.StatusNoContent,
	}), func(ctx context.Context, in *TutorialSendInput) (*struct{}, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		err = svc.Send(ctx, p.TelegramID, tutorial.Name(in.Name), p.LanguageCode)
		switch {
		case errors.Is(err, tutorial.ErrUnknown):
			return nil, huma.Error404NotFound(codeNotFound)
		case errors.Is(err, tutorial.ErrNoVideos):
			return nil, huma.Error400BadRequest(codeNoVideos)
		case err != nil:
			// odam botni oçmagan / bloklagan bölişi mumkin
			return nil, huma.Error400BadRequest(codeNotDelivered)
		}
		return nil, nil
	})
}
