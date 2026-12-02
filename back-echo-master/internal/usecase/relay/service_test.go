package relay

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

type fakeSender struct{ out map[int64][]string }

func (f *fakeSender) SendText(_ context.Context, chat int64, text string) error {
	f.out[chat] = append(f.out[chat], text)
	return nil
}

func TestRelayRoundTrip(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	snd := &fakeSender{out: map[int64][]string{}}
	svc := NewService(store.Profiles(), snd, []int64{900, 901}, zerolog.Nop()).WithStore(store.Inbox())
	now := time.Now()
	svc.now = func() time.Time { return now }
	_, _ = store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: 55, FirstName: "Ali", Username: "ali"})

	// buyruqlar relay emas
	if _, ok := svc.Incoming(ctx, 55, "Ali", "ali", "uz", "/start", ""); ok {
		t.Fatal("commands must not be relayed")
	}
	reply, ok := svc.Incoming(ctx, 55, "Ali", "ali", "uz", "Salom, savolim bor", "")
	if !ok || !strings.Contains(reply, "yetkazildi") {
		t.Fatalf("user reply: %q %v", reply, ok)
	}
	if len(snd.out[900]) != 1 || len(snd.out[901]) != 1 || !strings.Contains(snd.out[900][0], "#u55") || !strings.Contains(snd.out[900][0], "Salom, savolim bor") {
		t.Fatalf("admins: %+v", snd.out)
	}
	// daqiqasiga bitta
	if r, _ := svc.Incoming(ctx, 55, "Ali", "ali", "uz", "yana", ""); !strings.Contains(r, "kuting") {
		t.Fatalf("rate limit: %q", r)
	}
	// admin reply → foydalanuvchiga
	r, ok := svc.Incoming(ctx, 900, "Admin", "", "uz", "Javob: ha, boʻladi", snd.out[900][0])
	if !ok || r != "✅" || len(snd.out[55]) != 1 || !strings.Contains(snd.out[55][0], "Javob: ha") {
		t.Fatalf("admin answer: %q %v %+v", r, ok, snd.out[55])
	}
	// admin oddiy yozsa (reply emas) — relay emas
	if _, ok := svc.Incoming(ctx, 900, "Admin", "", "uz", "hello", ""); ok {
		t.Fatal("admin plain text must not relay")
	}
	// ikkala tomon ham admin panel uchun saqlangan, javobdan keyin o'qilgan
	msgs, _ := store.Inbox().Messages(ctx, 55, 10)
	if len(msgs) != 2 || msgs[0].Direction != entity.SupportIn || msgs[1].Direction != entity.SupportOut || msgs[1].AdminTelegramID != 900 {
		t.Fatalf("stored: %+v", msgs)
	}
	if n, _ := store.Inbox().Unread(ctx); n != 0 {
		t.Fatalf("unread: %d", n)
	}
}
