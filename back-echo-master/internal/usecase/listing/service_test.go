package listing

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

var fixedNow = time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC) // 14:00 in Tashkent

type fixture struct {
	svc       *Service
	store     *memory.Store
	driver    entity.Profile
	passenger entity.Profile
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	store := memory.NewStore()
	ctx := context.Background()
	mk := func(tgID int64, name string, role entity.Role, car string) entity.Profile {
		p, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: tgID, FirstName: name})
		p.Role, p.Phone, p.CarModel = role, "+998901234567", car
		p, _ = store.Profiles().UpdateDetails(ctx, repoUpdate(p))
		return p
	}
	svc := NewService(store.Listings())
	svc.now = func() time.Time { return fixedNow }
	return fixture{
		svc:       svc,
		store:     store,
		driver:    mk(1, "Haydovchi", entity.RoleDriver, "Cobalt"),
		passenger: mk(2, "Yo'lovchi", entity.RolePassenger, ""),
	}
}

func validOffer() CreateInput {
	return CreateInput{
		Kind:       entity.ListingOffer,
		FromRegion: "toshkent_sh",
		ToRegion:   "samarqand",
		DepartsAt:  fixedNow.Add(5 * time.Hour),
		Seats:      3,
		Price:      150_000,
		Comment:    "  Konditsioner bor  ",
	}
}

func TestCreateOfferByDriver(t *testing.T) {
	f := newFixture(t)
	got, err := f.svc.Create(context.Background(), f.driver, validOffer())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if got.Phone != f.driver.Phone || got.Status != entity.ListingActive {
		t.Fatalf("unexpected listing: %+v", got)
	}
	if got.Comment != "Konditsioner bor" {
		t.Fatalf("expected trimmed comment, got %q", got.Comment)
	}
	if got.Owner.CarModel != "Cobalt" {
		t.Fatal("expected owner car model on created listing")
	}
}

func TestCreateOfferDeniedForPassenger(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.Create(context.Background(), f.passenger, validOffer()); !errors.Is(err, ErrDriverOnly) {
		t.Fatalf("expected ErrDriverOnly, got %v", err)
	}
}

func TestCreateRequestOnlyByPassenger(t *testing.T) {
	f := newFixture(t)
	in := validOffer()
	in.Kind = entity.ListingRequest
	if _, err := f.svc.Create(context.Background(), f.passenger, in); err != nil {
		t.Fatalf("create request for passenger: %v", err)
	}
	// Haydovchi yo'lovchi buyurtmasini bera olmaydi — har bir rol o'z turidagi e'lonni beradi
	if _, err := f.svc.Create(context.Background(), f.driver, in); !errors.Is(err, ErrPassengerOnly) {
		t.Fatalf("expected ErrPassengerOnly for driver, got %v", err)
	}
}

func TestMineAndSearchFollowCurrentRole(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	// Bir odam avval haydovchi bo'lib safar, keyin yo'lovchi bo'lib buyurtma beradi
	offer, err := f.svc.Create(ctx, f.driver, validOffer())
	if err != nil {
		t.Fatal(err)
	}
	asPassenger, err := f.store.Profiles().UpdateDetails(ctx, repo.UpdateProfileParams{ID: f.driver.ID, Role: entity.RolePassenger, Phone: f.driver.Phone, Amenities: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	req := validRequest()
	request, err := f.svc.Create(ctx, asPassenger, req)
	if err != nil {
		t.Fatal(err)
	}

	mine, _ := f.svc.Mine(ctx, asPassenger)
	if len(mine) != 1 || mine[0].ID != request.ID {
		t.Fatalf("passenger must see only the request, got %d items", len(mine))
	}
	// Eski safar qidiruvda ko'rinmaydi (egasi endi yo'lovchi)
	page, err := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, FromRegion: offer.FromRegion, ToRegion: offer.ToRegion, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range page.Items {
		if l.ID == offer.ID {
			t.Fatal("offer of a user who switched to passenger must be hidden from search")
		}
	}

	// Rolni qaytarsa — safar yana ko'rinadi, buyurtma yashirinadi
	asDriver, _ := f.store.Profiles().UpdateDetails(ctx, repo.UpdateProfileParams{ID: f.driver.ID, Role: entity.RoleDriver, Phone: f.driver.Phone, Amenities: []string{}})
	mine, _ = f.svc.Mine(ctx, asDriver)
	if len(mine) != 1 || mine[0].ID != offer.ID {
		t.Fatalf("driver must see only the offer, got %d items", len(mine))
	}
	page, _ = f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, FromRegion: offer.FromRegion, ToRegion: offer.ToRegion, Limit: 20})
	found := false
	for _, l := range page.Items {
		found = found || l.ID == offer.ID
	}
	if !found {
		t.Fatal("offer must come back after switching to driver again")
	}
}

func TestCreateRequiresPhone(t *testing.T) {
	f := newFixture(t)
	noPhone := f.driver
	noPhone.Phone = ""
	if _, err := f.svc.Create(context.Background(), noPhone, validOffer()); !errors.Is(err, ErrPhoneRequired) {
		t.Fatalf("expected ErrPhoneRequired, got %v", err)
	}
}

func TestCreateValidation(t *testing.T) {
	f := newFixture(t)
	cases := map[string]func(*CreateInput){
		"from_region": func(in *CreateInput) { in.FromRegion = "moskva" },
		"to_region":   func(in *CreateInput) { in.ToRegion = in.FromRegion },
		"seats":       func(in *CreateInput) { in.Seats = 9 },
		"price":       func(in *CreateInput) { in.Price = -1 },
		"departs_at":  func(in *CreateInput) { in.DepartsAt = fixedNow.Add(-time.Hour) },
	}
	for field, mutate := range cases {
		t.Run(field, func(t *testing.T) {
			in := validOffer()
			mutate(&in)
			_, err := f.svc.Create(context.Background(), f.driver, in)
			var verr *ValidationError
			if !errors.As(err, &verr) || verr.Field != field {
				t.Fatalf("expected validation error on %s, got %v", field, err)
			}
		})
	}
}

func TestCreateLimitsOpenListings(t *testing.T) {
	f := newFixture(t)
	for i := 0; i < MaxOpenListingsPerUser; i++ {
		if _, err := f.svc.Create(context.Background(), f.driver, validOffer()); err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}
	if _, err := f.svc.Create(context.Background(), f.driver, validOffer()); !errors.Is(err, ErrTooManyListings) {
		t.Fatalf("expected ErrTooManyListings, got %v", err)
	}
}

func TestSearchFiltersByRouteAndDay(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	today := validOffer()
	tomorrow := validOffer()
	tomorrow.DepartsAt = fixedNow.Add(24 * time.Hour)
	otherRoute := validOffer()
	otherRoute.ToRegion = "buxoro"
	for _, in := range []CreateInput{today, tomorrow, otherRoute} {
		if _, err := f.svc.Create(ctx, f.driver, in); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	page, err := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, FromRegion: "toshkent_sh", ToRegion: "samarqand"})
	if err != nil || page.Total != 2 {
		t.Fatalf("route filter: total=%d err=%v", page.Total, err)
	}

	day := time.Date(2026, 11, 5, 0, 0, 0, 0, Tashkent)
	page, err = f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, ToRegion: "samarqand", Date: &day})
	if err != nil || page.Total != 1 || !page.Items[0].DepartsAt.Equal(tomorrow.DepartsAt) {
		t.Fatalf("day filter: total=%d err=%v", page.Total, err)
	}

	page, _ = f.svc.Search(ctx, SearchInput{Kind: entity.ListingRequest})
	if page.Total != 0 {
		t.Fatal("offers must not appear in request search")
	}
}

func TestCloseOnlyByOwner(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	created, _ := f.svc.Create(ctx, f.driver, validOffer())

	if err := f.svc.Close(ctx, f.passenger.ID, created.ID, ""); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for stranger, got %v", err)
	}
	if err := f.svc.Close(ctx, f.driver.ID, created.ID, entity.CloseFoundSafar); err != nil {
		t.Fatalf("owner close: %v", err)
	}
	if err := f.svc.Close(ctx, f.driver.ID, created.ID, entity.CloseFoundSafar); !errors.Is(err, ErrAlreadyClosed) {
		t.Fatalf("expected ErrAlreadyClosed, got %v", err)
	}

	page, _ := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer})
	if page.Total != 0 {
		t.Fatal("closed listing must disappear from search")
	}
}

func TestGetUnknownListing(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.Get(context.Background(), uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestOfferInheritsDriverAmenitiesAndPassengerFilters(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	withAC := f.driver
	withAC.Amenities = []string{"air_conditioner", "petrol"}
	created, err := f.svc.Create(ctx, withAC, validOffer())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(created.Amenities) != 2 {
		t.Fatalf("offer should inherit profile amenities, got %v", created.Amenities)
	}

	plain := validOffer()
	plain.Amenities = []string{} // explicit: nothing special on this trip
	if _, err := f.svc.Create(ctx, withAC, plain); err != nil {
		t.Fatalf("create plain: %v", err)
	}

	page, err := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, Amenities: []string{"air_conditioner"}})
	if err != nil || page.Total != 1 || page.Items[0].ID != created.ID {
		t.Fatalf("amenity filter: total=%d err=%v", page.Total, err)
	}
	page, _ = f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, Amenities: []string{"air_conditioner", "pets"}})
	if page.Total != 0 {
		t.Fatal("listing must contain all requested amenities")
	}
	if _, err := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, Amenities: []string{"sauna"}}); err == nil {
		t.Fatal("expected validation error for unknown amenity")
	}
}

func TestRequestStoresPassengerNeeds(t *testing.T) {
	f := newFixture(t)
	in := validOffer()
	in.Kind = entity.ListingRequest
	in.Amenities = []string{"front_seat", "air_conditioner"}
	got, err := f.svc.Create(context.Background(), f.passenger, in)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	if len(got.Amenities) != 2 || got.Amenities[0] != "air_conditioner" {
		t.Fatalf("expected normalized needs, got %v", got.Amenities)
	}
}

type recordingHook struct{ got []entity.Listing }

func (h *recordingHook) ListingCreated(l entity.Listing, _ entity.Profile) { h.got = append(h.got, l) }

func TestCreateCallsHooksOnlyOnSuccess(t *testing.T) {
	f := newFixture(t)
	hook := &recordingHook{}
	f.svc.hooks = []CreatedHook{hook}

	bad := validOffer()
	bad.Seats = 0
	_, _ = f.svc.Create(context.Background(), f.driver, bad)
	if len(hook.got) != 0 {
		t.Fatal("hook must not run for rejected listings")
	}
	created, err := f.svc.Create(context.Background(), f.driver, validOffer())
	if err != nil || len(hook.got) != 1 || hook.got[0].ID != created.ID {
		t.Fatalf("hook should receive the created listing: err=%v got=%d", err, len(hook.got))
	}
}

func TestDistrictValidationAndSearch(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	bad := validOffer()
	bad.ToDistrict = "chilonzor" // Toshkent shahri tumani, Samarqand emas
	var verr *ValidationError
	if _, err := f.svc.Create(ctx, f.driver, bad); !errors.As(err, &verr) || verr.Field != "to_district" {
		t.Fatalf("expected to_district validation error, got %v", err)
	}

	toUrgut := validOffer()
	toUrgut.FromDistrict, toUrgut.ToDistrict = "chilonzor", "urgut"
	toCity := validOffer()
	toCity.ToDistrict = "samarqand_sh"
	wholeRegion := validOffer()
	for _, in := range []CreateInput{toUrgut, toCity, wholeRegion} {
		if _, err := f.svc.Create(ctx, f.driver, in); err != nil {
			t.Fatalf("create: %v", err)
		}
	}

	// Urgut'ga boruvchi: Urgut e'loni + tumani ko'rsatilmagan e'lon; shahar e'loni emas
	page, err := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, ToRegion: "samarqand", ToDistrict: "urgut"})
	if err != nil || page.Total != 2 {
		t.Fatalf("district search: total=%d err=%v", page.Total, err)
	}
	if _, err := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, ToDistrict: "urgut"}); err == nil {
		t.Fatal("district without region must be rejected")
	}

	// Viloyat ichidagi safar ham mumkin, faqat aynan bir joy emas
	inside := validOffer()
	inside.FromRegion, inside.ToRegion = "qashqadaryo", "qashqadaryo"
	inside.FromDistrict, inside.ToDistrict = "qarshi_sh", "shahrisabz_sh"
	if _, err := f.svc.Create(ctx, f.driver, inside); err != nil {
		t.Fatalf("intra-region trip should be allowed: %v", err)
	}
	inside.ToDistrict = "qarshi_sh"
	if _, err := f.svc.Create(ctx, f.driver, inside); !errors.As(err, &verr) || verr.Field != "to_region" {
		t.Fatalf("same place must be rejected, got %v", err)
	}
}

func TestBlockedUsersCannotPostAndAreHidden(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if _, err := f.svc.Create(ctx, f.driver, validOffer()); err != nil {
		t.Fatalf("seed: %v", err)
	}
	blocked, _ := f.store.Admin().SetBlocked(ctx, f.driver.ID, true, "spam")
	if _, err := f.svc.Create(ctx, blocked, validOffer()); !errors.Is(err, ErrBlocked) {
		t.Fatalf("expected ErrBlocked, got %v", err)
	}
	page, _ := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer})
	if page.Total != 0 {
		t.Fatal("blocked user's listings must be hidden from search")
	}
}

func validRequest() CreateInput {
	return CreateInput{
		Kind:       entity.ListingRequest,
		FromRegion: "toshkent_sh",
		ToRegion:   "samarqand",
		DepartsAt:  fixedNow.Add(5 * time.Hour),
		Seats:      2,
		Price:      120_000,
	}
}

func TestParcelRequestNeedsParcelDriver(t *testing.T) {
	f := newFixture(t)
	in := validRequest()
	in.Parcel, in.Seats = true, 3
	got, err := f.svc.Create(context.Background(), f.passenger, in)
	if err != nil {
		t.Fatalf("create parcel: %v", err)
	}
	if !got.Parcel || got.Seats != 1 || len(got.Amenities) != 1 || got.Amenities[0] != "parcels" {
		t.Fatalf("parcel should take 1 seat and require parcels amenity: %+v", got)
	}
	offer := validOffer()
	offer.Parcel = true
	if _, err := f.svc.Create(context.Background(), f.driver, offer); err == nil {
		t.Fatal("offers cannot be parcels")
	}
	parcelsOnly, onlyPeople := true, false
	page, _ := f.svc.Search(context.Background(), SearchInput{Kind: entity.ListingRequest, Parcel: &parcelsOnly})
	if page.Total != 1 {
		t.Fatalf("parcel filter: %d", page.Total)
	}
	page, _ = f.svc.Search(context.Background(), SearchInput{Kind: entity.ListingRequest, Parcel: &onlyPeople})
	if page.Total != 0 {
		t.Fatalf("people filter: %d", page.Total)
	}
}

func TestPickupPointValidation(t *testing.T) {
	f := newFixture(t)
	lat, lng, far := 41.31, 69.28, 10.0
	in := validRequest()
	in.PickupLat, in.PickupLng = &lat, &lng
	got, err := f.svc.Create(context.Background(), f.passenger, in)
	if err != nil || *got.PickupLat != lat || *got.PickupLng != lng {
		t.Fatalf("pickup: %v %+v", err, got)
	}
	for name, mutate := range map[string]func(*CreateInput){
		"only lat":   func(c *CreateInput) { c.PickupLat, c.PickupLng = &lat, nil },
		"outside UZ": func(c *CreateInput) { c.PickupLat, c.PickupLng = &far, &lng },
		"on offer":   func(c *CreateInput) { c.Kind, c.PickupLat, c.PickupLng = entity.ListingOffer, &lat, &lng },
	} {
		in := validRequest()
		mutate(&in)
		owner := f.passenger
		if in.Kind == entity.ListingOffer {
			owner = f.driver
		}
		var verr *ValidationError
		if _, err := f.svc.Create(context.Background(), owner, in); !errors.As(err, &verr) {
			t.Fatalf("%s: expected validation error, got %v", name, err)
		}
	}
}

func TestCarFilters(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	// haydovchi: BYD Song Plus
	d := f.driver
	d.CarBrand = "byd_song_plus"
	d, _ = f.store.Profiles().UpdateDetails(ctx, repoUpdate(d))
	if _, err := f.svc.Create(ctx, d, validOffer()); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		cars []string
		want int64
	}{{nil, 1}, {[]string{"byd"}, 1}, {[]string{"byd_song_plus"}, 1}, {[]string{"chevrolet_cobalt", "byd_han"}, 0}, {[]string{"chevrolet"}, 0}} {
		page, err := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, CarBrands: tc.cars})
		if err != nil || page.Total != tc.want {
			t.Fatalf("cars %v: total=%d err=%v", tc.cars, page.Total, err)
		}
	}
	if _, err := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, CarBrands: []string{"tesla"}}); err == nil {
		t.Fatal("unknown car must be rejected")
	}
	in := validRequest()
	in.CarBrands = []string{"chevrolet", "chevrolet", "byd_han"}
	got, err := f.svc.Create(ctx, f.passenger, in)
	if err != nil || len(got.CarBrands) != 2 {
		t.Fatalf("request cars should be deduplicated: %v %+v", err, got.CarBrands)
	}
}

func TestCloseReasons(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	l, _ := f.svc.Create(ctx, f.driver, validOffer())
	if err := f.svc.Close(ctx, f.driver.ID, l.ID, "admin"); err == nil {
		t.Fatal("owners cannot use the admin reason")
	}
	if err := f.svc.Close(ctx, f.driver.ID, l.ID, entity.CloseFoundSafar); err != nil {
		t.Fatal(err)
	}
	got, _ := f.svc.Get(ctx, l.ID)
	if got.CloseReason != entity.CloseFoundSafar || got.Status != entity.ListingClosed {
		t.Fatalf("close reason not stored: %+v", got)
	}
}

func TestTimeOfDayFilter(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	day := time.Date(2026, 11, 5, 0, 0, 0, 0, Tashkent)
	for _, h := range []int{7, 13, 19} {
		in := validOffer()
		in.DepartsAt = day.Add(time.Duration(h) * time.Hour)
		if _, err := f.svc.Create(ctx, f.driver, in); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		from, to string
		want     int64
	}{{"", "", 3}, {"05:00", "12:00", 1}, {"12:00", "17:00", 1}, {"17:00", "", 1}, {"", "05:00", 0}} {
		page, err := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, TimeFrom: tc.from, TimeTo: tc.to})
		if err != nil || page.Total != tc.want {
			t.Fatalf("%s-%s: total=%d err=%v", tc.from, tc.to, page.Total, err)
		}
	}
	if _, err := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, TimeFrom: "25:00"}); err == nil {
		t.Fatal("bad time must be rejected")
	}
}

func TestGenderFilter(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	woman := f.driver
	woman.Gender = entity.GenderFemale
	woman, _ = f.store.Profiles().UpdateDetails(ctx, repoUpdate(woman))
	got, err := f.svc.Create(ctx, woman, validOffer())
	if err != nil || got.Owner.Gender != entity.GenderFemale {
		t.Fatalf("create: %v %+v", err, got.Owner)
	}
	for g, want := range map[entity.Gender]int64{"": 1, entity.GenderFemale: 1, entity.GenderMale: 0} {
		page, err := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, Gender: g})
		if err != nil || page.Total != want {
			t.Fatalf("gender %q: %d %v", g, page.Total, err)
		}
	}
	if _, err := f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, Gender: "x"}); err == nil {
		t.Fatal("bad gender must be rejected")
	}
}

func TestEmptySearchIsRecorded(t *testing.T) {
	f := newFixture(t)
	f.svc.RecordMisses(f.store.SearchMisses())
	ctx := context.Background()
	day := fixedNow.Add(48 * time.Hour)
	_, _ = f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, FromRegion: "buxoro", ToRegion: "xorazm", Date: &day, ViewerID: f.passenger.ID})
	_, _ = f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, FromRegion: "", ToRegion: "xorazm"}) // yo'nalish to'liq emas
	_, _ = f.svc.Search(ctx, SearchInput{Kind: entity.ListingOffer, FromRegion: "buxoro", ToRegion: "xorazm", Page: 2})
	misses := f.store.Misses()
	if len(misses) != 1 || misses[0].FromRegion != "buxoro" || misses[0].Date == nil || misses[0].ProfileID != f.passenger.ID {
		t.Fatalf("expected one recorded miss, got %+v", misses)
	}
	agg, _ := f.store.Admin().SearchMisses(ctx, fixedNow.Add(-24*time.Hour))
	if len(agg) != 1 || agg[0].Searches != 1 {
		t.Fatalf("aggregate: %+v", agg)
	}
}
