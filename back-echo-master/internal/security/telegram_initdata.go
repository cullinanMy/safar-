package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
)

var (
	ErrInitDataMissingHash = errors.New("telegram initData: missing hash")
	ErrInitDataBadHash     = errors.New("telegram initData: signature mismatch")
	ErrInitDataExpired     = errors.New("telegram initData: expired")
	ErrInitDataNoUser      = errors.New("telegram initData: missing user")
)

// InitDataValidator verifies Telegram Mini App initData as described in
// https://core.telegram.org/bots/webapps#validating-data-received-via-the-mini-app
type InitDataValidator struct {
	secret []byte
	maxAge time.Duration
	now    func() time.Time
}

func NewInitDataValidator(botToken string, maxAge time.Duration) *InitDataValidator {
	mac := hmac.New(sha256.New, []byte("WebAppData"))
	mac.Write([]byte(botToken))
	return &InitDataValidator{secret: mac.Sum(nil), maxAge: maxAge, now: time.Now}
}

// Validate checks the signature and freshness and returns the signed user.
func (v *InitDataValidator) Validate(initData string) (entity.TelegramIdentity, error) {
	values, err := url.ParseQuery(initData)
	if err != nil {
		return entity.TelegramIdentity{}, fmt.Errorf("telegram initData: parse: %w", err)
	}

	hash := values.Get("hash")
	if hash == "" {
		return entity.TelegramIdentity{}, ErrInitDataMissingHash
	}

	expected := v.sign(values)
	given, err := hex.DecodeString(hash)
	if err != nil || !hmac.Equal(given, expected) {
		return entity.TelegramIdentity{}, ErrInitDataBadHash
	}

	authDate, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
	if err != nil {
		return entity.TelegramIdentity{}, ErrInitDataExpired
	}
	if v.maxAge > 0 && v.now().Sub(time.Unix(authDate, 0)) > v.maxAge {
		return entity.TelegramIdentity{}, ErrInitDataExpired
	}

	var user struct {
		ID           int64  `json:"id"`
		FirstName    string `json:"first_name"`
		LastName     string `json:"last_name"`
		Username     string `json:"username"`
		LanguageCode string `json:"language_code"`
	}
	if raw := values.Get("user"); raw == "" || json.Unmarshal([]byte(raw), &user) != nil || user.ID == 0 {
		return entity.TelegramIdentity{}, ErrInitDataNoUser
	}

	return entity.TelegramIdentity{
		ID:           user.ID,
		FirstName:    user.FirstName,
		LastName:     user.LastName,
		Username:     user.Username,
		LanguageCode: user.LanguageCode,
	}, nil
}

// Sign builds a valid initData string. Used by tests and local tooling.
func (v *InitDataValidator) Sign(values url.Values) string {
	values.Del("hash")
	values.Set("hash", hex.EncodeToString(v.sign(values)))
	return values.Encode()
}

func (v *InitDataValidator) sign(values url.Values) []byte {
	keys := make([]string, 0, len(values))
	for key := range values {
		if key != "hash" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)

	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, key+"="+values.Get(key))
	}

	mac := hmac.New(sha256.New, v.secret)
	mac.Write([]byte(strings.Join(pairs, "\n")))
	return mac.Sum(nil)
}
