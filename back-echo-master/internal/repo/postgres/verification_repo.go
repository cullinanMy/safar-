package postgres

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/sqlc"
)

// VerificationRepository: driver document checks (photos live in Telegram, we keep file_ids).
type VerificationRepository struct {
	queries *sqlc.Queries
}

func NewVerificationRepository(queries *sqlc.Queries) *VerificationRepository {
	return &VerificationRepository{queries: queries}
}

func (r *VerificationRepository) Open(ctx context.Context, profileID uuid.UUID) (entity.Verification, error) {
	v, err := r.queries.GetOpenVerification(ctx, profileID)
	if err != nil {
		return entity.Verification{}, mapNotFound(err)
	}
	return mapVerification(v), nil
}

func (r *VerificationRepository) Latest(ctx context.Context, profileID uuid.UUID) (entity.Verification, error) {
	v, err := r.queries.GetLatestVerification(ctx, profileID)
	if err != nil {
		return entity.Verification{}, mapNotFound(err)
	}
	return mapVerification(v), nil
}

func (r *VerificationRepository) Get(ctx context.Context, id uuid.UUID) (entity.Verification, error) {
	v, err := r.queries.GetVerification(ctx, id)
	if err != nil {
		return entity.Verification{}, mapNotFound(err)
	}
	return mapVerification(v), nil
}

func (r *VerificationRepository) Create(ctx context.Context, id, profileID uuid.UUID) (entity.Verification, error) {
	v, err := r.queries.CreateVerification(ctx, sqlc.CreateVerificationParams{ID: id, ProfileID: profileID})
	if err != nil {
		return entity.Verification{}, err
	}
	return mapVerification(v), nil
}

func (r *VerificationRepository) AddFile(ctx context.Context, id uuid.UUID, fileID string) (entity.Verification, error) {
	v, err := r.queries.AddVerificationFile(ctx, sqlc.AddVerificationFileParams{ID: id, FileID: fileID})
	if err != nil {
		return entity.Verification{}, mapNotFound(err)
	}
	return mapVerification(v), nil
}

func (r *VerificationRepository) Submit(ctx context.Context, id uuid.UUID) (entity.Verification, error) {
	v, err := r.queries.SubmitVerification(ctx, id)
	if err != nil {
		return entity.Verification{}, mapNotFound(err)
	}
	return mapVerification(v), nil
}

func (r *VerificationRepository) CancelDraft(ctx context.Context, profileID uuid.UUID) (bool, error) {
	n, err := r.queries.CancelVerification(ctx, profileID)
	return n > 0, err
}

func (r *VerificationRepository) Review(ctx context.Context, id uuid.UUID, status entity.VerificationStatus, reason string) (entity.Verification, error) {
	v, err := r.queries.ReviewVerification(ctx, sqlc.ReviewVerificationParams{ID: id, Status: string(status), RejectReason: reason})
	if err != nil {
		return entity.Verification{}, mapNotFound(err)
	}
	return mapVerification(v), nil
}

func (r *VerificationRepository) SaveFile(ctx context.Context, id, verificationID uuid.UUID, contentType string, data []byte, encrypted bool) error {
	return r.queries.CreateVerificationFile(ctx, sqlc.CreateVerificationFileParams{ID: id, VerificationID: verificationID, ContentType: contentType, Data: data, Encrypted: encrypted})
}

func (r *VerificationRepository) GetFile(ctx context.Context, id uuid.UUID) ([]byte, string, bool, error) {
	row, err := r.queries.GetVerificationFile(ctx, id)
	if err != nil {
		return nil, "", false, mapNotFound(err)
	}
	return row.Data, row.ContentType, row.Encrypted, nil
}

func (r *VerificationRepository) PurgeFiles(ctx context.Context, verificationID uuid.UUID) error {
	_, err := r.queries.PurgeVerificationFiles(ctx, verificationID)
	return err
}

func (r *VerificationRepository) DeleteStaleDrafts(ctx context.Context) (int64, error) {
	return r.queries.DeleteStaleDrafts(ctx)
}

func (r *VerificationRepository) RemoveFile(ctx context.Context, verificationID uuid.UUID, ref string) (entity.Verification, error) {
	v, err := r.queries.RemoveVerificationFileRef(ctx, sqlc.RemoveVerificationFileRefParams{ID: verificationID, FileID: ref})
	if err != nil {
		return entity.Verification{}, mapNotFound(err)
	}
	if id, ok := strings.CutPrefix(ref, "db:"); ok {
		if fid, err := uuid.Parse(id); err == nil {
			_ = r.queries.DeleteVerificationFile(ctx, fid)
		}
	}
	return mapVerification(v), nil
}

func mapVerification(v sqlc.Verification) entity.Verification {
	files := v.FileIds
	if files == nil {
		files = []string{}
	}
	return entity.Verification{
		ID: v.ID, ProfileID: v.ProfileID, Status: entity.VerificationStatus(v.Status), FileIDs: files, PhotosCount: int(v.PhotosCount), RejectReason: v.RejectReason,
		CreatedAt: v.CreatedAt.Time, SubmittedAt: timePtr(v.SubmittedAt), ReviewedAt: timePtr(v.ReviewedAt),
	}
}

// SubscriptionRepository: route subscriptions for bot alerts.
type SubscriptionRepository struct {
	queries *sqlc.Queries
}

func NewSubscriptionRepository(queries *sqlc.Queries) *SubscriptionRepository {
	return &SubscriptionRepository{queries: queries}
}

func (r *SubscriptionRepository) List(ctx context.Context, profileID uuid.UUID) ([]entity.Subscription, error) {
	rows, err := r.queries.ListSubscriptions(ctx, profileID)
	if err != nil {
		return nil, err
	}
	out := make([]entity.Subscription, 0, len(rows))
	for _, s := range rows {
		out = append(out, mapSubscription(s))
	}
	return out, nil
}

func (r *SubscriptionRepository) Count(ctx context.Context, profileID uuid.UUID) (int64, error) {
	return r.queries.CountSubscriptions(ctx, profileID)
}

func (r *SubscriptionRepository) Create(ctx context.Context, sub entity.Subscription) (entity.Subscription, error) {
	s, err := r.queries.CreateSubscription(ctx, sqlc.CreateSubscriptionParams{
		ID: sub.ID, ProfileID: sub.ProfileID, Kind: string(sub.Kind), FromRegion: sub.FromRegion, ToRegion: sub.ToRegion,
	 FromDistrict: sub.FromDistrict, ToDistrict: sub.ToDistrict,})
	if err != nil {
		return entity.Subscription{}, err
	}
	return mapSubscription(s), nil
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id, profileID uuid.UUID) (bool, error) {
	n, err := r.queries.DeleteSubscription(ctx, sqlc.DeleteSubscriptionParams{ID: id, ProfileID: profileID})
	return n > 0, err
}

func (r *SubscriptionRepository) Subscribers(ctx context.Context, kind entity.ListingKind, fromRegion, toRegion string, excludeOwner uuid.UUID) ([]entity.Subscriber, error) {
	rows, err := r.queries.ListSubscribers(ctx, sqlc.ListSubscribersParams{Kind: string(kind), FromRegion: fromRegion, ToRegion: toRegion, ExcludeOwner: excludeOwner})
	if err != nil {
		return nil, err
	}
	out := make([]entity.Subscriber, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.Subscriber{ProfileID: row.ProfileID, TelegramID: row.TelegramID, LanguageCode: row.LanguageCode})
	}
	return out, nil
}

func mapSubscription(s sqlc.Subscription) entity.Subscription {
	return entity.Subscription{ID: s.ID, ProfileID: s.ProfileID, Kind: entity.ListingKind(s.Kind), FromRegion: s.FromRegion, ToRegion: s.ToRegion, FromDistrict: s.FromDistrict, ToDistrict: s.ToDistrict, CreatedAt: s.CreatedAt.Time}
}
