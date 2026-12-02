package referral

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

func TestReferralFlow(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()
	svc := NewService(store.Referrals(), "@SafarBot", "https://safar.test", zerolog.Nop())
	now := time.Date(2030, 1, 10, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	ali := entity.Profile{ID: uuid.New(), FirstName: "Ali", CreatedAt: now.AddDate(0, -1, 0)}
	sum, err := svc.Summary(ctx, ali)
	if err != nil || len(sum.Code) != codeLen || sum.Link != "https://t.me/SafarBot?start=r_"+sum.Code || sum.Invited != 0 {
		t.Fatalf("summary: %+v %v", sum, err)
	}
	again, _ := svc.Summary(ctx, ali)
	if again.Code != sum.Code {
		t.Fatalf("code must be stable: %s vs %s", again.Code, sum.Code)
	}

	newbie := entity.Profile{ID: uuid.New(), FirstName: "Vali", CreatedAt: now.Add(-time.Hour)}
	if ok, err := svc.Claim(ctx, newbie, sum.Code); !ok || err != nil {
		t.Fatalf("claim: %v %v", ok, err)
	}
	if ok, _ := svc.Claim(ctx, newbie, sum.Code); ok {
		t.Fatal("second claim must not count")
	}
	if _, err := svc.Claim(ctx, ali, sum.Code); !errors.Is(err, ErrSelf) {
		t.Fatalf("self invite: %v", err)
	}
	old := entity.Profile{ID: uuid.New(), CreatedAt: now.Add(-ClaimWindow - time.Hour)}
	if _, err := svc.Claim(ctx, old, sum.Code); !errors.Is(err, ErrTooLate) {
		t.Fatalf("old user: %v", err)
	}
	if _, err := svc.Claim(ctx, newbie, "nope0000"); !errors.Is(err, ErrBadCode) {
		t.Fatalf("unknown code: %v", err)
	}
	if _, err := svc.Claim(ctx, newbie, "DROP TABLE"); !errors.Is(err, ErrBadCode) {
		t.Fatalf("garbage code: %v", err)
	}

	sum, _ = svc.Summary(ctx, ali)
	if sum.Invited != 1 {
		t.Fatalf("invited: %d", sum.Invited)
	}
	top, _ := svc.TopInviters(ctx, 10)
	if len(top) != 1 || top[0].ProfileID != ali.ID || top[0].Invited != 1 {
		t.Fatalf("top: %+v", top)
	}
}
