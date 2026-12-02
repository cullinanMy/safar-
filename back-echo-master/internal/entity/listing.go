package entity

import (
	"time"

	"github.com/google/uuid"
)

// ListingKind: a driver offers seats, a passenger requests a ride.
type ListingKind string

const (
	ListingOffer   ListingKind = "offer"
	ListingRequest ListingKind = "request"
)

func (k ListingKind) Valid() bool {
	return k == ListingOffer || k == ListingRequest
}

type ListingStatus string

const (
	ListingActive ListingStatus = "active"
	ListingClosed ListingStatus = "closed"
)

// CloseReason says why a listing was taken down ("Topdim" flow).
type CloseReason string

const (
	CloseFoundSafar CloseReason = "found_safar" // found someone through Safar
	CloseFoundOther CloseReason = "found_other" // found elsewhere
	CloseCancelled  CloseReason = "cancelled"   // plans changed
	CloseAdmin      CloseReason = "admin"       // closed by an admin
	CloseExpired    CloseReason = "expired"     // departure long past, nobody answered the follow-up
)

func (r CloseReason) ValidForOwner() bool {
	return r == CloseFoundSafar || r == CloseFoundOther || r == CloseCancelled
}

type Listing struct {
	ID         uuid.UUID
	OwnerID    uuid.UUID
	Kind       ListingKind
	FromRegion string
	FromPlace  string
	ToRegion   string
	ToPlace    string
	// District codes (tuman / viloyatga bo'ysunuvchi shahar); "" = whole region.
	FromDistrict string
	ToDistrict   string
	DepartsAt    time.Time
	Seats        int
	Price        int64
	Comment      string
	Phone        string
	Status       ListingStatus
	Amenities    []string
	// Parcel: the passenger sends a parcel instead of travelling (request only).
	Parcel bool
	// CarBrands a request accepts (make or model codes); empty = any car.
	CarBrands []string
	// Pickup point chosen on the map (request only); nil = not set.
	PickupLat     *float64
	PickupLng     *float64
	PickupAddress string
	CloseReason   CloseReason
	// ChannelMessageID: the post in the public Telegram channel (nil = not posted).
	ChannelMessageID *int64
	// FollowupSentAt: when "did the trip happen?" was asked (nil = not yet).
	FollowupSentAt *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time

	Owner ListingOwner
}

// ListingOwner is the public part of the owner's profile shown on a listing.
type ListingOwner struct {
	FirstName string
	Username  string
	CarModel  string
	CarBrand  string
	Gender    Gender
	// Verified: admin checked this driver's documents.
	Verified bool
	// Licensed: taxi licence confirmed by the admin.
	Licensed bool
	// Rating from other users after trips (0 = none yet).
	Rating      float64
	RatingCount int64
	// AvatarID: the owner's profile photo (nil = none).
	AvatarID *uuid.UUID

	// Internal: where to deliver bot notifications. Never exposed over HTTP.
	TelegramID   int64
	LanguageCode string
}
