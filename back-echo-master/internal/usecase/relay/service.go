// Package relay: plain text written to the bot goes to the admins; an admin's Telegram reply
// to that message goes back to the user. The user never sees the admin's personal account.
//
// Uzbek texts use the 2026 Latin alphabet (ö, ğ, ş, ç; tutuq belgisi ʼ).
package relay

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

const (
	maxLen   = 2000
	perUser  = time.Minute // one message per user per minute
	tagStart = "#u"
)

// tag is appended to the admin copy so a reply can be routed back: "#u123456".
var tagPattern = regexp.MustCompile(`#u(\d{1,20})\b`)

type Sender interface {
	SendText(ctx context.Context, chatID int64, text string) error
}

type Service struct {
	profiles repo.ProfileRepository
	sender   Sender
	store    repo.InboxRepository // optional: keeps the thread for the admin panel
	admins   []int64
	logger   zerolog.Logger
	now      func() time.Time
	mu       sync.Mutex
	last     map[int64]time.Time
}

func NewService(profiles repo.ProfileRepository, sender Sender, admins []int64, logger zerolog.Logger) *Service {
	return &Service{profiles: profiles, sender: sender, admins: append([]int64(nil), admins...), logger: logger, now: time.Now, last: map[int64]time.Time{}}
}

// WithStore keeps every message (both ways) so the admin panel can show and answer the thread.
func (s *Service) WithStore(store repo.InboxRepository) *Service {
	s.store = store
	return s
}

func (s *Service) record(ctx context.Context, m entity.SupportMessage) {
	if s.store == nil {
		return
	}
	if _, err := s.store.Add(ctx, m); err != nil {
		s.logger.Warn().Err(err).Msg("relay: store")
	}
}

func (s *Service) isAdmin(id int64) bool {
	for _, a := range s.admins {
		if a == id {
			return true
		}
	}
	return false
}

// Incoming handles a plain-text message. replyTo is the text of the message being replied to (admins).
// Returns what to answer the sender ("" = nothing) and whether the message was consumed.
func (s *Service) Incoming(ctx context.Context, from int64, firstName, username, lang, text, replyTo string) (string, bool) {
	text = strings.TrimSpace(text)
	if text == "" || strings.HasPrefix(text, "/") || len(s.admins) == 0 {
		return "", false
	}
	ru := strings.HasPrefix(lang, "ru")

	// admin answers: reply to a relayed message that carries the #u tag
	if s.isAdmin(from) {
		m := tagPattern.FindStringSubmatch(replyTo)
		if m == nil {
			return "", false
		}
		target, _ := strconv.ParseInt(m[1], 10, 64)
		msg := pick(ru, "💬 Ответ администратора Safar:\n\n", "💬 Safar admini javobi:\n\n") + text
		if err := s.sender.SendText(ctx, target, msg); err != nil {
			s.logger.Warn().Err(err).Int64("to", target).Msg("relay: answer")
			switch e := err.Error(); {
			case strings.Contains(e, "blocked by the user"), strings.Contains(e, "user is deactivated"):
				return pick(ru, "⚠️ Не доставлено: пользователь заблокировал бота.", "⚠️ Yetkazib bölmadi: foydalanuvçi botni bloklagan."), true
			case strings.Contains(e, "can't initiate conversation"), strings.Contains(e, "chat not found"):
				return pick(ru, "⚠️ Не доставлено: пользователь не запускал бота.", "⚠️ Yetkazib bölmadi: foydalanuvçi botni oçmagan (Start bosmagan)."), true
			}
			return pick(ru, "⚠️ Не доставлено, попробуйте позже.", "⚠️ Yetkazib bölmadi, keyinroq urinib köring."), true
		}
		s.record(ctx, entity.SupportMessage{TelegramID: target, Direction: entity.SupportOut, Text: text, AdminTelegramID: from})
		if s.store != nil {
			if _, err := s.store.MarkRead(ctx, target); err != nil {
				s.logger.Warn().Err(err).Msg("relay: mark read")
			}
		}
		return "✅", true
	}

	// ordinary user → admins
	p, err := s.profiles.GetByTelegramID(ctx, from)
	if err == nil && p.Blocked() {
		return "", true // bloklanganlar jim
	}
	if errors.Is(err, repo.ErrNotFound) {
		p = entity.Profile{}
	}
	if !s.allow(from) {
		return pick(ru, "Подождите минуту перед следующим сообщением.", "Keyingi xabardan oldin bir daqiqa kuting."), true
	}
	if r := []rune(text); len(r) > maxLen {
		text = string(r[:maxLen]) + "…"
	}
	s.record(ctx, entity.SupportMessage{TelegramID: from, Direction: entity.SupportIn, Text: text})
	var b strings.Builder
	b.WriteString("💬 Botga xabar\n")
	fmt.Fprintf(&b, "👤 %s", firstOf(p.FirstName, firstName))
	if u := firstOf(p.Username, username); u != "" {
		fmt.Fprintf(&b, " @%s", u)
	}
	if p.Phone != "" {
		fmt.Fprintf(&b, " · %s", p.Phone)
	}
	switch p.Role {
	case entity.RoleDriver:
		b.WriteString(" · 🚕 haydovçi")
	case entity.RolePassenger:
		b.WriteString(" · 🙋 yölovçi")
	}
	b.WriteString("\n\n" + text)
	fmt.Fprintf(&b, "\n\n↩️ Şu xabarga reply qiling yoki Admin panel → Xabarlar · %s%d", tagStart, from)
	delivered := 0
	for _, a := range s.admins {
		if err := s.sender.SendText(ctx, a, b.String()); err != nil {
			s.logger.Warn().Err(err).Int64("admin", a).Msg("relay: to admin")
			continue
		}
		delivered++
	}
	if delivered == 0 {
		return pick(ru, "Не удалось отправить. Попробуйте позже.", "Yuborib bölmadi. Keyinroq urinib köring."), true
	}
	return pick(ru, "✅ Сообщение передано администратору. Ответ придёт сюда же.", "✅ Xabaringiz adminga yetkazildi. Javob şu yerga keladi."), true
}

func (s *Service) allow(id int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if t, ok := s.last[id]; ok && now.Sub(t) < perUser {
		return false
	}
	s.last[id] = now
	// eski yozuvlarni tozalash
	if len(s.last) > 10000 {
		for k, t := range s.last {
			if now.Sub(t) > perUser {
				delete(s.last, k)
			}
		}
	}
	return true
}

func firstOf(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func pick(ru bool, ruText, uzText string) string {
	if ru {
		return ruText
	}
	return uzText
}
