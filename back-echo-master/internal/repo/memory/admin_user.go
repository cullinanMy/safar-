package memory

import (
	"context"
	"sort"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

func (r *AdminRepository) UserDetail(_ context.Context, id uuid.UUID, limit int) (entity.AdminUserDetail, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	p, ok := r.s.profiles[id]
	if !ok {
		return entity.AdminUserDetail{}, repo.ErrNotFound
	}
	d := entity.AdminUserDetail{Profile: p, Ratings: []entity.AdminUserRating{}, Listings: []entity.AdminUserListing{}, Reports: []entity.AdminUserReport{}}
	ref := func(pid uuid.UUID) entity.PersonRef {
		q := r.s.profiles[pid]
		return entity.PersonRef{ID: q.ID, FirstName: q.FirstName, Username: q.Username, TelegramID: q.TelegramID, Role: q.Role}
	}
	own := map[uuid.UUID]bool{}
	for _, l := range r.s.listings {
		if l.OwnerID != id {
			continue
		}
		own[l.ID] = true
		d.Stats.ListingsTotal++
		if l.Status == entity.ListingActive {
			d.Stats.ListingsActive++
		}
		if l.CloseReason == entity.CloseFoundSafar {
			d.Stats.FoundViaSafar++
		}
		d.Listings = append(d.Listings, entity.AdminUserListing{ID: l.ID, Kind: l.Kind, FromRegion: l.FromRegion, ToRegion: l.ToRegion, FromDistrict: l.FromDistrict, ToDistrict: l.ToDistrict,
			DepartsAt: l.DepartsAt, Seats: l.Seats, Price: l.Price, Status: l.Status, CloseReason: string(l.CloseReason), CreatedAt: l.CreatedAt})
	}
	sort.Slice(d.Listings, func(i, j int) bool { return d.Listings[i].CreatedAt.After(d.Listings[j].CreatedAt) })
	for _, c := range r.s.contacts {
		if own[c.listingID] {
			d.Stats.ContactsReceived++
		}
		if c.viewerID == id {
			d.Stats.ContactsMade++
		}
	}
	var sum int
	for _, x := range r.s.ratings {
		if x.FromProfileID == id {
			d.Stats.RatingsGiven++
		}
		if x.ToProfileID != id {
			continue
		}
		d.Stats.RatingCount++
		sum += x.Stars
		for _, tg := range x.Tags {
			if tg == entity.TagNoShow {
				d.Stats.NoShows++
			}
		}
		item := entity.AdminUserRating{ID: x.ID, Stars: x.Stars, Tags: append([]string{}, x.Tags...), Comment: x.Comment, CreatedAt: x.CreatedAt, From: ref(x.FromProfileID)}
		if x.ListingID != nil {
			if l, ok := r.s.listings[*x.ListingID]; ok {
				t := l.DepartsAt
				item.FromRegion, item.ToRegion, item.DepartsAt = l.FromRegion, l.ToRegion, &t
			}
		}
		d.Ratings = append(d.Ratings, item)
	}
	if d.Stats.RatingCount > 0 {
		d.Stats.Rating = float64(sum) / float64(d.Stats.RatingCount)
	}
	sort.Slice(d.Ratings, func(i, j int) bool { return d.Ratings[i].CreatedAt.After(d.Ratings[j].CreatedAt) })
	for _, x := range r.s.reports {
		if x.ReporterID == id {
			d.Stats.ReportsBy++
		}
		if x.TargetID != id {
			continue
		}
		d.Stats.ReportsAgainst++
		d.Reports = append(d.Reports, entity.AdminUserReport{ID: x.ID, Reason: x.Reason, Comment: x.Comment, Status: x.Status, CreatedAt: x.CreatedAt, Reporter: ref(x.ReporterID)})
	}
	sort.Slice(d.Reports, func(i, j int) bool { return d.Reports[i].CreatedAt.After(d.Reports[j].CreatedAt) })
	for invitee, inviter := range r.s.invitedBy {
		if inviter == id {
			d.Stats.Invited++
		}
		if invitee == id {
			pr := ref(inviter)
			d.Inviter = &pr
		}
	}
	for _, sh := range r.s.shares {
		if own[sh.listing] {
			d.Stats.Shares++
		}
	}
	for _, m := range r.s.inbox {
		if m.Direction == entity.SupportIn && m.TelegramID == p.TelegramID {
			d.Stats.Messages++
		}
	}
	if len(d.Ratings) > limit {
		d.Ratings = d.Ratings[:limit]
	}
	if len(d.Listings) > limit {
		d.Listings = d.Listings[:limit]
	}
	if len(d.Reports) > limit {
		d.Reports = d.Reports[:limit]
	}
	return d, nil
}
