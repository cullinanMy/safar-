// Package availability: "Hozir bo'shman" — a driver without a route tells where he waits and until when.
// Passengers searching from that region see him (with phone) under the listings; new requests from the
// region are sent to him by the bot. Nothing here is a listing: it never shows up in route search.
//
// Uzbek texts use the 2026 Latin alphabet (ö, ğ, ş, ç; tutuq belgisi ʼ).
package availability

import (
	"context"
	"errors"
	"fmt"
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
	MaxHours    = 24
	MaxSeats    = 8
	sendTimeout = 30 * time.Second
)

var (
	ErrNotDriver = errors.New("availability: only drivers")
	ErrBlocked   = errors.New("availability: user is blocked")
	ErrNoPhone   = errors.New("availability: phone is required")
	ErrBadRegion = errors.New("availability: unknown region or district")
	ErrBadHours  = fmt.Errorf("availability: hours must be 1..%d", MaxHours)
	ErrBadSeats  = fmt.Errorf("availability: seats must be 1..%d", MaxSeats)

	ErrBadOutcome   = errors.New("availability: unknown outcome")
	ErrUnrelated    = errors.New("availability: these two were not connected")
	ErrSelfRating   = errors.New("availability: cannot rate yourself")
	ErrAlreadyRated = errors.New("availability: already rated today")
	ErrBadRating    = errors.New("availability: bad stars, tags or comment")
	ErrNotFound     = errors.New("availability: profile not found")
)

// Outcome: what the driver says when tapping "Band bo'ldim".
type Outcome string

const (
	OutcomeFoundSafar Outcome = "found_safar" // Safar orqali yo'lovchi topdim
	OutcomeFoundOther Outcome = "found_other" // boshqa joydan topdim
	OutcomeBusy       Outcome = "busy"        // shunchaki band bo'ldim / vaqtim tugadi

	// ContactWindow: who called a free driver within this window counts as "connected" (rating, "kim bilan ketdingiz?").
	ContactWindow = 24 * time.Hour
	maxComment    = 500
)

// Rater stores a rating (the trips repository).
type Rater interface {
	Rate(ctx context.Context, r entity.Rating) (entity.Rating, error)
}

// ProfileGetter loads the rated person.
type ProfileGetter interface {
	GetByID(ctx context.Context, id uuid.UUID) (entity.Profile, error)
}

// Messenger sends a bot message with a Mini App button.
type Messenger interface {
	SendWebAppMessage(ctx context.Context, chatID int64, text, buttonText, buttonURL string) error
}

type Service struct {
	avail     repo.AvailabilityRepository
	messenger Messenger
	notifier  notification.Notifier
	webAppURL string
	logger    zerolog.Logger
	now       func() time.Time
	wg        sync.WaitGroup
	ratings   Rater
	profiles  ProfileGetter
	newID     func() uuid.UUID
}

func NewService(avail repo.AvailabilityRepository, messenger Messenger, webAppURL string, logger zerolog.Logger) *Service {
	return &Service{avail: avail, messenger: messenger, webAppURL: strings.TrimRight(webAppURL, "/"), logger: logger, now: time.Now, newID: uuid.New}
}

// WithRatings lets drivers and passengers rate each other after a "Hozir bo'shman" trip.
func (s *Service) WithRatings(r Rater, profiles ProfileGetter) *Service {
	s.ratings, s.profiles = r, profiles
	return s
}

func (s *Service) WithNotifier(n notification.Notifier) *Service {
	s.notifier = n
	return s
}

type SetInput struct {
	Region   string
	District string
	Seats    int
	Hours    int
}

// Set marks the driver as free in a region for `Hours` from now (replaces the previous mark).
func (s *Service) Set(ctx context.Context, p entity.Profile, in SetInput) (entity.Availability, error) {
	switch {
	case p.Role != entity.RoleDriver:
		return entity.Availability{}, ErrNotDriver
	case p.Blocked():
		return entity.Availability{}, ErrBlocked
	case p.Phone == "":
		return entity.Availability{}, ErrNoPhone
	case !entity.IsRegion(in.Region) || !entity.IsDistrictOf(in.Region, in.District):
		return entity.Availability{}, ErrBadRegion
	case in.Hours < 1 || in.Hours > MaxHours:
		return entity.Availability{}, ErrBadHours
	case in.Seats < 1 || in.Seats > MaxSeats:
		return entity.Availability{}, ErrBadSeats
	}
	a, err := s.avail.Set(ctx, entity.Availability{ProfileID: p.ID, Region: in.Region, District: in.District, Seats: in.Seats, Until: s.now().Add(time.Duration(in.Hours) * time.Hour)})
	if err != nil {
		return entity.Availability{}, err
	}
	if err := s.avail.Log(ctx, p.ID, in.Region, in.Hours); err != nil {
		s.logger.Warn().Err(err).Msg("availability: log")
	}
	return a, nil
}

// Mine returns the driver's current mark, or false when none / expired.
func (s *Service) Mine(ctx context.Context, p entity.Profile) (entity.Availability, bool, error) {
	a, err := s.avail.Get(ctx, p.ID)
	if errors.Is(err, repo.ErrNotFound) {
		return entity.Availability{}, false, nil
	}
	if err != nil {
		return entity.Availability{}, false, err
	}
	if !a.Until.After(s.now()) {
		return entity.Availability{}, false, nil
	}
	return a, true, nil
}

// Clear: "Band bo'ldim" (old clients, no answer).
func (s *Service) Clear(ctx context.Context, p entity.Profile) error {
	_, err := s.avail.Clear(ctx, p.ID)
	return err
}

// Close: "Band bo'ldim" with the driver's answer — the outcome is saved for statistics, then the mark is removed.
func (s *Service) Close(ctx context.Context, p entity.Profile, outcome Outcome) error {
	switch outcome {
	case OutcomeFoundSafar, OutcomeFoundOther, OutcomeBusy:
	default:
		return ErrBadOutcome
	}
	region := ""
	if a, err := s.avail.Get(ctx, p.ID); err == nil {
		region = a.Region
	}
	if err := s.avail.LogOutcome(ctx, p.ID, region, string(outcome)); err != nil {
		s.logger.Warn().Err(err).Msg("availability: log outcome")
	}
	_, err := s.avail.Clear(ctx, p.ID)
	return err
}

// RecordContact: a passenger tapped call on a free driver (from the "Bo'sh haydovchilar" list).
func (s *Service) RecordContact(ctx context.Context, viewer entity.Profile, driverID uuid.UUID) error {
	if viewer.ID == driverID {
		return nil
	}
	return s.avail.RecordContact(ctx, driverID, viewer.ID)
}

// Counterparts: passengers who called this free driver in the last day ("Kim bilan ketdingiz?").
func (s *Service) Counterparts(ctx context.Context, driver entity.Profile) ([]entity.Counterpart, error) {
	return s.avail.Counterparts(ctx, driver.ID, s.now().Add(-ContactWindow))
}

// RateInput: a rating for a "Hozir bo'shman" trip (there is no listing).
type RateInput struct {
	ToProfileID uuid.UUID
	Stars       int
	Comment     string
	Tags        []string
}

// Rate: driver and passenger connected through "Hozir bo'shman" rate each other (once a day per pair).
func (s *Service) Rate(ctx context.Context, from entity.Profile, in RateInput) (entity.Rating, error) {
	if s.ratings == nil || s.profiles == nil {
		return entity.Rating{}, ErrUnrelated
	}
	in.Comment = strings.TrimSpace(in.Comment)
	switch {
	case in.ToProfileID == from.ID:
		return entity.Rating{}, ErrSelfRating
	case in.Stars < 1 || in.Stars > 5 || len([]rune(in.Comment)) > maxComment:
		return entity.Rating{}, ErrBadRating
	}
	since := s.now().Add(-ContactWindow)
	related, err := s.avail.Related(ctx, from.ID, in.ToProfileID, since)
	if err != nil {
		return entity.Rating{}, err
	}
	if !related {
		return entity.Rating{}, ErrUnrelated
	}
	rated, err := s.avail.RatedSince(ctx, from.ID, in.ToProfileID, since)
	if err != nil {
		return entity.Rating{}, err
	}
	if rated {
		return entity.Rating{}, ErrAlreadyRated
	}
	target, err := s.profiles.GetByID(ctx, in.ToProfileID)
	if err != nil {
		return entity.Rating{}, ErrNotFound
	}
	role := entity.RolePassenger
	if target.Role == entity.RoleDriver {
		role = entity.RoleDriver
	}
	tags, ok := entity.ValidRatingTags(role, in.Stars, in.Tags)
	if !ok {
		return entity.Rating{}, ErrBadRating
	}
	r, err := s.ratings.Rate(ctx, entity.Rating{ID: s.newID(), FromProfileID: from.ID, ToProfileID: target.ID, Stars: in.Stars, Comment: in.Comment, Tags: tags})
	if err == nil && s.notifier != nil {
		text := fmt.Sprintf("⭐ %s sizga %d yulduz qöydi", from.FirstName, in.Stars)
		if strings.HasPrefix(target.LanguageCode, "ru") {
			text = fmt.Sprintf("⭐ %s поставил(а) вам %d ★", from.FirstName, in.Stars)
		}
		if in.Comment != "" {
			text += "\n«" + in.Comment + "»"
		}
		s.notifier.Push(ctx, target.ID, entity.NotifyRating, text, "/profile")
	}
	return r, err
}

// InRegion lists free drivers for a passenger (phone included — they call directly).
func (s *Service) InRegion(ctx context.Context, viewer entity.Profile, region string) ([]entity.AvailableDriver, error) {
	if !entity.IsRegion(region) {
		return []entity.AvailableDriver{}, nil
	}
	return s.avail.ListInRegion(ctx, region, s.now(), viewer.ID)
}

// ListingCreated implements listing.CreatedHook: a new passenger request → free drivers of that region.
func (s *Service) ListingCreated(l entity.Listing, owner entity.Profile) {
	if l.Kind != entity.ListingRequest || (s.messenger == nil && s.notifier == nil) {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
		defer cancel()
		if _, err := s.Notify(ctx, l, owner); err != nil {
			s.logger.Warn().Err(err).Msg("availability: notify")
		}
	}()
}

// Notify sends the request to every free driver in its origin region; returns how many got it.
func (s *Service) Notify(ctx context.Context, l entity.Listing, owner entity.Profile) (int, error) {
	people, err := s.avail.Recipients(ctx, l.FromRegion, s.now(), l.OwnerID)
	if err != nil || len(people) == 0 {
		return 0, err
	}
	l.Owner = entity.ListingOwner{FirstName: owner.FirstName, Username: owner.Username}
	url := fmt.Sprintf("%s/listings/%s", s.webAppURL, l.ID)
	sent := 0
	for _, r := range people {
		text, button := message(l, r.LanguageCode, s.now())
		if s.notifier != nil {
			s.notifier.Push(ctx, r.ProfileID, entity.NotifyMatch, text, "/listings/"+l.ID.String())
		}
		if s.messenger == nil {
			sent++
			continue
		}
		if err := s.messenger.SendWebAppMessage(ctx, r.TelegramID, text, button, url); err != nil {
			s.logger.Debug().Err(err).Int64("chat_id", r.TelegramID).Msg("availability: send")
			continue
		}
		sent++
	}
	return sent, nil
}

func message(l entity.Listing, lang string, now time.Time) (text, button string) {
	ru := strings.HasPrefix(lang, "ru")
	var b strings.Builder
	if ru {
		b.WriteString("🙋 Новый пассажир из вашего региона!")
	} else {
		b.WriteString("🙋 Siz turgan hududdan yangi yölovçi!")
	}
	b.WriteString("\n\n📍 " + matching.RegionName(l.FromRegion, lang) + " → " + matching.RegionName(l.ToRegion, lang))
	b.WriteString("\n🗓 " + matching.When(l.DepartsAt, now, lang))
	if l.Parcel {
		b.WriteString("\n📦 " + pick(ru, "Посылка", "Poçta"))
	} else {
		b.WriteString(fmt.Sprintf("\n👥 %s: %d", pick(ru, "Человек", "Kişi"), l.Seats))
	}
	if l.Price > 0 {
		b.WriteString(fmt.Sprintf(" · %d %s", l.Price, pick(ru, "сум", "söm")))
	}
	return b.String(), pick(ru, "Открыть заявку", "Buyurtmani oçiş")
}

// Cleanup removes expired marks (housekeeping tick).
func (s *Service) Cleanup(ctx context.Context) {
	if n, err := s.avail.DeleteExpired(ctx, s.now().Add(-time.Hour)); err != nil {
		s.logger.Warn().Err(err).Msg("availability: cleanup")
	} else if n > 0 {
		s.logger.Info().Int64("deleted", n).Msg("availability: expired marks removed")
	}
}

func (s *Service) Wait() { s.wg.Wait() }

func pick(ru bool, ruText, uzText string) string {
	if ru {
		return ruText
	}
	return uzText
}
