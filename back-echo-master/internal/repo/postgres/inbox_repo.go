package postgres

import (
	"context"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/sqlc"
)

type InboxRepository struct {
	queries *sqlc.Queries
}

func NewInboxRepository(queries *sqlc.Queries) *InboxRepository {
	return &InboxRepository{queries: queries}
}

func mapSupportMessage(m sqlc.SupportMessage) entity.SupportMessage {
	out := entity.SupportMessage{ID: m.ID, TelegramID: m.TelegramID, Direction: entity.SupportDirection(m.Direction), Text: m.Text, AdminTelegramID: m.AdminTelegramID, CreatedAt: m.CreatedAt.Time}
	if m.ReadAt.Valid {
		t := m.ReadAt.Time
		out.ReadAt = &t
	}
	return out
}

func (r *InboxRepository) Add(ctx context.Context, m entity.SupportMessage) (entity.SupportMessage, error) {
	row, err := r.queries.CreateSupportMessage(ctx, sqlc.CreateSupportMessageParams{TelegramID: m.TelegramID, Direction: string(m.Direction), Text: m.Text, AdminTelegramID: m.AdminTelegramID})
	if err != nil {
		return entity.SupportMessage{}, err
	}
	return mapSupportMessage(row), nil
}

func (r *InboxRepository) Threads(ctx context.Context, limit int) ([]entity.SupportThread, error) {
	rows, err := r.queries.SupportThreads(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	out := make([]entity.SupportThread, 0, len(rows))
	for _, x := range rows {
		out = append(out, entity.SupportThread{
			TelegramID: x.TelegramID, LastText: x.LastText, LastDirection: entity.SupportDirection(x.LastDirection), LastAt: x.LastAt.Time, Unread: x.Unread,
			ProfileID: uuidPtr(x.ProfileID), FirstName: x.FirstName.String, LastName: x.LastName.String, Username: x.Username.String, Phone: x.Phone.String,
			Role: entity.Role(x.Role.String), Blocked: x.BlockedAt.Valid,
		})
	}
	return out, nil
}

func (r *InboxRepository) Messages(ctx context.Context, telegramID int64, limit int) ([]entity.SupportMessage, error) {
	rows, err := r.queries.SupportMessages(ctx, sqlc.SupportMessagesParams{TelegramID: telegramID, Limit: int32(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]entity.SupportMessage, 0, len(rows))
	for _, x := range rows {
		out = append(out, mapSupportMessage(x))
	}
	return out, nil
}

func (r *InboxRepository) MarkRead(ctx context.Context, telegramID int64) (int64, error) {
	return r.queries.MarkSupportRead(ctx, telegramID)
}

func (r *InboxRepository) Unread(ctx context.Context) (int64, error) {
	return r.queries.SupportUnread(ctx)
}
