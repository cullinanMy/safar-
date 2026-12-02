package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/sqlc"
)

// NotificationRepository: items behind the Mini App bell.
type NotificationRepository struct {
	queries *sqlc.Queries
}

func NewNotificationRepository(queries *sqlc.Queries) *NotificationRepository {
	return &NotificationRepository{queries: queries}
}

func (r *NotificationRepository) Create(ctx context.Context, n entity.Notification) (entity.Notification, error) {
	row, err := r.queries.CreateNotification(ctx, sqlc.CreateNotificationParams{
		ID: n.ID, ProfileID: n.ProfileID, Kind: string(n.Kind), Title: n.Title, Body: n.Body, Url: n.URL,
	})
	if err != nil {
		return entity.Notification{}, err
	}
	return mapNotification(row), nil
}

func (r *NotificationRepository) List(ctx context.Context, profileID uuid.UUID, limit, offset int) ([]entity.Notification, error) {
	rows, err := r.queries.ListNotifications(ctx, sqlc.ListNotificationsParams{ProfileID: profileID, Limit: int32(limit), Offset: int32(offset)})
	if err != nil {
		return nil, err
	}
	out := make([]entity.Notification, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapNotification(row))
	}
	return out, nil
}

func (r *NotificationRepository) CountUnread(ctx context.Context, profileID uuid.UUID) (int64, error) {
	return r.queries.CountUnreadNotifications(ctx, profileID)
}

func (r *NotificationRepository) MarkRead(ctx context.Context, id, profileID uuid.UUID) (bool, error) {
	n, err := r.queries.MarkNotificationRead(ctx, sqlc.MarkNotificationReadParams{ID: id, ProfileID: profileID})
	return n > 0, err
}

func (r *NotificationRepository) MarkAllRead(ctx context.Context, profileID uuid.UUID) (int64, error) {
	return r.queries.MarkAllNotificationsRead(ctx, profileID)
}

func (r *NotificationRepository) DeleteOld(ctx context.Context) (int64, error) {
	return r.queries.DeleteOldNotifications(ctx)
}

func mapNotification(n sqlc.Notification) entity.Notification {
	return entity.Notification{
		ID: n.ID, ProfileID: n.ProfileID, Kind: entity.NotificationKind(n.Kind), Title: n.Title, Body: n.Body, URL: n.Url,
		ReadAt: timePtr(n.ReadAt), CreatedAt: n.CreatedAt.Time,
	}
}
