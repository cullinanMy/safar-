// Package notification keeps the in-app bell: every bot message worth remembering
// (a match, a subscription hit, a rating, a document-check result, an admin
// broadcast) is also stored per user so the Mini App can show it with a badge.
//
// Other usecases talk to it through the small Notifier interface; a nil Notifier
// is fine everywhere (tests, tools without a database).
package notification

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

const (
	maxTitle = 120
	maxBody  = 600
)

var ErrNotFound = errors.New("notification: not found")

// Notifier is what other usecases call. Push never fails the caller: errors are logged.
type Notifier interface {
	Push(ctx context.Context, profileID uuid.UUID, kind entity.NotificationKind, text, url string)
}

type Service struct {
	notes  repo.NotificationRepository
	logger zerolog.Logger
	newID  func() uuid.UUID
}

func NewService(notes repo.NotificationRepository, logger zerolog.Logger) *Service {
	return &Service{notes: notes, logger: logger, newID: uuid.New}
}

// Push stores a notification. text is the bot message: the first line becomes the title.
func (s *Service) Push(ctx context.Context, profileID uuid.UUID, kind entity.NotificationKind, text, url string) {
	if s == nil || profileID == uuid.Nil {
		return
	}
	title, body := SplitTitle(text)
	if title == "" {
		return
	}
	// detach from request cancellation: the caller may return before the insert finishes
	ctx = context.WithoutCancel(ctx)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if _, err := s.notes.Create(ctx, entity.Notification{ID: s.newID(), ProfileID: profileID, Kind: kind, Title: title, Body: body, URL: url}); err != nil {
		s.logger.Warn().Err(err).Str("kind", string(kind)).Msg("notification: store")
	}
}

// SplitTitle turns a multi-line bot message into title + body.
func SplitTitle(text string) (title, body string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", ""
	}
	title, body, _ = strings.Cut(text, "\n")
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	if r := []rune(title); len(r) > maxTitle {
		title = string(r[:maxTitle-1]) + "…"
	}
	if r := []rune(body); len(r) > maxBody {
		body = string(r[:maxBody-1]) + "…"
	}
	return title, body
}

func (s *Service) List(ctx context.Context, p entity.Profile, page, limit int) ([]entity.Notification, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 30
	}
	items, err := s.notes.List(ctx, p.ID, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, err
	}
	unread, err := s.notes.CountUnread(ctx, p.ID)
	return items, unread, err
}

func (s *Service) Unread(ctx context.Context, p entity.Profile) (int64, error) {
	return s.notes.CountUnread(ctx, p.ID)
}

func (s *Service) Read(ctx context.Context, p entity.Profile, id uuid.UUID) error {
	ok, err := s.notes.MarkRead(ctx, id, p.ID)
	if err != nil {
		return err
	}
	if !ok {
		// already read or someone else's: both are fine for the UI
		return nil
	}
	return nil
}

func (s *Service) ReadAll(ctx context.Context, p entity.Profile) (int64, error) {
	return s.notes.MarkAllRead(ctx, p.ID)
}

// Cleanup removes notifications older than two months.
func (s *Service) Cleanup(ctx context.Context) {
	if n, err := s.notes.DeleteOld(ctx); err != nil {
		s.logger.Warn().Err(err).Msg("notification: cleanup")
	} else if n > 0 {
		s.logger.Info().Int64("deleted", n).Msg("notification: old items removed")
	}
}
