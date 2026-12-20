// Package inbox: the admin panel's "Xabarlar" — messages people wrote to the bot, and answers
// sent from the panel through the bot. The bot side (relay) stores what comes in; this side lists
// the threads and sends replies.
package inbox

import (
	"context"
	"errors"
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

const (
	MaxThreads  = 100
	MaxMessages = 100
	MaxReplyLen = 2000
)

var (
	ErrEmpty        = errors.New("inbox: empty text")
	ErrTooLong      = errors.New("inbox: text is too long")
	ErrNoBot        = errors.New("inbox: bot is not configured")
	ErrNotDelivered = errors.New("inbox: not delivered")
	// ErrBotBlocked: the user blocked the bot or deleted the account.
	ErrBotBlocked = errors.New("inbox: bot blocked by the user")
	// ErrNotStarted: the user never opened the bot (pressed Start) — a bot can't write first.
	ErrNotStarted = errors.New("inbox: user never started the bot")
)

// deliveryError turns a Telegram send error into what the admin should be told.
func deliveryError(err error) error {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "can't initiate conversation"), strings.Contains(msg, "chat not found"):
		return ErrNotStarted
	case strings.Contains(msg, "blocked by the user"), strings.Contains(msg, "user is deactivated"):
		return ErrBotBlocked
	}
	return ErrNotDelivered
}

// Sender sends bot messages: plain text, or HTML (for a link that opens a user's profile).
type Sender interface {
	SendText(ctx context.Context, chatID int64, text string) error
	SendHTML(ctx context.Context, chatID int64, text string) error
}

type Service struct {
	store  repo.InboxRepository
	sender Sender // nil when the API has no bot token
	logger zerolog.Logger
	now    func() time.Time
}

func NewService(store repo.InboxRepository, sender Sender, logger zerolog.Logger) *Service {
	return &Service{store: store, sender: sender, logger: logger, now: time.Now}
}

func (s *Service) Threads(ctx context.Context) ([]entity.SupportThread, int64, error) {
	items, err := s.store.Threads(ctx, MaxThreads)
	if err != nil {
		return nil, 0, err
	}
	unread, err := s.store.Unread(ctx)
	return items, unread, err
}

// Messages returns one chat (oldest first) and marks its incoming lines as read.
func (s *Service) Messages(ctx context.Context, telegramID int64) ([]entity.SupportMessage, error) {
	items, err := s.store.Messages(ctx, telegramID, MaxMessages)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.MarkRead(ctx, telegramID); err != nil {
		s.logger.Warn().Err(err).Msg("inbox: mark read")
	}
	return items, nil
}

// Reply sends the admin's answer to the user through the bot and keeps it in the thread.
func (s *Service) Reply(ctx context.Context, admin entity.Profile, telegramID int64, text string) (entity.SupportMessage, error) {
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return entity.SupportMessage{}, ErrEmpty
	case len([]rune(text)) > MaxReplyLen:
		return entity.SupportMessage{}, ErrTooLong
	case s.sender == nil:
		return entity.SupportMessage{}, ErrNoBot
	}
	if err := s.sender.SendText(ctx, telegramID, AnswerText(text)); err != nil {
		s.logger.Warn().Err(err).Int64("to", telegramID).Msg("inbox: reply")
		return entity.SupportMessage{}, deliveryError(err)
	}
	m, err := s.store.Add(ctx, entity.SupportMessage{TelegramID: telegramID, Direction: entity.SupportOut, Text: text, AdminTelegramID: admin.TelegramID})
	if err != nil {
		return entity.SupportMessage{}, err
	}
	// admin ko'rdi, javob berdi — kutilayotganlar ro'yxatidan chiqadi
	if _, err := s.store.MarkRead(ctx, telegramID); err != nil {
		s.logger.Warn().Err(err).Msg("inbox: mark read")
	}
	return m, nil
}

// AnswerText is what the user sees in the bot. Neutral wording: the admin may answer the user's
// question or start the conversation himself from the user's admin page.
func AnswerText(text string) string { return "💬 Safar adminidan xabar:\n\n" + text }

// MentionToAdmin sends the admin a bot message with the user's name as a tg://user?id= link.
// Telegram opens a profile by ID only for users the admin's app already "knows"; a mention inside a bot
// message carries the user with it, so it opens for anyone who used the bot — then "Send message" works
// even when the person has no username and hides their phone number.
func (s *Service) MentionToAdmin(ctx context.Context, admin entity.Profile, telegramID int64, name string) error {
	if s.sender == nil {
		return ErrNoBot
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = fmt.Sprintf("ID %d", telegramID)
	}
	if r := []rune(name); len(r) > 64 {
		name = string(r[:64])
	}
	text := fmt.Sprintf("👤 <a href=\"tg://user?id=%d\">%s</a>\n\nIsmni bosing — profili oçiladi, u yerdan «Xabar yoziş» mumkin.", telegramID, html.EscapeString(name))
	if err := s.sender.SendHTML(ctx, admin.TelegramID, text); err != nil {
		s.logger.Warn().Err(err).Int64("admin", admin.TelegramID).Msg("inbox: mention")
		return ErrNotDelivered
	}
	return nil
}
