package subscription

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

type fakeBot struct {
	sent map[int64][]string
	urls []string
}

func (b *fakeBot) SendWebAppMessage(_ context.Context, chatID int64, text, _, url string) error {
	if b.sent == nil {
		b.sent = map[int64][]string{}
	}
	b.sent[chatID] = append(b.sent[chatID], text)
	b.urls = append(b.urls, url)
	return nil
}

func person(t *testing.T, store *memory.Store, tg int64, role entity.Role, lang string) entity.Profile {
	t.Helper()
	ctx := context.Background()
	p, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: tg, FirstName: "U", LanguageCode: lang})
	p, _ = store.Profiles().UpdateDetails(ctx, repo.UpdateProfileParams{ID: p.ID, Role: role, Phone: "+998900000000", Amenities: []string{}})
	return p
}

func TestCreateListDeleteLimits(t *testing.T) {
	store := memory.NewStore()
	svc := NewService(store.Subscriptions(), nil, "https://app.test", zerolog.Nop())
	ctx := context.Background()
	p := person(t, store, 1, entity.RolePassenger, "uz")

	cases := []struct {
		in  CreateInput
		err error
	}{
		{CreateInput{Kind: "x", FromRegion: "toshkent_sh", ToRegion: "samarqand"}, ErrBadKind},
		{CreateInput{Kind: entity.ListingOffer, FromRegion: "mars", ToRegion: "samarqand"}, ErrBadRoute},
		{CreateInput{Kind: entity.ListingOffer, FromRegion: "samarqand", ToRegion: "samarqand"}, ErrSameRegions},
	}
	for _, c := range cases {
		if _, err := svc.Create(ctx, p, c.in); !errors.Is(err, c.err) {
			t.Fatalf("%+v: got %v want %v", c.in, err, c.err)
		}
	}
	s1, err := svc.Create(ctx, p, CreateInput{Kind: entity.ListingOffer, FromRegion: "toshkent_sh", ToRegion: "samarqand"})
	if err != nil {
		t.Fatal(err)
	}
	// same again -> same subscription, no duplicate
	s2, _ := svc.Create(ctx, p, CreateInput{Kind: entity.ListingOffer, FromRegion: "toshkent_sh", ToRegion: "samarqand"})
	if s1.ID != s2.ID {
		t.Fatal("duplicate subscription created")
	}
	regions := []string{"buxoro", "fargona", "andijon", "namangan", "xorazm"}
	for i, r := range regions {
		_, err := svc.Create(ctx, p, CreateInput{Kind: entity.ListingOffer, FromRegion: "toshkent_sh", ToRegion: r})
		if i < MaxPerUser-1 && err != nil {
			t.Fatalf("sub %d: %v", i, err)
		}
		if i >= MaxPerUser-1 && !errors.Is(err, ErrTooMany) {
			t.Fatalf("sub %d should hit the limit: %v", i, err)
		}
	}
	items, _ := svc.List(ctx, p)
	if len(items) != MaxPerUser {
		t.Fatalf("list: %d", len(items))
	}
	if err := svc.Delete(ctx, p, s1.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, p, s1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}
	other := person(t, store, 2, entity.RolePassenger, "uz")
	items, _ = svc.List(ctx, other)
	if len(items) != 0 {
		t.Fatal("subscriptions leaked to another user")
	}
}

func TestNotifySubscribers(t *testing.T) {
	store := memory.NewStore()
	bot := &fakeBot{}
	svc := NewService(store.Subscriptions(), bot, "https://app.test/", zerolog.Nop())
	svc.now = func() time.Time { return time.Date(2026, 11, 8, 9, 0, 0, 0, time.UTC) }
	ctx := context.Background()
	driver := person(t, store, 10, entity.RoleDriver, "uz")
	uz := person(t, store, 11, entity.RolePassenger, "uz")
	ru := person(t, store, 12, entity.RolePassenger, "ru")
	otherRoute := person(t, store, 13, entity.RolePassenger, "uz")
	wantsRequests := person(t, store, 14, entity.RoleDriver, "uz")
	blocked := person(t, store, 15, entity.RolePassenger, "uz")
	_, _ = store.Admin().SetBlocked(ctx, blocked.ID, true, "spam")

	for _, p := range []entity.Profile{uz, ru, blocked, driver} {
		_, _ = svc.Create(ctx, p, CreateInput{Kind: entity.ListingOffer, FromRegion: "toshkent_sh", ToRegion: "samarqand"})
	}
	_, _ = svc.Create(ctx, otherRoute, CreateInput{Kind: entity.ListingOffer, FromRegion: "toshkent_sh", ToRegion: "buxoro"})
	_, _ = svc.Create(ctx, wantsRequests, CreateInput{Kind: entity.ListingRequest, FromRegion: "toshkent_sh", ToRegion: "samarqand"})

	offer := entity.Listing{ID: uuid.New(), OwnerID: driver.ID, Kind: entity.ListingOffer, FromRegion: "toshkent_sh", ToRegion: "samarqand",
		DepartsAt: svc.now().Add(3 * time.Hour), Seats: 3, Price: 120000}
	sent, err := svc.Notify(ctx, offer, driver)
	if err != nil || sent != 2 {
		t.Fatalf("sent=%d err=%v", sent, err)
	}
	if len(bot.sent[11]) != 1 || !strings.Contains(bot.sent[11][0], "Obunangiz") {
		t.Fatalf("uz message: %+v", bot.sent[11])
	}
	if len(bot.sent[12]) != 1 || !strings.Contains(bot.sent[12][0], "подписке") {
		t.Fatalf("ru message: %+v", bot.sent[12])
	}
	for _, tg := range []int64{10, 13, 14, 15} {
		if len(bot.sent[tg]) != 0 {
			t.Fatalf("tg %d should not be notified", tg)
		}
	}
	if bot.urls[0] != "https://app.test/listings/"+offer.ID.String() {
		t.Fatalf("url: %s", bot.urls[0])
	}

	// hook runs in background
	svc.ListingCreated(offer, driver)
	svc.Wait()
	if len(bot.sent[11]) != 2 {
		t.Fatal("hook did not notify")
	}
}

func TestSubscriptionsFollowRole(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	svc := NewService(store.Subscriptions(), nil, "", zerolog.Nop())
	driver := person(t, store, 21, entity.RoleDriver, "uz")
	passenger := person(t, store, 22, entity.RolePassenger, "uz")

	// haydovchi yo'lovchi sifatida (haydovchi safarlariga) obuna bo'la olmaydi va aksincha
	if _, err := svc.Create(ctx, driver, CreateInput{Kind: entity.ListingOffer, FromRegion: "toshkent_sh", ToRegion: "samarqand"}); !errors.Is(err, ErrWrongRole) {
		t.Fatalf("driver -> offer: got %v want ErrWrongRole", err)
	}
	if _, err := svc.Create(ctx, passenger, CreateInput{Kind: entity.ListingRequest, FromRegion: "toshkent_sh", ToRegion: "samarqand"}); !errors.Is(err, ErrWrongRole) {
		t.Fatalf("passenger -> request: got %v want ErrWrongRole", err)
	}
	if _, err := svc.Create(ctx, driver, CreateInput{Kind: entity.ListingRequest, FromRegion: "toshkent_sh", ToRegion: "samarqand"}); err != nil {
		t.Fatalf("driver -> request: %v", err)
	}

	// rol almashsa eski obuna ro'yxatda ko'rinmaydi va xabar ham kelmaydi; qaytsa — yana bor
	asPassenger := driver
	asPassenger.Role = entity.RolePassenger
	if list, _ := svc.List(ctx, asPassenger); len(list) != 0 {
		t.Fatalf("driver subscription must be hidden in passenger mode: %+v", list)
	}
	if list, _ := svc.List(ctx, driver); len(list) != 1 {
		t.Fatalf("driver subscription must be back: %+v", list)
	}
	_, _ = store.Profiles().UpdateDetails(ctx, repo.UpdateProfileParams{ID: driver.ID, Role: entity.RolePassenger, Phone: "+998900000000", Amenities: []string{}})
	subs, _ := store.Subscriptions().Subscribers(ctx, entity.ListingRequest, "toshkent_sh", "samarqand", uuid.Nil)
	if len(subs) != 0 {
		t.Fatalf("no notifications for a subscription of the other role: %+v", subs)
	}
}
