package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/sqlc"
)

// PhotoRepository: profil va mashina rasmlari yozuvlari.
type PhotoRepository struct {
	queries *sqlc.Queries
}

func NewPhotoRepository(queries *sqlc.Queries) *PhotoRepository {
	return &PhotoRepository{queries: queries}
}

func mapPhoto(p sqlc.Photo) entity.Photo {
	return entity.Photo{ID: p.ID, ProfileID: p.ProfileID, Kind: entity.PhotoKind(p.Kind), ContentType: p.ContentType, Size: int(p.Size), CreatedAt: p.CreatedAt.Time}
}

func (r *PhotoRepository) Create(ctx context.Context, p entity.Photo) (entity.Photo, error) {
	row, err := r.queries.CreatePhoto(ctx, sqlc.CreatePhotoParams{ID: p.ID, ProfileID: p.ProfileID, Kind: string(p.Kind), ContentType: p.ContentType, Size: int32(p.Size)})
	if err != nil {
		return entity.Photo{}, err
	}
	return mapPhoto(row), nil
}

func (r *PhotoRepository) Get(ctx context.Context, id uuid.UUID) (entity.Photo, error) {
	row, err := r.queries.GetPhoto(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Photo{}, repo.ErrNotFound
	}
	if err != nil {
		return entity.Photo{}, err
	}
	return mapPhoto(row), nil
}

func (r *PhotoRepository) ListByProfile(ctx context.Context, profileID uuid.UUID) ([]entity.Photo, error) {
	rows, err := r.queries.ListPhotosByProfile(ctx, profileID)
	if err != nil {
		return nil, err
	}
	out := make([]entity.Photo, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapPhoto(row))
	}
	return out, nil
}

func (r *PhotoRepository) CountByKind(ctx context.Context, profileID uuid.UUID, kind entity.PhotoKind) (int64, error) {
	return r.queries.CountPhotosByKind(ctx, sqlc.CountPhotosByKindParams{ProfileID: profileID, Kind: string(kind)})
}

func (r *PhotoRepository) Delete(ctx context.Context, id, profileID uuid.UUID) (bool, error) {
	n, err := r.queries.DeletePhoto(ctx, sqlc.DeletePhotoParams{ID: id, ProfileID: profileID})
	return n > 0, err
}

func (r *PhotoRepository) DeleteAll(ctx context.Context, profileID uuid.UUID) ([]uuid.UUID, error) {
	return r.queries.DeletePhotosByProfile(ctx, profileID)
}

func (r *PhotoRepository) SetAvatar(ctx context.Context, profileID uuid.UUID, photoID *uuid.UUID) error {
	var id pgtype.UUID
	if photoID != nil {
		id = pgtype.UUID{Bytes: *photoID, Valid: true}
	}
	return r.queries.SetProfileAvatar(ctx, sqlc.SetProfileAvatarParams{ID: profileID, AvatarID: id})
}
