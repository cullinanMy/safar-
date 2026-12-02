// Package subscription: "tell me when a new listing appears on this route".
// The Mini App toggles a subscription on the search page; when someone posts a
// matching listing, subscribers get a bot message with a button to open it.
package subscription

import (
	"context"
	"errors"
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
	// MaxPerUser keeps bot noise down.
	MaxPerUser  = 5
	sendTimeout = 30 * time.Second
)

var (
	ErrNotFound    = errors.New("subscription: not found")
	ErrTooMany     = errors.New("subscription: too many subscriptions")
	ErrBadRoute    = errors.New("subscription: unknown region")
	ErrSameRegions = errors.New("subscription: from and to are the same")
	ErrBadKind     = errors.New("subscription: kind must be offer or request")
	// ErrWrongRole: a driver follows passenger requests only, a passenger — driver offers only.
	ErrWrongRole = errors.New("subscription: this kind does not fit the current role")
)

// Messenger delivers a bot message with one Mini App button.
type Messenger interface {
	SendWebAppMessage(ctx context.Context, chatID int64, text, buttonText, buttonURL string) error
}

type Service struct {
	subs      repo.SubscriptionRepository
	messenger Messenger // nil = no bot
	webAppURL string
	logger    zerolog.Logger
	now       func() time.Time
	newID     func() uuid.UUID
	notifier  notification.Notifier
	wg        sync.WaitGroup
}

func NewService(subs repo.SubscriptionRepository, messenger Messenger, webAppURL string, logger zerolog.Logger) *Service {
	return &Service{subs: subs, messenger: messenger, webAppURL: strings.TrimRight(webAppURL, "/"), logger: logger, now: time.Now, newID: uuid.New}
}

func (s *Service) Wait() { s.wg.Wait() }

func (s *Service) WithNotifier(n notification.Notifier) *Service {
	s.notifier = n
	return s
}

// List returns the subscriptions that fit the current role; the others stay stored
// and come back if the user switches the role again.
func (s *Service) List(ctx context.Context, p entity.Profile) ([]entity.Subscription, error) {
	all, err := s.subs.List(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	return forRole(all, p.Role), nil
}

func forRole(all []entity.Subscription, role entity.Role) []entity.Subscription {
	out := make([]entity.Subscription, 0, len(all))
	for _, sub := range all {
		if sub.Kind == role.WatchKind() {
			out = append(out, sub)
		}
	}
	return out
}

type CreateInput struct {
	Kind         entity.ListingKind
	FromRegion   string
	ToRegion     string
	FromDistrict string // optional
	ToDistrict   string // optional
}

func (s *Service) Create(ctx context.Context, p entity.Profile, in CreateInput) (entity.Subscription, error) {
	if in.Kind != entity.ListingOffer && in.Kind != entity.ListingRequest {
		return entity.Subscription{}, ErrBadKind
	}
	if in.Kind != p.Role.WatchKind() {
		return entity.Subscription{}, ErrWrongRole
	}
	if !entity.IsDistrictOf(in.FromRegion, in.FromDistrict) || !entity.IsDistrictOf(in.ToRegion, in.ToDistrict) {
		return entity.Subscription{}, ErrBadRoute
	}
	if !entity.IsRegion(in.FromRegion) || !entity.IsRegion(in.ToRegion) {
		return entity.Subscription{}, ErrBadRoute
	}
	if in.FromRegion == in.ToRegion {
		return entity.Subscription{}, ErrSameRegions
	}
	// An existing identical subscription is returned as is (upsert) and does not count against the limit.
	all, err := s.subs.List(ctx, p.ID)
	if err != nil {
		return entity.Subscription{}, err
	}
	existing := forRole(all, p.Role)
	for _, e := range existing {
		if e.Kind == in.Kind && e.FromRegion == in.FromRegion && e.ToRegion == in.ToRegion {
			return e, nil
		}
	}
	if len(existing) >= MaxPerUser {
		return entity.Subscription{}, ErrTooMany
	}
	return s.subs.Create(ctx, entity.Subscription{ID: s.newID(), ProfileID: p.ID, Kind: in.Kind, FromRegion: in.FromRegion, ToRegion: in.ToRegion, FromDistrict: in.FromDistrict, ToDistrict: in.ToDistrict})
}

func (s *Service) Delete(ctx context.Context, p entity.Profile, id uuid.UUID) error {
	ok, err := s.subs.Delete(ctx, id, p.ID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}

// ListingCreated implements listing.CreatedHook: notify subscribers in the background.
func (s *Service) ListingCreated(listing entity.Listing, owner entity.Profile) {
	if s.messenger == nil && s.notifier == nil {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
		defer cancel()
		if _, err := s.Notify(ctx, listing, owner); err != nil {
			s.logger.Warn().Err(err).Str("listing_id", listing.ID.String()).Msg("subscription: notify")
		}
	}()
}

// Notify sends the new listing to everyone subscribed to its kind+route. Returns how many got it.
func (s *Service) Notify(ctx context.Context, listing entity.Listing, owner entity.Profile) (int, error) {
	if s.messenger == nil && s.notifier == nil {
		return 0, nil
	}
	subscribers, err := s.subs.Subscribers(ctx, listing.Kind, listing.FromRegion, listing.ToRegion, listing.OwnerID)
	if err != nil {
		return 0, err
	}
	listing.Owner = entity.ListingOwner{FirstName: owner.FirstName, Username: owner.Username, CarModel: owner.CarModel, CarBrand: owner.CarBrand}
	sent := 0
	for _, sub := range subscribers {
		text, button := matching.SubscriptionMessage(listing, sub.LanguageCode, s.now())
		if s.notifier != nil {
			s.notifier.Push(ctx, sub.ProfileID, entity.NotifySubscription, text, "/listings/"+listing.ID.String())
		}
		if s.messenger == nil {
			continue
		}
		if err := s.messenger.SendWebAppMessage(ctx, sub.TelegramID, text, button, s.webAppURL+"/listings/"+listing.ID.String()); err != nil {
			s.logger.Debug().Err(err).Int64("chat_id", sub.TelegramID).Msg("subscription: send")
			continue
		}
		sent++
	}
	return sent, nil
}
