// Package channel mirrors every new listing into a public Telegram channel, so people
// discover Safar without opening the app first. A post carries a t.me deep link to the bot,
// which answers with a Mini App button for that listing. When the listing is closed the post
// is edited to "YOPILDI" so nobody calls about a finished trip.
package channel

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/matching"
)

const sendTimeout = 20 * time.Second

// Poster is the Telegram client subset the channel needs.
type Poster interface {
	SendToChat(ctx context.Context, chat any, text, buttonText, buttonURL string) (int64, error)
	EditChatMessage(ctx context.Context, chat any, messageID int64, text, buttonText, buttonURL string) error
}

type Service struct {
	listings    repo.ListingRepository
	poster      Poster
	channel     string // "@name" or "-100…"
	botUsername string
	logger      zerolog.Logger
	now         func() time.Time
	wg          sync.WaitGroup
}

func NewService(listings repo.ListingRepository, poster Poster, channelID, botUsername string, logger zerolog.Logger) *Service {
	return &Service{listings: listings, poster: poster, channel: channelID, botUsername: strings.TrimPrefix(botUsername, "@"), logger: logger, now: time.Now}
}

// Wait blocks until background posts finish (shutdown, tests).
func (s *Service) Wait() { s.wg.Wait() }

// ListingCreated posts the listing in the background (listing.CreatedHook).
func (s *Service) ListingCreated(listing entity.Listing, owner entity.Profile) {
	listing.Owner = entity.ListingOwner{FirstName: owner.FirstName, Username: owner.Username, CarModel: owner.CarModel, CarBrand: owner.CarBrand, Gender: owner.Gender}
	s.background(func(ctx context.Context) error { return s.Post(ctx, listing) })
}

// ListingClosed marks the channel post as closed (listing.ClosedHook).
func (s *Service) ListingClosed(listing entity.Listing) {
	s.background(func(ctx context.Context) error { return s.MarkClosed(ctx, listing) })
}

func (s *Service) background(fn func(ctx context.Context) error) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
		defer cancel()
		if err := fn(ctx); err != nil {
			s.logger.Warn().Err(err).Msg("channel: post")
		}
	}()
}

// Post publishes a listing and remembers the message id.
func (s *Service) Post(ctx context.Context, l entity.Listing) error {
	text := matching.ChannelText(l, s.now())
	id, err := s.poster.SendToChat(ctx, s.channel, text, "📲 Eʼlonni oçiş / Открыть", s.DeepLink(l.ID.String()))
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}
	if err := s.listings.SetChannelMessage(ctx, l.ID, id); err != nil {
		return fmt.Errorf("remember message: %w", err)
	}
	return nil
}

// MarkClosed edits the post: strikes the call to action and drops the button.
func (s *Service) MarkClosed(ctx context.Context, l entity.Listing) error {
	if l.ChannelMessageID == nil {
		fresh, err := s.listings.GetByID(ctx, l.ID)
		if err != nil || fresh.ChannelMessageID == nil {
			return nil // never posted
		}
		l = fresh
	}
	text := "✅ YOPILDI / ЗАКРЫТО\n\n" + matching.ChannelText(l, s.now())
	return s.poster.EditChatMessage(ctx, s.channel, *l.ChannelMessageID, text, "", "")
}

// DeepLink opens the bot with a payload; the bot answers with a Mini App button for the listing.
func (s *Service) DeepLink(listingID string) string {
	return "https://t.me/" + s.botUsername + "?start=l_" + listingID
}
