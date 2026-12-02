package channel

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

type fakePoster struct {
	sent   []string
	edited []string
	chat   any
	url    string
}

func (f *fakePoster) SendToChat(_ context.Context, chat any, text, _, url string) (int64, error) {
	f.chat, f.url = chat, url
	f.sent = append(f.sent, text)
	return int64(100 + len(f.sent)), nil
}

func (f *fakePoster) EditChatMessage(_ context.Context, _ any, id int64, text, button, _ string) error {
	if button != "" {
		return nil
	}
	f.edited = append(f.edited, text)
	_ = id
	return nil
}

func TestPostAndClose(t *testing.T) {
	store := memory.NewStore()
	ctx := context.Background()
	poster := &fakePoster{}
	svc := NewService(store.Listings(), poster, "@safar_elonlar", "@SafarBot", zerolog.Nop())
	owner, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: 1, FirstName: "Jasur"})
	owner.CarBrand, owner.Gender = "chevrolet_cobalt", entity.GenderMale
	l, _ := store.Listings().Create(ctx, repo.CreateListingParams{
		ID: uuid.New(), OwnerID: owner.ID, Kind: entity.ListingOffer, FromRegion: "toshkent_sh", ToRegion: "samarqand",
		DepartsAt: time.Now().Add(3 * time.Hour), Seats: 3, Price: 150000, Phone: "+998901112233", Comment: "Yukxona böş",
	})

	svc.ListingCreated(l, owner)
	svc.Wait()
	if len(poster.sent) != 1 || poster.chat != "@safar_elonlar" {
		t.Fatalf("expected one post to the channel, got %+v", poster)
	}
	text := poster.sent[0]
	for _, want := range []string{"HAYDOVÇI", "Toşkent şahri → Samarqand", "Böş joy: 3", "150 000 söm", "Chevrolet Cobalt", "Jasur"} {
		if !strings.Contains(text, want) {
			t.Errorf("post should mention %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "901") {
		t.Error("phone number must not appear in the public post")
	}
	if poster.url != "https://t.me/SafarBot?start=l_"+l.ID.String() {
		t.Errorf("deep link: %s", poster.url)
	}
	stored, _ := store.Listings().GetByID(ctx, l.ID)
	if stored.ChannelMessageID == nil || *stored.ChannelMessageID != 101 {
		t.Fatalf("message id not remembered: %+v", stored.ChannelMessageID)
	}

	svc.ListingClosed(entity.Listing{ID: l.ID})
	svc.Wait()
	if len(poster.edited) != 1 || !strings.HasPrefix(poster.edited[0], "✅ YOPILDI") {
		t.Fatalf("closed post should be edited: %+v", poster.edited)
	}
	// hech qachon joylanmagan e'lon: jim o'tkaziladi
	svc.ListingClosed(entity.Listing{ID: uuid.New()})
	svc.Wait()
	if len(poster.edited) != 1 {
		t.Fatal("unposted listing must not be edited")
	}
}
