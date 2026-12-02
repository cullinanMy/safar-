package security

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
)

func TestTokenManagerRoundTrip(t *testing.T) {
	manager := NewTokenManager("issuer", "secret", time.Minute, time.Hour)

	token, _, err := manager.GenerateAccessToken(entity.Principal{
		UserID:      uuid.New(),
		Email:       "user@example.com",
		DisplayName: "Test User",
	})
	if err != nil {
		t.Fatalf("generate access token: %v", err)
	}

	principal, err := manager.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("parse access token: %v", err)
	}

	if principal.Email != "user@example.com" {
		t.Fatalf("expected email to round-trip, got %s", principal.Email)
	}
}
