// Package matching notifies people through the Telegram bot when a new listing fits theirs:
// a new driver offer reaches passengers waiting on that route, and a new passenger
// request reaches drivers going that way.
package matching

import (
	"context"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/notification"
)

const (
	// Window around the new listing's departure that still counts as "the same trip".
	Window = 3 * time.Hour
	// Listings stay visible this long after departure (same rule as search).
	visibleAfterDeparture = time.Hour
	// At most this many people are notified about one new listing.
	maxRecipients = 30
	sendTimeout   = 30 * time.Second
	maxSeats      = 8
)

// Messenger delivers a bot message with a single Mini App button.
// Implemented by internal/platform/telegram.Client.
type Messenger interface {
	SendWebAppMessage(ctx context.Context, chatID int64, text, buttonText, buttonURL string) error
}

type Service struct {
	listings  repo.ListingRepository
	messenger Messenger
	webAppURL string
	logger    zerolog.Logger
	now       func() time.Time
	notifier  notification.Notifier // nil = no in-app bell
	wg        sync.WaitGroup
}

func NewService(listings repo.ListingRepository, messenger Messenger, webAppURL string, logger zerolog.Logger) *Service {
	return &Service{
		listings:  listings,
		messenger: messenger,
		webAppURL: strings.TrimRight(webAppURL, "/"),
		logger:    logger,
		now:       time.Now,
	}
}

// Notify also stores every message in the in-app bell.
func (s *Service) WithNotifier(n notification.Notifier) *Service {
	s.notifier = n
	return s
}

// ListingCreated runs matching in the background so posting a listing never waits on Telegram.
func (s *Service) ListingCreated(listing entity.Listing, owner entity.Profile) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
		defer cancel()
		if _, err := s.Notify(ctx, listing, owner); err != nil {
			s.logger.Warn().Err(err).Str("listing_id", listing.ID.String()).Msg("matching: notify")
		}
	}()
}

// Wait blocks until background notifications finish (graceful shutdown, tests).
func (s *Service) Wait() { s.wg.Wait() }

// Notify finds matches for a new listing and messages their owners. Returns how many were sent.
func (s *Service) Notify(ctx context.Context, listing entity.Listing, owner entity.Profile) (int, error) {
	newListing := listing
	newListing.Owner = entity.ListingOwner{
		FirstName: owner.FirstName, Username: owner.Username, CarModel: owner.CarModel, CarBrand: owner.CarBrand,
	}
	matches, err := s.listings.FindMatches(ctx, FilterFor(newListing, s.now()))
	if err != nil {
		return 0, err
	}

	sent := 0
	seen := map[int64]struct{}{}
	var notified []entity.Listing
	for _, match := range matches {
		chatID := match.Owner.TelegramID
		if _, dup := seen[chatID]; dup || chatID == 0 || sent >= maxRecipients {
			continue
		}
		seen[chatID] = struct{}{}

		text, button := MatchMessage(newListing, match.Owner.LanguageCode, s.now())
		if err := s.messenger.SendWebAppMessage(ctx, chatID, text, button, s.listingURL(listing.ID.String())); err != nil {
			// Typically the user never opened the bot or blocked it — skip, don't fail the batch.
			s.logger.Debug().Err(err).Int64("chat_id", chatID).Msg("matching: send")
			continue
		}
		sent++
		notified = append(notified, match)
		if s.notifier != nil {
			s.notifier.Push(ctx, match.OwnerID, entity.NotifyMatch, text, "/listings/"+listing.ID.String())
		}
	}

	// The author also learns right away who is already waiting on this route.
	if len(notified) > 0 && owner.TelegramID != 0 {
		text, button := SummaryMessage(listing.Kind, notified, owner.LanguageCode, s.now())
		if err := s.messenger.SendWebAppMessage(ctx, owner.TelegramID, text, button, s.searchURL(notified[0])); err != nil {
			s.logger.Debug().Err(err).Int64("chat_id", owner.TelegramID).Msg("matching: summary")
		}
		if s.notifier != nil {
			s.notifier.Push(ctx, owner.ID, entity.NotifyMatch, text, strings.TrimPrefix(s.searchURL(notified[0]), s.webAppURL))
		}
	}
	return sent, nil
}

// FilterFor turns a new listing into a search for the other side.
//   - new offer  -> requests that fit in its seats and need nothing the car lacks
//   - new request -> offers with enough seats and every amenity the passenger needs
func FilterFor(listing entity.Listing, now time.Time) repo.MatchFilter {
	from := listing.DepartsAt.Add(-Window)
	if earliest := now.Add(-visibleAfterDeparture); from.Before(earliest) {
		from = earliest
	}
	filter := repo.MatchFilter{
		FromRegion:   listing.FromRegion,
		ToRegion:     listing.ToRegion,
		DepartsFrom:  from,
		DepartsTo:    listing.DepartsAt.Add(Window),
		ExcludeOwner: listing.OwnerID,
	}

	if listing.Kind == entity.ListingOffer {
		filter.Kind = entity.ListingRequest
		filter.MinSeats, filter.MaxSeats = 1, listing.Seats
		filter.MustHave = []string{}
		filter.Within = append([]string{}, listing.Amenities...)
		// buyurtmada mashina tanlangan bo'lsa, shu haydovchining mashinasi mos kelishi kerak
		car := listing.Owner.CarBrand
		filter.OfferCar = &car
	} else {
		filter.Kind = entity.ListingOffer
		filter.MinSeats, filter.MaxSeats = listing.Seats, maxSeats
		filter.MustHave = append([]string{}, listing.Amenities...)
		filter.Within = nil
		filter.WantedCars = append([]string{}, listing.CarBrands...)
	}
	return filter
}

func (s *Service) listingURL(id string) string { return s.webAppURL + "/listings/" + id }

// searchURL opens the Mini App search pre-filled with the route and the other side's kind.
func (s *Service) searchURL(match entity.Listing) string {
	q := url.Values{}
	q.Set("kind", string(match.Kind))
	q.Set("from", match.FromRegion)
	q.Set("to", match.ToRegion)
	return s.webAppURL + "/search?" + q.Encode()
}
