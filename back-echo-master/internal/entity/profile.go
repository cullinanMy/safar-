package entity

import (
	"time"

	"github.com/google/uuid"
)

// Role is what the user does in Safar. Empty means onboarding is not finished.
type Role string

const (
	RoleNone      Role = ""
	RoleDriver    Role = "driver"
	RolePassenger Role = "passenger"
)

func (r Role) Valid() bool {
	return r == RoleDriver || r == RolePassenger
}

// WatchKind is the listing kind this role looks for: a driver looks for passenger
// requests, a passenger (or a user without a role yet) — for driver offers.
func (r Role) WatchKind() ListingKind {
	if r == RoleDriver {
		return ListingRequest
	}
	return ListingOffer
}

// Gender is optional; some passengers prefer to travel with a woman/man.
type Gender string

const (
	GenderNone   Gender = ""
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
)

func (g Gender) Valid() bool { return g == GenderNone || g == GenderMale || g == GenderFemale }

// Profile is a Telegram Mini App user. Identity fields come from verified initData.
type Profile struct {
	ID           uuid.UUID
	TelegramID   int64
	FirstName    string
	LastName     string
	Username     string
	LanguageCode string
	Role         Role
	Phone        string
	CarModel     string
	CarBrand     string
	Amenities    []string
	Gender       Gender
	// BlockedAt is set when an admin blocks the user: no new listings, existing ones hidden.
	BlockedAt *time.Time
	// BlockedReason is shown to the blocked user.
	BlockedReason string
	// NameLocked: the user edited their name in the app, Telegram's name no longer overwrites it.
	NameLocked bool
	// Verified: an admin checked the driver's documents (sent through the bot).
	Verified   bool
	VerifiedAt *time.Time
	// Licensed: the admin also saw a taxi licence (set together with Verified).
	Licensed bool
	// AvatarID: current profile photo (photos table), nil = none.
	AvatarID  *uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (p Profile) Blocked() bool { return p.BlockedAt != nil }

// TelegramIdentity is the user object Telegram signs inside initData.
type TelegramIdentity struct {
	ID           int64
	FirstName    string
	LastName     string
	Username     string
	LanguageCode string
}

// VerificationStatus is where a driver's document check stands.
type VerificationStatus string

const (
	VerificationDraft    VerificationStatus = "draft"   // bot is collecting photos
	VerificationPending  VerificationStatus = "pending" // submitted, waiting for an admin
	VerificationApproved VerificationStatus = "approved"
	VerificationRejected VerificationStatus = "rejected"
)

// Verification is one document-check request: photos arrive through the bot as Telegram file_ids.
type Verification struct {
	ID        uuid.UUID
	ProfileID uuid.UUID
	Status    VerificationStatus
	FileIDs   []string
	// PhotosCount survives the purge of the files after the decision.
	PhotosCount  int
	RejectReason string
	CreatedAt    time.Time
	SubmittedAt  *time.Time
	ReviewedAt   *time.Time
}

// Subscription: tell me through the bot when a new listing of this kind appears on this route.
type Subscription struct {
	ID         uuid.UUID
	ProfileID  uuid.UUID
	Kind       ListingKind
	FromRegion string
	ToRegion   string
	// Districts are optional and informational: alerts match by region.
	FromDistrict string
	ToDistrict   string
	CreatedAt    time.Time
}

// Subscriber is who to notify about a new listing.
type Subscriber struct {
	ProfileID    uuid.UUID
	TelegramID   int64
	LanguageCode string
}
