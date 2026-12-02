package memory

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

func (s *Store) Verifications() *VerificationRepository { return &VerificationRepository{s} }
func (s *Store) Subscriptions() *SubscriptionRepository { return &SubscriptionRepository{s} }

type VerificationRepository struct{ s *Store }

func (r *VerificationRepository) find(pred func(entity.Verification) bool) (int, bool) {
	for i := len(r.s.verifs) - 1; i >= 0; i-- { // newest first
		if pred(r.s.verifs[i]) {
			return i, true
		}
	}
	return -1, false
}

func isOpen(v entity.Verification) bool {
	return v.Status == entity.VerificationDraft || v.Status == entity.VerificationPending
}

func (r *VerificationRepository) Open(_ context.Context, profileID uuid.UUID) (entity.Verification, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if i, ok := r.find(func(v entity.Verification) bool { return v.ProfileID == profileID && isOpen(v) }); ok {
		return r.s.verifs[i], nil
	}
	return entity.Verification{}, repo.ErrNotFound
}

func (r *VerificationRepository) Latest(_ context.Context, profileID uuid.UUID) (entity.Verification, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if i, ok := r.find(func(v entity.Verification) bool { return v.ProfileID == profileID }); ok {
		return r.s.verifs[i], nil
	}
	return entity.Verification{}, repo.ErrNotFound
}

func (r *VerificationRepository) Get(_ context.Context, id uuid.UUID) (entity.Verification, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if i, ok := r.find(func(v entity.Verification) bool { return v.ID == id }); ok {
		return r.s.verifs[i], nil
	}
	return entity.Verification{}, repo.ErrNotFound
}

func (r *VerificationRepository) Create(_ context.Context, id, profileID uuid.UUID) (entity.Verification, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	v := entity.Verification{ID: id, ProfileID: profileID, Status: entity.VerificationDraft, FileIDs: []string{}, CreatedAt: time.Now().UTC()}
	r.s.verifs = append(r.s.verifs, v)
	return v, nil
}

func (r *VerificationRepository) AddFile(_ context.Context, id uuid.UUID, fileID string) (entity.Verification, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	i, ok := r.find(func(v entity.Verification) bool { return v.ID == id && v.Status == entity.VerificationDraft })
	if !ok {
		return entity.Verification{}, repo.ErrNotFound
	}
	r.s.verifs[i].FileIDs = append(append([]string{}, r.s.verifs[i].FileIDs...), fileID)
	return r.s.verifs[i], nil
}

func (r *VerificationRepository) Submit(_ context.Context, id uuid.UUID) (entity.Verification, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	i, ok := r.find(func(v entity.Verification) bool { return v.ID == id && v.Status == entity.VerificationDraft })
	if !ok {
		return entity.Verification{}, repo.ErrNotFound
	}
	now := time.Now().UTC()
	r.s.verifs[i].Status, r.s.verifs[i].SubmittedAt = entity.VerificationPending, &now
	return r.s.verifs[i], nil
}

func (r *VerificationRepository) CancelDraft(_ context.Context, profileID uuid.UUID) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	kept := r.s.verifs[:0]
	removed := false
	for _, v := range r.s.verifs {
		if v.ProfileID == profileID && v.Status == entity.VerificationDraft {
			removed = true
			continue
		}
		kept = append(kept, v)
	}
	r.s.verifs = kept
	return removed, nil
}

func (r *VerificationRepository) Review(_ context.Context, id uuid.UUID, status entity.VerificationStatus, reason string) (entity.Verification, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	i, ok := r.find(func(v entity.Verification) bool { return v.ID == id && v.Status == entity.VerificationPending })
	if !ok {
		return entity.Verification{}, repo.ErrNotFound
	}
	now := time.Now().UTC()
	r.s.verifs[i].Status, r.s.verifs[i].RejectReason, r.s.verifs[i].ReviewedAt = status, reason, &now
	r.s.verifs[i].PhotosCount = len(r.s.verifs[i].FileIDs)
	return r.s.verifs[i], nil
}

// Verifications for the admin fake.
func (r *AdminRepository) Verifications(_ context.Context, status entity.VerificationStatus, limit, offset int) ([]entity.AdminVerification, int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var all []entity.AdminVerification
	for i := len(r.s.verifs) - 1; i >= 0; i-- {
		v := r.s.verifs[i]
		if v.Status != status {
			continue
		}
		p := r.s.profiles[v.ProfileID]
		all = append(all, entity.AdminVerification{Verification: v, FirstName: p.FirstName, LastName: p.LastName, Username: p.Username,
			TelegramID: p.TelegramID, Phone: p.Phone, CarBrand: p.CarBrand, CarModel: p.CarModel, Verified: p.Verified, Licensed: p.Licensed})
	}
	total := int64(len(all))
	if offset > len(all) {
		offset = len(all)
	}
	end := offset + limit
	if end > len(all) {
		end = len(all)
	}
	return all[offset:end], total, nil
}

type storedFile struct {
	contentType string
	data        []byte
	encrypted   bool
	verifID     uuid.UUID
}

func (r *VerificationRepository) SaveFile(_ context.Context, id, verificationID uuid.UUID, contentType string, data []byte, encrypted bool) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if r.s.vfiles == nil {
		r.s.vfiles = map[uuid.UUID]storedFile{}
	}
	r.s.vfiles[id] = storedFile{contentType, append([]byte{}, data...), encrypted, verificationID}
	return nil
}

func (r *VerificationRepository) GetFile(_ context.Context, id uuid.UUID) ([]byte, string, bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	f, ok := r.s.vfiles[id]
	if !ok {
		return nil, "", false, repo.ErrNotFound
	}
	return f.data, f.contentType, f.encrypted, nil
}

func (r *VerificationRepository) PurgeFiles(_ context.Context, verificationID uuid.UUID) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	for id, f := range r.s.vfiles {
		if f.verifID == verificationID {
			delete(r.s.vfiles, id)
		}
	}
	for i := range r.s.verifs {
		if r.s.verifs[i].ID == verificationID {
			r.s.verifs[i].PhotosCount = len(r.s.verifs[i].FileIDs)
			r.s.verifs[i].FileIDs = []string{}
		}
	}
	return nil
}

func (r *VerificationRepository) DeleteStaleDrafts(_ context.Context) (int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var n int64
	kept := r.s.verifs[:0]
	for _, v := range r.s.verifs {
		if v.Status == entity.VerificationDraft && time.Since(v.CreatedAt) > 14*24*time.Hour {
			n++
			for id, f := range r.s.vfiles {
				if f.verifID == v.ID {
					delete(r.s.vfiles, id)
				}
			}
			continue
		}
		kept = append(kept, v)
	}
	r.s.verifs = kept
	return n, nil
}

func (r *VerificationRepository) RemoveFile(_ context.Context, verificationID uuid.UUID, ref string) (entity.Verification, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	i, ok := r.find(func(v entity.Verification) bool {
		return v.ID == verificationID && v.Status == entity.VerificationDraft
	})
	if !ok {
		return entity.Verification{}, repo.ErrNotFound
	}
	kept := []string{}
	for _, f := range r.s.verifs[i].FileIDs {
		if f != ref {
			kept = append(kept, f)
		}
	}
	r.s.verifs[i].FileIDs = kept
	if id, ok := strings.CutPrefix(ref, "db:"); ok {
		if fid, err := uuid.Parse(id); err == nil {
			delete(r.s.vfiles, fid)
		}
	}
	return r.s.verifs[i], nil
}

type SubscriptionRepository struct{ s *Store }

func (r *SubscriptionRepository) List(_ context.Context, profileID uuid.UUID) ([]entity.Subscription, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	out := []entity.Subscription{}
	for _, s := range r.s.subs {
		if s.ProfileID == profileID {
			out = append(out, s)
		}
	}
	return out, nil
}

func (r *SubscriptionRepository) Count(ctx context.Context, profileID uuid.UUID) (int64, error) {
	items, _ := r.List(ctx, profileID)
	return int64(len(items)), nil
}

func (r *SubscriptionRepository) Create(_ context.Context, sub entity.Subscription) (entity.Subscription, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	for _, s := range r.s.subs {
		if s.ProfileID == sub.ProfileID && s.Kind == sub.Kind && s.FromRegion == sub.FromRegion && s.ToRegion == sub.ToRegion {
			return s, nil
		}
	}
	sub.CreatedAt = time.Now().UTC()
	r.s.subs = append(r.s.subs, sub)
	return sub, nil
}

func (r *SubscriptionRepository) Delete(_ context.Context, id, profileID uuid.UUID) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	for i, s := range r.s.subs {
		if s.ID == id && s.ProfileID == profileID {
			r.s.subs = append(r.s.subs[:i], r.s.subs[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func (r *SubscriptionRepository) Subscribers(_ context.Context, kind entity.ListingKind, fromRegion, toRegion string, excludeOwner uuid.UUID) ([]entity.Subscriber, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	out := []entity.Subscriber{}
	for _, s := range r.s.subs {
		if s.Kind != kind || s.FromRegion != fromRegion || s.ToRegion != toRegion || s.ProfileID == excludeOwner {
			continue
		}
		p, ok := r.s.profiles[s.ProfileID]
		if !ok || p.Blocked() || p.TelegramID == 0 || p.Role.WatchKind() != s.Kind {
			continue
		}
		out = append(out, entity.Subscriber{ProfileID: p.ID, TelegramID: p.TelegramID, LanguageCode: p.LanguageCode})
	}
	return out, nil
}

// RawVerificationFile is what sits in the fake store (tests check encryption at rest).
type RawVerificationFile struct {
	Data      []byte
	Encrypted bool
}

func (s *Store) RawVerificationFiles() []RawVerificationFile {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []RawVerificationFile{}
	for _, f := range s.vfiles {
		out = append(out, RawVerificationFile{Data: f.data, Encrypted: f.encrypted})
	}
	return out
}
