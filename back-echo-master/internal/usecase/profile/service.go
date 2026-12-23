package profile

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

const (
	maxCarModelLen = 60
	maxNameLen     = 60
)

var (
	ErrInvalidRole     = errors.New("profile: role must be driver or passenger")
	ErrInvalidPhone    = errors.New("profile: phone must be an Uzbekistan number (+998XXXXXXXXX)")
	ErrInvalidCarBrand = errors.New("profile: unknown car brand")
	ErrInvalidAmenity  = errors.New("profile: unknown amenity")
	ErrCarModelLong    = fmt.Errorf("profile: car model must be at most %d characters", maxCarModelLen)
	ErrInvalidGender   = errors.New("profile: gender must be male, female or empty")
	ErrNameLong        = fmt.Errorf("profile: name must be at most %d characters", maxNameLen)
)

type Service struct {
	profiles repo.ProfileRepository
	// listings get the new phone number when it changes (may be nil in tests).
	listings repo.ListingRepository
	newID    func() uuid.UUID
	// onRole: called (in the background) when the user finishes registration or changes role —
	// the bot sends the matching how-to video once.
	onRole func(ctx context.Context, p entity.Profile)
}

func NewService(profiles repo.ProfileRepository, listings repo.ListingRepository) *Service {
	return &Service{profiles: profiles, listings: listings, newID: uuid.New}
}

// WithOnRole sets the hook run after registration or a role change.
func (s *Service) WithOnRole(fn func(ctx context.Context, p entity.Profile)) *Service {
	s.onRole = fn
	return s
}

// DisplayName is how the user is shown to others.
func DisplayName(p entity.Profile) string {
	return strings.TrimSpace(p.FirstName + " " + p.LastName)
}

// Authenticate maps a verified Telegram identity to a profile, creating it on first visit
// and refreshing name/username only when Telegram reports a change.
func (s *Service) Authenticate(ctx context.Context, identity entity.TelegramIdentity) (entity.Profile, error) {
	current, err := s.profiles.GetByTelegramID(ctx, identity.ID)
	switch {
	case err == nil && sameIdentity(current, identity):
		return current, nil
	case err == nil:
		return s.profiles.UpsertIdentity(ctx, current.ID, identity)
	case errors.Is(err, repo.ErrNotFound):
		return s.profiles.UpsertIdentity(ctx, s.newID(), identity)
	default:
		return entity.Profile{}, fmt.Errorf("profile: load: %w", err)
	}
}

type UpdateInput struct {
	// Name typed in the app; "" keeps the current (Telegram) name.
	Name      string
	Role      entity.Role
	Gender    entity.Gender
	Phone     string
	CarModel  string
	CarBrand  string
	Amenities []string
}

func (s *Service) Update(ctx context.Context, profileID uuid.UUID, input UpdateInput) (entity.Profile, error) {
	if !input.Role.Valid() {
		return entity.Profile{}, ErrInvalidRole
	}
	phone, ok := NormalizePhone(input.Phone)
	if !ok {
		return entity.Profile{}, ErrInvalidPhone
	}
	carModel := strings.TrimSpace(input.CarModel)
	if len([]rune(carModel)) > maxCarModelLen {
		return entity.Profile{}, ErrCarModelLong
	}
	if input.CarBrand != "" && !entity.IsCarBrand(input.CarBrand) {
		return entity.Profile{}, ErrInvalidCarBrand
	}
	amenities, unknown := entity.NormalizeAmenities(input.Amenities)
	if unknown != "" {
		return entity.Profile{}, fmt.Errorf("%w: %s", ErrInvalidAmenity, unknown)
	}
	if !input.Gender.Valid() {
		return entity.Profile{}, ErrInvalidGender
	}
	name := strings.Join(strings.Fields(input.Name), " ")
	if len([]rune(name)) > maxNameLen {
		return entity.Profile{}, ErrNameLong
	}
	carBrand := input.CarBrand
	// Car details are kept when the user switches to passenger: switching back to driver must not ask for
	// them again. Everything that shows a car (listings, public page) shows it for drivers only.

	before, err := s.profiles.GetByID(ctx, profileID)
	if err != nil {
		return entity.Profile{}, fmt.Errorf("profile: load: %w", err)
	}
	updated, err := s.profiles.UpdateDetails(ctx, repo.UpdateProfileParams{
		ID:        profileID,
		Role:      input.Role,
		Phone:     phone,
		CarModel:  carModel,
		CarBrand:  carBrand,
		Amenities: amenities,
		Gender:    input.Gender,
	})
	if err != nil {
		return entity.Profile{}, err
	}
	if name != "" && name != DisplayName(before) {
		if updated, err = s.profiles.UpdateName(ctx, profileID, name); err != nil {
			return entity.Profile{}, err
		}
	}
	if s.listings != nil && before.Phone != "" && before.Phone != phone {
		if err := s.listings.UpdatePhone(ctx, profileID, phone); err != nil {
			return entity.Profile{}, fmt.Errorf("profile: update listings phone: %w", err)
		}
	}
	// Röyxatdan ötdi (rol va telefon bor) yoki rolini almaşdi — mos qöllanma video (bir marta)
	if s.onRole != nil && updated.Role.Valid() && updated.Phone != "" && (before.Role != updated.Role || before.Phone == "") {
		go func(p entity.Profile) {
			bg, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			s.onRole(bg, p)
		}(updated)
	}
	return updated, nil
}

// NormalizePhone accepts "+998 90 123 45 67", "998901234567" or "901234567"
// and returns "+998901234567".
func NormalizePhone(raw string) (string, bool) {
	digits := strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, raw)
	if len(digits) == 9 {
		digits = "998" + digits
	}
	if len(digits) != 12 || !strings.HasPrefix(digits, "998") {
		return "", false
	}
	return "+" + digits, true
}

func sameIdentity(p entity.Profile, identity entity.TelegramIdentity) bool {
	// Ilovada tahrirlangan ism Telegram'dagi ism bilan solishtirilmaydi
	sameName := p.NameLocked || (p.FirstName == identity.FirstName && p.LastName == identity.LastName)
	return sameName &&
		p.Username == identity.Username &&
		p.LanguageCode == identity.LanguageCode
}
