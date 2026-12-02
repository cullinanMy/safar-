// Package feedback stores app ratings (1-5 stars) with an optional comment.
// People rate the app from their profile and when they close a listing with "Topdim".
package feedback

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

const MaxCommentLen = 1000

var (
	ErrInvalidRating = errors.New("feedback: rating must be 1..5")
	ErrCommentLong   = fmt.Errorf("feedback: comment must be at most %d characters", MaxCommentLen)
	ErrNotYours      = errors.New("feedback: listing not found or not yours")
)

type Service struct {
	feedback repo.FeedbackRepository
	listings repo.ListingRepository
	newID    func() uuid.UUID
}

func NewService(feedback repo.FeedbackRepository, listings repo.ListingRepository) *Service {
	return &Service{feedback: feedback, listings: listings, newID: uuid.New}
}

type Input struct {
	Rating  int
	Comment string
	// ListingID: the listing that was just closed with "Topdim" (optional, must be the author's).
	ListingID *uuid.UUID
}

func (s *Service) Submit(ctx context.Context, author entity.Profile, in Input) (entity.Feedback, error) {
	comment := strings.TrimSpace(in.Comment)
	switch {
	case in.Rating < 1 || in.Rating > 5:
		return entity.Feedback{}, ErrInvalidRating
	case len([]rune(comment)) > MaxCommentLen:
		return entity.Feedback{}, ErrCommentLong
	}
	if in.ListingID != nil {
		l, err := s.listings.GetByID(ctx, *in.ListingID)
		if errors.Is(err, repo.ErrNotFound) || (err == nil && l.OwnerID != author.ID) {
			return entity.Feedback{}, ErrNotYours
		}
		if err != nil {
			return entity.Feedback{}, fmt.Errorf("feedback: load listing: %w", err)
		}
	}
	return s.feedback.Create(ctx, repo.CreateFeedbackParams{
		ID: s.newID(), ProfileID: author.ID, ListingID: in.ListingID, Rating: in.Rating, Comment: comment,
	})
}
