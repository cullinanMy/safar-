package memory

import (
	"context"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

func (s *Store) RecurringTrips() *RecurringTripRepository { return &RecurringTripRepository{s} }

type RecurringTripRepository struct{ s *Store }

func day(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (r *RecurringTripRepository) Create(_ context.Context, t entity.RecurringTrip) (entity.RecurringTrip, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if r.s.recurring == nil {
		r.s.recurring = map[uuid.UUID]entity.RecurringTrip{}
	}
	t.Active = true
	t.CreatedAt = time.Now()
	r.s.recurring[t.ID] = t
	return t, nil
}

func (r *RecurringTripRepository) ListByOwner(_ context.Context, ownerID uuid.UUID) ([]entity.RecurringTrip, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	out := []entity.RecurringTrip{}
	for _, t := range r.s.recurring {
		if t.OwnerID == ownerID {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (r *RecurringTripRepository) Get(_ context.Context, id uuid.UUID) (entity.RecurringTrip, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	t, ok := r.s.recurring[id]
	if !ok {
		return entity.RecurringTrip{}, repo.ErrNotFound
	}
	return t, nil
}

func (r *RecurringTripRepository) CountByOwner(ctx context.Context, ownerID uuid.UUID) (int64, error) {
	list, _ := r.ListByOwner(ctx, ownerID)
	return int64(len(list)), nil
}

func (r *RecurringTripRepository) SetActive(_ context.Context, id, ownerID uuid.UUID, active bool) (entity.RecurringTrip, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	t, ok := r.s.recurring[id]
	if !ok || t.OwnerID != ownerID {
		return entity.RecurringTrip{}, repo.ErrNotFound
	}
	t.Active = active
	r.s.recurring[id] = t
	return t, nil
}

func (r *RecurringTripRepository) Delete(_ context.Context, id, ownerID uuid.UUID) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	t, ok := r.s.recurring[id]
	if !ok || t.OwnerID != ownerID {
		return false, nil
	}
	delete(r.s.recurring, id)
	return true, nil
}

func (r *RecurringTripRepository) ToAsk(_ context.Context, tripDate time.Time, weekdayBit int) ([]entity.RecurringAsk, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	d := day(tripDate)
	out := []entity.RecurringAsk{}
	for _, t := range r.s.recurring {
		p, ok := r.s.profiles[t.OwnerID]
		if !t.Active || t.Weekdays&weekdayBit == 0 || (t.AskedFor != nil && !t.AskedFor.Before(d)) {
			continue
		}
		if !ok || p.Blocked() || p.TelegramID == 0 || p.Role.WatchKind() == t.Kind {
			// rol mos emas: haydovchi safarini (offer) faqat haydovchi beradi
			continue
		}
		out = append(out, entity.RecurringAsk{ID: t.ID, TelegramID: p.TelegramID, LanguageCode: p.LanguageCode})
	}
	return out, nil
}

func (r *RecurringTripRepository) MarkAsked(_ context.Context, id uuid.UUID, tripDate time.Time) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	t, ok := r.s.recurring[id]
	d := day(tripDate)
	if !ok || (t.AskedFor != nil && !t.AskedFor.Before(d)) {
		return false, nil
	}
	t.AskedFor = &d
	r.s.recurring[id] = t
	return true, nil
}

func (r *RecurringTripRepository) Confirm(_ context.Context, id, ownerID uuid.UUID, tripDate time.Time) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	t, ok := r.s.recurring[id]
	d := day(tripDate)
	if !ok || t.OwnerID != ownerID || !t.Active || t.AskedFor == nil || !t.AskedFor.Equal(d) || (t.ConfirmedFor != nil && !t.ConfirmedFor.Before(d)) {
		return false, nil
	}
	t.ConfirmedFor = &d
	r.s.recurring[id] = t
	return true, nil
}

func (r *RecurringTripRepository) ToPost(_ context.Context) ([]entity.RecurringTrip, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	out := []entity.RecurringTrip{}
	for _, t := range r.s.recurring {
		if t.ConfirmedFor != nil && (t.PostedFor == nil || t.PostedFor.Before(*t.ConfirmedFor)) {
			out = append(out, t)
		}
	}
	return out, nil
}

func (r *RecurringTripRepository) MarkPosted(_ context.Context, id uuid.UUID, tripDate time.Time) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	t, ok := r.s.recurring[id]
	d := day(tripDate)
	if !ok || (t.PostedFor != nil && !t.PostedFor.Before(d)) {
		return false, nil
	}
	t.PostedFor = &d
	r.s.recurring[id] = t
	return true, nil
}
