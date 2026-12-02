package support

import (
	"context"
	"errors"
	"testing"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

func TestSupportCardLifecycle(t *testing.T) {
	svc := NewService(memory.NewStore().Settings())
	ctx := context.Background()

	if _, ok, err := svc.Public(ctx); ok || err != nil {
		t.Fatalf("nothing configured yet: ok=%v err=%v", ok, err)
	}
	card, err := svc.Update(ctx, entity.SupportCard{Enabled: true, CardNumber: "9860 1701 0489 9548", Holder: "  Muslimbek  "}, 42)
	if err != nil || card.CardNumber != "9860170104899548" || card.Holder != "Muslimbek" {
		t.Fatalf("update: %+v %v", card, err)
	}
	pub, ok, _ := svc.Public(ctx)
	if !ok || pub.UpdatedBy != 0 || CardNetwork(pub.CardNumber) != "Humo" {
		t.Fatalf("public card: %+v ok=%v", pub, ok)
	}
	if _, err := svc.Update(ctx, entity.SupportCard{Enabled: true, CardNumber: "1234"}, 42); !errors.Is(err, ErrInvalidCard) {
		t.Fatalf("expected invalid card, got %v", err)
	}
	_, _ = svc.Update(ctx, entity.SupportCard{Enabled: false, CardNumber: "9860170104899548"}, 42)
	if _, ok, _ := svc.Public(ctx); ok {
		t.Fatal("disabled card must be hidden")
	}
}

func TestCardNetwork(t *testing.T) {
	for num, want := range map[string]string{"8600123412341234": "Uzcard", "9860123412341234": "Humo", "4111111111111111": "Visa"} {
		if got := CardNetwork(num); got != want {
			t.Fatalf("%s: got %q want %q", num, got, want)
		}
	}
}
