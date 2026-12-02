// Package support manages the "support the project" card shown in the Mini App.
package support

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

const settingKey = "support_card"

var ErrInvalidCard = errors.New("support: card number must be 16 digits")

type Service struct {
	settings repo.SettingsRepository
}

func NewService(settings repo.SettingsRepository) *Service {
	return &Service{settings: settings}
}

// Card returns the stored card; a missing setting means "nothing to show".
func (s *Service) Card(ctx context.Context) (entity.SupportCard, error) {
	raw, err := s.settings.Get(ctx, settingKey)
	if errors.Is(err, repo.ErrNotFound) {
		return entity.SupportCard{}, nil
	}
	if err != nil {
		return entity.SupportCard{}, fmt.Errorf("support: load: %w", err)
	}
	var card entity.SupportCard
	if err := json.Unmarshal(raw, &card); err != nil {
		return entity.SupportCard{}, fmt.Errorf("support: decode: %w", err)
	}
	return card, nil
}

// Public is what the Mini App shows: only an enabled card with a number.
func (s *Service) Public(ctx context.Context) (entity.SupportCard, bool, error) {
	card, err := s.Card(ctx)
	if err != nil || !card.Enabled || card.CardNumber == "" {
		return entity.SupportCard{}, false, err
	}
	card.UpdatedBy = 0
	return card, true, nil
}

func (s *Service) Update(ctx context.Context, card entity.SupportCard, adminTelegramID int64) (entity.SupportCard, error) {
	digits := strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, card.CardNumber)
	if card.Enabled && len(digits) != 16 {
		return entity.SupportCard{}, ErrInvalidCard
	}
	if digits != "" && len(digits) != 16 {
		return entity.SupportCard{}, ErrInvalidCard
	}
	card.CardNumber = digits
	card.Holder = clip(card.Holder, 60)
	card.Bank = clip(card.Bank, 40)
	card.Note = clip(card.Note, 300)
	card.UpdatedBy = adminTelegramID

	raw, err := json.Marshal(card)
	if err != nil {
		return entity.SupportCard{}, err
	}
	if err := s.settings.Set(ctx, settingKey, raw); err != nil {
		return entity.SupportCard{}, fmt.Errorf("support: save: %w", err)
	}
	return card, nil
}

// CardNetwork guesses the payment system from the number prefix (shown next to the card).
func CardNetwork(number string) string {
	switch {
	case strings.HasPrefix(number, "9860"):
		return "Humo"
	case strings.HasPrefix(number, "8600"), strings.HasPrefix(number, "5614"):
		return "Uzcard"
	case strings.HasPrefix(number, "4"):
		return "Visa"
	case strings.HasPrefix(number, "5"):
		return "Mastercard"
	}
	return ""
}

func clip(s string, max int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > max {
		return string(r[:max])
	}
	return s
}
