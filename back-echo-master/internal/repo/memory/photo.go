package memory

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

func (s *Store) Photos() *PhotoRepository { return &PhotoRepository{s} }

type PhotoRepository struct{ s *Store }

func (r *PhotoRepository) Create(_ context.Context, p entity.Photo) (entity.Photo, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if r.s.photos == nil {
		r.s.photos = map[uuid.UUID]entity.Photo{}
	}
	r.s.seq++
	p.CreatedAt = time.Unix(r.s.seq, 0)
	r.s.photos[p.ID] = p
	return p, nil
}

func (r *PhotoRepository) Get(_ context.Context, id uuid.UUID) (entity.Photo, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	p, ok := r.s.photos[id]
	if !ok {
		return entity.Photo{}, repo.ErrNotFound
	}
	return p, nil
}

func (r *PhotoRepository) ListByProfile(_ context.Context, profileID uuid.UUID) ([]entity.Photo, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	out := []entity.Photo{}
	for _, p := range r.s.photos {
		if p.ProfileID == profileID {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (r *PhotoRepository) CountByKind(ctx context.Context, profileID uuid.UUID, kind entity.PhotoKind) (int64, error) {
	list, _ := r.ListByProfile(ctx, profileID)
	var n int64
	for _, p := range list {
		if p.Kind == kind {
			n++
		}
	}
	return n, nil
}

func (r *PhotoRepository) Delete(_ context.Context, id, profileID uuid.UUID) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	p, ok := r.s.photos[id]
	if !ok || p.ProfileID != profileID {
		return false, nil
	}
	delete(r.s.photos, id)
	return true, nil
}

func (r *PhotoRepository) DeleteAll(_ context.Context, profileID uuid.UUID) ([]uuid.UUID, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	ids := []uuid.UUID{}
	for id, p := range r.s.photos {
		if p.ProfileID == profileID {
			ids = append(ids, id)
			delete(r.s.photos, id)
		}
	}
	return ids, nil
}

func (r *PhotoRepository) SetAvatar(_ context.Context, profileID uuid.UUID, photoID *uuid.UUID) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	p, ok := r.s.profiles[profileID]
	if !ok {
		return repo.ErrNotFound
	}
	p.AvatarID = photoID
	r.s.profiles[profileID] = p
	return nil
}

// MediaStore is an in-memory media store for tests.
type MediaStore struct {
	mu   sync.Mutex
	data map[string][]byte
}

func NewMediaStore() *MediaStore { return &MediaStore{data: map[string][]byte{}} }

func (m *MediaStore) Put(_ context.Context, key string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = append([]byte{}, data...)
	return nil
}

func (m *MediaStore) Get(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.data[key]
	if !ok {
		return nil, repo.ErrNotFound
	}
	return d, nil
}

func (m *MediaStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

// Len: how many files are stored (tests).
func (m *MediaStore) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.data)
}
