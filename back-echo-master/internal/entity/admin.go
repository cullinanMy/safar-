package entity

import (
	"time"

	"github.com/google/uuid"
)

type AdminStats struct {
	UsersTotal           int64
	Drivers              int64
	Passengers           int64
	UsersNew             int64 // since the "since" moment (last 24h)
	UsersBlocked         int64
	ListingsTotal        int64
	OffersActive         int64
	RequestsActive       int64
	ListingsNew          int64
	FoundViaSafar        int64 // listings closed with "found through Safar"
	FeedbackTotal        int64
	RatingAvg            float64
	ReportsOpen          int64
	VerificationsPending int64
	TopRoutes            []RouteCount
}

// DailyStats is the morning report for admins: what happened in [From, To) plus current totals.
type DailyStats struct {
	From, To time.Time
	// over the period
	UsersNew      int64
	DriversNew    int64
	PassengersNew int64
	OffersNew     int64
	RequestsNew   int64
	Contacts      int64 // "Qo'ng'iroq" taps (unique viewer per listing)
	FoundViaSafar int64
	Ratings       int64
	Misses        int64 // searches that found nothing
	// right now
	UsersTotal           int64
	Drivers              int64
	Passengers           int64
	OffersActive         int64
	RequestsActive       int64
	VerificationsPending int64
	ReportsOpen          int64
	TopMisses            []SearchMiss
	NoShows              []NoShowAlert
	Shares               int64 // listing shares over the period
	FreeMarks            int64 // "I am free" taps over the period
	FreeDrivers          int64 // distinct drivers who marked themselves free
	FreeNow              int64
}

// ShareStats: "Ulashish" numbers for the admin dashboard.
type ShareStats struct {
	Total   int64 // all time
	Recent  int64 // since the requested moment
	Sharers int64 // distinct people who shared at least once
	Top     []SharedListing
}

type SharedListing struct {
	ListingID  uuid.UUID
	Kind       ListingKind
	FromRegion string
	ToRegion   string
	OwnerName  string
	OwnerUser  string
	Shares     int64
}

// FreeDriverStats: "Hozir bo'shman" numbers for the admin dashboard.
type FreeDriverStats struct {
	FreeNow       int64 // marked free right now
	MarksRecent   int64 // taps since the requested moment
	DriversRecent int64 // distinct drivers since the requested moment
	MarksTotal    int64
	ByRegion      []RegionCount // free right now, per region
	// "Band bo'ldim" answers since the requested moment, and passengers' calls to free drivers
	FoundSafarRecent int64
	FoundOtherRecent int64
	BusyRecent       int64
	CallsRecent      int64
}

type RegionCount struct {
	Region string
	Total  int64
}

type RouteCount struct {
	FromRegion string
	ToRegion   string
	Total      int64
}

type AdminUser struct {
	Profile
	ListingsCount int64
}

type AdminListing struct {
	Listing
	OwnerBlocked bool
}

type BroadcastRecipient struct {
	ProfileID    uuid.UUID
	TelegramID   int64
	LanguageCode string
}

// SupportCard is shown in the Mini App as "Loyihani qo'llab-quvvatlash" when Enabled.
type SupportCard struct {
	Enabled    bool   `json:"enabled"`
	CardNumber string `json:"card_number"`
	Holder     string `json:"holder"`
	Bank       string `json:"bank"`
	Note       string `json:"note"`
	UpdatedBy  int64  `json:"updated_by,omitempty"`
}

// StartOfDay is midnight in Tashkent, used for "new today" counters.
func StartOfDay(t time.Time) time.Time {
	tz := time.FixedZone("Asia/Tashkent", 5*60*60)
	y, m, d := t.In(tz).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, tz)
}

// Feedback is an app rating (1-5) with an optional comment.
type Feedback struct {
	ID        uuid.UUID
	ProfileID uuid.UUID
	ListingID *uuid.UUID
	Rating    int
	Comment   string
	CreatedAt time.Time
}

// AdminFeedback is feedback with its author for the admin panel.
type AdminFeedback struct {
	Feedback
	AuthorName       string
	AuthorUsername   string
	AuthorTelegramID int64
	AuthorRole       Role
}

// SearchMiss aggregates searches that returned nothing on a route: demand with no supply.
type SearchMiss struct {
	Kind       ListingKind
	FromRegion string
	ToRegion   string
	// Tuman kodlari; "" — butun viloyat
	FromDistrict string
	ToDistrict   string
	Searches     int64
	People       int64
	// Upcoming: misses whose searched date is today or later (still actionable).
	Upcoming int64
	LastAt   time.Time
}

// Counterpart is someone the listing owner was in touch with around a trip (called or was called).
type Counterpart struct {
	ProfileID uuid.UUID
	FirstName string
	CarBrand  string
	CarModel  string
	Role      Role
}

// Rating: one user rates another after a trip.
type Rating struct {
	ID            uuid.UUID
	FromProfileID uuid.UUID
	ToProfileID   uuid.UUID
	ListingID     *uuid.UUID
	Stars         int
	Comment       string
	Tags          []string
	CreatedAt     time.Time
}

// ReportReason is why a user complains about another.
type ReportReason string

const (
	ReportFake       ReportReason = "fake"        // fake listing
	ReportWrongPhone ReportReason = "wrong_phone" // number does not answer / belongs to someone else
	ReportRude       ReportReason = "rude"
	ReportNoShow     ReportReason = "no_show" // agreed and did not come
	ReportOther      ReportReason = "other"
)

func (r ReportReason) Valid() bool {
	switch r {
	case ReportFake, ReportWrongPhone, ReportRude, ReportNoShow, ReportOther:
		return true
	}
	return false
}

type Report struct {
	ID         uuid.UUID
	ReporterID uuid.UUID
	TargetID   uuid.UUID
	ListingID  *uuid.UUID
	Reason     ReportReason
	Comment    string
	Status     string // open | resolved
	CreatedAt  time.Time
	ResolvedAt *time.Time
}

// AdminReport is a report with both sides for the admin panel.
type AdminReport struct {
	Report
	ReporterName       string
	ReporterTelegramID int64
	TargetName         string
	TargetUsername     string
	TargetTelegramID   int64
	TargetPhone        string
	TargetRole         Role
	TargetBlocked      bool
	TargetReports      int64 // how many reports this target has in total
}

// AdminVerification is a document check with the driver's details for the admin panel.
type AdminVerification struct {
	Verification
	FirstName  string
	LastName   string
	Username   string
	TelegramID int64
	Phone      string
	CarBrand   string
	CarModel   string
	Verified   bool
	Licensed   bool
}

// FollowupDue is an active listing whose departure passed; the owner should be asked how it went.
type FollowupDue struct {
	ID            uuid.UUID
	OwnerID       uuid.UUID
	Kind          ListingKind
	FromRegion    string
	ToRegion      string
	DepartsAt     time.Time
	OwnerTelegram int64
	OwnerLanguage string
}

// AdminUserDetail: everything the admin sees when opening one user.
type AdminUserDetail struct {
	Profile
	Stats    AdminUserStats
	Inviter  *PersonRef
	Ratings  []AdminUserRating
	Listings []AdminUserListing
	Reports  []AdminUserReport
}

type AdminUserStats struct {
	ListingsTotal    int64
	ListingsActive   int64
	FoundViaSafar    int64
	ContactsReceived int64 // people pressed "call" on this user's listings
	ContactsMade     int64 // this user pressed "call" on others' listings
	Rating           float64
	RatingCount      int64
	RatingsGiven     int64
	NoShows          int64
	ReportsAgainst   int64
	ReportsBy        int64
	Invited          int64
	Shares           int64
	Messages         int64 // written to the bot
}

// PersonRef is a short link to another user.
type PersonRef struct {
	ID         uuid.UUID
	FirstName  string
	Username   string
	TelegramID int64
	Role       Role
}

type AdminUserRating struct {
	ID        uuid.UUID
	Stars     int
	Tags      []string
	Comment   string
	CreatedAt time.Time
	From      PersonRef
	// Route of the trip the rating is about (empty when the listing is gone)
	FromRegion, ToRegion string
	DepartsAt            *time.Time
}

type AdminUserListing struct {
	ID                       uuid.UUID
	Kind                     ListingKind
	FromRegion, ToRegion     string
	FromDistrict, ToDistrict string
	DepartsAt                time.Time
	Seats                    int
	Price                    int64
	Status                   ListingStatus
	CloseReason              string
	CreatedAt                time.Time
}

type AdminUserReport struct {
	ID        uuid.UUID
	Reason    ReportReason
	Comment   string
	Status    string
	CreatedAt time.Time
	Reporter  PersonRef
}

// AudienceEntry: someone who opened a listing (Count = how many times) or tapped call/write on it.
type AudienceEntry struct {
	ProfileID  uuid.UUID
	FirstName  string
	LastName   string
	Username   string
	TelegramID int64
	At         time.Time // last view / the contact tap
	Count      int
}

// ListingAudience: admin's "who saw / who contacted" for one listing (lists capped at 200).
type ListingAudience struct {
	Viewers       []AudienceEntry
	Contacts      []AudienceEntry
	ViewersTotal  int64
	Opens         int64
	ContactsTotal int64
}
