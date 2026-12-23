package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/sqlc"
)

// TutorialRepository remembers which how-to video was sent automatically to whom.
type TutorialRepository struct {
	queries *sqlc.Queries
}

func NewTutorialRepository(queries *sqlc.Queries) *TutorialRepository {
	return &TutorialRepository{queries: queries}
}

func (r *TutorialRepository) MarkSent(ctx context.Context, profileID uuid.UUID, name string) (bool, error) {
	n, err := r.queries.MarkTutorialSent(ctx, sqlc.MarkTutorialSentParams{ProfileID: profileID, Name: name})
	return n > 0, err
}

func (r *TutorialRepository) UnmarkSent(ctx context.Context, profileID uuid.UUID, name string) error {
	return r.queries.UnmarkTutorialSent(ctx, sqlc.UnmarkTutorialSentParams{ProfileID: profileID, Name: name})
}
