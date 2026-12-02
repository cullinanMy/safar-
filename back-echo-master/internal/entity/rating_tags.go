package entity

import "github.com/google/uuid"

// Ready-made rating tags instead of free text: no insults to moderate, same in every language.
// Praise goes with 4–5 stars, complaints with 1–3.
const (
	TagOnTime     = "on_time"
	TagCleanCar   = "clean_car"
	TagCareful    = "careful"
	TagPolite     = "polite"
	TagFairPrice  = "fair_price"
	TagKeptDeal   = "kept_deal"
	TagLate       = "late"
	TagFast       = "fast_driving"
	TagDirtyCar   = "dirty_car"
	TagRaisedCost = "raised_price"
	TagRude       = "rude"
	TagNoShow     = "no_show"
	TagHaggled    = "haggled"
)

// MaxRatingTags per rating.
const MaxRatingTags = 6

type tagSet struct{ praise, complaint []string }

var ratingTags = map[Role]tagSet{
	RoleDriver: {
		praise:    []string{TagOnTime, TagCleanCar, TagCareful, TagPolite, TagFairPrice},
		complaint: []string{TagLate, TagFast, TagDirtyCar, TagRaisedCost, TagRude, TagNoShow},
	},
	RolePassenger: {
		praise:    []string{TagOnTime, TagPolite, TagKeptDeal},
		complaint: []string{TagLate, TagNoShow, TagRude, TagHaggled},
	},
}

// RatingTagsFor lists the tags that fit a rated person's role and the stars given.
func RatingTagsFor(role Role, stars int) []string {
	set := ratingTags[role]
	if role == "" {
		set = ratingTags[RolePassenger]
	}
	if stars >= 4 {
		return set.praise
	}
	return set.complaint
}

// IsComplaintTag: shown in red on the profile page.
func IsComplaintTag(tag string) bool {
	switch tag {
	case TagLate, TagFast, TagDirtyCar, TagRaisedCost, TagRude, TagNoShow, TagHaggled:
		return true
	}
	return false
}

// ValidRatingTags checks tags against the role and stars; returns them de-duplicated.
func ValidRatingTags(role Role, stars int, tags []string) ([]string, bool) {
	allowed := map[string]bool{}
	for _, t := range RatingTagsFor(role, stars) {
		allowed[t] = true
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		if !allowed[t] {
			return nil, false
		}
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	if len(out) > MaxRatingTags {
		return nil, false
	}
	return out, true
}

// TagCount is how many times a tag was chosen for someone.
type TagCount struct {
	Tag   string
	Total int64
}

// PublicProfile is the driver/passenger page: no phone, no Telegram id.
type PublicProfile struct {
	Profile     Profile
	Rating      float64
	RatingCount int64
	Trips       int64 // listings closed as "found through Safar"
	Tags        []TagCount
	CarPhotos   []Photo
}

// NoShowAlert: someone got "no_show" several times recently (admin attention).
type NoShowAlert struct {
	ProfileID uuid.UUID
	FirstName string
	LastName  string
	Username  string
	Role      Role
	Total     int64
}
