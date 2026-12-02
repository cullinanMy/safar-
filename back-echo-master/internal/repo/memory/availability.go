package memory

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

func (s *Store) Availability() *AvailabilityRepository { return &AvailabilityRepository{s} }

type AvailabilityRepository struct{ s *Store }

func (r *AvailabilityRepository) Set(_ context.Context, a entity.Availability) (entity.Availability, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if r.s.avail == nil {
		r.s.avail = map[uuid.UUID]entity.Availability{}
	}
	a.CreatedAt = time.Now()
	r.s.avail[a.ProfileID] = a
	return a, nil
}

func (r *AvailabilityRepository) Get(_ context.Context, id uuid.UUID) (entity.Availability, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	a, ok := r.s.avail[id]
	if !ok {
		return entity.Availability{}, repo.ErrNotFound
	}
	return a, nil
}

func (r *AvailabilityRepository) Clear(_ context.Context, id uuid.UUID) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	_, ok := r.s.avail[id]
	delete(r.s.avail, id)
	return ok, nil
}

func (r *AvailabilityRepository) ListInRegion(_ context.Context, region string, now time.Time, viewer uuid.UUID) ([]entity.AvailableDriver, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	out := []entity.AvailableDriver{}
	for id, a := range r.s.avail {
		p, ok := r.s.profiles[id]
		if !ok || a.Region != region || !a.Until.After(now) || p.Role != entity.RoleDriver || p.Blocked() || id == viewer {
			continue
		}
		out = append(out, entity.AvailableDriver{Availability: a, FirstName: p.FirstName, Phone: p.Phone, Username: p.Username, CarBrand: p.CarBrand, CarModel: p.CarModel, Gender: p.Gender, Verified: p.Verified, AvatarID: p.AvatarID})
	}
	return out, nil
}

func (r *AvailabilityRepository) Recipients(_ context.Context, region string, now time.Time, ownerID uuid.UUID) ([]entity.AvailableRecipient, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	out := []entity.AvailableRecipient{}
	for id, a := range r.s.avail {
		p, ok := r.s.profiles[id]
		if !ok || a.Region != region || !a.Until.After(now) || p.Role != entity.RoleDriver || p.Blocked() || p.TelegramID == 0 || id == ownerID {
			continue
		}
		out = append(out, entity.AvailableRecipient{ProfileID: id, TelegramID: p.TelegramID, LanguageCode: p.LanguageCode})
	}
	return out, nil
}

func (r *AvailabilityRepository) DeleteExpired(_ context.Context, before time.Time) (int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var n int64
	for id, a := range r.s.avail {
		if a.Until.Before(before) {
			delete(r.s.avail, id)
			n++
		}
	}
	return n, nil
}

type availMark struct {
	profile uuid.UUID
	region  string
	at      time.Time
}

func (r *AvailabilityRepository) Log(_ context.Context, profileID uuid.UUID, region string, _ int) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	r.s.availLog = append(r.s.availLog, availMark{profileID, region, time.Now()})
	return nil
}
