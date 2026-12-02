package entity

import (
	"time"

	"github.com/google/uuid"
)

// NotificationKind groups in-app notifications (the bell icon) so the UI can pick an icon.
type NotificationKind string

const (
	NotifyMatch        NotificationKind = "match"        // a fitting listing appeared for yours
	NotifySubscription NotificationKind = "subscription" // new listing on a subscribed route
	NotifyContact      NotificationKind = "contact"      // someone tapped call/write on your listing
	NotifyFollowup     NotificationKind = "followup"     // "did the trip happen?"
	NotifyRating       NotificationKind = "rating"       // someone rated you
	NotifyVerification NotificationKind = "verification" // document check result
	NotifyBroadcast    NotificationKind = "broadcast"    // message from the admins
	NotifyBlocked      NotificationKind = "blocked"
	NotifyReferral     NotificationKind = "referral"  // a friend joined through your invite link
	NotifyRecurring    NotificationKind = "recurring" // a regular trip was posted (or could not be)
)

// Notification is a copy of a bot message kept for the Mini App bell.
type Notification struct {
	ID        uuid.UUID
	ProfileID uuid.UUID
	Kind      NotificationKind
	Title     string
	Body      string
	// URL is an in-app path ("/listings/<id>", "/profile"); empty = nothing to open.
	URL       string
	ReadAt    *time.Time
	CreatedAt time.Time
}
