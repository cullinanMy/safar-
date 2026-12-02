package memory

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
)

func (s *Store) Notifications() *NotificationRepository { return &NotificationRepository{s} }

type NotificationRepository struct{ s *Store }

func (r *NotificationRepository) Create(_ context.Context, n entity.Notification) (entity.Notification, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	n.CreatedAt = time.Now().UTC()
	r.s.notes = append(r.s.notes, n)
	return n, nil
}

func (r *NotificationRepository) List(_ context.Context, profileID uuid.UUID, limit, offset int) ([]entity.Notification, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var all []entity.Notification
	for i := len(r.s.notes) - 1; i >= 0; i-- {
		if r.s.notes[i].ProfileID == profileID {
			all = append(all, r.s.notes[i])
		}
	}
	if offset > len(all) {
		offset = len(all)
	}
	end := min(offset+limit, len(all))
	return append([]entity.Notification{}, all[offset:end]...), nil
}

func (r *NotificationRepository) CountUnread(_ context.Context, profileID uuid.UUID) (int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var n int64
	for _, x := range r.s.notes {
		if x.ProfileID == profileID && x.ReadAt == nil {
			n++
		}
	}
	return n, nil
}

func (r *NotificationRepository) MarkRead(_ context.Context, id, profileID uuid.UUID) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	for i, x := range r.s.notes {
		if x.ID == id && x.ProfileID == profileID && x.ReadAt == nil {
			now := time.Now().UTC()
			r.s.notes[i].ReadAt = &now
			return true, nil
		}
	}
	return false, nil
}

func (r *NotificationRepository) MarkAllRead(_ context.Context, profileID uuid.UUID) (int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var n int64
	now := time.Now().UTC()
	for i, x := range r.s.notes {
		if x.ProfileID == profileID && x.ReadAt == nil {
			r.s.notes[i].ReadAt = &now
			n++
		}
	}
	return n, nil
}

func (r *NotificationRepository) DeleteOld(_ context.Context) (int64, error) { return 0, nil }
