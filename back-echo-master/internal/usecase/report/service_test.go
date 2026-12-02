package report

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

func TestReportFlow(t *testing.T) {
	store := memory.NewStore()
	ctx := context.Background()
	svc := NewService(store.Reports(), store.Listings(), store.Profiles())
	a, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: 1, FirstName: "A"})
	b, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: 2, FirstName: "B"})
	l, _ := store.Listings().Create(ctx, repo.CreateListingParams{ID: uuid.New(), OwnerID: b.ID, Kind: entity.ListingOffer, DepartsAt: time.Now(), Seats: 1})

	r, err := svc.Create(ctx, a, Input{ListingID: &l.ID, Reason: entity.ReportFake, Comment: " soxta "})
	if err != nil || r.TargetID != b.ID || r.Comment != "soxta" || r.Status != "open" {
		t.Fatalf("create: %v %+v", err, r)
	}
	if _, err := svc.Create(ctx, b, Input{ListingID: &l.ID, Reason: entity.ReportRude}); !errors.Is(err, ErrSelf) {
		t.Fatalf("self report: %v", err)
	}
	if _, err := svc.Create(ctx, a, Input{TargetID: b.ID, Reason: "weird"}); !errors.Is(err, ErrInvalidReason) {
		t.Fatalf("reason: %v", err)
	}
	if _, err := svc.Create(ctx, a, Input{TargetID: uuid.New(), Reason: entity.ReportOther}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing target: %v", err)
	}
	for i := 0; i < MaxPerDay; i++ {
		_, _ = svc.Create(ctx, a, Input{TargetID: b.ID, Reason: entity.ReportOther})
	}
	if _, err := svc.Create(ctx, a, Input{TargetID: b.ID, Reason: entity.ReportOther}); !errors.Is(err, ErrTooMany) {
		t.Fatalf("rate limit: %v", err)
	}
	items, total, _ := store.Admin().Reports(ctx, "open", 50, 0)
	if total != MaxPerDay || items[0].TargetName != "B" || items[0].TargetReports != MaxPerDay {
		t.Fatalf("admin list: %d %+v", total, items[0])
	}
	ok, _ := store.Admin().ResolveReport(ctx, items[0].ID)
	if _, open, _ := store.Admin().Reports(ctx, "open", 50, 0); !ok || open != MaxPerDay-1 {
		t.Fatalf("resolve: ok=%v open=%d", ok, open)
	}
}
