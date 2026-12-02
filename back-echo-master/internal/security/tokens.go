package security

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
)

type TokenManager struct {
	issuer          string
	signingKey      []byte
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

type AccessClaims struct {
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	jwt.RegisteredClaims
}

func NewTokenManager(issuer, signingKey string, accessTTL, refreshTTL time.Duration) *TokenManager {
	return &TokenManager{
		issuer:          issuer,
		signingKey:      []byte(signingKey),
		accessTokenTTL:  accessTTL,
		refreshTokenTTL: refreshTTL,
	}
}

func (m *TokenManager) GenerateAccessToken(principal entity.Principal) (string, time.Time, error) {
	expiresAt := time.Now().UTC().Add(m.accessTokenTTL)
	claims := AccessClaims{
		Email:       principal.Email,
		DisplayName: principal.DisplayName,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   principal.UserID.String(),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.signingKey)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expiresAt, nil
}

func (m *TokenManager) ParseAccessToken(token string) (entity.Principal, error) {
	parsed, err := jwt.ParseWithClaims(token, &AccessClaims{}, func(_ *jwt.Token) (any, error) {
		return m.signingKey, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}))
	if err != nil {
		return entity.Principal{}, err
	}

	claims, ok := parsed.Claims.(*AccessClaims)
	if !ok || !parsed.Valid {
		return entity.Principal{}, errors.New("invalid access claims")
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return entity.Principal{}, err
	}

	return entity.Principal{
		UserID:      userID,
		Email:       claims.Email,
		DisplayName: claims.DisplayName,
	}, nil
}

func (m *TokenManager) GenerateRefreshToken(_ context.Context) (string, string, time.Time, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", "", time.Time{}, err
	}

	rawToken := base64.RawURLEncoding.EncodeToString(bytes)
	hash := sha256.Sum256([]byte(rawToken))
	expiresAt := time.Now().UTC().Add(m.refreshTokenTTL)
	return rawToken, hex.EncodeToString(hash[:]), expiresAt, nil
}

func HashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
