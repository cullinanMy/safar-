// Package trip closes the loop after a departure: asks the owner through the bot whether the
// trip happened ("Bo'ldimi?"), closes the listing accordingly, lets people rate each other,
// and expires listings nobody answered about. Contacts (who tapped "call" on whose listing)
// make the "who did you ride with?" question answerable.
package trip

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/matching"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/notification"
)

const (
	// AskAfter: how long after departure the owner is asked.
	AskAfter = 90 * time.Minute
	// AskWindow: listings older than this are not asked any more (just expired). Kept short: a
	// "did the trip happen?" a day later only confuses (e.g. the owner switched role and came back).
	AskWindow = 6 * time.Hour
	// ExpireAfter: unanswered listings close by themselves.
	ExpireAfter = 36 * time.Hour
	// CounterpartWindow around the departure for "who did you ride with?".
	CounterpartWindow = 2 * 24 * time.Hour
	MaxCommentLen     = 500
	tickEvery         = 5 * time.Minute
)

var (
	ErrNotFound     = errors.New("trip: listing not found")
	ErrForbidden    = errors.New("trip: not your listing")
	ErrInvalidStars = errors.New("trip: stars must be 1..5")
	ErrSelfRating   = errors.New("trip: cannot rate yourself")
	ErrUnrelated    = errors.New("trip: rating must be about a listing you or they posted")
	ErrBadTags      = errors.New("trip: tags do not fit the stars or the person's role")
	ErrCommentLong  = fmt.Errorf("trip: comment must be at most %d characters", MaxCommentLen)
)

// Button is one inline button: either a callback (Data) or a Mini App link (URL).
type Button struct {
	Text string
	Data string
	URL  string
}

// Messenger sends bot messages with inline keyboards (callback and web_app buttons).
type Messenger interface {
	SendButtons(ctx context.Context, chatID int64, text string, rows [][]Button) error
}

type Service struct {
	trips     repo.TripRepository
	listings  repo.ListingRepository
	profiles  repo.ProfileRepository
	messenger Messenger
	webAppURL string
	onClosed  func(entity.Listing)
	logger    zerolog.Logger
	notifier  notification.Notifier
	onTick    []func(context.Context)
	now       func() time.Time
	newID     func() uuid.UUID
	wg        sync.WaitGroup
}

func NewService(trips repo.TripRepository, listings repo.ListingRepository, profiles repo.ProfileRepository, messenger Messenger, webAppURL string, logger zerolog.Logger) *Service {
	return &Service{trips: trips, listings: listings, profiles: profiles, messenger: messenger, webAppURL: strings.TrimRight(webAppURL, "/"),
		logger: logger, now: time.Now, newID: uuid.New}
}

func (s *Service) WithNotifier(n notification.Notifier) *Service {
	s.notifier = n
	return s
}

// OnClosed is called for listings closed here (channel post gets marked).
func (s *Service) OnClosed(fn func(entity.Listing)) { s.onClosed = fn }

// Start runs follow-ups and expiry every few minutes until ctx ends.
func (s *Service) Start(ctx context.Context) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.Tick(ctx)
		t := time.NewTicker(tickEvery)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				s.Tick(ctx)
			}
		}
	}()
}

func (s *Service) Wait() { s.wg.Wait() }

// OnTick registers extra housekeeping that runs with each round (e.g. bell cleanup).
func (s *Service) OnTick(fn func(context.Context)) { s.onTick = append(s.onTick, fn) }

// Tick does one round: ask owners of departed listings, expire the old ones.
func (s *Service) Tick(ctx context.Context) {
	for _, fn := range s.onTick {
		fn(ctx)
	}
	if n, err := s.AskDue(ctx); err != nil {
		s.logger.Warn().Err(err).Msg("trip: follow-ups")
	} else if n > 0 {
		s.logger.Info().Int("asked", n).Msg("trip: follow-ups sent")
	}
	if n, err := s.ExpireOld(ctx); err != nil {
		s.logger.Warn().Err(err).Msg("trip: expire")
	} else if n > 0 {
		s.logger.Info().Int("expired", n).Msg("trip: listings expired")
	}
}

// AskDue messages owners whose departure passed: "did the trip happen?" with answer buttons.
func (s *Service) AskDue(ctx context.Context) (int, error) {
	if s.messenger == nil {
		return 0, nil
	}
	now := s.now()
	due, err := s.trips.FollowupDue(ctx, now.Add(-AskAfter), now.Add(-AskWindow))
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, d := range due {
		route := matching.RegionName(d.FromRegion, d.OwnerLanguage) + " → " + matching.RegionName(d.ToRegion, d.OwnerLanguage)
		if l, err := s.listings.GetByID(ctx, d.ID); err == nil {
			route = matching.Route(l, d.OwnerLanguage) // with districts: "Navoiy, Karmana → Navoiy, Zarafşon"
		}
		text, rows := followupMessage(d, route, now)
		if s.notifier != nil {
			s.notifier.Push(ctx, d.OwnerID, entity.NotifyFollowup, text, "/listings/"+d.ID.String())
		}
		if err := s.messenger.SendButtons(ctx, d.OwnerTelegram, text, rows); err != nil {
			s.logger.Debug().Err(err).Int64("chat", d.OwnerTelegram).Msg("trip: follow-up not delivered")
		} else {
			sent++
		}
		// delivered or not (user blocked the bot), don't ask again
		if err := s.trips.MarkFollowupSent(ctx, d.ID); err != nil {
			return sent, err
		}
	}
	return sent, nil
}

// ExpireOld closes listings whose departure is long past.
func (s *Service) ExpireOld(ctx context.Context) (int, error) {
	expired, err := s.trips.Expire(ctx, s.now().Add(-ExpireAfter))
	if err != nil {
		return 0, err
	}
	for _, l := range expired {
		if s.onClosed != nil {
			s.onClosed(l)
		}
	}
	return len(expired), nil
}

// RecordView: the viewer opened someone else's listing (admin panel: «Körganlar»). The owner is skipped;
// admins are skipped by the HTTP handler.
func (s *Service) RecordView(ctx context.Context, viewer entity.Profile, listingID uuid.UUID) error {
	l, err := s.listings.GetByID(ctx, listingID)
	if errors.Is(err, repo.ErrNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if l.OwnerID == viewer.ID {
		return nil
	}
	return s.trips.RecordView(ctx, listingID, viewer.ID)
}

// Audience: who opened the owner's own listing and who tapped call/write. Only the owner may see it.
func (s *Service) Audience(ctx context.Context, owner entity.Profile, listingID uuid.UUID) (entity.ListingAudience, error) {
	l, err := s.listings.GetByID(ctx, listingID)
	if errors.Is(err, repo.ErrNotFound) {
		return entity.ListingAudience{}, ErrNotFound
	}
	if err != nil {
		return entity.ListingAudience{}, err
	}
	if l.OwnerID != owner.ID {
		return entity.ListingAudience{}, ErrForbidden
	}
	return s.trips.Audience(ctx, listingID)
}

// RecordShare: "Ulashish" tugmasi bosildi — faqat statistika uchun.
func (s *Service) RecordShare(ctx context.Context, p entity.Profile, listingID uuid.UUID) error {
	if _, err := s.listings.GetByID(ctx, listingID); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	return s.trips.RecordShare(ctx, listingID, p.ID)
}

// RecordContact notes that viewer tapped call/write on a listing (not their own).
func (s *Service) RecordContact(ctx context.Context, viewer entity.Profile, listingID uuid.UUID) error {
	l, err := s.listings.GetByID(ctx, listingID)
	if errors.Is(err, repo.ErrNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if l.OwnerID == viewer.ID {
		return nil
	}
	first, err := s.trips.RecordContact(ctx, listingID, viewer.ID)
	if err != nil {
		return err
	}
	if first && s.notifier != nil {
		s.notifier.Push(ctx, l.OwnerID, entity.NotifyContact, contactText(l, viewer), "/listings/"+l.ID.String())
	}
	return nil
}

// contactText: "Malika sizning eʼloningiz böyiça boğlandi" — in the owner's language.
func contactText(l entity.Listing, viewer entity.Profile) string {
	who := viewer.FirstName
	if who == "" {
		who = "Kimdir"
	}
	route := matching.Route(l, l.Owner.LanguageCode)
	if strings.HasPrefix(l.Owner.LanguageCode, "ru") {
		return fmt.Sprintf("📞 %s посмотрел(а) ваш номер\n%s", who, route)
	}
	return fmt.Sprintf("📞 %s telefon raqamingizni oldi\n%s", who, route)
}

// Counterparts: people the owner of this listing was in touch with around the trip.
func (s *Service) Counterparts(ctx context.Context, owner entity.Profile, listingID uuid.UUID) ([]entity.Counterpart, error) {
	l, err := s.listings.GetByID(ctx, listingID)
	if errors.Is(err, repo.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if l.OwnerID != owner.ID {
		return nil, ErrForbidden
	}
	return s.trips.Counterparts(ctx, listingID, owner.ID, l.DepartsAt.Add(-CounterpartWindow), l.DepartsAt.Add(CounterpartWindow))
}

type RateInput struct {
	ToProfileID uuid.UUID
	ListingID   uuid.UUID // the trip this rating is about (yours or theirs)
	Stars       int
	Comment     string
	// Tags: ready-made praise (4–5 stars) or complaints (1–3), see entity.RatingTagsFor.
	Tags []string
}

// Rate stores (or updates) a rating of another user for one trip.
func (s *Service) Rate(ctx context.Context, from entity.Profile, in RateInput) (entity.Rating, error) {
	in.Comment = strings.TrimSpace(in.Comment)
	switch {
	case in.Stars < 1 || in.Stars > 5:
		return entity.Rating{}, ErrInvalidStars
	case in.ToProfileID == from.ID:
		return entity.Rating{}, ErrSelfRating
	case len([]rune(in.Comment)) > MaxCommentLen:
		return entity.Rating{}, ErrCommentLong
	}
	l, err := s.listings.GetByID(ctx, in.ListingID)
	if errors.Is(err, repo.ErrNotFound) {
		return entity.Rating{}, ErrNotFound
	}
	if err != nil {
		return entity.Rating{}, err
	}
	if l.OwnerID != from.ID && l.OwnerID != in.ToProfileID {
		return entity.Rating{}, ErrUnrelated
	}
	// Faqat haqiqatan bog'langanlar baholaydi: e'lon egasi va u bilan bog'langan odam
	// (e'longa "Qo'ng'iroq" bosgan yoki egasi uning e'loniga bog'langan).
	other := in.ToProfileID
	if l.OwnerID != from.ID {
		other = from.ID
	}
	cps, err := s.trips.Counterparts(ctx, l.ID, l.OwnerID, l.DepartsAt.Add(-CounterpartWindow), l.DepartsAt.Add(CounterpartWindow))
	if err != nil {
		return entity.Rating{}, err
	}
	related := false
	for _, c := range cps {
		if c.ProfileID == other {
			related = true
			break
		}
	}
	if !related {
		return entity.Rating{}, ErrUnrelated
	}
	target, err := s.profiles.GetByID(ctx, in.ToProfileID)
	if err != nil {
		return entity.Rating{}, ErrNotFound
	}
	// baholanayotgan odam shu safarda qaysi rolda: e'lon egasi — e'lon turiga qarab, qolgani — teskarisi
	role := entity.RolePassenger
	if (l.Kind == entity.ListingOffer) == (l.OwnerID == in.ToProfileID) {
		role = entity.RoleDriver
	}
	tags, ok := entity.ValidRatingTags(role, in.Stars, in.Tags)
	if !ok {
		return entity.Rating{}, ErrBadTags
	}
	lid := in.ListingID
	r, err := s.trips.Rate(ctx, entity.Rating{ID: s.newID(), FromProfileID: from.ID, ToProfileID: target.ID, ListingID: &lid, Stars: in.Stars, Comment: in.Comment, Tags: tags})
	if err == nil && s.notifier != nil {
		if to, perr := s.profiles.GetByID(ctx, in.ToProfileID); perr == nil {
			s.notifier.Push(ctx, to.ID, entity.NotifyRating, ratingText(from, in.Stars, in.Comment, to.LanguageCode), "/profile")
		}
	}
	return r, err
}

func ratingText(from entity.Profile, stars int, comment, lang string) string {
	text := fmt.Sprintf("⭐ %s sizga %d yulduz qöydi", from.FirstName, stars)
	if strings.HasPrefix(lang, "ru") {
		text = fmt.Sprintf("⭐ %s поставил(а) вам %d ★", from.FirstName, stars)
	}
	if comment != "" {
		text += "\n«" + comment + "»"
	}
	return text
}

// ProfileRating returns the average and count for a user.
func (s *Service) ProfileRating(ctx context.Context, id uuid.UUID) (float64, int64, error) {
	return s.trips.ProfileRating(ctx, id)
}

// ---- bot callbacks -------------------------------------------------------------------------

// Reply is what the bot shows after a button press: new text and keyboard for the same message.
type Reply struct {
	Text  string
	Rows  [][]Button
	Toast string // short answerCallbackQuery text
}

// HandleCallback processes "fu:", "rt:" and "st:" button data from the follow-up message.
func (s *Service) HandleCallback(ctx context.Context, telegramID int64, data string) (Reply, error) {
	parts := strings.Split(data, ":")
	if len(parts) < 3 {
		return Reply{}, fmt.Errorf("trip: bad callback %q", data)
	}
	p, err := s.profiles.GetByTelegramID(ctx, telegramID)
	if err != nil {
		return Reply{}, ErrNotFound
	}
	lid, err := uuid.Parse(parts[1])
	if err != nil {
		return Reply{}, ErrNotFound
	}
	ru := strings.HasPrefix(p.LanguageCode, "ru")
	switch parts[0] {
	case "fu": // fu:<listing>:<reason>
		if parts[2] == "skip" {
			return Reply{Text: pick(ru, "Хорошо! Спасибо, что пользуетесь Safar.", "Yaxşi! Safar'dan foydalanganingiz uçun rahmat."), Rows: s.appRow(ru)}, nil
		}
		reason := entity.CloseReason(parts[2])
		if !reason.ValidForOwner() {
			return Reply{}, fmt.Errorf("trip: bad reason %q", parts[2])
		}
		closed, err := s.listings.CloseAs(ctx, lid, p.ID, reason)
		if err != nil {
			return Reply{}, err
		}
		if closed && s.onClosed != nil {
			s.onClosed(entity.Listing{ID: lid, Status: entity.ListingClosed, CloseReason: reason})
		}
		if reason != entity.CloseFoundSafar {
			return Reply{Text: pick(ru, "Спасибо! Объявление снято.", "Rahmat! Eʼlon öçirildi."), Rows: s.appRow(ru), Toast: pick(ru, "Готово", "Tayyor")}, nil
		}
		people, err := s.Counterparts(ctx, p, lid)
		if err != nil || len(people) == 0 {
			return Reply{Text: pick(ru, "🎉 Отлично! Объявление снято. Спасибо, что пользуетесь Safar.", "🎉 Ajoyib! Eʼlon öçirildi. Safar'dan foydalanganingiz uçun rahmat."), Rows: s.appRow(ru), Toast: pick(ru, "Готово", "Tayyor")}, nil
		}
		rows := make([][]Button, 0, len(people)+1)
		for i, c := range people {
			if i == 5 {
				break
			}
			label := c.FirstName
			if car := matching.CarText(c.CarBrand, c.CarModel); car != "" {
				label += " · " + car
			}
			rows = append(rows, []Button{{Text: "⭐ " + label, Data: "rt:" + lid.String() + ":" + c.ProfileID.String()}})
		}
		rows = append(rows, []Button{{Text: pick(ru, "Пропустить", "Ötkazib yuboriş"), Data: "fu:" + lid.String() + ":skip"}})
		return Reply{Text: pick(ru, "🎉 Объявление снято. С кем вы ездили? Оцените человека — это поможет другим.", "🎉 Eʼlon öçirildi. Kim bilan ketdingiz? Uni baholang — boşqalarga yordam böladi."), Rows: rows, Toast: pick(ru, "Готово", "Tayyor")}, nil
	case "rt": // rt:<listing>:<profile>
		return Reply{Text: pick(ru, "Как всё прошло? Поставьте оценку:", "Qanday ötdi? Baho qöying:"), Rows: starsRow(lid, parts[2])}, nil
	case "st": // st:<listing>:<profile>:<stars>
		if len(parts) < 4 {
			return Reply{}, fmt.Errorf("trip: bad callback %q", data)
		}
		to, err := uuid.Parse(parts[2])
		if err != nil {
			return Reply{}, ErrNotFound
		}
		stars, _ := strconv.Atoi(parts[3])
		if _, err := s.Rate(ctx, p, RateInput{ToProfileID: to, ListingID: lid, Stars: stars}); err != nil {
			return Reply{}, err
		}
		return Reply{Text: pick(ru, fmt.Sprintf("Спасибо! Оценка %s сохранена.", strings.Repeat("⭐", stars)), fmt.Sprintf("Rahmat! %s baho saqlandi.", strings.Repeat("⭐", stars))), Rows: s.appRow(ru), Toast: pick(ru, "Сохранено", "Saqlandi")}, nil
	}
	return Reply{}, fmt.Errorf("trip: unknown callback %q", data)
}

func (s *Service) appRow(ru bool) [][]Button {
	if s.webAppURL == "" {
		return nil
	}
	return [][]Button{{{Text: pick(ru, "Открыть Safar", "Safarni oçiş"), URL: s.webAppURL}}}
}

func starsRow(lid uuid.UUID, pid string) [][]Button {
	row := make([]Button, 0, 5)
	for n := 1; n <= 5; n++ {
		row = append(row, Button{Text: strings.Repeat("⭐", n), Data: fmt.Sprintf("st:%s:%s:%d", lid, pid, n)})
	}
	return [][]Button{row[:3], row[3:]}
}

func followupMessage(d entity.FollowupDue, route string, now time.Time) (string, [][]Button) {
	ru := strings.HasPrefix(d.OwnerLanguage, "ru")
	text := fmt.Sprintf(pick(ru, "🚕 Поездка %s (%s) состоялась?\nСнимем объявление, чтобы вам больше не звонили.", "🚕 %s (%s) safari böldimi?\nEʼlonni öçiramiz — sizga boşqa qönğiroq qilişmaydi."), route, matching.When(d.DepartsAt, now, d.OwnerLanguage))
	id := d.ID.String()
	found := pick(ru, "✅ Да, нашёл через Safar", "✅ Ha, Safar orqali topdim")
	if d.Kind == entity.ListingOffer {
		found = pick(ru, "✅ Да, нашёл пассажиров через Safar", "✅ Ha, yölovçilarni Safar orqali topdim")
	}
	return text, [][]Button{
		{{Text: found, Data: "fu:" + id + ":found_safar"}},
		{{Text: pick(ru, "👍 Нашёл в другом месте", "👍 Boşqa joydan topdim"), Data: "fu:" + id + ":found_other"}},
		{{Text: pick(ru, "❌ Поездки не было", "❌ Safar bölmadi"), Data: "fu:" + id + ":cancelled"}},
	}
}

func pick(ru bool, ruText, uzText string) string {
	if ru {
		return ruText
	}
	return uzText
}

// PublicProfile: the page people see when they tap a driver/passenger (no phone, no Telegram id).
func (s *Service) PublicProfile(ctx context.Context, id uuid.UUID) (entity.PublicProfile, error) {
	pp, err := s.trips.PublicProfile(ctx, id)
	if errors.Is(err, repo.ErrNotFound) || (err == nil && pp.Profile.Blocked()) {
		return entity.PublicProfile{}, ErrNotFound
	}
	if err != nil {
		return entity.PublicProfile{}, err
	}
	pp.Tags, err = s.trips.RatingTags(ctx, id)
	return pp, err
}
