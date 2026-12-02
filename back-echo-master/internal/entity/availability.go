package entity

import (
	"time"

	"github.com/google/uuid"
)

// Availability: "Hozir bo'shman" — a driver with no fixed route, waiting in a region until a moment.
type Availability struct {
	ProfileID uuid.UUID
	Region    string
	District  string
	Seats     int
	Until     time.Time
	CreatedAt time.Time
}

// AvailableDriver is what a passenger sees in search: contact details included (they call directly).
type AvailableDriver struct {
	Availability
	FirstName   string
	Phone       string
	Username    string
	CarBrand    string
	CarModel    string
	Gender      Gender
	Verified    bool
	AvatarID    *uuid.UUID
	Rating      float64
	RatingCount int64
}

// AvailableRecipient: who to tell about a new request from their region.
type AvailableRecipient struct {
	ProfileID    uuid.UUID
	TelegramID   int64
	LanguageCode string
}
