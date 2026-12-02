// Package referral: "Do'stlarni taklif qilish". Each user gets a personal code;
// the link t.me/<bot>?start=r_<code> makes the bot open the Mini App with ?ref=<code>,
// and the Mini App claims it for a freshly registered user.
package referral

import (
	"context"
	"crypto/rand"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/notification"
)

const (
	codeLen = 8
	// ClaimWindow: only people who joined recently can be credited to someone
	// (an old user opening a friend's link is not "brought" by them).
	ClaimWindow = 48 * time.Hour
	// StartPrefix is the bot /start payload prefix: /start r_<code>.
	StartPrefix = "r_"
)

const alphabet = "abcdefghjkmnpqrstuvwxyz23456789" // no 0/o, 1/l/i

var (
	ErrBadCode  = errors.New("referral: unknown code")
	ErrSelf     = errors.New("referral: cannot invite yourself")
	ErrTooLate  = errors.New("referral: only new users can be invited")
	codePattern = regexp.MustCompile(`^[a-z0-9]{4,16}$`)
)

// ValidCode reports whether s looks like a referral code (cheap check before any lookup).
func ValidCode(s string) bool { return codePattern.MatchString(s) }

type Service struct {
	refs        repo.ReferralRepository
	botUsername string
	logger      zerolog.Logger
	notifier    notification.Notifier
	webAppURL   string
	now         func() time.Time
	newCode     func() string
}

func NewService(refs repo.ReferralRepository, botUsername, webAppURL string, logger zerolog.Logger) *Service {
	return &Service{refs: refs, botUsername: strings.TrimPrefix(botUsername, "@"), webAppURL: strings.TrimRight(webAppURL, "/"),
		logger: logger, now: time.Now, newCode: randomCode}
}

// WithNotifier: the inviter sees "a friend joined" in the bell.
func (s *Service) WithNotifier(n notification.Notifier) *Service {
	s.notifier = n
	return s
}

// Summary returns (creating on first use) the user's code, link and how many they brought.
func (s *Service) Summary(ctx context.Context, p entity.Profile) (entity.ReferralSummary, error) {
	code, err := s.code(ctx, p)
	if err != nil {
		return entity.ReferralSummary{}, err
	}
	n, err := s.refs.CountInvited(ctx, p.ID)
	if err != nil {
		return entity.ReferralSummary{}, err
	}
	return entity.ReferralSummary{Code: code, Link: s.Link(code), Invited: n}, nil
}

// Link is the share URL; empty when the bot username is unknown.
func (s *Service) Link(code string) string {
	if s.botUsername == "" || code == "" {
		return ""
	}
	return "https://t.me/" + s.botUsername + "?start=" + StartPrefix + code
}

func (s *Service) code(ctx context.Context, p entity.Profile) (string, error) {
	code, err := s.refs.CodeOf(ctx, p.ID)
	if err == nil {
		return code, nil
	}
	if !errors.Is(err, repo.ErrNotFound) {
		return "", err
	}
	// tasodifiy kod; juda kam ehtimol bilan band bo'lsa — qayta urinamiz
	for range 3 {
		if err = s.refs.CreateCode(ctx, p.ID, s.newCode()); err == nil {
			return s.refs.CodeOf(ctx, p.ID)
		}
	}
	return "", err
}

// Claim credits p to the code owner. Returns true only the first time.
func (s *Service) Claim(ctx context.Context, p entity.Profile, code string) (bool, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	if !ValidCode(code) {
		return false, ErrBadCode
	}
	inviter, err := s.refs.InviterByCode(ctx, code)
	if errors.Is(err, repo.ErrNotFound) {
		return false, ErrBadCode
	}
	if err != nil {
		return false, err
	}
	if inviter == p.ID {
		return false, ErrSelf
	}
	if s.now().Sub(p.CreatedAt) > ClaimWindow {
		return false, ErrTooLate
	}
	ok, err := s.refs.Claim(ctx, p.ID, inviter)
	if err != nil || !ok {
		return false, err
	}
	if s.notifier != nil {
		name := strings.TrimSpace(p.FirstName)
		if name == "" {
			name = "Döstingiz"
		}
		s.notifier.Push(ctx, inviter, entity.NotifyReferral, "🎉 "+name+" Safarğa qöşildi\nSiz taklif qilgan havola orqali kirdi. Rahmat!", s.webAppURL+"/profile")
	}
	s.logger.Info().Str("code", code).Msg("referral: claimed")
	return true, nil
}

// TopInviters is the admin list.
func (s *Service) TopInviters(ctx context.Context, limit int) ([]entity.Inviter, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.refs.TopInviters(ctx, limit)
}

func randomCode() string {
	b := make([]byte, codeLen)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b)
}
