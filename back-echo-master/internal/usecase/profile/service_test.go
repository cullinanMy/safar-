package profile

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

type profileRepoStub struct {
	byTelegram map[int64]entity.Profile
	upserts    int
	updated    repo.UpdateProfileParams
}

func newProfileRepoStub() *profileRepoStub {
	return &profileRepoStub{byTelegram: map[int64]entity.Profile{}}
}

func (r *profileRepoStub) GetByTelegramID(_ context.Context, id int64) (entity.Profile, error) {
	p, ok := r.byTelegram[id]
	if !ok {
		return entity.Profile{}, repo.ErrNotFound
	}
	return p, nil
}

func (r *profileRepoStub) GetByID(_ context.Context, id uuid.UUID) (entity.Profile, error) {
	return entity.Profile{ID: id}, nil
}

func (r *profileRepoStub) UpdateName(_ context.Context, id uuid.UUID, name string) (entity.Profile, error) {
	return entity.Profile{ID: id, FirstName: name, NameLocked: true}, nil
}

func (r *profileRepoStub) SetVerified(_ context.Context, id uuid.UUID, verified, _ bool) (entity.Profile, error) {
	return entity.Profile{ID: id, Verified: verified}, nil
}
func (r *profileRepoStub) UpsertIdentity(_ context.Context, id uuid.UUID, identity entity.TelegramIdentity) (entity.Profile, error) {
	r.upserts++
	p := r.byTelegram[identity.ID]
	p.ID, p.TelegramID = id, identity.ID
	p.FirstName, p.LastName, p.Username, p.LanguageCode = identity.FirstName, identity.LastName, identity.Username, identity.LanguageCode
	r.byTelegram[identity.ID] = p
	return p, nil
}

func (r *profileRepoStub) UpdateDetails(_ context.Context, params repo.UpdateProfileParams) (entity.Profile, error) {
	r.updated = params
	return entity.Profile{ID: params.ID, Role: params.Role, Phone: params.Phone, CarModel: params.CarModel}, nil
}

func TestAuthenticateCreatesThenReusesProfile(t *testing.T) {
	repoStub := newProfileRepoStub()
	svc := NewService(repoStub, nil)
	identity := entity.TelegramIdentity{ID: 42, FirstName: "Ali", Username: "ali"}

	first, err := svc.Authenticate(context.Background(), identity)
	if err != nil {
		t.Fatalf("first auth: %v", err)
	}
	second, err := svc.Authenticate(context.Background(), identity)
	if err != nil {
		t.Fatalf("second auth: %v", err)
	}

	if first.ID != second.ID {
		t.Fatal("expected the same profile on repeat visits")
	}
	if repoStub.upserts != 1 {
		t.Fatalf("expected one write for unchanged identity, got %d", repoStub.upserts)
	}
}

func TestAuthenticateRefreshesChangedUsername(t *testing.T) {
	repoStub := newProfileRepoStub()
	svc := NewService(repoStub, nil)
	_, _ = svc.Authenticate(context.Background(), entity.TelegramIdentity{ID: 42, FirstName: "Ali", Username: "ali"})

	updated, err := svc.Authenticate(context.Background(), entity.TelegramIdentity{ID: 42, FirstName: "Ali", Username: "ali_new"})
	if err != nil {
		t.Fatalf("auth: %v", err)
	}
	if updated.Username != "ali_new" || repoStub.upserts != 2 {
		t.Fatalf("expected username refresh, got %+v (upserts=%d)", updated, repoStub.upserts)
	}
}

func TestUpdateNormalizesPhoneAndDropsCarForPassenger(t *testing.T) {
	repoStub := newProfileRepoStub()
	svc := NewService(repoStub, nil)

	_, err := svc.Update(context.Background(), uuid.New(), UpdateInput{
		Role:     entity.RolePassenger,
		Phone:    "+998 (90) 123-45-67",
		CarModel: "Cobalt",
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if repoStub.updated.Phone != "+998901234567" {
		t.Fatalf("unexpected phone %q", repoStub.updated.Phone)
	}
	if repoStub.updated.CarModel != "Cobalt" {
		t.Fatal("car model must survive a switch to passenger")
	}
}

func TestUpdateRejectsInvalidInput(t *testing.T) {
	svc := NewService(newProfileRepoStub(), nil)
	cases := []struct {
		name  string
		input UpdateInput
		want  error
	}{
		{"no role", UpdateInput{Phone: "901234567"}, ErrInvalidRole},
		{"foreign phone", UpdateInput{Role: entity.RoleDriver, Phone: "+7 999 123 45 67"}, ErrInvalidPhone},
		{"short phone", UpdateInput{Role: entity.RoleDriver, Phone: "12345"}, ErrInvalidPhone},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.Update(context.Background(), uuid.New(), tc.input); !errors.Is(err, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, err)
			}
		})
	}
}

func TestNormalizePhone(t *testing.T) {
	for raw, want := range map[string]string{
		"901234567":         "+998901234567",
		"998901234567":      "+998901234567",
		"+998 90 123 45 67": "+998901234567",
	} {
		got, ok := NormalizePhone(raw)
		if !ok || got != want {
			t.Fatalf("NormalizePhone(%q) = %q, %v", raw, got, ok)
		}
	}
}

func TestUpdateDriverKeepsBrandAndNormalizedAmenities(t *testing.T) {
	repoStub := newProfileRepoStub()
	svc := NewService(repoStub, nil)
	_, err := svc.Update(context.Background(), uuid.New(), UpdateInput{
		Role:      entity.RoleDriver,
		Phone:     "901234567",
		CarBrand:  "chevrolet",
		CarModel:  "Cobalt",
		Amenities: []string{"petrol", "air_conditioner", "petrol"},
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	got := repoStub.updated
	if got.CarBrand != "chevrolet" || len(got.Amenities) != 2 || got.Amenities[0] != "air_conditioner" {
		t.Fatalf("unexpected driver details %+v", got)
	}
}

// Haydovchi → yo'lovchi → haydovchi: mashina ma'lumotlari qayta so'ralmasin.
func TestUpdatePassengerKeepsCarDetails(t *testing.T) {
	repoStub := newProfileRepoStub()
	svc := NewService(repoStub, nil)
	_, _ = svc.Update(context.Background(), uuid.New(), UpdateInput{
		Role: entity.RolePassenger, Phone: "901234567", CarBrand: "kia", Amenities: []string{"charger"},
	})
	if repoStub.updated.CarBrand != "kia" || len(repoStub.updated.Amenities) != 1 {
		t.Fatalf("passenger must keep car details for a later switch back: %+v", repoStub.updated)
	}
}

func TestUpdateRejectsUnknownBrandAndAmenity(t *testing.T) {
	svc := NewService(newProfileRepoStub(), nil)
	if _, err := svc.Update(context.Background(), uuid.New(), UpdateInput{Role: entity.RoleDriver, Phone: "901234567", CarBrand: "tesla-x"}); !errors.Is(err, ErrInvalidCarBrand) {
		t.Fatalf("expected ErrInvalidCarBrand, got %v", err)
	}
	if _, err := svc.Update(context.Background(), uuid.New(), UpdateInput{Role: entity.RoleDriver, Phone: "901234567", Amenities: []string{"jacuzzi"}}); !errors.Is(err, ErrInvalidAmenity) {
		t.Fatalf("expected ErrInvalidAmenity, got %v", err)
	}
}

func TestUpdateNameAndPhoneReachListings(t *testing.T) {
	store := memory.NewStore()
	ctx := context.Background()
	svc := NewService(store.Profiles(), store.Listings())

	p, _ := svc.Authenticate(ctx, entity.TelegramIdentity{ID: 77, FirstName: "Ali", LastName: "V"})
	p, err := svc.Update(ctx, p.ID, UpdateInput{Role: entity.RolePassenger, Phone: "901112233"})
	if err != nil || DisplayName(p) != "Ali V" {
		t.Fatalf("first update: %v %q", err, DisplayName(p))
	}
	l, _ := store.Listings().Create(ctx, repo.CreateListingParams{ID: uuid.New(), OwnerID: p.ID, Kind: entity.ListingRequest, Phone: p.Phone, Seats: 1})

	p, err = svc.Update(ctx, p.ID, UpdateInput{Name: "  Aliyev   Vali ", Role: entity.RolePassenger, Phone: "+998 93 000 11 22"})
	if err != nil || p.FirstName != "Aliyev Vali" || !p.NameLocked {
		t.Fatalf("rename: %v %+v", err, p)
	}
	got, _ := store.Listings().GetByID(ctx, l.ID)
	if got.Phone != "+998930001122" {
		t.Fatalf("active listing should get the new phone, got %s", got.Phone)
	}
	// Telegram'dagi ism o'zgarsa ham tahrirlangan ism qoladi
	p, _ = svc.Authenticate(ctx, entity.TelegramIdentity{ID: 77, FirstName: "Telegram", Username: "ali"})
	if p.FirstName != "Aliyev Vali" || p.Username != "ali" {
		t.Fatalf("locked name was overwritten: %+v", p)
	}
	if _, err := svc.Update(ctx, p.ID, UpdateInput{Name: strings.Repeat("a", 61), Role: entity.RolePassenger, Phone: "901112233"}); !errors.Is(err, ErrNameLong) {
		t.Fatalf("expected ErrNameLong, got %v", err)
	}
}
