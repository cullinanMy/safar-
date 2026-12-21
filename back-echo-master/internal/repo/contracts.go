package repo

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
)

type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (entity.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (entity.User, error)
}

type CreateSessionParams struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	UserAgent string
	IPAddress string
	ExpiresAt int64
}

type SessionRepository interface {
	Create(ctx context.Context, params CreateSessionParams) (entity.Session, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (entity.Session, error)
	RevokeByID(ctx context.Context, id uuid.UUID) error
}

// ErrNotFound is returned by repositories when a row does not exist.
var ErrNotFound = errors.New("repo: not found")

type ProfileRepository interface {
	GetByTelegramID(ctx context.Context, telegramID int64) (entity.Profile, error)
	GetByID(ctx context.Context, id uuid.UUID) (entity.Profile, error)
	UpsertIdentity(ctx context.Context, id uuid.UUID, identity entity.TelegramIdentity) (entity.Profile, error)
	UpdateDetails(ctx context.Context, params UpdateProfileParams) (entity.Profile, error)
	// UpdateName stores a name typed in the app; Telegram's name no longer overwrites it.
	UpdateName(ctx context.Context, id uuid.UUID, name string) (entity.Profile, error)
	// SetVerified sets the badge; licensed is kept only while verified.
	SetVerified(ctx context.Context, id uuid.UUID, verified, licensed bool) (entity.Profile, error)
}

type UpdateProfileParams struct {
	ID        uuid.UUID
	Role      entity.Role
	Phone     string
	CarModel  string
	CarBrand  string
	Amenities []string
	Gender    entity.Gender
}

type CreateListingParams struct {
	ID            uuid.UUID
	OwnerID       uuid.UUID
	Kind          entity.ListingKind
	FromRegion    string
	FromPlace     string
	ToRegion      string
	ToPlace       string
	DepartsAt     time.Time
	Seats         int
	Price         int64
	Comment       string
	Phone         string
	Amenities     []string
	FromDistrict  string
	ToDistrict    string
	Parcel        bool
	CarBrands     []string
	PickupLat     *float64
	PickupLng     *float64
	PickupAddress string
}

type ListingFilter struct {
	Kind          entity.ListingKind
	DepartsAfter  time.Time
	FromRegion    string // empty = any
	ToRegion      string // empty = any
	DepartsBefore *time.Time
	Amenities     []string // listing must have all of these
	FromDistrict  string   // "" = any; else this district or listings without a district
	ToDistrict    string
	CarBrands     []string // owner's car must match one (make or model); empty = any
	Parcel        *bool    // nil = both
	// Time of day in Tashkent, minutes from midnight: from <= t < to (nil = open end)
	TimeFrom     *int
	TimeTo       *int
	Gender       entity.Gender // "" = any; else the owner's gender
	VerifiedOnly bool
	Limit        int
	Offset       int
}

// MatchFilter finds active listings of the opposite kind that fit a new listing.
type MatchFilter struct {
	Kind         entity.ListingKind
	FromRegion   string
	ToRegion     string
	DepartsFrom  time.Time
	DepartsTo    time.Time
	ExcludeOwner uuid.UUID
	MinSeats     int
	MaxSeats     int
	MustHave     []string // candidate must have all of these amenities
	Within       []string // nil = any; else candidate's amenities must be a subset
	WantedCars   []string // looking for offers: owner's car must be one of these (empty = any)
	OfferCar     *string  // looking for requests: the new offer's car; requests must accept it
}

type ListingRepository interface {
	Create(ctx context.Context, params CreateListingParams) (entity.Listing, error)
	GetByID(ctx context.Context, id uuid.UUID) (entity.Listing, error)
	ListActive(ctx context.Context, filter ListingFilter) ([]entity.Listing, int64, error)
	// ListByOwner returns the owner's listings; kind "" = all kinds.
	ListByOwner(ctx context.Context, ownerID uuid.UUID, kind entity.ListingKind) ([]entity.Listing, error)
	CountOpenByOwner(ctx context.Context, ownerID uuid.UUID, departsAfter time.Time) (int64, error)
	FindMatches(ctx context.Context, filter MatchFilter) ([]entity.Listing, error)
	// Close returns false when the listing does not exist, is not owned by ownerID, or is already closed.
	Close(ctx context.Context, id, ownerID uuid.UUID, reason entity.CloseReason) (bool, error)
	// UpdatePhone puts a changed phone number on the owner's active listings.
	UpdatePhone(ctx context.Context, ownerID uuid.UUID, phone string) error
	// SetChannelMessage remembers the channel post of a listing.
	SetChannelMessage(ctx context.Context, id uuid.UUID, messageID int64) error
	// CloseAs closes the owner's active listing with a reason (bot follow-up); false = not active / not theirs.
	CloseAs(ctx context.Context, id, ownerID uuid.UUID, reason entity.CloseReason) (bool, error)
}

// TripRepository backs the after-trip flow: follow-ups, who contacted whom, ratings.
type TripRepository interface {
	FollowupDue(ctx context.Context, departedBefore, notOlderThan time.Time) ([]entity.FollowupDue, error)
	MarkFollowupSent(ctx context.Context, listingID uuid.UUID) error
	// Expire closes listings whose departure is older than `before`; returns ids and channel message ids.
	Expire(ctx context.Context, before time.Time) ([]entity.Listing, error)
	// RecordContact returns true the first time this viewer contacts this listing.
	RecordContact(ctx context.Context, listingID, viewerID uuid.UUID) (bool, error)
	// RecordShare: the "Share" button was tapped on a listing (statistics only).
	RecordShare(ctx context.Context, listingID, profileID uuid.UUID) error
	// RecordView: viewer opened the listing (one row per viewer, counter + last time).
	RecordView(ctx context.Context, listingID, viewerID uuid.UUID) error
	// Audience: who opened the listing and who tapped call/write (shown to its owner).
	Audience(ctx context.Context, listingID uuid.UUID) (entity.ListingAudience, error)
	Counterparts(ctx context.Context, listingID, ownerID uuid.UUID, from, to time.Time) ([]entity.Counterpart, error)
	Rate(ctx context.Context, r entity.Rating) (entity.Rating, error)
	ProfileRating(ctx context.Context, profileID uuid.UUID) (avg float64, total int64, err error)
	// PublicProfile: profile + rating + finished trips (ErrNotFound if missing).
	PublicProfile(ctx context.Context, profileID uuid.UUID) (entity.PublicProfile, error)
	RatingTags(ctx context.Context, profileID uuid.UUID) ([]entity.TagCount, error)
}

// VerificationRepository stores driver document checks.
type VerificationRepository interface {
	// Open returns the draft/pending request of a profile (ErrNotFound if none).
	Open(ctx context.Context, profileID uuid.UUID) (entity.Verification, error)
	// Latest returns the newest request of a profile, any status (ErrNotFound if none).
	Latest(ctx context.Context, profileID uuid.UUID) (entity.Verification, error)
	Get(ctx context.Context, id uuid.UUID) (entity.Verification, error)
	Create(ctx context.Context, id, profileID uuid.UUID) (entity.Verification, error)
	AddFile(ctx context.Context, id uuid.UUID, fileID string) (entity.Verification, error)
	Submit(ctx context.Context, id uuid.UUID) (entity.Verification, error)
	CancelDraft(ctx context.Context, profileID uuid.UUID) (bool, error)
	Review(ctx context.Context, id uuid.UUID, status entity.VerificationStatus, reason string) (entity.Verification, error)
	// Photos uploaded from the Mini App live in the database (ref "db:<id>" in FileIDs).
	SaveFile(ctx context.Context, id, verificationID uuid.UUID, contentType string, data []byte, encrypted bool) error
	GetFile(ctx context.Context, id uuid.UUID) (data []byte, contentType string, encrypted bool, err error)
	// PurgeFiles deletes the stored photos of a request and clears the references (count is kept).
	PurgeFiles(ctx context.Context, verificationID uuid.UUID) error
	// DeleteStaleDrafts removes drafts nobody submitted for two weeks.
	DeleteStaleDrafts(ctx context.Context) (int64, error)
	// RemoveFile drops a reference from a draft (and the stored bytes for db refs).
	RemoveFile(ctx context.Context, verificationID uuid.UUID, ref string) (entity.Verification, error)
}

// SubscriptionRepository stores route subscriptions.
type SubscriptionRepository interface {
	List(ctx context.Context, profileID uuid.UUID) ([]entity.Subscription, error)
	Count(ctx context.Context, profileID uuid.UUID) (int64, error)
	Create(ctx context.Context, sub entity.Subscription) (entity.Subscription, error)
	Delete(ctx context.Context, id, profileID uuid.UUID) (bool, error)
	// Subscribers lists who wants to hear about a new listing of this kind on this route.
	Subscribers(ctx context.Context, kind entity.ListingKind, fromRegion, toRegion string, excludeOwner uuid.UUID) ([]entity.Subscriber, error)
}

// NotificationRepository stores the in-app bell items.
type NotificationRepository interface {
	Create(ctx context.Context, n entity.Notification) (entity.Notification, error)
	List(ctx context.Context, profileID uuid.UUID, limit, offset int) ([]entity.Notification, error)
	CountUnread(ctx context.Context, profileID uuid.UUID) (int64, error)
	MarkRead(ctx context.Context, id, profileID uuid.UUID) (bool, error)
	MarkAllRead(ctx context.Context, profileID uuid.UUID) (int64, error)
	DeleteOld(ctx context.Context) (int64, error)
}

// ReportRepository stores complaints.
type ReportRepository interface {
	Create(ctx context.Context, r entity.Report) (entity.Report, error)
	// RecentByReporter counts reports by one user in the last day (rate limit).
	RecentByReporter(ctx context.Context, reporterID uuid.UUID) (int64, error)
}

type SearchMiss struct {
	ProfileID    uuid.UUID
	Kind         entity.ListingKind
	FromRegion   string
	ToRegion     string
	FromDistrict string
	ToDistrict   string
	Date         *time.Time
}

// SearchMissRepository records searches that found nothing.
type SearchMissRepository interface {
	Record(ctx context.Context, miss SearchMiss) error
}

type CreateFeedbackParams struct {
	ID        uuid.UUID
	ProfileID uuid.UUID
	ListingID *uuid.UUID
	Rating    int
	Comment   string
}

type FeedbackRepository interface {
	Create(ctx context.Context, params CreateFeedbackParams) (entity.Feedback, error)
}

type AdminUserFilter struct {
	Role        string // "" | driver | passenger
	Search      string // name, username, phone or exact telegram id
	OnlyBlocked bool
	Limit       int
	Offset      int
}

type AdminListingFilter struct {
	Kind   string // "" | offer | request
	Status string // "" | active | closed | closed:<reason> (found_safar, found_other, cancelled, expired, admin)
	Search string // phone, owner name or username
	// DayFrom/DayTo: only listings departing in [DayFrom, DayTo); zero = any day.
	DayFrom, DayTo time.Time
	Limit          int
	Offset         int
}

type AdminRepository interface {
	// ListingAudience: who opened the listing and who tapped call/write (newest first).
	ListingAudience(ctx context.Context, listingID uuid.UUID) (entity.ListingAudience, error)
	Stats(ctx context.Context, since, departsAfter time.Time) (entity.AdminStats, error)
	// Daily counts what happened in [from, to) plus current totals (TopMisses is filled by the caller).
	Daily(ctx context.Context, from, to, departsAfter time.Time) (entity.DailyStats, error)
	ListUsers(ctx context.Context, filter AdminUserFilter) ([]entity.AdminUser, int64, error)
	SetBlocked(ctx context.Context, profileID uuid.UUID, blocked bool, reason string) (entity.Profile, error)
	ListListings(ctx context.Context, filter AdminListingFilter) ([]entity.AdminListing, int64, error)
	// UserDetail: one user with stats, ratings received, listings and reports (limit per list).
	UserDetail(ctx context.Context, id uuid.UUID, limit int) (entity.AdminUserDetail, error)
	// CloseListing closes any active listing regardless of owner; false if missing or already closed.
	CloseListing(ctx context.Context, id uuid.UUID) (bool, error)
	Recipients(ctx context.Context, role string) ([]entity.BroadcastRecipient, error)
	// ListFeedback: rating 0 = all.
	ListFeedback(ctx context.Context, rating, limit, offset int) ([]entity.AdminFeedback, int64, error)
	// SearchMisses since a moment, busiest routes first.
	SearchMisses(ctx context.Context, since time.Time) ([]entity.SearchMiss, error)
	// Reports: status "" = all, "open", "resolved".
	Reports(ctx context.Context, status string, limit, offset int) ([]entity.AdminReport, int64, error)
	ResolveReport(ctx context.Context, id uuid.UUID) (bool, error)
	// Verifications by status: draft, pending, approved, rejected.
	Verifications(ctx context.Context, status entity.VerificationStatus, limit, offset int) ([]entity.AdminVerification, int64, error)
	// Shares: how often listings were shared (totals + top listings since a moment).
	Shares(ctx context.Context, since time.Time) (entity.ShareStats, error)
	SharesInRange(ctx context.Context, from, to time.Time) (int64, error)
	// FreeDrivers: "Hozir bo'shman" numbers.
	FreeDrivers(ctx context.Context, now, since time.Time) (entity.FreeDriverStats, error)
	FreeDriversInRange(ctx context.Context, from, to time.Time) (marks, drivers int64, err error)
	// NoShows: people with at least minCount "no_show" tags since a moment.
	NoShows(ctx context.Context, since time.Time, minCount int64) ([]entity.NoShowAlert, error)
}

// AvailabilityRepository: drivers who are free right now in a region.
type AvailabilityRepository interface {
	Set(ctx context.Context, a entity.Availability) (entity.Availability, error)
	Get(ctx context.Context, profileID uuid.UUID) (entity.Availability, error) // ErrNotFound
	Clear(ctx context.Context, profileID uuid.UUID) (bool, error)
	ListInRegion(ctx context.Context, region string, now time.Time, viewer uuid.UUID) ([]entity.AvailableDriver, error)
	Recipients(ctx context.Context, region string, now time.Time, ownerID uuid.UUID) ([]entity.AvailableRecipient, error)
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
	// Log: one row per "I am free" tap (statistics).
	Log(ctx context.Context, profileID uuid.UUID, region string, hours int) error
	// RecordContact: a passenger tapped call on a free driver (one row per pair, last time kept).
	RecordContact(ctx context.Context, driverID, viewerID uuid.UUID) error
	// LogOutcome: what the driver said when tapping "Band bo'ldim" (found_safar | found_other | busy).
	LogOutcome(ctx context.Context, profileID uuid.UUID, region, outcome string) error
	// Counterparts: passengers who called this free driver since `since` (newest first).
	Counterparts(ctx context.Context, driverID uuid.UUID, since time.Time) ([]entity.Counterpart, error)
	// Related: a and b were connected through "Hozir bo'shman" since `since` (either one the driver).
	Related(ctx context.Context, a, b uuid.UUID, since time.Time) (bool, error)
	// RatedSince: from already rated to without a listing since `since` (one free-trip rating a day).
	RatedSince(ctx context.Context, from, to uuid.UUID, since time.Time) (bool, error)
}

// PhotoRepository: rows for profile and car photos (bytes are in the media store).
type PhotoRepository interface {
	Create(ctx context.Context, p entity.Photo) (entity.Photo, error)
	Get(ctx context.Context, id uuid.UUID) (entity.Photo, error)
	ListByProfile(ctx context.Context, profileID uuid.UUID) ([]entity.Photo, error)
	CountByKind(ctx context.Context, profileID uuid.UUID, kind entity.PhotoKind) (int64, error)
	// Delete removes the owner's photo; false if missing or someone else's.
	Delete(ctx context.Context, id, profileID uuid.UUID) (bool, error)
	// DeleteAll removes every photo of a profile and returns their ids (admin moderation).
	DeleteAll(ctx context.Context, profileID uuid.UUID) ([]uuid.UUID, error)
	SetAvatar(ctx context.Context, profileID uuid.UUID, photoID *uuid.UUID) error
}

// MediaStore keeps image bytes by key (local disk now; S3/MinIO can implement it later).
type MediaStore interface {
	Put(ctx context.Context, key string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error) // ErrNotFound when missing
	Delete(ctx context.Context, key string) error
}

// RecurringTripRepository stores regular routes and their daily ask/confirm/post state.
type RecurringTripRepository interface {
	Create(ctx context.Context, t entity.RecurringTrip) (entity.RecurringTrip, error)
	ListByOwner(ctx context.Context, ownerID uuid.UUID) ([]entity.RecurringTrip, error)
	Get(ctx context.Context, id uuid.UUID) (entity.RecurringTrip, error)
	CountByOwner(ctx context.Context, ownerID uuid.UUID) (int64, error)
	SetActive(ctx context.Context, id, ownerID uuid.UUID, active bool) (entity.RecurringTrip, error)
	Delete(ctx context.Context, id, ownerID uuid.UUID) (bool, error)
	// ToAsk: active trips running on tripDate (weekday bit) that were not asked about it yet.
	ToAsk(ctx context.Context, tripDate time.Time, weekdayBit int) ([]entity.RecurringAsk, error)
	// MarkAsked/MarkPosted are conditional: false when another worker already did it.
	MarkAsked(ctx context.Context, id uuid.UUID, tripDate time.Time) (bool, error)
	// Confirm: the owner said "yes" for tripDate (must be the day asked about); false if not applicable.
	Confirm(ctx context.Context, id, ownerID uuid.UUID, tripDate time.Time) (bool, error)
	ToPost(ctx context.Context) ([]entity.RecurringTrip, error)
	MarkPosted(ctx context.Context, id uuid.UUID, tripDate time.Time) (bool, error)
}

// ReferralRepository keeps personal invite codes and who brought whom.
type ReferralRepository interface {
	// CodeOf returns the profile's code (ErrNotFound if none yet).
	CodeOf(ctx context.Context, profileID uuid.UUID) (string, error)
	// CreateCode stores a code unless the profile already has one; a taken code returns an error.
	CreateCode(ctx context.Context, profileID uuid.UUID, code string) error
	// InviterByCode returns the code owner (ErrNotFound if unknown).
	InviterByCode(ctx context.Context, code string) (uuid.UUID, error)
	// Claim records invitee -> inviter; false if the invitee was already claimed.
	Claim(ctx context.Context, inviteeID, inviterID uuid.UUID) (bool, error)
	CountInvited(ctx context.Context, inviterID uuid.UUID) (int64, error)
	TopInviters(ctx context.Context, limit int) ([]entity.Inviter, error)
}

// SettingsRepository stores small JSON documents by key (ErrNotFound when missing).
type SettingsRepository interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte) error
}

// InboxRepository: messages written to the bot and the admins' answers (admin panel "Xabarlar").
type InboxRepository interface {
	Add(ctx context.Context, m entity.SupportMessage) (entity.SupportMessage, error)
	Threads(ctx context.Context, limit int) ([]entity.SupportThread, error)
	// Messages: the last `limit` lines of one chat, oldest first.
	Messages(ctx context.Context, telegramID int64, limit int) ([]entity.SupportMessage, error)
	MarkRead(ctx context.Context, telegramID int64) (int64, error)
	Unread(ctx context.Context) (int64, error)
}
