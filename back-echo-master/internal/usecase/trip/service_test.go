package trip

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
	sent []struct {
		chat int64
		text string
		rows [][]Button
	}
}

func (b *fakeBot) SendButtons(_ context.Context, chatID int64, text string, rows [][]Button) error {
	b.sent = append(b.sent, struct {
		chat int64
		text string
		rows [][]Button
	}{chatID, text, rows})
	return nil
}

var now = time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)

type world struct {
	store             *memory.Store
	svc               *Service
	bot               *fakeBot
	driver, passenger entity.Profile
	offer, request    entity.Listing
	closed            []entity.Listing
}

func setup(t *testing.T) *world {
	t.Helper()
	store := memory.NewStore()
	ctx := context.Background()
	bot := &fakeBot{}
	svc := NewService(store.Trips(), store.Listings(), store.Profiles(), bot, "https://app.test/", zerolog.Nop())
	svc.now = func() time.Time { return now }
	w := &world{store: store, svc: svc, bot: bot}
	svc.OnClosed(func(l entity.Listing) { w.closed = append(w.closed, l) })
	mk := func(tg int64, name string, role entity.Role, car string) entity.Profile {
		p, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: tg, FirstName: name, LanguageCode: "uz"})
		p, _ = store.Profiles().UpdateDetails(ctx, repo.UpdateProfileParams{ID: p.ID, Role: role, Phone: "+99890000000" + string(rune('0'+tg)), CarBrand: car, Amenities: []string{}})
		return p
	}
	w.driver = mk(1, "Jasur", entity.RoleDriver, "chevrolet_cobalt")
	w.passenger = mk(2, "Malika", entity.RolePassenger, "")
	departed := now.Add(-2 * time.Hour)
	w.offer, _ = store.Listings().Create(ctx, repo.CreateListingParams{ID: uuid.New(), OwnerID: w.driver.ID, Kind: entity.ListingOffer, FromRegion: "toshkent_sh", ToRegion: "samarqand", DepartsAt: departed, Seats: 3, Phone: w.driver.Phone})
	w.request, _ = store.Listings().Create(ctx, repo.CreateListingParams{ID: uuid.New(), OwnerID: w.passenger.ID, Kind: entity.ListingRequest, FromRegion: "toshkent_sh", ToRegion: "samarqand", DepartsAt: departed, Seats: 1, Phone: w.passenger.Phone})
	return w
}

func TestAskDueOnlyOnceAndWithinWindow(t *testing.T) {
	w := setup(t)
	ctx := context.Background()
	// kelajakdagi e'lon so'ralmaydi
	_, _ = w.store.Listings().Create(ctx, repo.CreateListingParams{ID: uuid.New(), OwnerID: w.driver.ID, Kind: entity.ListingOffer, FromRegion: "a", ToRegion: "b", DepartsAt: now.Add(5 * time.Hour), Seats: 1})
	n, err := w.svc.AskDue(ctx)
	if err != nil || n != 2 {
		t.Fatalf("asked=%d err=%v", n, err)
	}
	if n, _ := w.svc.AskDue(ctx); n != 0 {
		t.Fatalf("must not ask twice, asked %d", n)
	}
	msg := w.bot.sent[0]
	if !strings.Contains(msg.text, "Toşkent şahri → Samarqand") || len(msg.rows) != 3 || !strings.HasPrefix(msg.rows[0][0].Data, "fu:") {
		t.Fatalf("unexpected follow-up %+v", msg)
	}
}

func TestAskDueSkipsLongDeparted(t *testing.T) {
	w := setup(t)
	ctx := context.Background()
	_, _ = w.store.Listings().Create(ctx, repo.CreateListingParams{ID: uuid.New(), OwnerID: w.driver.ID, Kind: entity.ListingOffer, FromRegion: "a", ToRegion: "b", DepartsAt: now.Add(-AskWindow - time.Hour), Seats: 1})
	if n, err := w.svc.AskDue(ctx); err != nil || n != 2 {
		t.Fatalf("only the two recent listings must be asked, asked=%d err=%v", n, err)
	}
}

func TestExpireClosesOldListings(t *testing.T) {
	w := setup(t)
	ctx := context.Background()
	old, _ := w.store.Listings().Create(ctx, repo.CreateListingParams{ID: uuid.New(), OwnerID: w.driver.ID, Kind: entity.ListingOffer, FromRegion: "a", ToRegion: "b", DepartsAt: now.Add(-3 * 24 * time.Hour), Seats: 1})
	n, err := w.svc.ExpireOld(ctx)
	if err != nil || n != 1 {
		t.Fatalf("expired=%d err=%v", n, err)
	}
	got, _ := w.store.Listings().GetByID(ctx, old.ID)
	if got.Status != entity.ListingClosed || got.CloseReason != entity.CloseExpired || len(w.closed) != 1 {
		t.Fatalf("not expired: %+v closed=%d", got, len(w.closed))
	}
	fresh, _ := w.store.Listings().GetByID(ctx, w.offer.ID)
	if fresh.Status != entity.ListingActive {
		t.Fatal("recent listing must stay active")
	}
}

func TestCallbackFlowFoundViaSafarThenRate(t *testing.T) {
	w := setup(t)
	ctx := context.Background()
	// yo'lovchi haydovchining e'lonida "qo'ng'iroq" bosdi
	if err := w.svc.RecordContact(ctx, w.passenger, w.offer.ID); err != nil {
		t.Fatal(err)
	}
	_ = w.svc.RecordContact(ctx, w.passenger, w.offer.ID) // takror — xato emas
	_ = w.svc.RecordContact(ctx, w.driver, w.offer.ID)    // o'ziniki — yozilmaydi

	// yo'lovchi botda "Safar orqali topdim" bosdi
	reply, err := w.svc.HandleCallback(ctx, 2, "fu:"+w.request.ID.String()+":found_safar")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := w.store.Listings().GetByID(ctx, w.request.ID)
	if got.Status != entity.ListingClosed || got.CloseReason != entity.CloseFoundSafar || len(w.closed) != 1 {
		t.Fatalf("listing not closed: %+v", got)
	}
	if len(reply.Rows) != 2 || !strings.Contains(reply.Rows[0][0].Text, "Jasur") || !strings.Contains(reply.Rows[0][0].Text, "Chevrolet Cobalt") {
		t.Fatalf("expected the driver as a counterpart: %+v", reply.Rows)
	}
	// haydovchini tanladi -> yulduzlar
	reply, err = w.svc.HandleCallback(ctx, 2, reply.Rows[0][0].Data)
	if err != nil || len(reply.Rows) != 2 || len(reply.Rows[0])+len(reply.Rows[1]) != 5 {
		t.Fatalf("stars keyboard: %v %+v", err, reply.Rows)
	}
	// 5 yulduz
	reply, err = w.svc.HandleCallback(ctx, 2, reply.Rows[1][1].Data)
	if err != nil || !strings.Contains(reply.Text, "⭐⭐⭐⭐⭐") {
		t.Fatalf("rate: %v %+v", err, reply)
	}
	avg, total, _ := w.svc.ProfileRating(ctx, w.driver.ID)
	if avg != 5 || total != 1 {
		t.Fatalf("driver rating: %v %d", avg, total)
	}
	page, _, _ := w.store.Listings().ListActive(ctx, repo.ListingFilter{Kind: entity.ListingOffer, DepartsAfter: now.Add(-3 * time.Hour), Limit: 10})
	if len(page) != 1 || page[0].Owner.Rating != 5 || page[0].Owner.RatingCount != 1 {
		t.Fatalf("rating must show on the owner's listings: %+v", page)
	}

	// boshqa odamning e'lonini yopib bo'lmaydi
	if _, err := w.svc.HandleCallback(ctx, 2, "fu:"+w.offer.ID.String()+":cancelled"); err != nil {
		t.Fatalf("foreign listing: should be a no-op, got %v", err)
	}
	if l, _ := w.store.Listings().GetByID(ctx, w.offer.ID); l.Status != entity.ListingActive {
		t.Fatal("someone else's listing must stay active")
	}
}

func TestRateValidation(t *testing.T) {
	w := setup(t)
	ctx := context.Background()
	other, _ := w.store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: 9, FirstName: "X"})
	cases := map[string]struct {
		in  RateInput
		err error
	}{
		"self":       {RateInput{ToProfileID: w.passenger.ID, ListingID: w.request.ID, Stars: 5}, ErrSelfRating},
		"stars":      {RateInput{ToProfileID: w.driver.ID, ListingID: w.request.ID, Stars: 6}, ErrInvalidStars},
		"unrelated":  {RateInput{ToProfileID: other.ID, ListingID: w.offer.ID, Stars: 4}, ErrUnrelated},
		"no listing": {RateInput{ToProfileID: w.driver.ID, ListingID: uuid.New(), Stars: 4}, ErrNotFound},
	}
	for name, c := range cases {
		if _, err := w.svc.Rate(ctx, w.passenger, c.in); !errors.Is(err, c.err) {
			t.Errorf("%s: got %v want %v", name, err, c.err)
		}
	}
	// bog'lanmagan yo'lovchi haydovchini baholay olmaydi
	if _, err := w.svc.Rate(ctx, w.passenger, RateInput{ToProfileID: w.driver.ID, ListingID: w.offer.ID, Stars: 1}); !errors.Is(err, ErrUnrelated) {
		t.Fatalf("rating without contact: got %v want ErrUnrelated", err)
	}
	// e'lon egasi ham bog'lanmagan odamni baholay olmaydi
	if _, err := w.svc.Rate(ctx, w.driver, RateInput{ToProfileID: other.ID, ListingID: w.offer.ID, Stars: 1}); !errors.Is(err, ErrUnrelated) {
		t.Fatalf("owner rating a stranger: got %v want ErrUnrelated", err)
	}
	// yo'lovchi haydovchining e'loniga qo'ng'iroq qildi — endi baholashi mumkin, haydovchi ham uni
	if _, err := w.store.Trips().RecordContact(ctx, w.offer.ID, w.passenger.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.Rate(ctx, w.driver, RateInput{ToProfileID: w.passenger.ID, ListingID: w.offer.ID, Stars: 5}); err != nil {
		t.Fatalf("owner rates contact: %v", err)
	}
	// belgilar: yulduzga va rolga mos bo'lishi shart
	if _, err := w.svc.Rate(ctx, w.passenger, RateInput{ToProfileID: w.driver.ID, ListingID: w.offer.ID, Stars: 5, Tags: []string{entity.TagLate}}); !errors.Is(err, ErrBadTags) {
		t.Fatalf("complaint with 5 stars: %v", err)
	}
	if _, err := w.svc.Rate(ctx, w.passenger, RateInput{ToProfileID: w.driver.ID, ListingID: w.offer.ID, Stars: 2, Tags: []string{entity.TagHaggled}}); !errors.Is(err, ErrBadTags) {
		t.Fatalf("passenger-only tag for a driver: %v", err)
	}
	if _, err := w.svc.Rate(ctx, w.driver, RateInput{ToProfileID: w.passenger.ID, ListingID: w.offer.ID, Stars: 5, Tags: []string{entity.TagCleanCar}}); !errors.Is(err, ErrBadTags) {
		t.Fatalf("driver-only tag for a passenger: %v", err)
	}
	if _, err := w.svc.Rate(ctx, w.passenger, RateInput{ToProfileID: w.driver.ID, ListingID: w.offer.ID, Stars: 5, Tags: []string{entity.TagOnTime, entity.TagCleanCar, entity.TagOnTime}}); err != nil {
		t.Fatalf("praise tags: %v", err)
	}
	pp, err := w.svc.PublicProfile(ctx, w.driver.ID)
	if err != nil || len(pp.Tags) != 2 || pp.RatingCount != 1 {
		t.Fatalf("public profile: %+v %v", pp, err)
	}
	if _, err := w.svc.Rate(ctx, w.passenger, RateInput{ToProfileID: w.driver.ID, ListingID: w.offer.ID, Stars: 4, Comment: " Yaxşi "}); err != nil {
		t.Fatalf("rate via their listing: %v", err)
	}
	// qayta baholasa — yangilanadi, ikkilanmaydi
	_, _ = w.svc.Rate(ctx, w.passenger, RateInput{ToProfileID: w.driver.ID, ListingID: w.offer.ID, Stars: 2})
	if avg, total, _ := w.svc.ProfileRating(ctx, w.driver.ID); avg != 2 || total != 1 {
		t.Fatalf("rating should be replaced: %v %d", avg, total)
	}
}
