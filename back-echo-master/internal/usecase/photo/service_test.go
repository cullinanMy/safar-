package photo

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

func pngOf(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{200, 150, 50, 255})
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func TestSanitizeShrinksAndStripsMetadata(t *testing.T) {
	// JPEG ichiga EXIF-ga o'xshash APP1 bo'lagini qo'shamiz
	var raw bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 3300, 1000))
	_ = jpeg.Encode(&raw, img, nil)
	withExif := append([]byte{0xFF, 0xD8, 0xFF, 0xE1, 0x00, 0x10}, append([]byte("Exif\x00\x00GPS-SECRET"), raw.Bytes()[2:]...)...)
	out, err := Sanitize(withExif)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out, []byte("GPS-SECRET")) {
		t.Fatal("metadata must be stripped")
	}
	cfg, format, _ := image.DecodeConfig(bytes.NewReader(out))
	if format != "jpeg" || cfg.Width > maxSide || cfg.Height > maxSide {
		t.Fatalf("got %s %dx%d", format, cfg.Width, cfg.Height)
	}
	if _, err := Sanitize([]byte("GIF89a not really")); !errors.Is(err, ErrBadImage) {
		t.Fatalf("garbage: %v", err)
	}
	if _, err := Sanitize(pngOf(20, 10)); err != nil {
		t.Fatalf("png: %v", err)
	}
}

func TestAvatarAndCarPhotos(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	files := memory.NewMediaStore()
	svc := NewService(store.Photos(), files, zerolog.Nop())
	p, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: 1, FirstName: "A"})
	p, _ = store.Profiles().UpdateDetails(ctx, repo.UpdateProfileParams{ID: p.ID, Role: entity.RolePassenger, Phone: "+998900000000", Amenities: []string{}})

	a1, err := svc.SetAvatar(ctx, p, pngOf(40, 40))
	if err != nil {
		t.Fatal(err)
	}
	p, _ = store.Profiles().GetByID(ctx, p.ID)
	if p.AvatarID == nil || *p.AvatarID != a1.ID {
		t.Fatalf("avatar not set: %v", p.AvatarID)
	}
	// almashtirilsa eskisi o'chadi
	a2, _ := svc.SetAvatar(ctx, p, pngOf(40, 40))
	p, _ = store.Profiles().GetByID(ctx, p.ID)
	if *p.AvatarID != a2.ID || files.Len() != 1 {
		t.Fatalf("old avatar must be removed: files=%d", files.Len())
	}
	if _, err := svc.File(ctx, a1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("old file: %v", err)
	}

	// yo'lovchi mashina rasmi qo'sha olmaydi
	if _, err := svc.AddCar(ctx, p, pngOf(10, 10)); !errors.Is(err, ErrNotDriver) {
		t.Fatalf("passenger car: %v", err)
	}
	p, _ = store.Profiles().UpdateDetails(ctx, repo.UpdateProfileParams{ID: p.ID, Role: entity.RoleDriver, Phone: "+998900000000", Amenities: []string{}})
	for i := 0; i < MaxCarPhotos; i++ {
		if _, err := svc.AddCar(ctx, p, pngOf(10, 10)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.AddCar(ctx, p, pngOf(10, 10)); !errors.Is(err, ErrTooMany) {
		t.Fatalf("limit: %v", err)
	}

	// boshqa odam o'chira olmaydi
	other := entity.Profile{ID: uuid.New()}
	if err := svc.Remove(ctx, other, a2.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("stranger remove: %v", err)
	}
	if err := svc.Remove(ctx, p, a2.ID); err != nil {
		t.Fatal(err)
	}
	p, _ = store.Profiles().GetByID(ctx, p.ID)
	if p.AvatarID != nil {
		t.Fatal("avatar must be cleared")
	}

	// admin hammasini o'chiradi
	n, err := svc.Purge(ctx, p.ID)
	if err != nil || n != MaxCarPhotos || files.Len() != 0 {
		t.Fatalf("purge: n=%d err=%v files=%d", n, err, files.Len())
	}
}
