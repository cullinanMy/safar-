package entity

import "github.com/google/uuid"

// Inviter is a row of the admin "who brought the most people" list.
type Inviter struct {
	ProfileID uuid.UUID
	FirstName string
	LastName  string
	Username  string
	Role      Role
	Invited   int64
}

// ReferralSummary is what the profile page shows.
type ReferralSummary struct {
	Code    string
	Link    string
	Invited int64
}
