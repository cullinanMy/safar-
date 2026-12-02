package listing

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

const (
	MaxOpenListingsPerUser = 5
	MaxSeats               = 8
	MaxPrice               = 10_000_000
	MaxCommentLen          = 500
	MaxPlaceLen            = 80
	DefaultPageSize        = 20
	MaxPageSize            = 50

	// A listing stays visible a little after its departure time (people run late).
	visibleAfterDeparture = time.Hour
	maxDaysAhead          = 30
)

// Tashkent is UTC+5 all year (no DST), so a fixed zone avoids tzdata dependency.
var Tashkent = time.FixedZone("Asia/Tashkent", 5*60*60)

var (
	ErrNotFound        = errors.New("listing: not found")
	ErrBlocked         = errors.New("listing: user is blocked")
	ErrForbidden       = errors.New("listing: not allowed")
	ErrPhoneRequired   = errors.New("listing: add a phone number to your profile first")
	ErrDriverOnly      = errors.New("listing: only drivers can offer seats")
	ErrPassengerOnly   = errors.New("listing: only passengers can post requests")
	ErrTooManyListings = fmt.Errorf("listing: at most %d open listings per user", MaxOpenListingsPerUser)
	ErrAlreadyClosed   = errors.New("listing: already closed")
)

// ValidationError describes which field is wrong; transport maps it to 422.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

// ClosedHook is told when a listing is taken down (channel post gets marked). Must not block.
type ClosedHook interface {
	ListingClosed(listing entity.Listing)
}

// CreatedHook is told about every new listing (e.g. bot notifications). It must not block.
type CreatedHook interface {
	ListingCreated(listing entity.Listing, owner entity.Profile)
}

type Service struct {
	listings repo.ListingRepository
	hooks    []CreatedHook
	closed   []ClosedHook
	misses   repo.SearchMissRepository // nil = don't record empty searches
	now      func() time.Time
	newID    func() uuid.UUID
}

func NewService(listings repo.ListingRepository, hooks ...CreatedHook) *Service {
	return &Service{listings: listings, hooks: hooks, now: time.Now, newID: uuid.New}
}

// OnClosed registers a hook for closed listings.
func (s *Service) OnClosed(h ClosedHook) { s.closed = append(s.closed, h) }

// RecordMisses turns on logging of searches that returned nothing (admin "demand" view).
func (s *Service) RecordMisses(r repo.SearchMissRepository) { s.misses = r }

type CreateInput struct {
	Kind       entity.ListingKind
	FromRegion string
	FromPlace  string
	ToRegion   string
	ToPlace    string
	// Optional district codes; "" = whole region.
	FromDistrict string
	ToDistrict   string
	DepartsAt    time.Time
	Seats        int
	Price        int64
	Comment      string
	// offer: what the car has (nil = take from the driver's profile); request: what the passenger needs.
	Amenities []string
	// Request only: a parcel instead of a passenger; acceptable cars; pickup point on the map.
	Parcel    bool
	CarBrands []string
	PickupLat *float64
	PickupLng *float64
	// PickupAddress: human-readable place (reverse-geocoded or typed), max 160 chars.
	PickupAddress string
}

// Uzbekistan bounding box (with a margin) for map pickup points.
const (
	minLat, maxLat = 37.0, 46.0
	minLng, maxLng = 55.5, 73.5
)

// Check runs every rule Create does without saving (used for recurring-trip templates).
func (s *Service) Check(owner entity.Profile, input CreateInput) error {
	if err := s.check(owner, &input); err != nil {
		return err
	}
	if _, unknown := entity.NormalizeAmenities(input.Amenities); unknown != "" {
		return &ValidationError{"amenities", "unknown amenity " + unknown}
	}
	if _, unknown := entity.NormalizeCars(input.CarBrands); unknown != "" {
		return &ValidationError{"car_brands", "unknown car " + unknown}
	}
	return nil
}

func (s *Service) check(owner entity.Profile, input *CreateInput) error {
	if owner.Blocked() {
		return ErrBlocked
	}
	if owner.Phone == "" {
		return ErrPhoneRequired
	}
	if !input.Kind.Valid() {
		return &ValidationError{"kind", "must be offer or request"}
	}
	if input.Kind == entity.ListingOffer && owner.Role != entity.RoleDriver {
		return ErrDriverOnly
	}
	// Har bir rol faqat o'z turidagi e'lonni beradi: haydovchi — safar, yo'lovchi — buyurtma
	if input.Kind == entity.ListingRequest && owner.Role != entity.RolePassenger {
		return ErrPassengerOnly
	}
	return s.validate(input)
}

func (s *Service) Create(ctx context.Context, owner entity.Profile, input CreateInput) (entity.Listing, error) {
	if err := s.check(owner, &input); err != nil {
		return entity.Listing{}, err
	}
	if input.Amenities == nil && input.Kind == entity.ListingOffer {
		input.Amenities = owner.Amenities
	}
	if input.Parcel {
		// pochta: haydovchi posilka olishi kerak
		input.Amenities = append(input.Amenities, "parcels")
	}
	amenities, unknown := entity.NormalizeAmenities(input.Amenities)
	if unknown != "" {
		return entity.Listing{}, &ValidationError{"amenities", "unknown amenity " + unknown}
	}
	cars, unknownCar := entity.NormalizeCars(input.CarBrands)
	if unknownCar != "" {
		return entity.Listing{}, &ValidationError{"car_brands", "unknown car " + unknownCar}
	}

	now := s.now()
	open, err := s.listings.CountOpenByOwner(ctx, owner.ID, now.Add(-visibleAfterDeparture))
	if err != nil {
		return entity.Listing{}, fmt.Errorf("listing: count open: %w", err)
	}
	if open >= MaxOpenListingsPerUser {
		return entity.Listing{}, ErrTooManyListings
	}

	created, err := s.listings.Create(ctx, repo.CreateListingParams{
		ID:            s.newID(),
		OwnerID:       owner.ID,
		Kind:          input.Kind,
		FromRegion:    input.FromRegion,
		FromPlace:     input.FromPlace,
		ToRegion:      input.ToRegion,
		ToPlace:       input.ToPlace,
		FromDistrict:  input.FromDistrict,
		ToDistrict:    input.ToDistrict,
		DepartsAt:     input.DepartsAt,
		Seats:         input.Seats,
		Price:         input.Price,
		Comment:       input.Comment,
		Phone:         owner.Phone,
		Amenities:     amenities,
		Parcel:        input.Parcel,
		CarBrands:     cars,
		PickupLat:     input.PickupLat,
		PickupLng:     input.PickupLng,
		PickupAddress: input.PickupAddress,
	})
	if err != nil {
		return entity.Listing{}, fmt.Errorf("listing: create: %w", err)
	}
	created.Owner = entity.ListingOwner{FirstName: owner.FirstName, Username: owner.Username, CarModel: owner.CarModel, CarBrand: owner.CarBrand, Gender: owner.Gender, Verified: owner.Verified, AvatarID: owner.AvatarID}
	for _, hook := range s.hooks {
		hook.ListingCreated(created, owner)
	}
	return created, nil
}

func (s *Service) validate(in *CreateInput) error {
	in.FromPlace = strings.TrimSpace(in.FromPlace)
	in.ToPlace = strings.TrimSpace(in.ToPlace)
	in.Comment = strings.TrimSpace(in.Comment)
	in.PickupAddress = strings.Join(strings.Fields(in.PickupAddress), " ")
	if len([]rune(in.PickupAddress)) > 160 {
		return &ValidationError{"pickup_address", "at most 160 characters"}
	}

	if in.Kind == entity.ListingOffer {
		switch {
		case in.Parcel:
			return &ValidationError{"parcel", "only requests can be parcels"}
		case len(in.CarBrands) > 0:
			return &ValidationError{"car_brands", "only requests choose cars"}
		case in.PickupLat != nil || in.PickupLng != nil || in.PickupAddress != "":
			return &ValidationError{"pickup", "only passengers share a pickup point"}
		}
	}
	if in.Parcel {
		in.Seats = 1 // pochta joy egallamaydi, lekin jadvalda kamida 1
	}
	if (in.PickupLat == nil) != (in.PickupLng == nil) {
		return &ValidationError{"pickup", "latitude and longitude go together"}
	}
	if in.PickupLat != nil && (*in.PickupLat < minLat || *in.PickupLat > maxLat || *in.PickupLng < minLng || *in.PickupLng > maxLng) {
		return &ValidationError{"pickup", "point must be in Uzbekistan"}
	}
	if len(in.CarBrands) > 30 {
		return &ValidationError{"car_brands", "at most 30 cars"}
	}

	switch {
	case !entity.IsRegion(in.FromRegion):
		return &ValidationError{"from_region", "unknown region"}
	case !entity.IsRegion(in.ToRegion):
		return &ValidationError{"to_region", "unknown region"}
	case !entity.IsDistrictOf(in.FromRegion, in.FromDistrict):
		return &ValidationError{"from_district", "district does not belong to the region"}
	case !entity.IsDistrictOf(in.ToRegion, in.ToDistrict):
		return &ValidationError{"to_district", "district does not belong to the region"}
	// Viloyat ichida ham safar bo'ladi (Qarshi -> Shahrisabz), faqat aynan bir joy bo'lmasin
	case in.FromRegion == in.ToRegion && in.FromDistrict == in.ToDistrict && strings.EqualFold(in.FromPlace, in.ToPlace):
		return &ValidationError{"to_region", "destination must differ from origin"}
	case len([]rune(in.FromPlace)) > MaxPlaceLen:
		return &ValidationError{"from_place", fmt.Sprintf("at most %d characters", MaxPlaceLen)}
	case len([]rune(in.ToPlace)) > MaxPlaceLen:
		return &ValidationError{"to_place", fmt.Sprintf("at most %d characters", MaxPlaceLen)}
	case in.Seats < 1 || in.Seats > MaxSeats:
		return &ValidationError{"seats", fmt.Sprintf("must be between 1 and %d", MaxSeats)}
	case in.Price < 0 || in.Price > MaxPrice:
		return &ValidationError{"price", fmt.Sprintf("must be between 0 and %d", MaxPrice)}
	case len([]rune(in.Comment)) > MaxCommentLen:
		return &ValidationError{"comment", fmt.Sprintf("at most %d characters", MaxCommentLen)}
	}

	now := s.now()
	if in.DepartsAt.Before(now.Add(-10 * time.Minute)) {
		return &ValidationError{"departs_at", "must be in the future"}
	}
	if in.DepartsAt.After(now.AddDate(0, 0, maxDaysAhead)) {
		return &ValidationError{"departs_at", fmt.Sprintf("must be within %d days", maxDaysAhead)}
	}
	return nil
}

type SearchInput struct {
	Kind       entity.ListingKind
	FromRegion string
	ToRegion   string
	// Date is a calendar day in Tashkent time; nil means any upcoming day.
	Date *time.Time
	// Amenities the listing must include (passenger filtering drivers).
	Amenities []string
	// Optional districts: listings in that district or covering the whole region.
	FromDistrict string
	ToDistrict   string
	// Cars the passenger accepts (make or model codes); offers only.
	CarBrands []string
	// Parcel: nil = all requests, true = parcels only, false = passengers only.
	Parcel *bool
	// Time of day in Tashkent, "HH:MM": from <= departure < to ("" = open end).
	TimeFrom string
	TimeTo   string
	// Owner's gender: "" = any.
	Gender entity.Gender
	// VerifiedOnly: only listings by admin-verified drivers.
	VerifiedOnly bool
	// ViewerID: who searches (for the empty-search log; uuid.Nil = anonymous).
	ViewerID uuid.UUID
	Page     int
	Limit    int
}

// parseClock turns "HH:MM" into minutes from midnight ("" = nil).
func parseClock(field, v string) (*int, error) {
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse("15:04", v)
	if err != nil {
		return nil, &ValidationError{field, "expected HH:MM"}
	}
	m := t.Hour()*60 + t.Minute()
	return &m, nil
}

type Page struct {
	Items []entity.Listing
	Total int64
	Page  int
	Limit int
}

func (s *Service) Search(ctx context.Context, in SearchInput) (Page, error) {
	if !in.Kind.Valid() {
		return Page{}, &ValidationError{"kind", "must be offer or request"}
	}
	if in.FromRegion != "" && !entity.IsRegion(in.FromRegion) {
		return Page{}, &ValidationError{"from", "unknown region"}
	}
	if in.ToRegion != "" && !entity.IsRegion(in.ToRegion) {
		return Page{}, &ValidationError{"to", "unknown region"}
	}
	if in.FromDistrict != "" && (in.FromRegion == "" || !entity.IsDistrictOf(in.FromRegion, in.FromDistrict)) {
		return Page{}, &ValidationError{"from_district", "district does not belong to the region"}
	}
	if in.ToDistrict != "" && (in.ToRegion == "" || !entity.IsDistrictOf(in.ToRegion, in.ToDistrict)) {
		return Page{}, &ValidationError{"to_district", "district does not belong to the region"}
	}
	amenities, unknown := entity.NormalizeAmenities(in.Amenities)
	if unknown != "" {
		return Page{}, &ValidationError{"amenities", "unknown amenity " + unknown}
	}
	cars, unknownCar := entity.NormalizeCars(in.CarBrands)
	if unknownCar != "" {
		return Page{}, &ValidationError{"cars", "unknown car " + unknownCar}
	}
	if !in.Gender.Valid() {
		return Page{}, &ValidationError{"gender", "must be male or female"}
	}
	timeFrom, err := parseClock("time_from", in.TimeFrom)
	if err != nil {
		return Page{}, err
	}
	timeTo, err := parseClock("time_to", in.TimeTo)
	if err != nil {
		return Page{}, err
	}
	if in.Page < 1 {
		in.Page = 1
	}
	if in.Limit < 1 {
		in.Limit = DefaultPageSize
	}
	if in.Limit > MaxPageSize {
		in.Limit = MaxPageSize
	}

	filter := repo.ListingFilter{
		Kind:         in.Kind,
		DepartsAfter: s.now().Add(-visibleAfterDeparture),
		FromRegion:   in.FromRegion,
		ToRegion:     in.ToRegion,
		Amenities:    amenities,
		FromDistrict: in.FromDistrict,
		ToDistrict:   in.ToDistrict,
		CarBrands:    cars,
		Parcel:       in.Parcel,
		TimeFrom:     timeFrom,
		TimeTo:       timeTo,
		Gender:       in.Gender,
		VerifiedOnly: in.VerifiedOnly,
		Limit:        in.Limit,
		Offset:       (in.Page - 1) * in.Limit,
	}
	if in.Date != nil {
		y, m, d := in.Date.Date()
		dayStart := time.Date(y, m, d, 0, 0, 0, 0, Tashkent)
		dayEnd := dayStart.AddDate(0, 0, 1)
		if dayStart.After(filter.DepartsAfter) {
			filter.DepartsAfter = dayStart
		}
		filter.DepartsBefore = &dayEnd
	}

	items, total, err := s.listings.ListActive(ctx, filter)
	if err != nil {
		return Page{}, fmt.Errorf("listing: search: %w", err)
	}
	// Bo'sh natija + aniq yo'nalish = talab bor, e'lon yo'q (admin "Topilmadi" bo'limi).
	if total == 0 && s.misses != nil && in.Page == 1 && in.FromRegion != "" && in.ToRegion != "" {
		miss := repo.SearchMiss{ProfileID: in.ViewerID, Kind: in.Kind, FromRegion: in.FromRegion, ToRegion: in.ToRegion,
			FromDistrict: in.FromDistrict, ToDistrict: in.ToDistrict}
		if in.Date != nil {
			d := time.Date(in.Date.Year(), in.Date.Month(), in.Date.Day(), 0, 0, 0, 0, time.UTC)
			miss.Date = &d
		}
		_ = s.misses.Record(ctx, miss) // best effort
	}
	return Page{Items: items, Total: total, Page: in.Page, Limit: in.Limit}, nil
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (entity.Listing, error) {
	item, err := s.listings.GetByID(ctx, id)
	if errors.Is(err, repo.ErrNotFound) {
		return entity.Listing{}, ErrNotFound
	}
	return item, err
}

// Mine lists the owner's listings for their current role only: a passenger sees their requests,
// a driver their offers. Listings of the other role stay in the database and come back on switch.
func (s *Service) Mine(ctx context.Context, owner entity.Profile) ([]entity.Listing, error) {
	return s.listings.ListByOwner(ctx, owner.ID, KindForRole(owner.Role))
}

// KindForRole is the listing kind a role posts; "" for a profile without a role yet.
func KindForRole(role entity.Role) entity.ListingKind {
	switch role {
	case entity.RoleDriver:
		return entity.ListingOffer
	case entity.RolePassenger:
		return entity.ListingRequest
	}
	return ""
}

// Close lets the owner take a listing down ("Topdim": found someone, or plans changed)
// so people stop calling. An empty reason counts as "plans changed".
func (s *Service) Close(ctx context.Context, ownerID, id uuid.UUID, reason entity.CloseReason) error {
	if reason == "" {
		reason = entity.CloseCancelled
	}
	if !reason.ValidForOwner() {
		return &ValidationError{"reason", "must be found_safar, found_other or cancelled"}
	}
	item, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if item.OwnerID != ownerID {
		return ErrForbidden
	}
	closed, err := s.listings.Close(ctx, id, ownerID, reason)
	if err != nil {
		return fmt.Errorf("listing: close: %w", err)
	}
	if !closed {
		return ErrAlreadyClosed
	}
	item.Status, item.CloseReason = entity.ListingClosed, reason
	for _, h := range s.closed {
		h.ListingClosed(item)
	}
	return nil
}
