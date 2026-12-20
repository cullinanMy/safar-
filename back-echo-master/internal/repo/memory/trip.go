package memory

import (
	"context"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

type view struct {
	listingID, viewerID uuid.UUID
	first, last         time.Time
	count               int
}

type contact struct {
	listingID, viewerID uuid.UUID
	at                  time.Time
}

func (s *Store) Trips() *TripRepository     { return &TripRepository{s} }
func (s *Store) Reports() *ReportRepository { return &ReportRepository{s} }

type TripRepository struct{ s *Store }

func (r *TripRepository) FollowupDue(_ context.Context, before, notOlderThan time.Time) ([]entity.FollowupDue, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var out []entity.FollowupDue
	for _, l := range r.s.listings {
		if l.Status != entity.ListingActive || l.FollowupSentAt != nil || !l.DepartsAt.Before(before) || !l.DepartsAt.After(notOlderThan) {
			continue
		}
		p := r.s.profiles[l.OwnerID]
		if !roleFits(p, l.Kind) {
			continue
		}
		out = append(out, entity.FollowupDue{ID: l.ID, OwnerID: l.OwnerID, Kind: l.Kind, FromRegion: l.FromRegion, ToRegion: l.ToRegion,
			DepartsAt: l.DepartsAt, OwnerTelegram: p.TelegramID, OwnerLanguage: p.LanguageCode})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DepartsAt.Before(out[j].DepartsAt) })
	return out, nil
}

func (r *TripRepository) MarkFollowupSent(_ context.Context, id uuid.UUID) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if l, ok := r.s.listings[id]; ok {
		now := time.Now()
		l.FollowupSentAt = &now
		r.s.listings[id] = l
	}
	return nil
}

func (r *TripRepository) Expire(_ context.Context, before time.Time) ([]entity.Listing, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var out []entity.Listing
	for id, l := range r.s.listings {
		if l.Status == entity.ListingActive && l.DepartsAt.Before(before) {
			l.Status, l.CloseReason = entity.ListingClosed, entity.CloseExpired
			r.s.listings[id] = l
			out = append(out, l)
		}
	}
	return out, nil
}

func (r *TripRepository) RecordContact(_ context.Context, listingID, viewerID uuid.UUID) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	for _, c := range r.s.contacts {
		if c.listingID == listingID && c.viewerID == viewerID {
			return false, nil
		}
	}
	r.s.contacts = append(r.s.contacts, contact{listingID, viewerID, time.Now()})
	return true, nil
}

func (r *TripRepository) Counterparts(_ context.Context, listingID, ownerID uuid.UUID, from, to time.Time) ([]entity.Counterpart, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	seen := map[uuid.UUID]bool{}
	var out []entity.Counterpart
	add := func(id uuid.UUID) {
		p, ok := r.s.profiles[id]
		if !ok || id == ownerID || seen[id] || p.BlockedAt != nil {
			return
		}
		seen[id] = true
		out = append(out, entity.Counterpart{ProfileID: id, FirstName: p.FirstName, CarBrand: p.CarBrand, CarModel: p.CarModel, Role: p.Role})
	}
	for _, c := range r.s.contacts {
		if c.listingID == listingID {
			add(c.viewerID)
		}
		if c.viewerID == ownerID {
			if l, ok := r.s.listings[c.listingID]; ok && !l.DepartsAt.Before(from) && !l.DepartsAt.After(to) {
				add(l.OwnerID)
			}
		}
	}
	return out, nil
}

func (r *TripRepository) Rate(_ context.Context, in entity.Rating) (entity.Rating, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	for i, x := range r.s.ratings {
		if x.FromProfileID == in.FromProfileID && x.ListingID != nil && in.ListingID != nil && *x.ListingID == *in.ListingID {
			x.ToProfileID, x.Stars, x.Comment, x.Tags = in.ToProfileID, in.Stars, in.Comment, in.Tags
			r.s.ratings[i] = x
			return x, nil
		}
	}
	in.CreatedAt = time.Now()
	r.s.ratings = append(r.s.ratings, in)
	return in, nil
}

func (r *TripRepository) ProfileRating(_ context.Context, id uuid.UUID) (float64, int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	sum, n := 0, int64(0)
	for _, x := range r.s.ratings {
		if x.ToProfileID == id {
			sum += x.Stars
			n++
		}
	}
	if n == 0 {
		return 0, 0, nil
	}
	return float64(sum) / float64(n), n, nil
}

type ReportRepository struct{ s *Store }

func (r *ReportRepository) Create(_ context.Context, in entity.Report) (entity.Report, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	in.Status, in.CreatedAt = "open", time.Now()
	r.s.reports = append(r.s.reports, in)
	return in, nil
}

func (r *ReportRepository) RecentByReporter(_ context.Context, id uuid.UUID) (int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var n int64
	for _, x := range r.s.reports {
		if x.ReporterID == id {
			n++
		}
	}
	return n, nil
}

func (r *TripRepository) PublicProfile(ctx context.Context, profileID uuid.UUID) (entity.PublicProfile, error) {
	avg, total, _ := r.ProfileRating(ctx, profileID)
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	p, ok := r.s.profiles[profileID]
	if !ok {
		return entity.PublicProfile{}, repo.ErrNotFound
	}
	var trips int64
	for _, l := range r.s.listings {
		if l.OwnerID == profileID && l.CloseReason == entity.CloseFoundSafar {
			trips++
		}
	}
	return entity.PublicProfile{Profile: p, Rating: avg, RatingCount: total, Trips: trips}, nil
}

func (r *TripRepository) RatingTags(_ context.Context, profileID uuid.UUID) ([]entity.TagCount, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	counts := map[string]int64{}
	for _, x := range r.s.ratings {
		if x.ToProfileID == profileID {
			for _, t := range x.Tags {
				counts[t]++
			}
		}
	}
	out := make([]entity.TagCount, 0, len(counts))
	for t, n := range counts {
		out = append(out, entity.TagCount{Tag: t, Total: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Total != out[j].Total {
			return out[i].Total > out[j].Total
		}
		return out[i].Tag < out[j].Tag
	})
	return out, nil
}

type share struct {
	listing, profile uuid.UUID
	at               time.Time
}

func (r *TripRepository) Audience(_ context.Context, listingID uuid.UUID) (entity.ListingAudience, error) {
	return r.s.audience(listingID), nil
}

func (r *TripRepository) RecordView(_ context.Context, listingID, viewerID uuid.UUID) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	now := time.Now()
	for i, v := range r.s.views {
		if v.listingID == listingID && v.viewerID == viewerID {
			r.s.views[i].count++
			r.s.views[i].last = now
			return nil
		}
	}
	r.s.views = append(r.s.views, view{listingID, viewerID, now, now, 1})
	return nil
}

func (r *TripRepository) RecordShare(_ context.Context, listingID, profileID uuid.UUID) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	r.s.shares = append(r.s.shares, share{listingID, profileID, time.Now()})
	return nil
}
