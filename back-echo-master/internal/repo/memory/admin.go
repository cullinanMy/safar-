package memory

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

func (s *Store) Admin() *AdminRepository { return &AdminRepository{s} }
func (s *Store) Settings() *SettingsRepository {
	return &SettingsRepository{s: s, data: map[string][]byte{}}
}

type AdminRepository struct{ s *Store }

func (r *AdminRepository) Daily(_ context.Context, from, to, departsAfter time.Time) (entity.DailyStats, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	in := func(t time.Time) bool { return !t.Before(from) && t.Before(to) }
	st := entity.DailyStats{From: from, To: to}
	for _, p := range r.s.profiles {
		st.UsersTotal++
		switch p.Role {
		case entity.RoleDriver:
			st.Drivers++
		case entity.RolePassenger:
			st.Passengers++
		}
		if in(p.CreatedAt) {
			st.UsersNew++
			switch p.Role {
			case entity.RoleDriver:
				st.DriversNew++
			case entity.RolePassenger:
				st.PassengersNew++
			}
		}
	}
	for _, l := range r.s.listings {
		if in(l.CreatedAt) {
			if l.Kind == entity.ListingOffer {
				st.OffersNew++
			} else {
				st.RequestsNew++
			}
		}
		if l.CloseReason == entity.CloseFoundSafar && in(l.UpdatedAt) {
			st.FoundViaSafar++
		}
		if l.Status == entity.ListingActive && !l.DepartsAt.Before(departsAfter) {
			if l.Kind == entity.ListingOffer {
				st.OffersActive++
			} else {
				st.RequestsActive++
			}
		}
	}
	for _, c := range r.s.contacts {
		if in(c.at) {
			st.Contacts++
		}
	}
	for _, x := range r.s.ratings {
		if in(x.CreatedAt) {
			st.Ratings++
		}
	}
	st.Misses = int64(len(r.s.misses)) // memory fake keeps no time
	for _, v := range r.s.verifs {
		if v.Status == entity.VerificationPending {
			st.VerificationsPending++
		}
	}
	for _, x := range r.s.reports {
		if x.Status == "open" {
			st.ReportsOpen++
		}
	}
	return st, nil
}

func (r *AdminRepository) Stats(_ context.Context, since, departsAfter time.Time) (entity.AdminStats, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var st entity.AdminStats
	for _, p := range r.s.profiles {
		st.UsersTotal++
		switch p.Role {
		case entity.RoleDriver:
			st.Drivers++
		case entity.RolePassenger:
			st.Passengers++
		}
		if !p.CreatedAt.Before(since) {
			st.UsersNew++
		}
		if p.BlockedAt != nil {
			st.UsersBlocked++
		}
	}
	routes := map[[2]string]int64{}
	for _, l := range r.s.listings {
		st.ListingsTotal++
		if !l.CreatedAt.Before(since) {
			st.ListingsNew++
		}
		if l.Status == entity.ListingActive && !l.DepartsAt.Before(departsAfter) {
			if l.Kind == entity.ListingOffer {
				st.OffersActive++
			} else {
				st.RequestsActive++
			}
		}
		routes[[2]string{l.FromRegion, l.ToRegion}]++
		if l.CloseReason == entity.CloseFoundSafar {
			st.FoundViaSafar++
		}
	}
	for _, x := range r.s.reports {
		if x.Status == "open" {
			st.ReportsOpen++
		}
	}
	for _, v := range r.s.verifs {
		if v.Status == entity.VerificationPending {
			st.VerificationsPending++
		}
	}
	var sum int
	for _, f := range r.s.feedback {
		st.FeedbackTotal++
		sum += f.Rating
	}
	if st.FeedbackTotal > 0 {
		st.RatingAvg = float64(sum) / float64(st.FeedbackTotal)
	}
	for k, n := range routes {
		st.TopRoutes = append(st.TopRoutes, entity.RouteCount{FromRegion: k[0], ToRegion: k[1], Total: n})
	}
	sort.Slice(st.TopRoutes, func(i, j int) bool { return st.TopRoutes[i].Total > st.TopRoutes[j].Total })
	if len(st.TopRoutes) > 5 {
		st.TopRoutes = st.TopRoutes[:5]
	}
	return st, nil
}

func (r *AdminRepository) ListUsers(_ context.Context, f repo.AdminUserFilter) ([]entity.AdminUser, int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var all []entity.AdminUser
	for _, p := range r.s.profiles {
		if f.Role != "" && string(p.Role) != f.Role {
			continue
		}
		if f.OnlyBlocked && !p.Blocked() {
			continue
		}
		if q := strings.ToLower(f.Search); q != "" &&
			!strings.Contains(strings.ToLower(p.FirstName+" "+p.LastName+" "+p.Username), q) &&
			!strings.Contains(p.Phone, q) && strconv.FormatInt(p.TelegramID, 10) != q {
			continue
		}
		var n int64
		for _, l := range r.s.listings {
			if l.OwnerID == p.ID {
				n++
			}
		}
		all = append(all, entity.AdminUser{Profile: p, ListingsCount: n})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].CreatedAt.After(all[j].CreatedAt) })
	return page(all, f.Offset, f.Limit), int64(len(all)), nil
}

func (r *AdminRepository) SetBlocked(_ context.Context, id uuid.UUID, blocked bool, reason string) (entity.Profile, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	p, ok := r.s.profiles[id]
	if !ok {
		return entity.Profile{}, repo.ErrNotFound
	}
	if blocked && p.BlockedAt == nil {
		now := time.Now().UTC()
		p.BlockedAt = &now
	} else if !blocked {
		p.BlockedAt = nil
	}
	p.BlockedReason = ""
	if blocked {
		p.BlockedReason = reason
	}
	r.s.profiles[id] = p
	return p, nil
}

func (r *AdminRepository) ListListings(_ context.Context, f repo.AdminListingFilter) ([]entity.AdminListing, int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var all []entity.AdminListing
	for _, l := range r.s.listings {
		if !f.DayFrom.IsZero() && (l.DepartsAt.Before(f.DayFrom) || !l.DepartsAt.Before(f.DayTo)) {
			continue
		}
		if (f.Kind != "" && string(l.Kind) != f.Kind) || (f.Status != "" && string(l.Status) != f.Status && "closed:"+string(l.CloseReason) != f.Status) {
			continue
		}
		p := r.s.profiles[l.OwnerID]
		if q := strings.ToLower(f.Search); q != "" && !strings.Contains(l.Phone, q) &&
			!strings.Contains(strings.ToLower(p.FirstName+" "+p.Username), q) {
			continue
		}
		all = append(all, entity.AdminListing{Listing: r.s.Listings().withOwner(l), OwnerBlocked: p.BlockedAt != nil})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].CreatedAt.After(all[j].CreatedAt) })
	return page(all, f.Offset, f.Limit), int64(len(all)), nil
}

func (r *AdminRepository) ListingAudience(_ context.Context, listingID uuid.UUID) (entity.ListingAudience, error) {
	return r.s.audience(listingID), nil
}

func (r *AdminRepository) CloseListing(_ context.Context, id uuid.UUID) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	l, ok := r.s.listings[id]
	if !ok || l.Status != entity.ListingActive {
		return false, nil
	}
	l.Status, l.CloseReason = entity.ListingClosed, entity.CloseAdmin
	r.s.listings[id] = l
	return true, nil
}

func (r *AdminRepository) SearchMisses(_ context.Context, since time.Time) ([]entity.SearchMiss, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	type key struct{ k, f, fd, t, td string }
	agg := map[key]*entity.SearchMiss{}
	for _, m := range r.s.misses {
		k := key{string(m.Kind), m.FromRegion, m.FromDistrict, m.ToRegion, m.ToDistrict}
		if agg[k] == nil {
			agg[k] = &entity.SearchMiss{Kind: m.Kind, FromRegion: m.FromRegion, ToRegion: m.ToRegion, FromDistrict: m.FromDistrict, ToDistrict: m.ToDistrict}
		}
		agg[k].Searches++
		agg[k].People++
	}
	out := make([]entity.SearchMiss, 0, len(agg))
	for _, v := range agg {
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Searches > out[j].Searches })
	_ = since
	return out, nil
}

func (r *AdminRepository) Reports(_ context.Context, status string, limit, offset int) ([]entity.AdminReport, int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var all []entity.AdminReport
	for _, x := range r.s.reports {
		if status != "" && x.Status != status {
			continue
		}
		rp, tp := r.s.profiles[x.ReporterID], r.s.profiles[x.TargetID]
		var count int64
		for _, y := range r.s.reports {
			if y.TargetID == x.TargetID {
				count++
			}
		}
		all = append(all, entity.AdminReport{Report: x, ReporterName: rp.FirstName, ReporterTelegramID: rp.TelegramID,
			TargetName: tp.FirstName, TargetUsername: tp.Username, TargetTelegramID: tp.TelegramID, TargetPhone: tp.Phone,
			TargetRole: tp.Role, TargetBlocked: tp.BlockedAt != nil, TargetReports: count})
	}
	sort.SliceStable(all, func(i, j int) bool {
		if (all[i].Status == "open") != (all[j].Status == "open") {
			return all[i].Status == "open"
		}
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})
	return page(all, offset, limit), int64(len(all)), nil
}

func (r *AdminRepository) ResolveReport(_ context.Context, id uuid.UUID) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	for i, x := range r.s.reports {
		if x.ID == id && x.Status == "open" {
			now := time.Now()
			x.Status, x.ResolvedAt = "resolved", &now
			r.s.reports[i] = x
			return true, nil
		}
	}
	return false, nil
}

func (r *AdminRepository) ListFeedback(_ context.Context, rating, limit, offset int) ([]entity.AdminFeedback, int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var all []entity.AdminFeedback
	for _, f := range r.s.feedback {
		if rating != 0 && f.Rating != rating {
			continue
		}
		p := r.s.profiles[f.ProfileID]
		all = append(all, entity.AdminFeedback{Feedback: f, AuthorName: p.FirstName, AuthorUsername: p.Username, AuthorTelegramID: p.TelegramID, AuthorRole: p.Role})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].CreatedAt.After(all[j].CreatedAt) })
	return page(all, offset, limit), int64(len(all)), nil
}

func (r *AdminRepository) Recipients(_ context.Context, role string) ([]entity.BroadcastRecipient, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var out []entity.BroadcastRecipient
	for _, p := range r.s.profiles {
		if p.BlockedAt == nil && (role == "" || string(p.Role) == role) {
			out = append(out, entity.BroadcastRecipient{ProfileID: p.ID, TelegramID: p.TelegramID, LanguageCode: p.LanguageCode})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TelegramID < out[j].TelegramID })
	return out, nil
}

func page[T any](items []T, offset, limit int) []T {
	if offset >= len(items) {
		return []T{}
	}
	end := offset + limit
	if limit <= 0 || end > len(items) {
		end = len(items)
	}
	return items[offset:end]
}

type SettingsRepository struct {
	s    *Store
	data map[string][]byte
}

func (r *SettingsRepository) Get(_ context.Context, key string) ([]byte, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	v, ok := r.data[key]
	if !ok {
		return nil, repo.ErrNotFound
	}
	return v, nil
}

func (r *SettingsRepository) Set(_ context.Context, key string, value []byte) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	r.data[key] = append([]byte{}, value...)
	return nil
}

func (r *AdminRepository) NoShows(_ context.Context, since time.Time, minCount int64) ([]entity.NoShowAlert, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	counts := map[uuid.UUID]int64{}
	for _, x := range r.s.ratings {
		if x.CreatedAt.Before(since) {
			continue
		}
		for _, t := range x.Tags {
			if t == entity.TagNoShow {
				counts[x.ToProfileID]++
			}
		}
	}
	out := []entity.NoShowAlert{}
	for id, n := range counts {
		if n >= minCount {
			p := r.s.profiles[id]
			out = append(out, entity.NoShowAlert{ProfileID: id, FirstName: p.FirstName, LastName: p.LastName, Username: p.Username, Role: p.Role, Total: n})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Total > out[j].Total })
	return out, nil
}

func (r *AdminRepository) Shares(_ context.Context, since time.Time) (entity.ShareStats, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	st := entity.ShareStats{Total: int64(len(r.s.shares))}
	people := map[uuid.UUID]bool{}
	per := map[uuid.UUID]int64{}
	for _, x := range r.s.shares {
		people[x.profile] = true
		if !x.at.Before(since) {
			st.Recent++
			per[x.listing]++
		}
	}
	st.Sharers = int64(len(people))
	for id, n := range per {
		l := r.s.listings[id]
		p := r.s.profiles[l.OwnerID]
		st.Top = append(st.Top, entity.SharedListing{ListingID: id, Kind: l.Kind, FromRegion: l.FromRegion, ToRegion: l.ToRegion, OwnerName: p.FirstName, OwnerUser: p.Username, Shares: n})
	}
	sort.Slice(st.Top, func(i, j int) bool { return st.Top[i].Shares > st.Top[j].Shares })
	return st, nil
}

func (r *AdminRepository) SharesInRange(_ context.Context, from, to time.Time) (int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var n int64
	for _, x := range r.s.shares {
		if !x.at.Before(from) && x.at.Before(to) {
			n++
		}
	}
	return n, nil
}

func (r *AdminRepository) FreeDrivers(_ context.Context, now, since time.Time) (entity.FreeDriverStats, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	st := entity.FreeDriverStats{MarksTotal: int64(len(r.s.availLog))}
	byRegion := map[string]int64{}
	for id, a := range r.s.avail {
		p := r.s.profiles[id]
		if a.Until.After(now) && p.Role == entity.RoleDriver && !p.Blocked() {
			st.FreeNow++
			byRegion[a.Region]++
		}
	}
	for reg, n := range byRegion {
		st.ByRegion = append(st.ByRegion, entity.RegionCount{Region: reg, Total: n})
	}
	sort.Slice(st.ByRegion, func(i, j int) bool { return st.ByRegion[i].Total > st.ByRegion[j].Total })
	people := map[uuid.UUID]bool{}
	for _, m := range r.s.availLog {
		if !m.at.Before(since) {
			st.MarksRecent++
			people[m.profile] = true
		}
	}
	st.DriversRecent = int64(len(people))
	for _, o := range r.s.availOut {
		if o.at.Before(since) {
			continue
		}
		switch o.outcome {
		case "found_safar":
			st.FoundSafarRecent++
		case "found_other":
			st.FoundOtherRecent++
		case "busy":
			st.BusyRecent++
		}
	}
	for _, c := range r.s.availCont {
		if !c.at.Before(since) {
			st.CallsRecent++
		}
	}
	return st, nil
}

func (r *AdminRepository) FreeDriversInRange(_ context.Context, from, to time.Time) (int64, int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var marks int64
	people := map[uuid.UUID]bool{}
	for _, m := range r.s.availLog {
		if !m.at.Before(from) && m.at.Before(to) {
			marks++
			people[m.profile] = true
		}
	}
	return marks, int64(len(people)), nil
}

// audience is shared by the admin panel and the owner's view.
func (s *Store) audience(listingID uuid.UUID) entity.ListingAudience {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := func(id uuid.UUID, at time.Time, n int) entity.AudienceEntry {
		p := s.profiles[id]
		return entity.AudienceEntry{ProfileID: id, FirstName: p.FirstName, LastName: p.LastName, Username: p.Username, TelegramID: p.TelegramID, At: at, Count: n}
	}
	out := entity.ListingAudience{Viewers: []entity.AudienceEntry{}, Contacts: []entity.AudienceEntry{}}
	for _, v := range s.views {
		if v.listingID == listingID {
			out.Viewers = append(out.Viewers, entry(v.viewerID, v.last, v.count))
			out.ViewersTotal++
			out.Opens += int64(v.count)
		}
	}
	for _, c := range s.contacts {
		if c.listingID == listingID {
			out.Contacts = append(out.Contacts, entry(c.viewerID, c.at, 1))
			out.ContactsTotal++
		}
	}
	sort.Slice(out.Viewers, func(i, j int) bool { return out.Viewers[i].At.After(out.Viewers[j].At) })
	sort.Slice(out.Contacts, func(i, j int) bool { return out.Contacts[i].At.After(out.Contacts[j].At) })
	return out
}
