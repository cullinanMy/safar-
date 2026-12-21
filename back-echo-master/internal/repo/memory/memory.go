// Package memory provides in-memory repository fakes for tests.
// It mirrors the Postgres adapters' behavior closely enough for usecase and handler tests.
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

var tashkent = time.FixedZone("Asia/Tashkent", 5*60*60)

type Store struct {
	mu        sync.Mutex
	profiles  map[uuid.UUID]entity.Profile
	listings  map[uuid.UUID]entity.Listing
	feedback  []entity.Feedback
	misses    []repo.SearchMiss
	contacts  []contact
	ratings   []entity.Rating
	reports   []entity.Report
	verifs    []entity.Verification
	subs      []entity.Subscription
	notes     []entity.Notification
	vfiles    map[uuid.UUID]storedFile
	refCodes  map[uuid.UUID]string
	invitedBy map[uuid.UUID]uuid.UUID // invitee -> inviter
	recurring map[uuid.UUID]entity.RecurringTrip
	photos    map[uuid.UUID]entity.Photo
	avail     map[uuid.UUID]entity.Availability
	shares    []share
	views     []view
	availLog  []availMark
	availCont []availContact
	availOut  []availOutcome
	inbox     []entity.SupportMessage
	seq       int64
}

func (s *Store) SearchMisses() *SearchMissRepository { return &SearchMissRepository{s} }

type SearchMissRepository struct{ s *Store }

func (r *SearchMissRepository) Record(_ context.Context, m repo.SearchMiss) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	r.s.misses = append(r.s.misses, m)
	return nil
}

// Misses returns recorded empty searches (tests).
func (s *Store) Misses() []repo.SearchMiss {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]repo.SearchMiss{}, s.misses...)
}

func NewStore() *Store {
	return &Store{profiles: map[uuid.UUID]entity.Profile{}, listings: map[uuid.UUID]entity.Listing{}}
}

func (s *Store) Feedback() *FeedbackRepository { return &FeedbackRepository{s} }

type FeedbackRepository struct{ s *Store }

func (r *FeedbackRepository) Create(_ context.Context, p repo.CreateFeedbackParams) (entity.Feedback, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	r.s.seq++
	f := entity.Feedback{ID: p.ID, ProfileID: p.ProfileID, ListingID: p.ListingID, Rating: p.Rating, Comment: p.Comment,
		CreatedAt: time.Now().UTC().Add(time.Duration(r.s.seq))}
	r.s.feedback = append(r.s.feedback, f)
	return f, nil
}

func (s *Store) Profiles() *ProfileRepository { return &ProfileRepository{s} }
func (s *Store) Listings() *ListingRepository { return &ListingRepository{s} }

type ProfileRepository struct{ s *Store }

func (r *ProfileRepository) GetByTelegramID(_ context.Context, telegramID int64) (entity.Profile, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	for _, p := range r.s.profiles {
		if p.TelegramID == telegramID {
			return p, nil
		}
	}
	return entity.Profile{}, repo.ErrNotFound
}

func (r *ProfileRepository) GetByID(_ context.Context, id uuid.UUID) (entity.Profile, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	p, ok := r.s.profiles[id]
	if !ok {
		return entity.Profile{}, repo.ErrNotFound
	}
	return p, nil
}

func (r *ProfileRepository) UpsertIdentity(_ context.Context, id uuid.UUID, identity entity.TelegramIdentity) (entity.Profile, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	for existingID, p := range r.s.profiles {
		if p.TelegramID == identity.ID {
			id = existingID
		}
	}
	p := r.s.profiles[id]
	now := time.Now().UTC()
	if p.ID == uuid.Nil {
		p.ID, p.CreatedAt = id, now
		p.Role = entity.RolePassenger // yangi foydalanuvchi — yo'lovchi (SQL bilan bir xil)
	}
	p.TelegramID = identity.ID
	if !p.NameLocked {
		p.FirstName, p.LastName = identity.FirstName, identity.LastName
	}
	p.Username, p.LanguageCode = identity.Username, identity.LanguageCode
	p.UpdatedAt = now
	r.s.profiles[id] = p
	return p, nil
}

func (r *ProfileRepository) UpdateDetails(_ context.Context, params repo.UpdateProfileParams) (entity.Profile, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	p, ok := r.s.profiles[params.ID]
	if !ok {
		return entity.Profile{}, repo.ErrNotFound
	}
	p.Role, p.Phone, p.CarModel, p.UpdatedAt = params.Role, params.Phone, params.CarModel, time.Now().UTC()
	p.CarBrand, p.Amenities, p.Gender = params.CarBrand, append([]string{}, params.Amenities...), params.Gender
	r.s.profiles[p.ID] = p
	return p, nil
}

func (r *ProfileRepository) UpdateName(_ context.Context, id uuid.UUID, name string) (entity.Profile, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	p, ok := r.s.profiles[id]
	if !ok {
		return entity.Profile{}, repo.ErrNotFound
	}
	p.FirstName, p.LastName, p.NameLocked, p.UpdatedAt = name, "", true, time.Now().UTC()
	r.s.profiles[id] = p
	return p, nil
}

func (r *ProfileRepository) SetVerified(_ context.Context, id uuid.UUID, verified, licensed bool) (entity.Profile, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	p, ok := r.s.profiles[id]
	if !ok {
		return entity.Profile{}, repo.ErrNotFound
	}
	p.Verified = verified
	p.Licensed = verified && licensed
	if verified {
		now := time.Now().UTC()
		p.VerifiedAt = &now
	} else {
		p.VerifiedAt = nil
	}
	r.s.profiles[id] = p
	return p, nil
}

type ListingRepository struct{ s *Store }

func (r *ListingRepository) Create(_ context.Context, params repo.CreateListingParams) (entity.Listing, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	r.s.seq++
	now := time.Now().UTC().Add(time.Duration(r.s.seq)) // keep created_at strictly ordered
	l := entity.Listing{
		ID: params.ID, OwnerID: params.OwnerID, Kind: params.Kind,
		FromRegion: params.FromRegion, FromPlace: params.FromPlace, ToRegion: params.ToRegion, ToPlace: params.ToPlace,
		DepartsAt: params.DepartsAt, Seats: params.Seats, Price: params.Price, Comment: params.Comment, Phone: params.Phone,
		Status: entity.ListingActive, Amenities: append([]string{}, params.Amenities...), CreatedAt: now, UpdatedAt: now,
		FromDistrict: params.FromDistrict, ToDistrict: params.ToDistrict,
		Parcel: params.Parcel, CarBrands: append([]string{}, params.CarBrands...), PickupLat: params.PickupLat, PickupLng: params.PickupLng, PickupAddress: params.PickupAddress,
	}
	r.s.listings[l.ID] = l
	return l, nil
}

func (r *ListingRepository) GetByID(_ context.Context, id uuid.UUID) (entity.Listing, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	l, ok := r.s.listings[id]
	if !ok {
		return entity.Listing{}, repo.ErrNotFound
	}
	return r.withOwner(l), nil
}

func (r *ListingRepository) ListActive(_ context.Context, f repo.ListingFilter) ([]entity.Listing, int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var matched []entity.Listing
	for _, l := range r.s.listings {
		if l.Kind != f.Kind || l.Status != entity.ListingActive || l.DepartsAt.Before(f.DepartsAfter) {
			continue
		}
		if (f.FromRegion != "" && l.FromRegion != f.FromRegion) || (f.ToRegion != "" && l.ToRegion != f.ToRegion) {
			continue
		}
		if f.DepartsBefore != nil && !l.DepartsAt.Before(*f.DepartsBefore) {
			continue
		}
		if !containsAll(l.Amenities, f.Amenities) {
			continue
		}
		if !districtFits(l.FromDistrict, f.FromDistrict) || !districtFits(l.ToDistrict, f.ToDistrict) {
			continue
		}
		if f.Parcel != nil && l.Parcel != *f.Parcel {
			continue
		}
		local := l.DepartsAt.In(tashkent)
		minute := local.Hour()*60 + local.Minute()
		if (f.TimeFrom != nil && minute < *f.TimeFrom) || (f.TimeTo != nil && minute >= *f.TimeTo) {
			continue
		}
		owner := r.s.profiles[l.OwnerID]
		if !roleFits(owner, l.Kind) || owner.BlockedAt != nil || !entity.CarAccepted(owner.CarBrand, f.CarBrands) || (f.Gender != "" && owner.Gender != f.Gender) || (f.VerifiedOnly && !owner.Verified) {
			continue
		}
		matched = append(matched, r.withOwner(l))
	}
	sort.Slice(matched, func(i, j int) bool {
		if !matched[i].DepartsAt.Equal(matched[j].DepartsAt) {
			return matched[i].DepartsAt.Before(matched[j].DepartsAt)
		}
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := int64(len(matched))
	if f.Offset >= len(matched) {
		return []entity.Listing{}, total, nil
	}
	end := f.Offset + f.Limit
	if end > len(matched) {
		end = len(matched)
	}
	return matched[f.Offset:end], total, nil
}

func (r *ListingRepository) ListByOwner(_ context.Context, ownerID uuid.UUID, kind entity.ListingKind) ([]entity.Listing, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	items := []entity.Listing{}
	for _, l := range r.s.listings {
		if l.OwnerID == ownerID && (kind == "" || l.Kind == kind) {
			items = append(items, r.withOwner(l))
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
	return items, nil
}

func (r *ListingRepository) CountOpenByOwner(_ context.Context, ownerID uuid.UUID, departsAfter time.Time) (int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var n int64
	for _, l := range r.s.listings {
		if l.OwnerID == ownerID && l.Status == entity.ListingActive && !l.DepartsAt.Before(departsAfter) {
			n++
		}
	}
	return n, nil
}

func (r *ListingRepository) FindMatches(_ context.Context, f repo.MatchFilter) ([]entity.Listing, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var out []entity.Listing
	for _, l := range r.s.listings {
		if l.Kind != f.Kind || l.Status != entity.ListingActive || l.FromRegion != f.FromRegion || l.ToRegion != f.ToRegion {
			continue
		}
		if l.DepartsAt.Before(f.DepartsFrom) || l.DepartsAt.After(f.DepartsTo) || l.OwnerID == f.ExcludeOwner {
			continue
		}
		if l.Seats < f.MinSeats || l.Seats > f.MaxSeats || !containsAll(l.Amenities, f.MustHave) {
			continue
		}
		if f.Within != nil && !containsAll(f.Within, l.Amenities) {
			continue
		}
		owner := r.s.profiles[l.OwnerID]
		if !roleFits(owner, l.Kind) || owner.BlockedAt != nil || !entity.CarAccepted(owner.CarBrand, f.WantedCars) {
			continue
		}
		if f.OfferCar != nil && !entity.CarAccepted(*f.OfferCar, l.CarBrands) {
			continue
		}
		out = append(out, r.withOwner(l))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DepartsAt.Before(out[j].DepartsAt) })
	return out, nil
}

func (r *ListingRepository) Close(_ context.Context, id, ownerID uuid.UUID, reason entity.CloseReason) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	l, ok := r.s.listings[id]
	if !ok || l.OwnerID != ownerID || l.Status != entity.ListingActive {
		return false, nil
	}
	l.Status, l.CloseReason, l.UpdatedAt = entity.ListingClosed, reason, time.Now().UTC()
	r.s.listings[id] = l
	return true, nil
}

func (r *ListingRepository) SetChannelMessage(_ context.Context, id uuid.UUID, messageID int64) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if l, ok := r.s.listings[id]; ok {
		l.ChannelMessageID = &messageID
		r.s.listings[id] = l
	}
	return nil
}

func (r *ListingRepository) CloseAs(_ context.Context, id, ownerID uuid.UUID, reason entity.CloseReason) (bool, error) {
	return r.Close(context.Background(), id, ownerID, reason)
}

func (r *ListingRepository) UpdatePhone(_ context.Context, ownerID uuid.UUID, phone string) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	for id, l := range r.s.listings {
		if l.OwnerID == ownerID && l.Status == entity.ListingActive {
			l.Phone = phone
			r.s.listings[id] = l
		}
	}
	return nil
}

// roleFits mirrors the SQL rule: an offer shows only while its owner is a driver, a request while a passenger.
func roleFits(owner entity.Profile, kind entity.ListingKind) bool {
	return (kind == entity.ListingOffer && owner.Role == entity.RoleDriver) || (kind == entity.ListingRequest && owner.Role == entity.RolePassenger)
}

func (r *ListingRepository) withOwner(l entity.Listing) entity.Listing {
	if p, ok := r.s.profiles[l.OwnerID]; ok {
		l.Owner = entity.ListingOwner{FirstName: p.FirstName, Username: p.Username, CarModel: p.CarModel, CarBrand: p.CarBrand, TelegramID: p.TelegramID, LanguageCode: p.LanguageCode, Gender: p.Gender, Verified: p.Verified, Licensed: p.Licensed}
		sum, n := 0, int64(0)
		for _, x := range r.s.ratings {
			if x.ToProfileID == p.ID {
				sum += x.Stars
				n++
			}
		}
		if n > 0 {
			l.Owner.Rating, l.Owner.RatingCount = float64(sum)/float64(n), n
		}
	}
	return l
}

// districtFits mirrors SQL: no filter, or the listing covers the whole region, or exact match.
func districtFits(listing, filter string) bool {
	return filter == "" || listing == "" || listing == filter
}

func containsAll(have, want []string) bool {
	set := make(map[string]struct{}, len(have))
	for _, v := range have {
		set[v] = struct{}{}
	}
	for _, v := range want {
		if _, ok := set[v]; !ok {
			return false
		}
	}
	return true
}
