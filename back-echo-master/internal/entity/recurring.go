package entity

import (
	"time"

	"github.com/google/uuid"
)

// RecurringTrip is a regular route ("har kuni 07:00 Toshkent -> Samarqand"). Every evening the bot asks
// the owner about tomorrow; on "Yes" a normal listing is created from this template.
type RecurringTrip struct {
	ID           uuid.UUID
	OwnerID      uuid.UUID
	Kind         ListingKind
	FromRegion   string
	FromDistrict string
	FromPlace    string
	ToRegion     string
	ToDistrict   string
	ToPlace      string
	// DepartTime is "HH:MM" in Tashkent time.
	DepartTime string
	// Weekdays is a bit mask: Monday = 1, Tuesday = 2 ... Sunday = 64.
	Weekdays      int
	Seats         int
	Price         int64
	Comment       string
	Amenities     []string
	Parcel        bool
	CarBrands     []string
	PickupLat     *float64
	PickupLng     *float64
	PickupAddress string
	Active        bool
	// Calendar days (Tashkent): last day asked about, confirmed by the owner, and posted.
	AskedFor     *time.Time
	ConfirmedFor *time.Time
	PostedFor    *time.Time
	CreatedAt    time.Time
}

// AllWeekdays is every day of the week.
const AllWeekdays = 127

// WeekdayBit returns the mask bit of a weekday (Monday = 1 ... Sunday = 64).
func WeekdayBit(d time.Weekday) int {
	return 1 << ((int(d) + 6) % 7)
}

// RecurringAsk is one evening question to send.
type RecurringAsk struct {
	ID           uuid.UUID
	TelegramID   int64
	LanguageCode string
}
