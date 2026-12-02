// Package recurring: "Doimiy reys". The owner saves a regular route once; every evening the bot asks
// "Ertaga yurasizmi?" and on "Ha" the API posts a normal listing from the template.
//
// The bot process only records the answer (Confirm); the API ticker does the posting, so the usual
// listing hooks (matching, subscriptions, channel) fire exactly as for a listing made in the app.
//
// Uzbek texts use the 2026 Latin alphabet (ö, ğ, ş, ç; tutuq belgisi ʼ).
package recurring

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/listing"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/matching"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/notification"
)

const (
	MaxPerUser = 3
	// AskHour: from this hour (Tashkent) the bot asks about tomorrow's trips.
	AskHour   = 19
	tickEvery = time.Minute
	// CallbackPrefix: rt:<id>:y|n
	CallbackPrefix = "rt:"
)

var (
	ErrNotFound    = errors.New("recurring: not found")
	ErrTooMany     = fmt.Errorf("recurring: at most %d regular trips", MaxPerUser)
	ErrBadTime     = errors.New("recurring: time must be HH:MM")
	ErrBadWeekdays = errors.New("recurring: choose at least one weekday")
	timePattern    = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	tashkent       = time.FixedZone("Asia/Tashkent", 5*60*60)
)

// Button is an inline button: callback (Data) or Mini App link (URL).
type Button struct {
	Text string
	Data string
	URL  string
}

// Messenger sends a bot message with inline buttons.
type Messenger interface {
	SendButtons(ctx context.Context, chatID int64, text string, rows [][]Button) error
}

// Reply is what the bot shows after a callback (edits the question message).
type Reply struct {
	Text  string
	Toast string
	Rows  [][]Button
}

// Creator posts listings (listing.Service).
type Creator interface {
	Create(ctx context.Context, owner entity.Profile, input listing.CreateInput) (entity.Listing, error)
	Check(owner entity.Profile, input listing.CreateInput) error
}

type Service struct {
	trips     repo.RecurringTripRepository
	profiles  repo.ProfileRepository
	listings  Creator // nil in the bot process
	messenger Messenger
	notifier  notification.Notifier
	webAppURL string
	logger    zerolog.Logger
	now       func() time.Time
	newID     func() uuid.UUID
	wg        sync.WaitGroup
}

func NewService(trips repo.RecurringTripRepository, profiles repo.ProfileRepository, listings Creator, messenger Messenger, webAppURL string, logger zerolog.Logger) *Service {
	return &Service{trips: trips, profiles: profiles, listings: listings, messenger: messenger,
		webAppURL: strings.TrimRight(webAppURL, "/"), logger: logger, now: time.Now, newID: uuid.New}
}

func (s *Service) WithNotifier(n notification.Notifier) *Service {
	s.notifier = n
	return s
}

// Input is the template: the listing fields plus time of day and weekdays.
type Input struct {
	Listing    listing.CreateInput // DepartsAt is ignored
	DepartTime string              // "HH:MM"
	Weekdays   int                 // Monday = 1 ... Sunday = 64
}

func (s *Service) Create(ctx context.Context, owner entity.Profile, in Input) (entity.RecurringTrip, error) {
	if !timePattern.MatchString(in.DepartTime) {
		return entity.RecurringTrip{}, ErrBadTime
	}
	if in.Weekdays <= 0 || in.Weekdays > entity.AllWeekdays {
		return entity.RecurringTrip{}, ErrBadWeekdays
	}
	// listing qoidalari bilan tekshiramiz: keyingi yurish vaqtini qo'yib
	l := in.Listing
	l.DepartsAt = s.nextRun(in.DepartTime, in.Weekdays)
	if s.listings != nil {
		if err := s.listings.Check(owner, l); err != nil {
			return entity.RecurringTrip{}, err
		}
	}
	n, err := s.trips.CountByOwner(ctx, owner.ID)
	if err != nil {
		return entity.RecurringTrip{}, err
	}
	if n >= MaxPerUser {
		return entity.RecurringTrip{}, ErrTooMany
	}
	return s.trips.Create(ctx, entity.RecurringTrip{
		ID: s.newID(), OwnerID: owner.ID, Kind: l.Kind,
		FromRegion: l.FromRegion, FromDistrict: l.FromDistrict, FromPlace: strings.TrimSpace(l.FromPlace),
		ToRegion: l.ToRegion, ToDistrict: l.ToDistrict, ToPlace: strings.TrimSpace(l.ToPlace),
		DepartTime: in.DepartTime, Weekdays: in.Weekdays, Seats: l.Seats, Price: l.Price, Comment: strings.TrimSpace(l.Comment),
		Amenities: l.Amenities, Parcel: l.Parcel, CarBrands: l.CarBrands,
		PickupLat: l.PickupLat, PickupLng: l.PickupLng, PickupAddress: strings.TrimSpace(l.PickupAddress),
	})
}

// nextRun is the next moment (within a week) this template runs; used only for validation.
func (s *Service) nextRun(hhmm string, weekdays int) time.Time {
	now := s.now().In(tashkent)
	for i := 0; i <= 7; i++ {
		d := now.AddDate(0, 0, i)
		if weekdays&entity.WeekdayBit(d.Weekday()) == 0 {
			continue
		}
		at := at(d, hhmm)
		if at.After(now) {
			return at
		}
	}
	return now.Add(24 * time.Hour)
}

func at(day time.Time, hhmm string) time.Time {
	var h, m int
	_, _ = fmt.Sscanf(hhmm, "%d:%d", &h, &m)
	y, mo, d := day.In(tashkent).Date()
	return time.Date(y, mo, d, h, m, 0, 0, tashkent)
}

func (s *Service) List(ctx context.Context, owner entity.Profile) ([]entity.RecurringTrip, error) {
	return s.trips.ListByOwner(ctx, owner.ID)
}

func (s *Service) SetActive(ctx context.Context, owner entity.Profile, id uuid.UUID, active bool) (entity.RecurringTrip, error) {
	t, err := s.trips.SetActive(ctx, id, owner.ID, active)
	if errors.Is(err, repo.ErrNotFound) {
		return entity.RecurringTrip{}, ErrNotFound
	}
	return t, err
}

func (s *Service) Delete(ctx context.Context, owner entity.Profile, id uuid.UUID) error {
	ok, err := s.trips.Delete(ctx, id, owner.ID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}

// Start runs the ask/post loop until ctx is done (API process).
func (s *Service) Start(ctx context.Context) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		t := time.NewTicker(tickEvery)
		defer t.Stop()
		for {
			s.Tick(ctx)
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
}

func (s *Service) Wait() { s.wg.Wait() }

// Tick: post confirmed trips, then (in the evening) ask about tomorrow.
func (s *Service) Tick(ctx context.Context) {
	if n := s.PostConfirmed(ctx); n > 0 {
		s.logger.Info().Int("posted", n).Msg("recurring: listings posted")
	}
	if n := s.AskTomorrow(ctx); n > 0 {
		s.logger.Info().Int("asked", n).Msg("recurring: owners asked")
	}
}

// AskTomorrow sends "Ertaga yurasizmi?" for tomorrow's runs (from AskHour on).
func (s *Service) AskTomorrow(ctx context.Context) int {
	if s.messenger == nil {
		return 0
	}
	now := s.now().In(tashkent)
	if now.Hour() < AskHour {
		return 0
	}
	tomorrow := now.AddDate(0, 0, 1)
	asks, err := s.trips.ToAsk(ctx, tomorrow, entity.WeekdayBit(tomorrow.Weekday()))
	if err != nil {
		s.logger.Warn().Err(err).Msg("recurring: to ask")
		return 0
	}
	sent := 0
	for _, a := range asks {
		// avval belgilaymiz: xabar ketmasa ham qayta-qayta so'ramaymiz
		if ok, err := s.trips.MarkAsked(ctx, a.ID, tomorrow); err != nil || !ok {
			if err != nil {
				s.logger.Warn().Err(err).Msg("recurring: mark asked")
			}
			continue
		}
		t, err := s.trips.Get(ctx, a.ID)
		if err != nil {
			continue
		}
		ru := strings.HasPrefix(a.LanguageCode, "ru")
		text := pick(ru, "🔁 Регулярная поездка\n", "🔁 Doimiy reys\n") + describe(t, at(tomorrow, t.DepartTime), now, a.LanguageCode) +
			pick(ru, "\n\nЕдете? Нажмёте «Да» — объявление опубликуется само.", "\n\nYurasizmi? «Ha» desangiz eʼlon özi joylanadi.")
		rows := [][]Button{{
			{Text: pick(ru, "✅ Да, публиковать", "✅ Ha, joylaş"), Data: fmt.Sprintf("%s%s:y", CallbackPrefix, t.ID)},
			{Text: pick(ru, "❌ Нет", "❌ Yöq"), Data: fmt.Sprintf("%s%s:n", CallbackPrefix, t.ID)},
		}}
		if err := s.messenger.SendButtons(ctx, a.TelegramID, text, rows); err != nil {
			s.logger.Warn().Err(err).Int64("chat_id", a.TelegramID).Msg("recurring: ask")
			continue
		}
		sent++
	}
	return sent
}

// HandleCallback is called by the bot process for rt:<id>:y|n.
func (s *Service) HandleCallback(ctx context.Context, telegramID int64, data string) (Reply, error) {
	parts := strings.Split(strings.TrimPrefix(data, CallbackPrefix), ":")
	if len(parts) != 2 {
		return Reply{}, fmt.Errorf("recurring: bad callback %q", data)
	}
	id, err := uuid.Parse(parts[0])
	if err != nil {
		return Reply{}, ErrNotFound
	}
	p, err := s.profiles.GetByTelegramID(ctx, telegramID)
	if err != nil {
		return Reply{}, ErrNotFound
	}
	ru := strings.HasPrefix(p.LanguageCode, "ru")
	t, err := s.trips.Get(ctx, id)
	if err != nil || t.OwnerID != p.ID {
		return Reply{Text: pick(ru, "Поездка не найдена.", "Reys topilmadi."), Toast: "⚠️"}, nil
	}
	if t.AskedFor == nil {
		return Reply{Toast: "⚠️"}, nil
	}
	day := *t.AskedFor
	departs := at(time.Date(day.Year(), day.Month(), day.Day(), 12, 0, 0, 0, tashkent), t.DepartTime)
	when := describe(t, departs, s.now(), p.LanguageCode)
	switch parts[1] {
	case "n":
		return Reply{Text: pick(ru, "Хорошо, на эту дату объявление не публикуем.\n", "Yaxşi, bu kunga eʼlon joylanmaydi.\n") + when, Toast: "👌", Rows: s.appRow(ru)}, nil
	case "y":
		if !departs.After(s.now()) {
			return Reply{Text: pick(ru, "Время отправления уже прошло.\n", "Jönaş vaqti ötib ketdi.\n") + when, Toast: "⏰"}, nil
		}
		ok, err := s.trips.Confirm(ctx, t.ID, p.ID, day)
		if err != nil {
			return Reply{}, err
		}
		if !ok && (t.ConfirmedFor == nil || !sameDay(*t.ConfirmedFor, day)) {
			return Reply{Text: pick(ru, "Поездка выключена или уже не актуальна.", "Reys öçirilgan yoki eskirgan."), Toast: "⚠️", Rows: s.appRow(ru)}, nil
		}
		return Reply{Text: pick(ru, "✅ Принято! Объявление опубликуется в течение минуты.\n", "✅ Qabul qilindi! Eʼlon bir daqiqa içida joylanadi.\n") + when, Toast: "✅"}, nil
	}
	return Reply{}, fmt.Errorf("recurring: bad answer %q", parts[1])
}

// PostConfirmed creates listings for confirmed days (API process).
func (s *Service) PostConfirmed(ctx context.Context) int {
	if s.listings == nil {
		return 0
	}
	due, err := s.trips.ToPost(ctx)
	if err != nil {
		s.logger.Warn().Err(err).Msg("recurring: to post")
		return 0
	}
	posted := 0
	for _, t := range due {
		day := *t.ConfirmedFor
		// avval belgilaymiz: xato bo'lsa ham qayta urinib, ikki marta joylamaymiz
		if ok, err := s.trips.MarkPosted(ctx, t.ID, day); err != nil || !ok {
			if err != nil {
				s.logger.Warn().Err(err).Msg("recurring: mark posted")
			}
			continue
		}
		owner, err := s.profiles.GetByID(ctx, t.OwnerID)
		if err != nil {
			continue
		}
		ru := strings.HasPrefix(owner.LanguageCode, "ru")
		departs := at(time.Date(day.Year(), day.Month(), day.Day(), 12, 0, 0, 0, tashkent), t.DepartTime)
		l, err := s.listings.Create(ctx, owner, listing.CreateInput{
			Kind: t.Kind, FromRegion: t.FromRegion, FromDistrict: t.FromDistrict, FromPlace: t.FromPlace,
			ToRegion: t.ToRegion, ToDistrict: t.ToDistrict, ToPlace: t.ToPlace, DepartsAt: departs,
			Seats: t.Seats, Price: t.Price, Comment: t.Comment, Amenities: t.Amenities,
			Parcel: t.Parcel, CarBrands: t.CarBrands, PickupLat: t.PickupLat, PickupLng: t.PickupLng, PickupAddress: t.PickupAddress,
		})
		if err != nil {
			s.logger.Warn().Err(err).Str("trip", t.ID.String()).Msg("recurring: create listing")
			s.tell(ctx, owner, pick(ru, "⚠️ Не удалось опубликовать регулярную поездку\n", "⚠️ Doimiy reysni joylab bölmadi\n")+describe(t, departs, s.now(), owner.LanguageCode)+"\n"+reason(err, ru), s.webAppURL+"/my")
			continue
		}
		posted++
		s.tell(ctx, owner, pick(ru, "✅ Объявление опубликовано\n", "✅ Eʼlon joylandi\n")+describe(t, departs, s.now(), owner.LanguageCode), fmt.Sprintf("%s/listings/%s", s.webAppURL, l.ID))
	}
	return posted
}

func (s *Service) tell(ctx context.Context, owner entity.Profile, text, url string) {
	if s.notifier != nil {
		s.notifier.Push(ctx, owner.ID, entity.NotifyRecurring, text, strings.TrimPrefix(url, s.webAppURL))
	}
	if s.messenger == nil || owner.TelegramID == 0 {
		return
	}
	ru := strings.HasPrefix(owner.LanguageCode, "ru")
	rows := [][]Button{{{Text: pick(ru, "Открыть", "Oçiş"), URL: url}}}
	if err := s.messenger.SendButtons(ctx, owner.TelegramID, text, rows); err != nil {
		s.logger.Warn().Err(err).Msg("recurring: notify owner")
	}
}

func reason(err error, ru bool) string {
	switch {
	case errors.Is(err, listing.ErrTooManyListings):
		return pick(ru, "У вас уже много активных объявлений — закройте лишние.", "Faol eʼlonlaringiz köp — keraksizlarini yoping.")
	case errors.Is(err, listing.ErrDriverOnly), errors.Is(err, listing.ErrPassengerOnly):
		return pick(ru, "Ваша роль изменилась — поездка не подходит текущему режиму.", "Rolingiz özgargan — reys joriy rejimga mos emas.")
	case errors.Is(err, listing.ErrBlocked):
		return pick(ru, "Аккаунт заблокирован.", "Akkaunt bloklangan.")
	}
	return pick(ru, "Попробуйте опубликовать вручную.", "Eʼlonni qölda joylab köring.")
}

func (s *Service) appRow(ru bool) [][]Button {
	if s.webAppURL == "" {
		return nil
	}
	return [][]Button{{{Text: pick(ru, "🔁 Мои регулярные поездки", "🔁 Doimiy reyslarim"), URL: s.webAppURL + "/my"}}}
}

// describe: "Ertaga (14.11) 07:00 — Toşkent şahri → Samarqand"
func describe(t entity.RecurringTrip, departs, now time.Time, lang string) string {
	return fmt.Sprintf("%s — %s → %s", matching.When(departs, now, lang), matching.RegionName(t.FromRegion, lang), matching.RegionName(t.ToRegion, lang))
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func pick(ru bool, ruText, uzText string) string {
	if ru {
		return ruText
	}
	return uzText
}
