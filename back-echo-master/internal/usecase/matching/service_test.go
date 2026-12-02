package matching

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

var now = time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC) // 14:00 Tashkent

type sentMessage struct {
	chatID       int64
	text, button string
	url          string
}

type fakeMessenger struct {
	mu      sync.Mutex
	sent    []sentMessage
	failFor map[int64]bool
}

func (m *fakeMessenger) SendWebAppMessage(_ context.Context, chatID int64, text, button, url string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failFor[chatID] {
		return errors.New("Forbidden: bot was blocked by the user")
	}
	m.sent = append(m.sent, sentMessage{chatID, text, button, url})
	return nil
}

func (m *fakeMessenger) to(chatID int64) []sentMessage {
	var out []sentMessage
	for _, s := range m.sent {
		if s.chatID == chatID {
			out = append(out, s)
		}
	}
	return out
}

type world struct {
	store     *memory.Store
	svc       *Service
	messenger *fakeMessenger
}

func newWorld(t *testing.T) *world {
	t.Helper()
	store := memory.NewStore()
	m := &fakeMessenger{failFor: map[int64]bool{}}
	svc := NewService(store.Listings(), m, "https://safar.example.com/", zerolog.Nop())
	svc.now = func() time.Time { return now }
	return &world{store: store, svc: svc, messenger: m}
}

func (w *world) person(t *testing.T, tgID int64, name, lang string, role entity.Role, amenities ...string) entity.Profile {
	t.Helper()
	ctx := context.Background()
	p, _ := w.store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: tgID, FirstName: name, LanguageCode: lang})
	p, _ = w.store.Profiles().UpdateDetails(ctx, repo.UpdateProfileParams{
		ID: p.ID, Role: role, Phone: "+99890000000" + string(rune('0'+tgID%10)), CarBrand: "chevrolet", CarModel: "Cobalt", Amenities: amenities,
	})
	return p
}

func (w *world) post(t *testing.T, owner entity.Profile, kind entity.ListingKind, from, to string, at time.Time, seats int, amenities ...string) entity.Listing {
	t.Helper()
	l, err := w.store.Listings().Create(context.Background(), repo.CreateListingParams{
		ID: uuid.New(), OwnerID: owner.ID, Kind: kind, FromRegion: from, ToRegion: to,
		DepartsAt: at, Seats: seats, Price: 150000, Phone: owner.Phone, Amenities: amenities,
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	return l
}

func TestNewOfferNotifiesFittingPassengers(t *testing.T) {
	w := newWorld(t)
	at := now.Add(4 * time.Hour)

	fits := w.person(t, 11, "Aziza", "uz", entity.RolePassenger)
	w.post(t, fits, entity.ListingRequest, "toshkent_sh", "samarqand", at.Add(time.Hour), 2, "air_conditioner")

	needsPets := w.person(t, 12, "Bobur", "uz", entity.RolePassenger)
	w.post(t, needsPets, entity.ListingRequest, "toshkent_sh", "samarqand", at, 1, "pets")

	tooMany := w.person(t, 13, "Dilshod", "uz", entity.RolePassenger)
	w.post(t, tooMany, entity.ListingRequest, "toshkent_sh", "samarqand", at, 4)

	otherDay := w.person(t, 14, "Eldor", "uz", entity.RolePassenger)
	w.post(t, otherDay, entity.ListingRequest, "toshkent_sh", "samarqand", at.Add(24*time.Hour), 1)

	otherRoute := w.person(t, 15, "Feruza", "uz", entity.RolePassenger)
	w.post(t, otherRoute, entity.ListingRequest, "samarqand", "toshkent_sh", at, 1)

	driver := w.person(t, 21, "Jasur", "uz", entity.RoleDriver, "air_conditioner", "petrol")
	offer := w.post(t, driver, entity.ListingOffer, "toshkent_sh", "samarqand", at, 3, "air_conditioner", "petrol")

	sent, err := w.svc.Notify(context.Background(), offer, driver)
	if err != nil {
		t.Fatalf("notify: %v", err)
	}
	if sent != 1 {
		t.Fatalf("expected exactly one passenger to be notified, got %d (%+v)", sent, w.messenger.sent)
	}
	got := w.messenger.to(11)
	if len(got) != 1 {
		t.Fatalf("Aziza should get one message, got %d", len(got))
	}
	msg := got[0]
	for _, want := range []string{"Sizga mos haydovçi topildi", "Toşkent şahri → Samarqand", "Bugun (04.11), 18:00", "Chevrolet Cobalt", "konditsioner", "Jasur"} {
		if !strings.Contains(msg.text, want) {
			t.Fatalf("message missing %q:\n%s", want, msg.text)
		}
	}
	if msg.button != "Eʼlonni körish" || msg.url != "https://safar.example.com/listings/"+offer.ID.String() {
		t.Fatalf("unexpected button %q %q", msg.button, msg.url)
	}

	summary := w.messenger.to(21)
	if len(summary) != 1 || !strings.Contains(summary[0].text, "1 ta yölovçi") || !strings.Contains(summary[0].text, "Aziza") {
		t.Fatalf("driver should get a summary, got %+v", summary)
	}
	if summary[0].url != "https://safar.example.com/search?from=toshkent_sh&kind=request&to=samarqand" {
		t.Fatalf("summary should open search on the same route, got %s", summary[0].url)
	}
}

func TestNewRequestNotifiesDriversWithEnoughSeatsAndAmenities(t *testing.T) {
	w := newWorld(t)
	at := now.Add(5 * time.Hour)

	good := w.person(t, 31, "Good", "ru", entity.RoleDriver, "air_conditioner", "big_trunk")
	w.post(t, good, entity.ListingOffer, "navoiy", "toshkent_sh", at.Add(-2*time.Hour), 3, "air_conditioner", "big_trunk")

	noAC := w.person(t, 32, "NoAC", "uz", entity.RoleDriver)
	w.post(t, noAC, entity.ListingOffer, "navoiy", "toshkent_sh", at, 4, "big_trunk")

	full := w.person(t, 33, "Full", "uz", entity.RoleDriver)
	w.post(t, full, entity.ListingOffer, "navoiy", "toshkent_sh", at, 1, "air_conditioner")

	passenger := w.person(t, 41, "Muslim", "uz", entity.RolePassenger)
	request := w.post(t, passenger, entity.ListingRequest, "navoiy", "toshkent_sh", at, 2, "air_conditioner")

	sent, err := w.svc.Notify(context.Background(), request, passenger)
	if err != nil || sent != 1 {
		t.Fatalf("expected one driver, sent=%d err=%v (%+v)", sent, err, w.messenger.sent)
	}
	msg := w.messenger.to(31)[0]
	if !strings.Contains(msg.text, "Новый пассажир") || !strings.Contains(msg.text, "Навои → Ташкент") || msg.button != "Открыть объявление" {
		t.Fatalf("driver with ru Telegram should get Russian text:\n%s", msg.text)
	}
	if s := w.messenger.to(41); len(s) != 1 || !strings.Contains(s[0].text, "1 ta haydovçi") {
		t.Fatalf("passenger summary missing: %+v", s)
	}
}

func TestOwnListingsAndClosedListingsAreSkipped(t *testing.T) {
	w := newWorld(t)
	at := now.Add(3 * time.Hour)
	driver := w.person(t, 51, "Driver", "uz", entity.RoleDriver)
	// Same person posting both sides must not notify themselves.
	w.post(t, driver, entity.ListingRequest, "buxoro", "navoiy", at, 1)

	passenger := w.person(t, 52, "Closed", "uz", entity.RolePassenger)
	closed := w.post(t, passenger, entity.ListingRequest, "buxoro", "navoiy", at, 1)
	if ok, _ := w.store.Listings().Close(context.Background(), closed.ID, passenger.ID, entity.CloseFoundSafar); !ok {
		t.Fatal("close seed")
	}

	offer := w.post(t, driver, entity.ListingOffer, "buxoro", "navoiy", at, 3)
	sent, _ := w.svc.Notify(context.Background(), offer, driver)
	if sent != 0 || len(w.messenger.sent) != 0 {
		t.Fatalf("expected nothing sent, got %+v", w.messenger.sent)
	}
}

func TestBlockedUsersDoNotStopOthers(t *testing.T) {
	w := newWorld(t)
	at := now.Add(3 * time.Hour)
	blocked := w.person(t, 61, "Blocked", "uz", entity.RolePassenger)
	w.post(t, blocked, entity.ListingRequest, "jizzax", "samarqand", at, 1)
	ok := w.person(t, 62, "Ok", "uz", entity.RolePassenger)
	w.post(t, ok, entity.ListingRequest, "jizzax", "samarqand", at, 1)
	w.messenger.failFor[61] = true

	driver := w.person(t, 63, "Driver", "uz", entity.RoleDriver)
	offer := w.post(t, driver, entity.ListingOffer, "jizzax", "samarqand", at, 4)
	sent, err := w.svc.Notify(context.Background(), offer, driver)
	if err != nil || sent != 1 || len(w.messenger.to(62)) != 1 {
		t.Fatalf("expected delivery to the other passenger, sent=%d err=%v", sent, err)
	}
}

func TestListingCreatedRunsInBackground(t *testing.T) {
	w := newWorld(t)
	at := now.Add(3 * time.Hour)
	p := w.person(t, 71, "P", "uz", entity.RolePassenger)
	w.post(t, p, entity.ListingRequest, "andijon", "toshkent_sh", at, 1)
	d := w.person(t, 72, "D", "uz", entity.RoleDriver)
	offer := w.post(t, d, entity.ListingOffer, "andijon", "toshkent_sh", at, 2)

	w.svc.ListingCreated(offer, d)
	w.svc.Wait()
	if len(w.messenger.to(71)) != 1 {
		t.Fatal("background notification not delivered")
	}
}

func TestFilterWindowNeverReachesIntoThePast(t *testing.T) {
	f := FilterFor(entity.Listing{Kind: entity.ListingRequest, DepartsAt: now.Add(15 * time.Minute), Seats: 2}, now)
	if f.DepartsFrom.Before(now.Add(-time.Hour)) {
		t.Fatalf("window starts too early: %v", f.DepartsFrom)
	}
	if !f.DepartsTo.Equal(now.Add(15*time.Minute + Window)) {
		t.Fatalf("unexpected window end: %v", f.DepartsTo)
	}
	if f.Kind != entity.ListingOffer || f.MinSeats != 2 || f.Within != nil {
		t.Fatalf("request should look for offers with >= seats: %+v", f)
	}
}

func TestPriceFormatting(t *testing.T) {
	if got := price(1500000, uz); got != "1 500 000 söm" {
		t.Fatalf("got %q", got)
	}
	if got := price(0, ru); got != "цена договорная" {
		t.Fatalf("got %q", got)
	}
}

func TestMessageShowsDistricts(t *testing.T) {
	l := entity.Listing{
		Kind: entity.ListingOffer, FromRegion: "toshkent_sh", FromDistrict: "chilonzor",
		ToRegion: "samarqand", ToDistrict: "urgut", DepartsAt: now.Add(2 * time.Hour), Seats: 2, Phone: "+998901234567",
	}
	text, _ := MatchMessage(l, "uz", now)
	if !strings.Contains(text, "Toşkent şahri, Çilonzor tumani → Samarqand, Urgut tumani") {
		t.Fatalf("districts missing:\n%s", text)
	}
	text, _ = MatchMessage(l, "ru", now)
	if !strings.Contains(text, "Ургутский район") {
		t.Fatalf("ru district missing:\n%s", text)
	}
}

func TestCarWishesLimitMatches(t *testing.T) {
	w := newWorld(t)
	at := now.Add(6 * time.Hour)
	ctx := context.Background()
	// yo'lovchi faqat BYD ni xohlaydi; haydovchida Chevrolet Cobalt
	passenger := w.person(t, 61, "Byd fan", "uz", entity.RolePassenger)
	req, _ := w.store.Listings().Create(ctx, repo.CreateListingParams{
		ID: uuid.New(), OwnerID: passenger.ID, Kind: entity.ListingRequest, FromRegion: "jizzax", ToRegion: "samarqand",
		DepartsAt: at, Seats: 1, Phone: passenger.Phone, CarBrands: []string{"byd"},
	})
	driver := w.person(t, 62, "Cobalt", "uz", entity.RoleDriver)
	offer := w.post(t, driver, entity.ListingOffer, "jizzax", "samarqand", at, 3)
	offer.Owner.CarBrand = "chevrolet"
	if n, _ := w.svc.Notify(ctx, offer, driver); n != 0 {
		t.Fatalf("Chevrolet must not reach a BYD-only passenger, sent %d", n)
	}

	// yangi buyurtma: aniq model so'ralsa, modeli ko'rsatilmagan Chevrolet mos emas; marka so'ralsa — mos
	req.CarBrands = []string{"chevrolet_cobalt"}
	if n, _ := w.svc.Notify(ctx, req, passenger); n != 0 {
		t.Fatalf("model-less Chevrolet must not match a Cobalt-only request, sent %d", n)
	}
	req.CarBrands = []string{"byd", "chevrolet"}
	if n, _ := w.svc.Notify(ctx, req, passenger); n != 1 {
		t.Fatalf("any-Chevrolet request should reach the driver, sent %d", n)
	}
}
