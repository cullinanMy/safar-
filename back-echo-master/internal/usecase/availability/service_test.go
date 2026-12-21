package availability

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

type fakeBot struct{ sent []string }

func (b *fakeBot) SendWebAppMessage(_ context.Context, _ int64, text, _, _ string) error {
	b.sent = append(b.sent, text)
	return nil
}

func person(t *testing.T, store *memory.Store, tg int64, role entity.Role) entity.Profile {
	t.Helper()
	ctx := context.Background()
	p, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: tg, FirstName: "U", LanguageCode: "uz"})
	p, _ = store.Profiles().UpdateDetails(ctx, repo.UpdateProfileParams{ID: p.ID, Role: role, Phone: "+998900000000", Amenities: []string{}})
	return p
}

func TestAvailability(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	bot := &fakeBot{}
	svc := NewService(store.Availability(), bot, "https://safar.test", zerolog.Nop())
	now := time.Now()
	svc.now = func() time.Time { return now }
	driver := person(t, store, 1, entity.RoleDriver)
	passenger := person(t, store, 2, entity.RolePassenger)

	if _, err := svc.Set(ctx, passenger, SetInput{Region: "samarqand", Seats: 3, Hours: 2}); !errors.Is(err, ErrNotDriver) {
		t.Fatalf("passenger: %v", err)
	}
	if _, err := svc.Set(ctx, driver, SetInput{Region: "mars", Seats: 3, Hours: 2}); !errors.Is(err, ErrBadRegion) {
		t.Fatalf("region: %v", err)
	}
	if _, err := svc.Set(ctx, driver, SetInput{Region: "samarqand", Seats: 3, Hours: 48}); !errors.Is(err, ErrBadHours) {
		t.Fatalf("hours: %v", err)
	}
	if _, err := svc.Set(ctx, driver, SetInput{Region: "samarqand", Seats: 3, Hours: 2}); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := svc.Mine(ctx, driver); !ok {
		t.Fatal("mine must be set")
	}
	// yo'lovchi shu viloyatda bo'sh haydovchini telefoni bilan ko'radi
	list, _ := svc.InRegion(ctx, passenger, "samarqand")
	if len(list) != 1 || list[0].Phone != "+998900000000" {
		t.Fatalf("list: %+v", list)
	}
	// boshqa viloyatda ko'rinmaydi; o'zini o'zi ko'rmaydi
	if l, _ := svc.InRegion(ctx, passenger, "buxoro"); len(l) != 0 {
		t.Fatal("other region")
	}
	if l, _ := svc.InRegion(ctx, driver, "samarqand"); len(l) != 0 {
		t.Fatal("self")
	}
	// shu viloyatdan yangi buyurtma — bot yozadi; boshqa viloyatdan — yo'q
	n, _ := svc.Notify(ctx, entity.Listing{ID: uuid.New(), Kind: entity.ListingRequest, OwnerID: passenger.ID, FromRegion: "samarqand", ToRegion: "toshkent_sh", Seats: 2, DepartsAt: now.Add(time.Hour)}, passenger)
	if n != 1 || len(bot.sent) != 1 || !strings.Contains(bot.sent[0], "Samarqand") {
		t.Fatalf("notify: %d %v", n, bot.sent)
	}
	n, _ = svc.Notify(ctx, entity.Listing{ID: uuid.New(), Kind: entity.ListingRequest, OwnerID: passenger.ID, FromRegion: "buxoro", ToRegion: "toshkent_sh", Seats: 2, DepartsAt: now.Add(time.Hour)}, passenger)
	if n != 0 {
		t.Fatal("other region notified")
	}
	// muddat tugadi
	now = now.Add(4 * time.Hour)
	if _, ok, _ := svc.Mine(ctx, driver); ok {
		t.Fatal("expired mark must be hidden")
	}
	if l, _ := svc.InRegion(ctx, passenger, "samarqand"); len(l) != 0 {
		t.Fatal("expired in list")
	}
	svc.Cleanup(ctx)
	if _, err := store.Availability().Get(ctx, driver.ID); !errors.Is(err, repo.ErrNotFound) {
		t.Fatal("cleanup must delete")
	}
	// qayta belgilab, "Band bo'ldim"
	_, _ = svc.Set(ctx, driver, SetInput{Region: "samarqand", Seats: 1, Hours: 1})
	if err := svc.Clear(ctx, driver); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := svc.Mine(ctx, driver); ok {
		t.Fatal("cleared")
	}
}

func TestCloseContactsAndRating(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	svc := NewService(store.Availability(), &fakeBot{}, "https://safar.test", zerolog.Nop()).WithRatings(store.Trips(), store.Profiles())
	driver := person(t, store, 1, entity.RoleDriver)
	passenger := person(t, store, 2, entity.RolePassenger)
	stranger := person(t, store, 3, entity.RolePassenger)

	if _, err := svc.Set(ctx, driver, SetInput{Region: "samarqand", Seats: 3, Hours: 2}); err != nil {
		t.Fatal(err)
	}
	// yo'lovchi bo'sh haydovchiga qo'ng'iroq qildi (o'ziga bosgani yozilmaydi)
	if err := svc.RecordContact(ctx, passenger, driver.ID); err != nil {
		t.Fatal(err)
	}
	_ = svc.RecordContact(ctx, driver, driver.ID)
	cps, err := svc.Counterparts(ctx, driver)
	if err != nil || len(cps) != 1 || cps[0].ProfileID != passenger.ID {
		t.Fatalf("counterparts: %+v %v", cps, err)
	}

	if err := svc.Close(ctx, driver, "maybe"); !errors.Is(err, ErrBadOutcome) {
		t.Fatalf("bad outcome: %v", err)
	}
	if err := svc.Close(ctx, driver, OutcomeFoundSafar); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := svc.Mine(ctx, driver); ok {
		t.Fatal("mark must be cleared")
	}

	// baholash: faqat bog'langanlar, kuniga bir marta
	if _, err := svc.Rate(ctx, driver, RateInput{ToProfileID: stranger.ID, Stars: 5}); !errors.Is(err, ErrUnrelated) {
		t.Fatalf("stranger: %v", err)
	}
	if _, err := svc.Rate(ctx, driver, RateInput{ToProfileID: driver.ID, Stars: 5}); !errors.Is(err, ErrSelfRating) {
		t.Fatalf("self: %v", err)
	}
	if _, err := svc.Rate(ctx, driver, RateInput{ToProfileID: passenger.ID, Stars: 5}); err != nil {
		t.Fatalf("rate: %v", err)
	}
	if _, err := svc.Rate(ctx, driver, RateInput{ToProfileID: passenger.ID, Stars: 4}); !errors.Is(err, ErrAlreadyRated) {
		t.Fatalf("second rating the same day: %v", err)
	}
	// yo'lovchi ham haydovchini baholay oladi
	if _, err := svc.Rate(ctx, passenger, RateInput{ToProfileID: driver.ID, Stars: 5}); err != nil {
		t.Fatalf("passenger rates driver: %v", err)
	}
}
