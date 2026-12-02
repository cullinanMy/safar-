// Package report lets users complain about a listing or a person; admins review and block.
package report

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

const (
	MaxCommentLen = 500
	MaxPerDay     = 10
)

var (
	ErrNotFound      = errors.New("report: target not found")
	ErrSelf          = errors.New("report: cannot report yourself")
	ErrInvalidReason = errors.New("report: unknown reason")
	ErrCommentLong   = fmt.Errorf("report: comment must be at most %d characters", MaxCommentLen)
	ErrTooMany       = errors.New("report: too many reports today")
)

type Service struct {
	reports  repo.ReportRepository
	listings repo.ListingRepository
	profiles repo.ProfileRepository
	newID    func() uuid.UUID
}

func NewService(reports repo.ReportRepository, listings repo.ListingRepository, profiles repo.ProfileRepository) *Service {
	return &Service{reports: reports, listings: listings, profiles: profiles, newID: uuid.New}
}

type Input struct {
	// ListingID: complaint about a listing (its owner becomes the target).
	ListingID *uuid.UUID
	// TargetID: complaint about a person directly (used when ListingID is nil).
	TargetID uuid.UUID
	Reason   entity.ReportReason
	Comment  string
}

func (s *Service) Create(ctx context.Context, reporter entity.Profile, in Input) (entity.Report, error) {
	in.Comment = strings.TrimSpace(in.Comment)
	switch {
	case !in.Reason.Valid():
		return entity.Report{}, ErrInvalidReason
	case len([]rune(in.Comment)) > MaxCommentLen:
		return entity.Report{}, ErrCommentLong
	}
	target := in.TargetID
	if in.ListingID != nil {
		l, err := s.listings.GetByID(ctx, *in.ListingID)
		if errors.Is(err, repo.ErrNotFound) {
			return entity.Report{}, ErrNotFound
		}
		if err != nil {
			return entity.Report{}, err
		}
		target = l.OwnerID
	} else if _, err := s.profiles.GetByID(ctx, target); err != nil {
		return entity.Report{}, ErrNotFound
	}
	if target == reporter.ID {
		return entity.Report{}, ErrSelf
	}
	n, err := s.reports.RecentByReporter(ctx, reporter.ID)
	if err != nil {
		return entity.Report{}, err
	}
	if n >= MaxPerDay {
		return entity.Report{}, ErrTooMany
	}
	return s.reports.Create(ctx, entity.Report{ID: s.newID(), ReporterID: reporter.ID, TargetID: target, ListingID: in.ListingID, Reason: in.Reason, Comment: in.Comment})
}
