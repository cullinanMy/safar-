package http

import (
	"context"
	"errors"
	"io"
	stdhttp "net/http"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/photo"
)

const (
	codeBadImage      = "bad_image"
	codeTooManyPhotos = "too_many_photos"
	codeNotDriver     = "not_driver"
)

type photoDTO struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind" enum:"avatar,car"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

func toPhotoDTO(p entity.Photo) photoDTO {
	id := p.ID
	return photoDTO{ID: p.ID.String(), Kind: string(p.Kind), URL: mediaURL(&id), CreatedAt: p.CreatedAt.UTC()}
}

func photoError(err error) error {
	switch {
	case errors.Is(err, photo.ErrBadImage):
		return huma.Error422UnprocessableEntity(codeBadImage)
	case errors.Is(err, photo.ErrTooBig):
		return huma.NewError(stdhttp.StatusRequestEntityTooLarge, codeFileTooBig)
	case errors.Is(err, photo.ErrTooMany):
		return huma.Error409Conflict(codeTooManyPhotos)
	case errors.Is(err, photo.ErrNotDriver):
		return huma.Error403Forbidden(codeNotDriver)
	case errors.Is(err, photo.ErrNotFound):
		return huma.Error404NotFound(codeNotFound)
	}
	return huma.Error500InternalServerError("photo error")
}

// Profil va mashina rasmlari (Telegram bilan kirgan foydalanuvchi).
func registerPhotos(api huma.API, svc *photo.Service) {
	tags := []string{"photos"}

	type PhotoListOutput struct {
		Body struct {
			Items []photoDTO `json:"items"`
			Max   int        `json:"max_car" doc:"Car photos allowed"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "photos-mine", Method: stdhttp.MethodGet, Path: "/me/photos", Summary: "My profile and car photos", Tags: tags,
	}), func(ctx context.Context, _ *struct{}) (*PhotoListOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		items, err := svc.List(ctx, p.ID)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load photos")
		}
		out := &PhotoListOutput{}
		out.Body.Max = photo.MaxCarPhotos
		out.Body.Items = make([]photoDTO, 0, len(items))
		for _, ph := range items {
			out.Body.Items = append(out.Body.Items, toPhotoDTO(ph))
		}
		return out, nil
	})

	type UploadForm struct {
		File huma.FormFile `form:"file" required:"true" doc:"JPEG or PNG, up to 8 MB"`
	}
	type UploadInput struct {
		Kind    string `path:"kind" enum:"avatar,car"`
		RawBody huma.MultipartFormFiles[UploadForm]
	}
	type PhotoOutput struct {
		Body photoDTO
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "photos-upload", Method: stdhttp.MethodPost, Path: "/me/photos/{kind}", Summary: "Upload a profile (avatar) or car photo",
		Tags: tags, MaxBodyBytes: photo.MaxUploadBytes + 1<<20, DefaultStatus: stdhttp.StatusCreated,
	}), func(ctx context.Context, in *UploadInput) (*PhotoOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		form := in.RawBody.Data()
		if !form.File.IsSet {
			return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body.file", Message: "file is required"})
		}
		if form.File.Size > photo.MaxUploadBytes {
			return nil, huma.NewError(stdhttp.StatusRequestEntityTooLarge, codeFileTooBig)
		}
		if !photo.IsImageType(form.File.ContentType) {
			return nil, huma.Error422UnprocessableEntity(codeBadImage)
		}
		data, err := io.ReadAll(io.LimitReader(form.File, photo.MaxUploadBytes+1))
		if err != nil {
			return nil, huma.Error400BadRequest("failed to read file")
		}
		var ph entity.Photo
		if in.Kind == string(entity.PhotoAvatar) {
			ph, err = svc.SetAvatar(ctx, p, data)
		} else {
			ph, err = svc.AddCar(ctx, p, data)
		}
		if err != nil {
			return nil, photoError(err)
		}
		return &PhotoOutput{Body: toPhotoDTO(ph)}, nil
	})

	type DeleteInput struct {
		ID string `path:"id" format:"uuid"`
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "photos-delete", Method: stdhttp.MethodDelete, Path: "/me/photos/{id}", Summary: "Delete my photo",
		Tags: tags, DefaultStatus: stdhttp.StatusNoContent,
	}), func(ctx context.Context, in *DeleteInput) (*struct{}, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		if err := svc.Remove(ctx, p, id); err != nil {
			return nil, photoError(err)
		}
		return nil, nil
	})
}

// GET /v1/media/<id>.jpg — ochiq (img teg sarlavha yubora olmaydi); id taxmin qilib bo'lmaydigan uuid.
func registerMediaPublic(api huma.API, svc *photo.Service) {
	type MediaInput struct {
		File string `path:"file" pattern:"^[a-f0-9-]{36}\\.jpg$"`
	}
	huma.Register(api, huma.Operation{
		OperationID: "media-get", Method: stdhttp.MethodGet, Path: "/media/{file}", Summary: "Photo bytes (public, cached)", Tags: []string{"photos"},
		Responses: map[string]*huma.Response{"200": {Description: "JPEG", Content: map[string]*huma.MediaType{"image/jpeg": {}}}},
	}, func(ctx context.Context, in *MediaInput) (*huma.StreamResponse, error) {
		id, err := uuid.Parse(strings.TrimSuffix(in.File, ".jpg"))
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		data, err := svc.File(ctx, id)
		if err != nil {
			if errors.Is(err, photo.ErrNotFound) {
				return nil, huma.Error404NotFound(codeNotFound)
			}
			return nil, huma.Error500InternalServerError("failed to read photo")
		}
		return &huma.StreamResponse{Body: func(hctx huma.Context) {
			hctx.SetHeader("Content-Type", "image/jpeg")
			hctx.SetHeader("Content-Length", strconv.Itoa(len(data)))
			// fayl nomi o'zgarmaydi (yangi rasm — yangi id), shuning uchun uzoq kesh
			hctx.SetHeader("Cache-Control", "public, max-age=31536000, immutable")
			hctx.SetHeader("X-Content-Type-Options", "nosniff")
			_, _ = hctx.BodyWriter().Write(data)
		}}, nil
	})
}

func registerAdminPhotos(api huma.API, svc *photo.Service) {
	type PurgeInput struct {
		ID string `path:"id" format:"uuid"`
	}
	type PurgeOutput struct {
		Body struct {
			Removed int `json:"removed"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID: "admin-photos-purge", Method: stdhttp.MethodPost, Path: "/admin/users/{id}/photos/purge",
		Summary: "Remove every photo of a user (moderation)", Tags: []string{"admin"},
	}), func(ctx context.Context, in *PurgeInput) (*PurgeOutput, error) {
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		n, err := svc.Purge(ctx, id)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to remove photos")
		}
		out := &PurgeOutput{}
		out.Body.Removed = n
		return out, nil
	})
}
