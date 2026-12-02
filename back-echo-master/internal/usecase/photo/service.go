// Package photo: profile picture and car photos.
//
// Every upload is decoded and re-encoded as JPEG on the server: that drops EXIF (GPS location,
// phone model) and anything hidden after the image data, and caps the size.
package photo

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // decoder
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

const (
	MaxUploadBytes = 8 << 20
	MaxCarPhotos   = 3
	maxSide        = 1600       // longer side after re-encoding
	maxPixels      = 40_000_000 // refuse "decompression bombs"
	jpegQuality    = 85
)

var (
	ErrBadImage  = errors.New("photo: not a JPEG or PNG image")
	ErrTooBig    = errors.New("photo: file is too big")
	ErrTooMany   = errors.New("photo: too many car photos")
	ErrNotDriver = errors.New("photo: only drivers add car photos")
	ErrNotFound  = errors.New("photo: not found")
)

type Service struct {
	photos repo.PhotoRepository
	store  repo.MediaStore
	logger zerolog.Logger
	newID  func() uuid.UUID
}

func NewService(photos repo.PhotoRepository, store repo.MediaStore, logger zerolog.Logger) *Service {
	return &Service{photos: photos, store: store, logger: logger, newID: uuid.New}
}

// Key is the media-store name of a photo.
func Key(id uuid.UUID) string { return id.String() + ".jpg" }

// SetAvatar replaces the profile picture.
func (s *Service) SetAvatar(ctx context.Context, p entity.Profile, data []byte) (entity.Photo, error) {
	ph, err := s.save(ctx, p, entity.PhotoAvatar, data)
	if err != nil {
		return entity.Photo{}, err
	}
	if err := s.photos.SetAvatar(ctx, p.ID, &ph.ID); err != nil {
		s.drop(ctx, p.ID, ph.ID)
		return entity.Photo{}, err
	}
	if p.AvatarID != nil {
		s.drop(ctx, p.ID, *p.AvatarID)
	}
	return ph, nil
}

// AddCar adds one of up to MaxCarPhotos car photos (drivers only).
func (s *Service) AddCar(ctx context.Context, p entity.Profile, data []byte) (entity.Photo, error) {
	if p.Role != entity.RoleDriver {
		return entity.Photo{}, ErrNotDriver
	}
	n, err := s.photos.CountByKind(ctx, p.ID, entity.PhotoCar)
	if err != nil {
		return entity.Photo{}, err
	}
	if n >= MaxCarPhotos {
		return entity.Photo{}, ErrTooMany
	}
	return s.save(ctx, p, entity.PhotoCar, data)
}

func (s *Service) save(ctx context.Context, p entity.Profile, kind entity.PhotoKind, data []byte) (entity.Photo, error) {
	if len(data) > MaxUploadBytes {
		return entity.Photo{}, ErrTooBig
	}
	clean, err := Sanitize(data)
	if err != nil {
		return entity.Photo{}, err
	}
	id := s.newID()
	if err := s.store.Put(ctx, Key(id), clean); err != nil {
		return entity.Photo{}, err
	}
	ph, err := s.photos.Create(ctx, entity.Photo{ID: id, ProfileID: p.ID, Kind: kind, ContentType: "image/jpeg", Size: len(clean)})
	if err != nil {
		_ = s.store.Delete(ctx, Key(id))
		return entity.Photo{}, err
	}
	return ph, nil
}

// Remove deletes one of the user's own photos.
func (s *Service) Remove(ctx context.Context, p entity.Profile, id uuid.UUID) error {
	ph, err := s.photos.Get(ctx, id)
	if err != nil || ph.ProfileID != p.ID {
		return ErrNotFound
	}
	if p.AvatarID != nil && *p.AvatarID == id {
		if err := s.photos.SetAvatar(ctx, p.ID, nil); err != nil {
			return err
		}
	}
	s.drop(ctx, p.ID, id)
	return nil
}

func (s *Service) drop(ctx context.Context, profileID, id uuid.UUID) {
	if _, err := s.photos.Delete(ctx, id, profileID); err != nil {
		s.logger.Warn().Err(err).Msg("photo: delete row")
	}
	if err := s.store.Delete(ctx, Key(id)); err != nil {
		s.logger.Warn().Err(err).Msg("photo: delete file")
	}
}

// List returns a profile's photos (avatar first, then car photos).
func (s *Service) List(ctx context.Context, profileID uuid.UUID) ([]entity.Photo, error) {
	return s.photos.ListByProfile(ctx, profileID)
}

// File returns the JPEG bytes of a photo.
func (s *Service) File(ctx context.Context, id uuid.UUID) ([]byte, error) {
	data, err := s.store.Get(ctx, Key(id))
	if errors.Is(err, repo.ErrNotFound) {
		return nil, ErrNotFound
	}
	return data, err
}

// Purge removes every photo of a user (admin moderation). Returns how many were removed.
func (s *Service) Purge(ctx context.Context, profileID uuid.UUID) (int, error) {
	if err := s.photos.SetAvatar(ctx, profileID, nil); err != nil && !errors.Is(err, repo.ErrNotFound) {
		return 0, err
	}
	ids, err := s.photos.DeleteAll(ctx, profileID)
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		if err := s.store.Delete(ctx, Key(id)); err != nil {
			s.logger.Warn().Err(err).Msg("photo: purge file")
		}
	}
	return len(ids), nil
}

// Sanitize decodes a JPEG/PNG, shrinks it to maxSide and re-encodes it as JPEG (no metadata).
func Sanitize(data []byte) ([]byte, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") {
		return nil, ErrBadImage
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxPixels {
		return nil, ErrBadImage
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrBadImage
	}
	img = shrink(img, maxSide)
	// shaffof PNG qora bo'lib qolmasin — oq fonga qo'yamiz
	b := img.Bounds()
	flat := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(flat, flat.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), img, b.Min, draw.Over)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, flat, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// shrink downsizes by an integer factor with box averaging (good enough for photos, no extra deps).
func shrink(src image.Image, limit int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	longest := max(w, h)
	if longest <= limit {
		return src
	}
	f := (longest + limit - 1) / limit
	nw, nh := w/f, h/f
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		for x := 0; x < nw; x++ {
			var r, g, bl, a uint64
			for dy := 0; dy < f; dy++ {
				for dx := 0; dx < f; dx++ {
					cr, cg, cb, ca := src.At(b.Min.X+x*f+dx, b.Min.Y+y*f+dy).RGBA()
					r, g, bl, a = r+uint64(cr), g+uint64(cg), bl+uint64(cb), a+uint64(ca)
				}
			}
			n := uint64(f * f)
			dst.Set(x, y, color.RGBA64{R: uint16(r / n), G: uint16(g / n), B: uint16(bl / n), A: uint16(a / n)})
		}
	}
	return dst
}

// IsImageType is a quick check of the declared content type before reading the body.
func IsImageType(ct string) bool {
	ct = strings.ToLower(ct)
	return ct == "" || ct == "application/octet-stream" || ct == "image/jpeg" || ct == "image/png" || ct == "image/jpg"
}
