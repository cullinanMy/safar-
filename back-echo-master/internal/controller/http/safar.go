package http

import (
	"context"
	"errors"
	stdhttp "net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/feedback"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/listing"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/profile"
)

// Error details are stable machine codes; the Mini App translates them.
const (
	codeValidation      = "validation"
	codePhoneRequired   = "phone_required"
	codeDriverOnly      = "driver_only"
	codePassengerOnly   = "passenger_only"
	codeWrongRole       = "wrong_role"
	codeTooManyListings = "too_many_listings"
	codeForbidden       = "forbidden"
	codeNotFound        = "not_found"
	codeAlreadyClosed   = "already_closed"
	codeInvalidRole     = "invalid_role"
	codeInvalidPhone    = "invalid_phone"
)

type profileDTO struct {
	ID         string   `json:"id"`
	TelegramID int64    `json:"telegram_id"`
	FirstName  string   `json:"first_name"`
	LastName   string   `json:"last_name"`
	Username   string   `json:"username"`
	Role       string   `json:"role" enum:",driver,passenger"`
	Gender     string   `json:"gender" enum:",male,female"`
	Phone      string   `json:"phone"`
	CarModel   string   `json:"car_model"`
	CarBrand   string   `json:"car_brand"`
	Amenities  []string `json:"amenities" doc:"Driver's car amenities"`
	Onboarded  bool     `json:"onboarded" doc:"Role and phone are set; the user can post listings"`
	Blocked    bool     `json:"blocked" doc:"Blocked by an admin: cannot post listings"`
	// Sababi bloklangan foydalanuvchiga ko'rsatiladi
	BlockedReason string `json:"blocked_reason"`
	IsAdmin       bool   `json:"is_admin" doc:"Can open the admin panel"`
	// Verified: admin checked the driver's documents
	Verified bool `json:"verified"`
	// Licensed: taxi licence confirmed by the admin
	Licensed bool `json:"licensed"`
	// AvatarURL: profile photo ("" = none)
	AvatarURL string `json:"avatar_url"`
}

type pointDTO struct {
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
	Address string  `json:"address" doc:"Human-readable place, may be empty"`
}

type listingOwnerDTO struct {
	ID        string `json:"id" doc:"Profile id (public driver/passenger page)"`
	AvatarURL string `json:"avatar_url" doc:"Profile photo, empty = none"`
	FirstName string `json:"first_name"`
	Username  string `json:"username"`
	CarModel  string `json:"car_model"`
	CarBrand  string `json:"car_brand"`
	Gender    string `json:"gender" enum:",male,female"`
	// Rating from other users after trips (0 = none yet)
	Rating      float64 `json:"rating"`
	RatingCount int64   `json:"rating_count"`
	// Verified: admin checked this driver's documents
	Verified bool `json:"verified"`
	// Licensed: taxi licence confirmed by the admin
	Licensed bool `json:"licensed"`
}

type listingDTO struct {
	ID           string          `json:"id"`
	Kind         string          `json:"kind" enum:"offer,request"`
	FromRegion   string          `json:"from_region"`
	FromPlace    string          `json:"from_place"`
	ToRegion     string          `json:"to_region"`
	ToPlace      string          `json:"to_place"`
	FromDistrict string          `json:"from_district" doc:"District code or empty (whole region)"`
	ToDistrict   string          `json:"to_district"`
	DepartsAt    time.Time       `json:"departs_at"`
	Seats        int             `json:"seats"`
	Price        int64           `json:"price" doc:"UZS per seat, 0 = negotiable"`
	Comment      string          `json:"comment"`
	Phone        string          `json:"phone"`
	Status       string          `json:"status" enum:"active,closed"`
	Amenities    []string        `json:"amenities" doc:"offer: what the car has; request: what the passenger needs"`
	Parcel       bool            `json:"parcel" doc:"request: a parcel is sent instead of a passenger"`
	CarBrands    []string        `json:"car_brands" doc:"request: acceptable cars (make or model codes), empty = any"`
	Pickup       *pointDTO       `json:"pickup" doc:"request: pickup point chosen on the map"`
	CloseReason  string          `json:"close_reason" enum:",found_safar,found_other,cancelled,admin"`
	IsMine       bool            `json:"is_mine"`
	CreatedAt    time.Time       `json:"created_at"`
	Owner        listingOwnerDTO `json:"owner"`
}

func toProfileDTO(p entity.Profile) profileDTO {
	return profileDTO{
		ID:         p.ID.String(),
		TelegramID: p.TelegramID,
		FirstName:  p.FirstName,
		LastName:   p.LastName,
		Username:   p.Username,
		Role:       string(p.Role),
		Gender:     string(p.Gender),
		Phone:      p.Phone,
		CarModel:   p.CarModel,
		CarBrand:   p.CarBrand,
		Amenities:  p.Amenities,
		Onboarded:  p.Role.Valid() && p.Phone != "",
		Blocked:    p.Blocked(),

		BlockedReason: p.BlockedReason,
		Verified:      p.Verified,
		Licensed:      p.Licensed,
		AvatarURL:     mediaURL(p.AvatarID),
	}
}

// mediaURL is where the Mini App loads a photo from (public, immutable).
func mediaURL(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return "/v1/media/" + id.String() + ".jpg"
}

func toListingDTO(l entity.Listing, viewer uuid.UUID) listingDTO {
	var pickup *pointDTO
	if l.PickupLat != nil && l.PickupLng != nil {
		pickup = &pointDTO{Lat: *l.PickupLat, Lng: *l.PickupLng, Address: l.PickupAddress}
	}
	return listingDTO{
		Parcel:       l.Parcel,
		CarBrands:    nonNilStrings(l.CarBrands),
		Pickup:       pickup,
		CloseReason:  string(l.CloseReason),
		ID:           l.ID.String(),
		Kind:         string(l.Kind),
		FromRegion:   l.FromRegion,
		FromPlace:    l.FromPlace,
		ToRegion:     l.ToRegion,
		ToPlace:      l.ToPlace,
		FromDistrict: l.FromDistrict,
		ToDistrict:   l.ToDistrict,
		DepartsAt:    l.DepartsAt.UTC(),
		Seats:        l.Seats,
		Price:        l.Price,
		Comment:      l.Comment,
		Phone:        l.Phone,
		Status:       string(l.Status),
		Amenities:    l.Amenities,
		IsMine:       l.OwnerID == viewer,
		CreatedAt:    l.CreatedAt.UTC(),
		Owner: listingOwnerDTO{
			ID:          l.OwnerID.String(),
			AvatarURL:   mediaURL(l.Owner.AvatarID),
			FirstName:   l.Owner.FirstName,
			Username:    l.Owner.Username,
			CarModel:    l.Owner.CarModel,
			CarBrand:    l.Owner.CarBrand,
			Gender:      string(l.Owner.Gender),
			Rating:      l.Owner.Rating,
			RatingCount: l.Owner.RatingCount,
			Verified:    l.Owner.Verified,
			Licensed:    l.Owner.Licensed,
		},
	}
}

func currentProfile(ctx context.Context) (entity.Profile, error) {
	p, ok := ProfileFromContext(ctx)
	if !ok {
		return entity.Profile{}, huma.Error401Unauthorized("missing profile")
	}
	return p, nil
}

func registerSafar(api huma.API, profiles *profile.Service, listings *listing.Service, isAdmin func(int64) bool) {
	registerProfile(api, profiles, isAdmin)
	registerListings(api, listings)
}

func registerProfile(api huma.API, profiles *profile.Service, isAdmin func(int64) bool) {
	me := func(p entity.Profile) profileDTO {
		dto := toProfileDTO(p)
		dto.IsAdmin = isAdmin(p.TelegramID)
		return dto
	}
	type MeOutput struct {
		Body profileDTO
	}
	type UpdateMeInput struct {
		Body struct {
			Name      string   `json:"name,omitempty" maxLength:"60" doc:"Name shown on listings; empty keeps the current one"`
			Role      string   `json:"role" enum:"driver,passenger"`
			Gender    string   `json:"gender,omitempty" enum:",male,female" doc:"Optional"`
			Phone     string   `json:"phone" maxLength:"32" example:"+998901234567"`
			CarModel  string   `json:"car_model,omitempty" maxLength:"60" example:"Cobalt, oq"`
			CarBrand  string   `json:"car_brand,omitempty" example:"chevrolet"`
			Amenities []string `json:"amenities,omitempty" maxItems:"16" example:"[\"air_conditioner\",\"petrol\"]"`
		}
	}

	Register(api, TelegramOperation(huma.Operation{
		OperationID: "get-my-profile",
		Method:      stdhttp.MethodGet,
		Path:        "/me",
		Summary:     "Current Telegram user's profile",
		Tags:        []string{"profile"},
	}), func(ctx context.Context, _ *struct{}) (*MeOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		return &MeOutput{Body: me(p)}, nil
	})

	Register(api, TelegramOperation(huma.Operation{
		OperationID: "update-my-profile",
		Method:      stdhttp.MethodPut,
		Path:        "/me",
		Summary:     "Set role, phone and car",
		Tags:        []string{"profile"},
	}), func(ctx context.Context, input *UpdateMeInput) (*MeOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		updated, err := profiles.Update(ctx, p.ID, profile.UpdateInput{
			Name:      input.Body.Name,
			Role:      entity.Role(input.Body.Role),
			Gender:    entity.Gender(input.Body.Gender),
			Phone:     input.Body.Phone,
			CarModel:  input.Body.CarModel,
			CarBrand:  input.Body.CarBrand,
			Amenities: input.Body.Amenities,
		})
		switch {
		case errors.Is(err, profile.ErrInvalidRole):
			return nil, huma.Error422UnprocessableEntity(codeInvalidRole, &huma.ErrorDetail{Location: "body.role", Message: err.Error()})
		case errors.Is(err, profile.ErrInvalidPhone):
			return nil, huma.Error422UnprocessableEntity(codeInvalidPhone, &huma.ErrorDetail{Location: "body.phone", Message: err.Error()})
		case errors.Is(err, profile.ErrInvalidCarBrand):
			return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body.car_brand", Message: err.Error()})
		case errors.Is(err, profile.ErrInvalidAmenity):
			return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body.amenities", Message: err.Error()})
		case errors.Is(err, profile.ErrInvalidGender):
			return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body.gender", Message: err.Error()})
		case errors.Is(err, profile.ErrNameLong):
			return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body.name", Message: err.Error()})
		case errors.Is(err, profile.ErrCarModelLong):
			return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body.car_model", Message: err.Error()})
		case err != nil:
			return nil, huma.Error500InternalServerError("failed to update profile")
		}
		return &MeOutput{Body: me(updated)}, nil
	})
}

func registerListings(api huma.API, listings *listing.Service) {
	type SearchInput struct {
		Kind         string `query:"kind" enum:"offer,request" default:"offer" doc:"offer = drivers with seats, request = passengers looking for a ride"`
		From         string `query:"from" doc:"Origin region code"`
		To           string `query:"to" doc:"Destination region code"`
		FromDistrict string `query:"from_district" doc:"Origin district code (needs from)"`
		ToDistrict   string `query:"to_district" doc:"Destination district code (needs to)"`
		Date         string `query:"date" pattern:"^\\d{4}-\\d{2}-\\d{2}$" doc:"Departure day in Tashkent time, YYYY-MM-DD"`
		// Comma separated; listing must have all of them (e.g. air_conditioner,petrol)
		Amenities string `query:"amenities" doc:"Comma-separated amenity codes the listing must include"`
		Cars      string `query:"cars" doc:"offers: comma-separated car codes (make = any model of it)"`
		Parcel    string `query:"parcel" enum:",true,false" doc:"requests: true = parcels only, false = passengers only"`
		TimeFrom  string `query:"time_from" pattern:"^([01]\\d|2[0-3]):[0-5]\\d$" doc:"Departure time of day from (Tashkent), HH:MM"`
		Gender    string `query:"gender" enum:",male,female" doc:"Only listings whose owner has this gender"`
		Verified  bool   `query:"verified" doc:"true = only admin-verified drivers"`
		TimeTo    string `query:"time_to" pattern:"^([01]\\d|2[0-3]):[0-5]\\d$" doc:"Departure time of day before (Tashkent), HH:MM"`
		Page      int    `query:"page" minimum:"1" default:"1"`
		Limit     int    `query:"limit" minimum:"1" maximum:"50" default:"20"`
	}
	type PageOutput struct {
		Body struct {
			Items []listingDTO `json:"items"`
			Total int64        `json:"total"`
			Page  int          `json:"page"`
			Limit int          `json:"limit"`
		}
	}
	type IDInput struct {
		ID string `path:"id" format:"uuid"`
	}
	type ListingOutput struct {
		Body listingDTO
	}
	type CreateInput struct {
		Body struct {
			Kind          string    `json:"kind" enum:"offer,request"`
			FromRegion    string    `json:"from_region" example:"toshkent_sh"`
			FromPlace     string    `json:"from_place,omitempty" maxLength:"80" example:"Olmazor metro"`
			ToRegion      string    `json:"to_region" example:"samarqand"`
			ToPlace       string    `json:"to_place,omitempty" maxLength:"80"`
			FromDistrict  string    `json:"from_district,omitempty" example:"chilonzor"`
			ToDistrict    string    `json:"to_district,omitempty" example:"urgut"`
			DepartsAt     time.Time `json:"departs_at" doc:"RFC 3339 timestamp"`
			Seats         int       `json:"seats" minimum:"1" maximum:"8"`
			Price         int64     `json:"price,omitempty" minimum:"0" doc:"UZS per seat, 0 = negotiable"`
			Comment       string    `json:"comment,omitempty" maxLength:"500"`
			Amenities     []string  `json:"amenities,omitempty" maxItems:"16" doc:"offer: defaults to the driver's profile amenities; request: what the passenger needs"`
			Parcel        bool      `json:"parcel,omitempty" doc:"request: send a parcel instead of a passenger"`
			CarBrands     []string  `json:"car_brands,omitempty" maxItems:"30" doc:"request: acceptable cars"`
			PickupLat     *float64  `json:"pickup_lat,omitempty" doc:"request: pickup point"`
			PickupLng     *float64  `json:"pickup_lng,omitempty"`
			PickupAddress string    `json:"pickup_address,omitempty" maxLength:"160" doc:"request: address text for the pickup point"`
		}
	}
	type MineOutput struct {
		Body struct {
			Items []listingDTO `json:"items"`
		}
	}
	type CloseOutput struct {
		Body listingDTO
	}
	type CloseInput struct {
		ID   string `path:"id" format:"uuid"`
		Body *struct {
			Reason string `json:"reason,omitempty" enum:"found_safar,found_other,cancelled" doc:"Why the listing is closed; default cancelled"`
		}
	}

	Register(api, TelegramOperation(huma.Operation{
		OperationID: "search-listings",
		Method:      stdhttp.MethodGet,
		Path:        "/listings",
		Summary:     "Search active listings by route and day",
		Tags:        []string{"listings"},
	}), func(ctx context.Context, input *SearchInput) (*PageOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		search := listing.SearchInput{
			Kind:         entity.ListingKind(input.Kind),
			FromRegion:   input.From,
			ToRegion:     input.To,
			Page:         input.Page,
			Limit:        input.Limit,
			Amenities:    splitCSV(input.Amenities),
			FromDistrict: input.FromDistrict,
			ToDistrict:   input.ToDistrict,
			CarBrands:    splitCSV(input.Cars),
			TimeFrom:     input.TimeFrom,
			TimeTo:       input.TimeTo,
			Gender:       entity.Gender(input.Gender),
			VerifiedOnly: input.Verified,
			ViewerID:     p.ID,
		}
		// Haydovchi faqat yo'lovchi buyurtmalarini, yo'lovchi faqat haydovchi safarlarini ko'radi
		if p.Role.Valid() {
			search.Kind = p.Role.WatchKind()
		}
		if input.Parcel != "" {
			v := input.Parcel == "true"
			search.Parcel = &v
		}
		if input.Date != "" {
			day, err := time.ParseInLocation(time.DateOnly, input.Date, listing.Tashkent)
			if err != nil {
				return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "query.date", Message: "expected YYYY-MM-DD"})
			}
			search.Date = &day
		}
		page, err := listings.Search(ctx, search)
		if err != nil {
			return nil, listingError(err)
		}
		out := &PageOutput{}
		out.Body.Items = make([]listingDTO, 0, len(page.Items))
		for _, item := range page.Items {
			out.Body.Items = append(out.Body.Items, toListingDTO(item, p.ID))
		}
		out.Body.Total, out.Body.Page, out.Body.Limit = page.Total, page.Page, page.Limit
		return out, nil
	})

	Register(api, TelegramOperation(huma.Operation{
		OperationID: "get-listing",
		Method:      stdhttp.MethodGet,
		Path:        "/listings/{id}",
		Summary:     "Listing details with contact phone",
		Tags:        []string{"listings"},
	}), func(ctx context.Context, input *IDInput) (*ListingOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(input.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		item, err := listings.Get(ctx, id)
		if err != nil {
			return nil, listingError(err)
		}
		return &ListingOutput{Body: toListingDTO(item, p.ID)}, nil
	})

	Register(api, TelegramOperation(huma.Operation{
		OperationID:   "create-listing",
		Method:        stdhttp.MethodPost,
		Path:          "/listings",
		Summary:       "Post a ride offer (drivers) or a ride request",
		Tags:          []string{"listings"},
		DefaultStatus: stdhttp.StatusCreated,
	}), func(ctx context.Context, input *CreateInput) (*ListingOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		created, err := listings.Create(ctx, p, listing.CreateInput{
			Kind:          entity.ListingKind(input.Body.Kind),
			FromRegion:    input.Body.FromRegion,
			FromPlace:     input.Body.FromPlace,
			ToRegion:      input.Body.ToRegion,
			ToPlace:       input.Body.ToPlace,
			FromDistrict:  input.Body.FromDistrict,
			ToDistrict:    input.Body.ToDistrict,
			DepartsAt:     input.Body.DepartsAt,
			Seats:         input.Body.Seats,
			Price:         input.Body.Price,
			Comment:       input.Body.Comment,
			Amenities:     input.Body.Amenities,
			Parcel:        input.Body.Parcel,
			CarBrands:     input.Body.CarBrands,
			PickupLat:     input.Body.PickupLat,
			PickupLng:     input.Body.PickupLng,
			PickupAddress: input.Body.PickupAddress,
		})
		if err != nil {
			return nil, listingError(err)
		}
		return &ListingOutput{Body: toListingDTO(created, p.ID)}, nil
	})

	Register(api, TelegramOperation(huma.Operation{
		OperationID: "list-my-listings",
		Method:      stdhttp.MethodGet,
		Path:        "/me/listings",
		Summary:     "Listings posted by the current user",
		Tags:        []string{"listings"},
	}), func(ctx context.Context, _ *struct{}) (*MineOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		items, err := listings.Mine(ctx, p)
		if err != nil {
			return nil, listingError(err)
		}
		out := &MineOutput{}
		out.Body.Items = make([]listingDTO, 0, len(items))
		for _, item := range items {
			out.Body.Items = append(out.Body.Items, toListingDTO(item, p.ID))
		}
		return out, nil
	})

	Register(api, TelegramOperation(huma.Operation{
		OperationID: "close-listing",
		Method:      stdhttp.MethodPost,
		Path:        "/listings/{id}/close",
		Summary:     "Close own listing (\"Topdim\": found someone, or plans changed)",
		Tags:        []string{"listings"},
	}), func(ctx context.Context, input *CloseInput) (*CloseOutput, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(input.ID)
		if err != nil {
			return nil, huma.Error404NotFound(codeNotFound)
		}
		reason := entity.CloseReason("")
		if input.Body != nil {
			reason = entity.CloseReason(input.Body.Reason)
		}
		if err := listings.Close(ctx, p.ID, id, reason); err != nil {
			return nil, listingError(err)
		}
		item, err := listings.Get(ctx, id)
		if err != nil {
			return nil, listingError(err)
		}
		return &CloseOutput{Body: toListingDTO(item, p.ID)}, nil
	})
}

func registerRegions(api huma.API) {
	type RegionsOutput struct {
		Body struct {
			Items []string `json:"items"`
		}
	}
	Register(api, huma.Operation{
		OperationID: "list-regions",
		Method:      stdhttp.MethodGet,
		Path:        "/regions",
		Summary:     "Region codes accepted by listings",
		Tags:        []string{"listings"},
	}, func(context.Context, *struct{}) (*RegionsOutput, error) {
		out := &RegionsOutput{}
		out.Body.Items = entity.Regions
		return out, nil
	})
}

func registerCatalog(api huma.API) {
	type CatalogOutput struct {
		Body struct {
			Regions   []string     `json:"regions"`
			Amenities []string     `json:"amenities"`
			CarBrands []string     `json:"car_brands" doc:"All accepted car codes: makes and models"`
			CarMakes  []carMakeDTO `json:"car_makes"`
		}
	}
	Register(api, huma.Operation{
		OperationID: "get-catalog",
		Method:      stdhttp.MethodGet,
		Path:        "/catalog",
		Summary:     "Codes for regions, amenities and car brands",
		Tags:        []string{"listings"},
	}, func(context.Context, *struct{}) (*CatalogOutput, error) {
		out := &CatalogOutput{}
		out.Body.Regions, out.Body.Amenities, out.Body.CarBrands = entity.Regions, entity.Amenities, entity.CarBrands
		for _, mk := range entity.CarMakes {
			out.Body.CarMakes = append(out.Body.CarMakes, carMakeDTO{Code: mk.Code, Models: nonNilStrings(mk.Models)})
		}
		return out, nil
	})
}

type carMakeDTO struct {
	Code   string   `json:"code"`
	Models []string `json:"models"`
}

func nonNilStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func registerFeedback(api huma.API, svc *feedback.Service) {
	type Input struct {
		Body struct {
			Rating    int    `json:"rating" minimum:"1" maximum:"5"`
			Comment   string `json:"comment,omitempty" maxLength:"1000"`
			ListingID string `json:"listing_id,omitempty" doc:"Listing just closed with Topdim (optional)"`
		}
	}
	type Output struct {
		Body struct {
			ID string `json:"id"`
		}
	}
	Register(api, TelegramOperation(huma.Operation{
		OperationID:   "send-feedback",
		Method:        stdhttp.MethodPost,
		Path:          "/feedback",
		Summary:       "Rate the app (1-5) with an optional comment",
		Tags:          []string{"feedback"},
		DefaultStatus: stdhttp.StatusCreated,
	}), func(ctx context.Context, in *Input) (*Output, error) {
		p, err := currentProfile(ctx)
		if err != nil {
			return nil, err
		}
		input := feedback.Input{Rating: in.Body.Rating, Comment: in.Body.Comment}
		if in.Body.ListingID != "" {
			id, err := uuid.Parse(in.Body.ListingID)
			if err != nil {
				return nil, huma.Error404NotFound(codeNotFound)
			}
			input.ListingID = &id
		}
		f, err := svc.Submit(ctx, p, input)
		switch {
		case errors.Is(err, feedback.ErrNotYours):
			return nil, huma.Error404NotFound(codeNotFound)
		case errors.Is(err, feedback.ErrInvalidRating), errors.Is(err, feedback.ErrCommentLong):
			return nil, huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body", Message: err.Error()})
		case err != nil:
			return nil, huma.Error500InternalServerError("failed to save feedback")
		}
		out := &Output{}
		out.Body.ID = f.ID.String()
		return out, nil
	})
}

func splitCSV(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func listingError(err error) error {
	var verr *listing.ValidationError
	switch {
	case errors.As(err, &verr):
		return huma.Error422UnprocessableEntity(codeValidation, &huma.ErrorDetail{Location: "body." + verr.Field, Message: verr.Message})
	case errors.Is(err, listing.ErrBlocked):
		return huma.Error403Forbidden(codeBlocked)
	case errors.Is(err, listing.ErrPhoneRequired):
		return huma.Error409Conflict(codePhoneRequired)
	case errors.Is(err, listing.ErrDriverOnly):
		return huma.Error403Forbidden(codeDriverOnly)
	case errors.Is(err, listing.ErrPassengerOnly):
		return huma.Error403Forbidden(codePassengerOnly)
	case errors.Is(err, listing.ErrTooManyListings):
		return huma.Error409Conflict(codeTooManyListings)
	case errors.Is(err, listing.ErrForbidden):
		return huma.Error403Forbidden(codeForbidden)
	case errors.Is(err, listing.ErrNotFound):
		return huma.Error404NotFound(codeNotFound)
	case errors.Is(err, listing.ErrAlreadyClosed):
		return huma.Error409Conflict(codeAlreadyClosed)
	default:
		return huma.Error500InternalServerError("unexpected error")
	}
}
