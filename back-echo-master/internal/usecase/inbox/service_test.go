package inbox

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

type fakeSender struct {
	sent map[int64][]string
	fail bool
}

func (f *fakeSender) SendText(_ context.Context, chatID int64, text string) error {
	if f.fail {
		return errors.New("blocked")
	}
	if f.sent == nil {
		f.sent = map[int64][]string{}
	}
	f.sent[chatID] = append(f.sent[chatID], text)
	return nil
}

func TestReplyAndThreads(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	snd := &fakeSender{}
	svc := NewService(store.Inbox(), snd, zerolog.Nop())
	admin := entity.Profile{ID: uuid.New(), TelegramID: 1}

	if _, err := store.Inbox().Add(ctx, entity.SupportMessage{TelegramID: 500, Direction: entity.SupportIn, Text: "salom"}); err != nil {
		t.Fatal(err)
	}
	items, unread, err := svc.Threads(ctx)
	if err != nil || len(items) != 1 || unread != 1 || items[0].Unread != 1 {
		t.Fatalf("threads: %v %d %+v", err, unread, items)
	}

	if _, err := svc.Reply(ctx, admin, 500, "  "); !errors.Is(err, ErrEmpty) {
		t.Fatalf("empty: %v", err)
	}
	m, err := svc.Reply(ctx, admin, 500, "javob")
	if err != nil || m.Direction != entity.SupportOut || m.AdminTelegramID != 1 {
		t.Fatalf("reply: %v %+v", err, m)
	}
	if got := snd.sent[500]; len(got) != 1 || got[0] != AnswerText("javob") {
		t.Fatalf("sent: %v", got)
	}
	_, unread, _ = svc.Threads(ctx)
	if unread != 0 {
		t.Fatalf("unread after reply: %d", unread)
	}
	msgs, err := svc.Messages(ctx, 500)
	if err != nil || len(msgs) != 2 || msgs[0].Direction != entity.SupportIn || msgs[1].Direction != entity.SupportOut {
		t.Fatalf("messages: %v %+v", err, msgs)
	}

	snd.fail = true
	if _, err := svc.Reply(ctx, admin, 500, "x"); !errors.Is(err, ErrNotDelivered) {
		t.Fatalf("not delivered: %v", err)
	}
	if _, err := NewService(store.Inbox(), nil, zerolog.Nop()).Reply(ctx, admin, 500, "x"); !errors.Is(err, ErrNoBot) {
		t.Fatalf("no bot: %v", err)
	}
}
