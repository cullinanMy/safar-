// Package admin is the back office: stats, users (block/unblock), listings moderation and broadcasts.
// Access control lives in transport (ADMIN_TELEGRAM_IDS); IsAdmin is injected so the usecase can
// refuse to block an admin.
package admin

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
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/notification"
)

const (
	DefaultPageSize  = 20
	MaxPageSize      = 100
	MaxBroadcastLen  = 3500 // Telegram limit is 4096; leave room
	MaxCaptionLen    = 1000 // media caption limit is 1024
	MaxPhotoBytes    = 10 << 20
	MaxMediaBytes    = 50 << 20 // Bot API upload limit
	MaxBlockReason   = 300
	broadcastPerSec  = 25 // Telegram allows ~30 msg/s per bot
	visibleAfterTrip = time.Hour
)

var (
	ErrNotFound       = errors.New("admin: not found")
	ErrCannotBlock    = errors.New("admin: admins cannot be blocked")
	ErrEmptyMessage   = errors.New("admin: message is empty")
	ErrMessageTooLong = fmt.Errorf("admin: message must be at most %d characters", MaxBroadcastLen)
	ErrBadAudience    = errors.New("admin: audience must be all, driver or passenger")
	ErrNoMessenger    = errors.New("admin: bot is not configured (TELEGRAM_BOT_TOKEN)")
	ErrBusy           = errors.New("admin: another broadcast is still running")
	ErrCaptionTooLong = fmt.Errorf("admin: text with a file must be at most %d characters", MaxCaptionLen)
	ErrFileTooBig     = errors.New("admin: file is too big (photo 10 MB, video/file 50 MB)")
	ErrReasonTooLong  = fmt.Errorf("admin: block reason must be at most %d characters", MaxBlockReason)
)

// MediaKind is how Telegram shows the attachment.
type MediaKind string

const (
	MediaPhoto    MediaKind = "photo"
	MediaVideo    MediaKind = "video"
	MediaDocument MediaKind = "document"
)

// Media is a broadcast attachment: uploaded once (Data), then re-sent by Telegram's FileID.
type Media struct {
	Kind     MediaKind
	Filename string
	Data     []byte
	FileID   string
}

// MediaKindFor picks photo/video/document from the uploaded content type.
func MediaKindFor(contentType string) MediaKind {
	ct := strings.ToLower(contentType)
	switch {
	case ct == "image/jpeg" || ct == "image/png" || ct == "image/webp":
		return MediaPhoto
	case strings.HasPrefix(ct, "video/mp4") || ct == "video/quicktime" || ct == "video/webm":
		return MediaVideo
	default:
		return MediaDocument
	}
}

// Messenger sends one bot message with an optional Mini App button.
type Messenger interface {
	SendWebAppMessage(ctx context.Context, chatID int64, text, buttonText, buttonURL string) error
	// SendMedia uploads media.Data (or re-sends media.FileID) and returns Telegram's file_id.
	SendMedia(ctx context.Context, chatID int64, media Media, caption, buttonText, buttonURL string) (string, error)
}

type Service struct {
	admin     repo.AdminRepository
	profiles  repo.ProfileRepository
	messenger Messenger // nil when the bot token is missing
	webAppURL string
	isAdmin   func(telegramID int64) bool
	logger    zerolog.Logger
	notifier  notification.Notifier
	onClosed  func(entity.Listing)
	now       func() time.Time
	pause     func(time.Duration)
	settings  repo.SettingsRepository // daily report state; nil = report off
	reportTo  []int64

	mu      sync.Mutex
	running bool
	last    BroadcastResult
	wg      sync.WaitGroup
}

type BroadcastResult struct {
	Audience  string
	MediaKind MediaKind
	Total     int
	Sent      int
	Failed    int
	Running   bool
	StartedAt time.Time
	EndedAt   time.Time
}

func NewService(admin repo.AdminRepository, profiles repo.ProfileRepository, messenger Messenger, webAppURL string, isAdmin func(int64) bool, logger zerolog.Logger) *Service {
	return &Service{
		admin: admin, profiles: profiles, messenger: messenger, webAppURL: strings.TrimRight(webAppURL, "/"),
		isAdmin: isAdmin, logger: logger, now: time.Now, pause: time.Sleep,
	}
}

func (s *Service) Stats(ctx context.Context) (entity.AdminStats, error) {
	now := s.now()
	return s.admin.Stats(ctx, entity.StartOfDay(now), now.Add(-visibleAfterTrip))
}

func clampPage(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = DefaultPageSize
	}
	if limit > MaxPageSize {
		limit = MaxPageSize
	}
	return page, limit
}

func (s *Service) Users(ctx context.Context, role, search string, onlyBlocked bool, page, limit int) ([]entity.AdminUser, int64, error) {
	if role != "" && !entity.Role(role).Valid() {
		return nil, 0, fmt.Errorf("admin: unknown role %q", role)
	}
	page, limit = clampPage(page, limit)
	return s.admin.ListUsers(ctx, repo.AdminUserFilter{
		Role: role, Search: cleanSearch(search), OnlyBlocked: onlyBlocked, Limit: limit, Offset: (page - 1) * limit,
	})
}

// UserDetailLimit: how many ratings / listings / reports the user page shows.
const UserDetailLimit = 50

// User returns one user with everything the admin needs to judge him.
func (s *Service) User(ctx context.Context, id uuid.UUID) (entity.AdminUserDetail, error) {
	d, err := s.admin.UserDetail(ctx, id, UserDetailLimit)
	if errors.Is(err, repo.ErrNotFound) {
		return entity.AdminUserDetail{}, ErrNotFound
	}
	return d, err
}

// SetBlocked blocks (with a reason the user will see) or unblocks a user.
// The user is told through the bot, best effort.
func (s *Service) SetBlocked(ctx context.Context, target uuid.UUID, blocked bool, reason string) (entity.Profile, error) {
	reason = strings.TrimSpace(reason)
	if len([]rune(reason)) > MaxBlockReason {
		return entity.Profile{}, ErrReasonTooLong
	}
	current, err := s.profiles.GetByID(ctx, target)
	if errors.Is(err, repo.ErrNotFound) {
		return entity.Profile{}, ErrNotFound
	}
	if err != nil {
		return entity.Profile{}, err
	}
	if blocked && s.isAdmin(current.TelegramID) {
		return entity.Profile{}, ErrCannotBlock
	}
	p, err := s.admin.SetBlocked(ctx, target, blocked, reason)
	if errors.Is(err, repo.ErrNotFound) {
		return entity.Profile{}, ErrNotFound
	}
	if err == nil && s.messenger != nil && current.Blocked() != blocked {
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if s.notifier != nil {
				s.notifier.Push(ctx, p.ID, entity.NotifyBlocked, blockMessage(p.LanguageCode, blocked, reason), "/profile")
			}
			if err := s.messenger.SendWebAppMessage(ctx, p.TelegramID, blockMessage(p.LanguageCode, blocked, reason), "", ""); err != nil {
				s.logger.Debug().Err(err).Msg("admin: block notice not delivered")
			}
		}()
	}
	return p, err
}

func blockMessage(lang string, blocked bool, reason string) string {
	ru := strings.HasPrefix(lang, "ru")
	if !blocked {
		if ru {
			return "✅ Ваш профиль в Safar разблокирован. Можно снова размещать объявления."
		}
		return "✅ Safar'dagi profilingiz blokdan çiqarildi. Yana eʼlon berişingiz mumkin."
	}
	msg := "⛔️ Safar'dagi profilingiz bloklandi: eʼlon bera olmaysiz, eʼlonlaringiz yaşirildi."
	label := "Sabab: "
	if ru {
		msg = "⛔️ Ваш профиль в Safar заблокирован: размещать объявления нельзя, ваши объявления скрыты."
		label = "Причина: "
	}
	if reason != "" {
		msg += "\n\n" + label + reason
	}
	return msg
}

func (s *Service) WithNotifier(n notification.Notifier) *Service {
	s.notifier = n
	return s
}

// OnListingClosed registers a callback for listings closed by admins (channel post gets marked).
func (s *Service) OnListingClosed(fn func(entity.Listing)) { s.onClosed = fn }

// SearchMisses: routes people searched in the last `days` days and found nothing.
func (s *Service) SearchMisses(ctx context.Context, days int) ([]entity.SearchMiss, error) {
	if days < 1 || days > 90 {
		days = 7
	}
	return s.admin.SearchMisses(ctx, s.now().AddDate(0, 0, -days))
}

// Reports lists complaints (status "" | open | resolved), open ones first.
func (s *Service) Reports(ctx context.Context, status string, page, limit int) ([]entity.AdminReport, int64, error) {
	if status != "" && status != "open" && status != "resolved" {
		return nil, 0, fmt.Errorf("admin: bad report status")
	}
	page, limit = clampPage(page, limit)
	return s.admin.Reports(ctx, status, limit, (page-1)*limit)
}

// ResolveReport marks a complaint as handled.
func (s *Service) ResolveReport(ctx context.Context, id uuid.UUID) error {
	ok, err := s.admin.ResolveReport(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}

// Feedback lists app ratings, newest first; rating 0 = all.
func (s *Service) Feedback(ctx context.Context, rating, page, limit int) ([]entity.AdminFeedback, int64, error) {
	if rating < 0 || rating > 5 {
		return nil, 0, fmt.Errorf("admin: rating must be 0..5")
	}
	page, limit = clampPage(page, limit)
	return s.admin.ListFeedback(ctx, rating, limit, (page-1)*limit)
}

// Listings: admin list; `day` (YYYY-MM-DD, Tashkent) limits to trips departing that day — past days included.
// validListingStatus: "" | active | closed | closed:<close reason> (natija böyiça filtr).
func validListingStatus(status string) bool {
	switch status {
	case "", string(entity.ListingActive), string(entity.ListingClosed):
		return true
	}
	reason, ok := strings.CutPrefix(status, string(entity.ListingClosed)+":")
	if !ok {
		return false
	}
	switch entity.CloseReason(reason) {
	case entity.CloseFoundSafar, entity.CloseFoundOther, entity.CloseCancelled, entity.CloseAdmin, entity.CloseExpired:
		return true
	}
	return false
}

func (s *Service) Listings(ctx context.Context, kind, status, search, day string, page, limit int) ([]entity.AdminListing, int64, error) {
	if kind != "" && !entity.ListingKind(kind).Valid() {
		return nil, 0, fmt.Errorf("admin: unknown kind %q", kind)
	}
	if !validListingStatus(status) {
		return nil, 0, fmt.Errorf("admin: unknown status %q", status)
	}
	page, limit = clampPage(page, limit)
	f := repo.AdminListingFilter{Kind: kind, Status: status, Search: cleanSearch(search), Limit: limit, Offset: (page - 1) * limit}
	if day != "" {
		d, err := time.ParseInLocation(time.DateOnly, day, tashkent)
		if err != nil {
			return nil, 0, fmt.Errorf("admin: bad day %q", day)
		}
		f.DayFrom, f.DayTo = d, d.AddDate(0, 0, 1)
	}
	return s.admin.ListListings(ctx, f)
}

// ListingAudience: who opened the listing and who tapped call/write on it.
func (s *Service) ListingAudience(ctx context.Context, id uuid.UUID) (entity.ListingAudience, error) {
	return s.admin.ListingAudience(ctx, id)
}

func (s *Service) CloseListing(ctx context.Context, id uuid.UUID) error {
	ok, err := s.admin.CloseListing(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	if s.onClosed != nil {
		s.onClosed(entity.Listing{ID: id, Status: entity.ListingClosed, CloseReason: entity.CloseAdmin})
	}
	return nil
}

// Broadcast sends text (and optionally a photo/video/file) to every non-blocked user of the
// audience in the background, throttled to Telegram's limits. Returns how many recipients were queued.
func (s *Service) Broadcast(ctx context.Context, audience, text string, media *Media) (int, error) {
	text = strings.TrimSpace(text)
	switch {
	case s.messenger == nil:
		return 0, ErrNoMessenger
	case text == "" && media == nil:
		return 0, ErrEmptyMessage
	case media == nil && len([]rune(text)) > MaxBroadcastLen:
		return 0, ErrMessageTooLong
	case media != nil && len([]rune(text)) > MaxCaptionLen:
		return 0, ErrCaptionTooLong
	case media != nil && len(media.Data) == 0 && media.FileID == "":
		return 0, ErrEmptyMessage
	case media != nil && media.Kind == MediaPhoto && len(media.Data) > MaxPhotoBytes,
		media != nil && len(media.Data) > MaxMediaBytes:
		return 0, ErrFileTooBig
	}
	role := ""
	switch audience {
	case "all", "":
		audience = "all"
	case string(entity.RoleDriver), string(entity.RolePassenger):
		role = audience
	default:
		return 0, ErrBadAudience
	}

	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return 0, ErrBusy
	}
	s.running = true
	s.mu.Unlock()

	recipients, err := s.admin.Recipients(ctx, role)
	if err != nil {
		s.finish(BroadcastResult{})
		return 0, err
	}

	s.mu.Lock()
	s.last = BroadcastResult{Audience: audience, Total: len(recipients), Running: true, StartedAt: s.now()}
	if media != nil {
		s.last.MediaKind = media.Kind
	}
	s.mu.Unlock()

	var attachment Media
	if media != nil {
		attachment = *media
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		sent, failed := 0, 0
		for i, r := range recipients {
			if i > 0 && i%broadcastPerSec == 0 {
				s.pause(time.Second)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			button := ""
			if s.webAppURL != "" {
				button = openButton(r.LanguageCode)
			}
			if s.notifier != nil {
				bell := text
				if bell == "" {
					bell = "📎 Admindan fayl"
					if strings.HasPrefix(r.LanguageCode, "ru") {
						bell = "📎 Файл от админа"
					}
				}
				s.notifier.Push(ctx, r.ProfileID, entity.NotifyBroadcast, "📣 "+bell, "")
			}
			var err error
			if media != nil {
				var fileID string
				fileID, err = s.messenger.SendMedia(ctx, r.TelegramID, attachment, text, button, s.webAppURL)
				if err == nil && fileID != "" && attachment.FileID == "" {
					// bir marta yuklandi — qolganlarga Telegram'dagi nusxasi yuboriladi
					attachment.FileID, attachment.Data = fileID, nil
				}
			} else {
				err = s.messenger.SendWebAppMessage(ctx, r.TelegramID, text, button, s.webAppURL)
			}
			if err != nil {
				failed++ // user never started the bot or blocked it
			} else {
				sent++
			}
			cancel()
			s.mu.Lock()
			s.last.Sent, s.last.Failed = sent, failed
			s.mu.Unlock()
		}
		s.logger.Info().Str("audience", audience).Int("sent", sent).Int("failed", failed).Msg("admin: broadcast finished")
		s.mu.Lock()
		s.last.Running, s.last.EndedAt = false, s.now()
		s.running = false
		s.mu.Unlock()
	}()
	return len(recipients), nil
}

func (s *Service) finish(r BroadcastResult) {
	s.mu.Lock()
	s.running = false
	s.last = r
	s.mu.Unlock()
}

// LastBroadcast reports progress of the current or previous broadcast.
func (s *Service) LastBroadcast() BroadcastResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.last
}

// Wait blocks until a running broadcast finishes (shutdown, tests).
func (s *Service) Wait() { s.wg.Wait() }

func openButton(lang string) string {
	if strings.HasPrefix(lang, "ru") {
		return "🚕 Открыть Safar"
	}
	return "🚕 Safarni oçiş"
}

// cleanSearch: "@username" ham, "username" ham topilsin; telefon "+998 90" ham raqamga keltiriladi.
func cleanSearch(q string) string {
	q = strings.TrimPrefix(strings.TrimSpace(q), "@")
	if strings.Trim(q, "+0123456789 -()") == "" {
		return strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, q)
	}
	return q
}

// NoShows: people marked "Kelmadi" at least NoShowAlertMin times in the last `days`.
func (s *Service) NoShows(ctx context.Context, days int) ([]entity.NoShowAlert, error) {
	if days < 1 || days > 365 {
		days = 30
	}
	return s.admin.NoShows(ctx, s.now().AddDate(0, 0, -days), NoShowAlertMin)
}

// Shares: how often listings were shared in the last `days` (+ all-time total).
func (s *Service) Shares(ctx context.Context, days int) (entity.ShareStats, error) {
	if days < 1 || days > 365 {
		days = 7
	}
	return s.admin.Shares(ctx, s.now().AddDate(0, 0, -days))
}

// FreeDrivers: "Hozir bo'shman" numbers for the last `days`.
func (s *Service) FreeDrivers(ctx context.Context, days int) (entity.FreeDriverStats, error) {
	if days < 1 || days > 365 {
		days = 7
	}
	now := s.now()
	return s.admin.FreeDrivers(ctx, now, now.AddDate(0, 0, -days))
}
