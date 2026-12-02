package recurring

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
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/listing"
)

type sent struct {
	chat int64
	text string
	rows [][]Button
}

type fakeBot struct {
	mu  sync.Mutex
	out []sent
}

func (b *fakeBot) SendButtons(_ context.Context, chat int64, text string, rows [][]Button) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.out = append(b.out, sent{chat, text, rows})
	return nil
}

func person(t *testing.T, store *memory.Store, tg int64, role entity.Role) entity.Profile {
	t.Helper()
	ctx := context.Background()
	p, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: tg, FirstName: "U", LanguageCode: "uz"})
	p, _ = store.Profiles().UpdateDetails(ctx, repo.UpdateProfileParams{ID: p.ID, Role: role, Phone: "+998900000000", Amenities: []string{}})
	return p
}

func TestRecurringAskConfirmPost(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	bot := &fakeBot{}
	listings := listing.NewService(store.Listings())
	svc := NewService(store.RecurringTrips(), store.Profiles(), listings, bot, "https://safar.test", zerolog.Nop())
	// botdagi xizmat: listing yo'q, faqat javobni yozadi
	botSide := NewService(store.RecurringTrips(), store.Profiles(), nil, nil, "https://safar.test", zerolog.Nop())

	// listing xizmati haqiqiy soatni ishlatadi — shuning uchun yaqin kelgusi payshanbani olamiz
	thu := time.Now().In(tashkent).AddDate(0, 0, 1)
	for thu.Weekday() != time.Thursday {
		thu = thu.AddDate(0, 0, 1)
	}
	dayAt := func(plus, h, m int) time.Time {
		d := thu.AddDate(0, 0, plus)
		return time.Date(d.Year(), d.Month(), d.Day(), h, m, 0, 0, tashkent)
	}
	now := dayAt(0, 10, 0)
	clock := func() time.Time { return now }
	svc.now, botSide.now = clock, clock

	driver := person(t, store, 10, entity.RoleDriver)
	in := Input{
		Listing:    listing.CreateInput{Kind: entity.ListingOffer, FromRegion: "toshkent_sh", ToRegion: "samarqand", Seats: 3, Price: 150000},
		DepartTime: "07:00",
		Weekdays:   entity.WeekdayBit(time.Friday) | entity.WeekdayBit(time.Saturday),
	}
	rt, err := svc.Create(ctx, driver, in)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, driver, Input{Listing: in.Listing, DepartTime: "7:00", Weekdays: 1}); !errors.Is(err, ErrBadTime) {
		t.Fatalf("bad time: %v", err)
	}
	if _, err := svc.Create(ctx, driver, Input{Listing: in.Listing, DepartTime: "07:00"}); !errors.Is(err, ErrBadWeekdays) {
		t.Fatalf("no weekdays: %v", err)
	}
	passenger := person(t, store, 11, entity.RolePassenger)
	if _, err := svc.Create(ctx, passenger, in); !errors.Is(err, listing.ErrDriverOnly) {
		t.Fatalf("passenger offer template: %v", err)
	}

	// kunduzi so'ralmaydi
	svc.Tick(ctx)
	if len(bot.out) != 0 {
		t.Fatalf("asked before %d:00: %d", AskHour, len(bot.out))
	}
	// kechqurun: ertaga juma — so'raladi, bir marta
	now = dayAt(0, 19, 5)
	svc.Tick(ctx)
	svc.Tick(ctx)
	if len(bot.out) != 1 || !strings.Contains(bot.out[0].text, "Yurasizmi") || bot.out[0].rows[0][0].Data != "rt:"+rt.ID.String()+":y" {
		t.Fatalf("ask: %+v", bot.out)
	}

	// boshqa odam bossa — hech narsa
	if r, _ := botSide.HandleCallback(ctx, 11, "rt:"+rt.ID.String()+":y"); r.Toast != "⚠️" {
		t.Fatalf("stranger: %+v", r)
	}
	// egasi "Ha" — bot faqat yozadi, e'lonni API joylaydi
	r, err := botSide.HandleCallback(ctx, 10, "rt:"+rt.ID.String()+":y")
	if err != nil || r.Toast != "✅" {
		t.Fatalf("confirm: %+v %v", r, err)
	}
	if mine, _ := listings.Mine(ctx, driver); len(mine) != 0 {
		t.Fatal("bot side must not post")
	}
	svc.Tick(ctx)
	mine, _ := listings.Mine(ctx, driver)
	if len(mine) != 1 {
		t.Fatalf("posted: %d", len(mine))
	}
	l := mine[0]
	if want := dayAt(1, 7, 0); !l.DepartsAt.Equal(want) || l.Seats != 3 || l.Price != 150000 {
		t.Fatalf("listing: %v seats %d price %d", l.DepartsAt, l.Seats, l.Price)
	}
	// qayta tick — ikkinchi marta joylanmaydi
	svc.Tick(ctx)
	if mine, _ := listings.Mine(ctx, driver); len(mine) != 1 {
		t.Fatalf("double post: %d", len(mine))
	}

	// juma kechqurun: shanba uchun so'raydi; "Yo'q" — joylanmaydi
	now = dayAt(1, 20, 0)
	svc.Tick(ctx)
	last := bot.out[len(bot.out)-1]
	if !strings.Contains(last.text, "Yurasizmi") {
		t.Fatalf("saturday ask missing: %q", last.text)
	}
	if r, _ := botSide.HandleCallback(ctx, 10, "rt:"+rt.ID.String()+":n"); r.Toast != "👌" {
		t.Fatalf("no: %+v", r)
	}
	svc.Tick(ctx)
	if mine, _ := listings.Mine(ctx, driver); len(mine) != 1 {
		t.Fatalf("posted after no: %d", len(mine))
	}

	// shanba kechqurun: yakshanba jadvalda yo'q — so'ralmaydi
	n := len(bot.out)
	now = dayAt(2, 21, 0)
	svc.Tick(ctx)
	if len(bot.out) != n {
		t.Fatal("asked for a day not in the schedule")
	}

	// to'xtatilgan reys so'ralmaydi
	if _, err := svc.SetActive(ctx, driver, rt.ID, false); err != nil {
		t.Fatal(err)
	}
	now = dayAt(7, 19, 30) // keyingi payshanba, ertaga juma
	svc.Tick(ctx)
	if len(bot.out) != n {
		t.Fatal("paused trip was asked")
	}
	if err := svc.Delete(ctx, passenger, rt.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete by stranger: %v", err)
	}
	if err := svc.Delete(ctx, driver, rt.ID); err != nil {
		t.Fatal(err)
	}
}

func TestRecurringLimit(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	svc := NewService(store.RecurringTrips(), store.Profiles(), listing.NewService(store.Listings()), nil, "", zerolog.Nop())
	d := person(t, store, 20, entity.RoleDriver)
	in := Input{Listing: listing.CreateInput{Kind: entity.ListingOffer, FromRegion: "toshkent_sh", ToRegion: "buxoro", Seats: 2}, DepartTime: "06:30", Weekdays: entity.AllWeekdays}
	for i := 0; i < MaxPerUser; i++ {
		if _, err := svc.Create(ctx, d, in); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.Create(ctx, d, in); !errors.Is(err, ErrTooMany) {
		t.Fatalf("limit: %v", err)
	}
}
