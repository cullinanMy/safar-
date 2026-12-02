package memory

import (
	"context"
	"sort"
	"time"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
)

func (s *Store) Inbox() *InboxRepository { return &InboxRepository{s} }

type InboxRepository struct{ s *Store }

func (r *InboxRepository) Add(_ context.Context, m entity.SupportMessage) (entity.SupportMessage, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	m.ID = int64(len(r.s.inbox) + 1)
	m.CreatedAt = time.Now()
	r.s.inbox = append(r.s.inbox, m)
	return m, nil
}

func (r *InboxRepository) Threads(_ context.Context, limit int) ([]entity.SupportThread, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	byChat := map[int64]*entity.SupportThread{}
	for _, m := range r.s.inbox {
		t := byChat[m.TelegramID]
		if t == nil {
			t = &entity.SupportThread{TelegramID: m.TelegramID}
			byChat[m.TelegramID] = t
		}
		t.LastText, t.LastDirection, t.LastAt = m.Text, m.Direction, m.CreatedAt
		if m.Direction == entity.SupportIn && m.ReadAt == nil {
			t.Unread++
		}
	}
	out := make([]entity.SupportThread, 0, len(byChat))
	for _, t := range byChat {
		for _, p := range r.s.profiles {
			if p.TelegramID == t.TelegramID {
				id := p.ID
				t.ProfileID, t.FirstName, t.LastName, t.Username, t.Phone, t.Role, t.Blocked = &id, p.FirstName, p.LastName, p.Username, p.Phone, p.Role, p.Blocked()
			}
		}
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		if (out[i].Unread > 0) != (out[j].Unread > 0) {
			return out[i].Unread > 0
		}
		return out[i].LastAt.After(out[j].LastAt)
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *InboxRepository) Messages(_ context.Context, telegramID int64, limit int) ([]entity.SupportMessage, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	out := []entity.SupportMessage{}
	for _, m := range r.s.inbox {
		if m.TelegramID == telegramID {
			out = append(out, m)
		}
	}
	if len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out, nil
}

func (r *InboxRepository) MarkRead(_ context.Context, telegramID int64) (int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var n int64
	now := time.Now()
	for i := range r.s.inbox {
		m := &r.s.inbox[i]
		if m.TelegramID == telegramID && m.Direction == entity.SupportIn && m.ReadAt == nil {
			m.ReadAt = &now
			n++
		}
	}
	return n, nil
}

func (r *InboxRepository) Unread(_ context.Context) (int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var n int64
	for _, m := range r.s.inbox {
		if m.Direction == entity.SupportIn && m.ReadAt == nil {
			n++
		}
	}
	return n, nil
}
