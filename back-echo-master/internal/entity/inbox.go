package entity

import (
	"time"

	"github.com/google/uuid"
)

// SupportDirection: who wrote the message in a bot chat.
type SupportDirection string

const (
	SupportIn  SupportDirection = "in"  // user → bot
	SupportOut SupportDirection = "out" // admin → user (via bot)
)

// SupportMessage is one line of the chat between a user and the admins, kept so the
// admin panel can show the thread and answer from there.
type SupportMessage struct {
	ID              int64
	TelegramID      int64 // the user's chat
	Direction       SupportDirection
	Text            string
	AdminTelegramID int64 // for SupportOut
	ReadAt          *time.Time
	CreatedAt       time.Time
}

// SupportThread: one user in the admin inbox list.
type SupportThread struct {
	TelegramID    int64
	LastText      string
	LastDirection SupportDirection
	LastAt        time.Time
	Unread        int64
	ProfileID     *uuid.UUID // nil when the person never opened the Mini App
	FirstName     string
	LastName      string
	Username      string
	Phone         string
	Role          Role
	Blocked       bool
}
