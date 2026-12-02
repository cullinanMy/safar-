package notification

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

func TestPushListRead(t *testing.T) {
	store := memory.NewStore()
	svc := NewService(store.Notifications(), zerolog.Nop())
	ctx := context.Background()
	me := entity.Profile{ID: uuid.New()}
	other := entity.Profile{ID: uuid.New()}

	svc.Push(ctx, me.ID, entity.NotifyMatch, "🚕 Sizga mos haydovçi topildi!\n📍 Toşkent → Samarqand\n🗓 bugun", "/listings/x")
	svc.Push(ctx, me.ID, entity.NotifyRating, "⭐ Malika sizga 5 yulduz qöydi", "/profile")
	svc.Push(ctx, other.ID, entity.NotifyBroadcast, "📣 salom", "")
	svc.Push(ctx, me.ID, entity.NotifyBroadcast, "   ", "")  // empty -> ignored
	svc.Push(ctx, uuid.Nil, entity.NotifyBroadcast, "x", "") // nobody -> ignored

	items, unread, err := svc.List(ctx, me, 1, 10)
	if err != nil || len(items) != 2 || unread != 2 {
		t.Fatalf("list: %v %d %d", err, len(items), unread)
	}
	if items[0].Kind != entity.NotifyRating || items[1].Title != "🚕 Sizga mos haydovçi topildi!" || !strings.HasPrefix(items[1].Body, "📍") {
		t.Fatalf("items: %+v", items)
	}
	if err := svc.Read(ctx, me, items[0].ID); err != nil {
		t.Fatal(err)
	}
	if n, _ := svc.Unread(ctx, me); n != 1 {
		t.Fatalf("unread after one read: %d", n)
	}
	// other's item cannot be marked by me
	otherItems, _, _ := svc.List(ctx, other, 1, 10)
	_ = svc.Read(ctx, me, otherItems[0].ID)
	if n, _ := svc.Unread(ctx, other); n != 1 {
		t.Fatal("marked someone else's notification")
	}
	if n, _ := svc.ReadAll(ctx, me); n != 1 {
		t.Fatalf("read all: %d", n)
	}
	if n, _ := svc.Unread(ctx, me); n != 0 {
		t.Fatal("unread left")
	}
}

func TestSplitTitle(t *testing.T) {
	title, body := SplitTitle(strings.Repeat("a", 200) + "\nbody")
	if len([]rune(title)) != 120 || !strings.HasSuffix(title, "…") || body != "body" {
		t.Fatalf("%q %q", title, body)
	}
	if ti, b := SplitTitle("one line"); ti != "one line" || b != "" {
		t.Fatalf("%q %q", ti, b)
	}
}
