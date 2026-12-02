package entity

import (
	"time"

	"github.com/google/uuid"
)

// PhotoKind: profile picture or a car photo (drivers).
type PhotoKind string

const (
	PhotoAvatar PhotoKind = "avatar"
	PhotoCar    PhotoKind = "car"
)

// Photo is a stored image; the bytes live in the media store under ID.
type Photo struct {
	ID          uuid.UUID
	ProfileID   uuid.UUID
	Kind        PhotoKind
	ContentType string
	Size        int
	CreatedAt   time.Time
}
