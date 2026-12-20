package http

import (
	"context"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/labstack/echo/v4"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/security"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/profile"
)

type profileContextKey string

const currentProfileKey profileContextKey = "telegram-profile"

const telegramSecurityScheme = "telegramInitData"

// RequireTelegram authenticates Mini App requests sent as `Authorization: tma <initData>`.
// The signed Telegram user is mapped to a Safar profile (created on first visit).
// With devAuth (local only) `tma dev:<telegram_id>` is accepted without a signature.
func RequireTelegram(validator *security.InitDataValidator, devAuth bool, profiles *profile.Service) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		header := strings.TrimSpace(ctx.Header(echo.HeaderAuthorization))
		initData, ok := strings.CutPrefix(header, "tma ")
		if !ok || strings.TrimSpace(initData) == "" {
			writeUnauthorized(ctx, "expected tma authorization")
			return
		}

		identity, err := identityFromInitData(validator, devAuth, strings.TrimSpace(initData))
		if err != nil {
			writeUnauthorized(ctx, "invalid telegram init data")
			return
		}

		// Bot xabarlari ilovada tanlangan tilda kelsin (Telegram sozlamasidagi tilda emas).
		if lang := appLanguage(ctx.Header("Accept-Language")); lang != "" {
			identity.LanguageCode = lang
		}

		current, err := profiles.Authenticate(ctx.Context(), identity)
		if err != nil {
			ctx.SetStatus(500)
			ctx.SetHeader(echo.HeaderContentType, "application/problem+json")
			_, _ = ctx.BodyWriter().Write([]byte(`{"title":"Internal Server Error","status":500,"detail":"failed to load profile"}`))
			return
		}

		next(huma.WithValue(ctx, currentProfileKey, current))
	}
}

// appLanguage: the Mini App sends its chosen language as Accept-Language ("uz", "uz-Cyrl", "ru", "en").
// Anything else (a browser default like "ru-RU,ru;q=0.9") is ignored and Telegram's language stays.
func appLanguage(header string) string {
	switch strings.TrimSpace(header) {
	case "uz":
		return "uz"
	case "uz-Cyrl":
		return "uz-Cyrl"
	case "ru":
		return "ru"
	case "en":
		return "en"
	}
	return ""
}

func identityFromInitData(validator *security.InitDataValidator, devAuth bool, initData string) (entity.TelegramIdentity, error) {
	if devAuth {
		if raw, ok := strings.CutPrefix(initData, "dev:"); ok {
			id, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || id <= 0 {
				return entity.TelegramIdentity{}, security.ErrInitDataNoUser
			}
			return entity.TelegramIdentity{ID: id, FirstName: "Dev " + raw, Username: "dev_" + raw, LanguageCode: "uz"}, nil
		}
	}
	if validator == nil {
		return entity.TelegramIdentity{}, security.ErrInitDataBadHash
	}
	return validator.Validate(initData)
}

func ProfileFromContext(ctx context.Context) (entity.Profile, bool) {
	current, ok := ctx.Value(currentProfileKey).(entity.Profile)
	return current, ok
}

func TelegramOperation(op huma.Operation) huma.Operation {
	op.Security = []map[string][]string{{telegramSecurityScheme: {}}}
	return op
}
