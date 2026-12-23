package tutorial

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
)

type fakeSender struct {
	uploads, resends int
	fail             bool
}

func (f *fakeSender) SendVideo(_ context.Context, _ int64, fileID, _ string, data []byte, _ string) (string, error) {
	if f.fail {
		return "", errors.New("telegram down")
	}
	if len(data) > 0 {
		f.uploads++
		return "FILE123", nil
	}
	f.resends++
	return fileID, nil
}

type fakeStore struct {
	mu   sync.Mutex
	sent map[string]bool
}

func (f *fakeStore) MarkSent(_ context.Context, id uuid.UUID, name string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := id.String() + name
	if f.sent[k] {
		return false, nil
	}
	f.sent[k] = true
	return true, nil
}

func (f *fakeStore) UnmarkSent(_ context.Context, id uuid.UUID, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.sent, id.String()+name)
	return nil
}

func videosDir(t *testing.T) string {
	dir := t.TempDir()
	for _, n := range All {
		if err := os.WriteFile(filepath.Join(dir, string(n)+".mp4"), []byte("video"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestUploadOnceThenResend(t *testing.T) {
	bot := &fakeSender{}
	svc := NewService(videosDir(t), bot, &fakeStore{sent: map[string]bool{}}, zerolog.Nop())
	for i := 0; i < 3; i++ {
		if err := svc.Send(context.Background(), 7, DriverLogin, "uz"); err != nil {
			t.Fatal(err)
		}
	}
	if bot.uploads != 1 || bot.resends != 2 {
		t.Fatalf("uploads=%d resends=%d", bot.uploads, bot.resends)
	}
	if err := svc.Send(context.Background(), 7, "nope", "uz"); !errors.Is(err, ErrUnknown) {
		t.Fatalf("unknown: %v", err)
	}
}

func TestAfterRoleOncePerUser(t *testing.T) {
	bot := &fakeSender{}
	store := &fakeStore{sent: map[string]bool{}}
	svc := NewService(videosDir(t), bot, store, zerolog.Nop())
	p := entity.Profile{ID: uuid.New(), TelegramID: 9, Role: entity.RoleDriver}
	svc.AfterRole(context.Background(), p)
	svc.AfterRole(context.Background(), p) // ikkinçi marta yuborilmaydi
	if bot.uploads+bot.resends != 1 {
		t.Fatalf("driver video must be sent once, got %d", bot.uploads+bot.resends)
	}
	p.Role = entity.RolePassenger // rol almaşdi — yölovçi videosi ham bir marta
	svc.AfterRole(context.Background(), p)
	if bot.uploads+bot.resends != 2 {
		t.Fatalf("passenger video expected, got %d sends", bot.uploads+bot.resends)
	}

	// yuborilmasa belgi olib tashlanadi — keyin qayta urinadi
	bot.fail = true
	q := entity.Profile{ID: uuid.New(), TelegramID: 10, Role: entity.RolePassenger}
	svc.AfterRole(context.Background(), q)
	if store.sent[q.ID.String()+string(FindingDriver)] {
		t.Fatal("failed send must not be remembered")
	}
}

func TestKeyboardText(t *testing.T) {
	if !IsKeyboardText(KeyboardText("uz")) || !IsKeyboardText(KeyboardText("ru")) || IsKeyboardText("salom") {
		t.Fatal("keyboard text detection")
	}
}
