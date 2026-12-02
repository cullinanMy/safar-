package feedback

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

func TestSubmitValidatesAndStores(t *testing.T) {
	store := memory.NewStore()
	ctx := context.Background()
	svc := NewService(store.Feedback(), store.Listings())
	me, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: 1, FirstName: "A"})
	other, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: 2, FirstName: "B"})
	mine, _ := store.Listings().Create(ctx, repo.CreateListingParams{ID: uuid.New(), OwnerID: me.ID, Kind: entity.ListingRequest, Seats: 1, DepartsAt: time.Now()})
	theirs, _ := store.Listings().Create(ctx, repo.CreateListingParams{ID: uuid.New(), OwnerID: other.ID, Kind: entity.ListingRequest, Seats: 1, DepartsAt: time.Now()})

	for _, bad := range []Input{{Rating: 0}, {Rating: 6}, {Rating: 5, Comment: strings.Repeat("x", 1001)}} {
		if _, err := svc.Submit(ctx, me, bad); err == nil {
			t.Fatalf("expected validation error for %+v", bad)
		}
	}
	if _, err := svc.Submit(ctx, me, Input{Rating: 4, ListingID: &theirs.ID}); !errors.Is(err, ErrNotYours) {
		t.Fatalf("someone else's listing must be refused, got %v", err)
	}
	f, err := svc.Submit(ctx, me, Input{Rating: 5, Comment: "  Zör ilova  ", ListingID: &mine.ID})
	if err != nil || f.Comment != "Zör ilova" || f.Rating != 5 || *f.ListingID != mine.ID {
		t.Fatalf("submit: %v %+v", err, f)
	}
	items, total, _ := store.Admin().ListFeedback(ctx, 0, 10, 0)
	if total != 1 || items[0].AuthorName != "A" {
		t.Fatalf("admin list: %d %+v", total, items)
	}
}
