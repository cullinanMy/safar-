// Package tutorial sends Safar's how-to videos through the bot: registration (driver / passenger),
// finding a driver and finding passengers.
//
// Videos are uploaded to Telegram once per process and then re-sent by file_id (no re-upload).
// The role video is sent automatically once, right after the user picks a role.
// Uzbek texts use the 2026 Latin alphabet (ö, ğ, ş, ç; tutuq belgisi ʼ).
package tutorial

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
)

// Name of a video; the file is <dir>/<name>.mp4.
type Name string

const (
	DriverLogin      Name = "driver_login"      // haydovçi sifatida röyxatdan ötiş
	PassengerLogin   Name = "passenger_login"   // yölovçi sifatida röyxatdan ötiş
	FindingDriver    Name = "finding_driver"    // yölovçi: haydovçi topiş
	FindingPassenger Name = "finding_passenger" // haydovçi: yölovçi (mijoz) topiş

	// CallbackPrefix: bot inline buttons "tut:<name>".
	CallbackPrefix = "tut:"
)

// All videos in menu order.
var All = []Name{DriverLogin, PassengerLogin, FindingPassenger, FindingDriver}

var (
	ErrUnknown  = errors.New("tutorial: unknown video")
	ErrNoVideos = errors.New("tutorial: videos are not configured")
)

func (n Name) Valid() bool {
	for _, x := range All {
		if x == n {
			return true
		}
	}
	return false
}

// Sender uploads (data) or re-sends (fileID) a video and returns its Telegram file_id.
type Sender interface {
	SendVideo(ctx context.Context, chatID int64, fileID, filename string, data []byte, caption string) (string, error)
}

// Store remembers which video was sent automatically to whom.
type Store interface {
	// MarkSent returns true when the mark is new (the video was not sent before).
	MarkSent(ctx context.Context, profileID uuid.UUID, name string) (bool, error)
	UnmarkSent(ctx context.Context, profileID uuid.UUID, name string) error
}

type Service struct {
	dir    string
	sender Sender
	store  Store
	logger zerolog.Logger

	mu  sync.Mutex
	ids map[Name]string // file_id after the first upload
}

// NewService: dir holds <name>.mp4 files; an empty dir disables the videos.
func NewService(dir string, sender Sender, store Store, logger zerolog.Logger) *Service {
	return &Service{dir: dir, sender: sender, store: store, logger: logger, ids: map[Name]string{}}
}

// Enabled: the videos are configured and present.
func (s *Service) Enabled() bool {
	if s == nil || s.dir == "" || s.sender == nil {
		return false
	}
	_, err := os.Stat(filepath.Join(s.dir, string(DriverLogin)+".mp4"))
	return err == nil
}

// Send sends one video to a chat.
func (s *Service) Send(ctx context.Context, chatID int64, name Name, languageCode string) error {
	if !name.Valid() {
		return ErrUnknown
	}
	if s == nil || s.dir == "" || s.sender == nil {
		return ErrNoVideos
	}
	caption := Caption(name, languageCode)

	s.mu.Lock()
	id := s.ids[name]
	s.mu.Unlock()
	if id != "" {
		if _, err := s.sender.SendVideo(ctx, chatID, id, "", nil, caption); err == nil {
			return nil
		}
		// file_id eskirgan bölişi mumkin — qaytadan yuklaymiz
	}
	data, err := os.ReadFile(filepath.Join(s.dir, string(name)+".mp4"))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrNoVideos, err)
	}
	newID, err := s.sender.SendVideo(ctx, chatID, "", string(name)+".mp4", data, caption)
	if err != nil {
		return err
	}
	if newID != "" {
		s.mu.Lock()
		s.ids[name] = newID
		s.mu.Unlock()
	}
	return nil
}

// ForRole: the "how to find" video for a role (driver → finding passengers, passenger → finding a driver).
func ForRole(role entity.Role) (Name, bool) {
	switch role {
	case entity.RoleDriver:
		return FindingPassenger, true
	case entity.RolePassenger:
		return FindingDriver, true
	}
	return "", false
}

// AfterRole sends the role's video once per user (called when a profile is onboarded or the role changes).
func (s *Service) AfterRole(ctx context.Context, p entity.Profile) {
	if !s.Enabled() || s.store == nil || p.TelegramID == 0 {
		return
	}
	name, ok := ForRole(p.Role)
	if !ok {
		return
	}
	fresh, err := s.store.MarkSent(ctx, p.ID, string(name))
	if err != nil || !fresh {
		return
	}
	if err := s.Send(ctx, p.TelegramID, name, p.LanguageCode); err != nil {
		s.logger.Warn().Err(err).Str("video", string(name)).Msg("tutorial: send")
		_ = s.store.UnmarkSent(ctx, p.ID, string(name)) // keyingi safar yana urinadi
	}
}

func pick(lang, ru, uz string) string {
	if strings.HasPrefix(lang, "ru") {
		return ru
	}
	return uz
}

// Caption under the video.
func Caption(name Name, lang string) string {
	switch name {
	case DriverLogin:
		return pick(lang, "🚕 Как зарегистрироваться водителю в Safar", "🚕 Haydovçi sifatida Safarda röyxatdan ötiş")
	case PassengerLogin:
		return pick(lang, "🙋 Как зарегистрироваться пассажиру в Safar", "🙋 Yölovçi sifatida Safarda röyxatdan ötiş")
	case FindingDriver:
		return pick(lang, "🔎 Как найти водителя через Safar", "🔎 Safar orqali haydovçi topiş")
	case FindingPassenger:
		return pick(lang, "🧍 Как найти пассажиров через Safar", "🧍 Safar orqali yölovçi (mijoz) topiş")
	}
	return ""
}

// KeyboardText: the always-visible button under the input field in the bot chat.
func KeyboardText(lang string) string {
	return pick(lang, "📹 Видеоинструкции", "📹 Video qöllanma")
}

// IsKeyboardText: the user tapped that button (any language).
func IsKeyboardText(text string) bool {
	text = strings.TrimSpace(text)
	return text == KeyboardText("uz") || text == KeyboardText("ru")
}

// ButtonText for menus.
func ButtonText(name Name, lang string) string {
	switch name {
	case DriverLogin:
		return pick(lang, "🚕 Регистрация водителя", "🚕 Haydovçi röyxatdan ötişi")
	case PassengerLogin:
		return pick(lang, "🙋 Регистрация пассажира", "🙋 Yölovçi röyxatdan ötişi")
	case FindingDriver:
		return pick(lang, "🔎 Как найти водителя", "🔎 Haydovçi topiş")
	case FindingPassenger:
		return pick(lang, "🧍 Как найти пассажиров", "🧍 Yölovçi (mijoz) topiş")
	}
	return string(name)
}
