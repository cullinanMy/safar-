package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/trace/noop"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/config"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/observability"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/security"
	authusecase "github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/auth"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/greeting"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/health"
)

type rateLimitUserRepoStub struct {
	user entity.User
}

func (r rateLimitUserRepoStub) GetByEmail(context.Context, string) (entity.User, error) {
	return r.user, nil
}

func (r rateLimitUserRepoStub) GetByID(context.Context, uuid.UUID) (entity.User, error) {
	return r.user, nil
}

type rateLimitSessionRepoStub struct {
	sessions map[string]entity.Session
}

func newRateLimitSessionRepoStub() *rateLimitSessionRepoStub {
	return &rateLimitSessionRepoStub{
		sessions: make(map[string]entity.Session),
	}
}

func (r *rateLimitSessionRepoStub) Create(_ context.Context, params repo.CreateSessionParams) (entity.Session, error) {
	session := entity.Session{
		ID:        params.ID,
		UserID:    params.UserID,
		TokenHash: params.TokenHash,
		UserAgent: params.UserAgent,
		IPAddress: params.IPAddress,
		ExpiresAt: time.Unix(params.ExpiresAt, 0).UTC(),
		CreatedAt: time.Now().UTC(),
	}
	r.sessions[params.TokenHash] = session
	return session, nil
}

func (r *rateLimitSessionRepoStub) GetByTokenHash(_ context.Context, tokenHash string) (entity.Session, error) {
	session, ok := r.sessions[tokenHash]
	if !ok {
		return entity.Session{}, authusecase.ErrInvalidCredentials
	}
	return session, nil
}

func (r *rateLimitSessionRepoStub) RevokeByID(_ context.Context, id uuid.UUID) error {
	for key, session := range r.sessions {
		if session.ID == id {
			now := time.Now().UTC()
			session.RevokedAt = &now
			r.sessions[key] = session
			return nil
		}
	}
	return nil
}

type authResponseBody struct {
	RefreshToken string `json:"refresh_token"`
}

func TestGlobalRateLimitAppliesToVersionedRoutesOnly(t *testing.T) {
	srv := newRateLimitTestServer(t, func(cfg *config.Config) {
		cfg.HTTP.RateLimit.Global = config.RateLimitRule{
			Enabled:   true,
			Requests:  1,
			WindowSec: 60,
		}
		cfg.HTTP.RateLimit.AuthLogin.Enabled = false
		cfg.HTTP.RateLimit.AuthRefresh.Enabled = false
	})

	// Autentifikatsiyasiz so'rov faqat IP chizig'iga tushadi: foydalanuvchi limiti × ipShareFactor (CGNAT uchun)
	for i := 1; i <= ipShareFactor; i++ {
		if r := performRequest(t, srv, http.MethodGet, "/v1/greetings/world", nil, "198.51.100.10:1000"); r.Code != http.StatusOK {
			t.Fatalf("request %d: expected 200, got %d", i, r.Code)
		}
	}
	second := performRequest(t, srv, http.MethodGet, "/v1/greetings/world", nil, "198.51.100.10:1000")
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("expected request %d to be rate limited, got %d", ipShareFactor+1, second.Code)
	}

	health := performRequest(t, srv, http.MethodGet, "/healthz", nil, "198.51.100.10:1000")
	if health.Code != http.StatusOK {
		t.Fatalf("expected health endpoint to bypass rate limiting, got %d", health.Code)
	}
}

func TestLoginRateLimitReturnsTooManyRequests(t *testing.T) {
	srv := newRateLimitTestServer(t, func(cfg *config.Config) {
		cfg.HTTP.RateLimit.Global.Enabled = false
		cfg.HTTP.RateLimit.AuthLogin = config.RateLimitRule{
			Enabled:   true,
			Requests:  1,
			WindowSec: 60,
		}
		cfg.HTTP.RateLimit.AuthRefresh.Enabled = false
	})

	body := []byte(`{"email":"admin@example.com","password":"changeme123"}`)

	first := performRequest(t, srv, http.MethodPost, "/v1/auth/login", body, "198.51.100.11:1000")
	if first.Code != http.StatusOK {
		t.Fatalf("expected first login request to succeed, got %d", first.Code)
	}

	second := performRequest(t, srv, http.MethodPost, "/v1/auth/login", body, "198.51.100.11:1000")
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("expected second login request to be rate limited, got %d", second.Code)
	}

	if retryAfter := second.Header().Get("Retry-After"); retryAfter == "" {
		t.Fatal("expected Retry-After header on rate-limited response")
	}
}

func TestRefreshRateLimitReturnsTooManyRequests(t *testing.T) {
	srv := newRateLimitTestServer(t, func(cfg *config.Config) {
		cfg.HTTP.RateLimit.Global.Enabled = false
		cfg.HTTP.RateLimit.AuthLogin = config.RateLimitRule{
			Enabled:   true,
			Requests:  10,
			WindowSec: 60,
		}
		cfg.HTTP.RateLimit.AuthRefresh = config.RateLimitRule{
			Enabled:   true,
			Requests:  1,
			WindowSec: 60,
		}
	})

	loginBody := []byte(`{"email":"admin@example.com","password":"changeme123"}`)
	loginResp := performRequest(t, srv, http.MethodPost, "/v1/auth/login", loginBody, "198.51.100.12:1000")
	if loginResp.Code != http.StatusOK {
		t.Fatalf("expected login request to succeed, got %d", loginResp.Code)
	}

	var loginPayload authResponseBody
	decodeJSON(t, loginResp, &loginPayload)

	firstRefresh := performRequest(t, srv, http.MethodPost, "/v1/auth/refresh", mustMarshal(t, map[string]string{
		"refresh_token": loginPayload.RefreshToken,
	}), "198.51.100.12:1000")
	if firstRefresh.Code != http.StatusOK {
		t.Fatalf("expected first refresh request to succeed, got %d", firstRefresh.Code)
	}

	var refreshPayload authResponseBody
	decodeJSON(t, firstRefresh, &refreshPayload)

	secondRefresh := performRequest(t, srv, http.MethodPost, "/v1/auth/refresh", mustMarshal(t, map[string]string{
		"refresh_token": refreshPayload.RefreshToken,
	}), "198.51.100.12:1000")
	if secondRefresh.Code != http.StatusTooManyRequests {
		t.Fatalf("expected second refresh request to be rate limited, got %d", secondRefresh.Code)
	}
}

func newRateLimitTestServer(t *testing.T, mutate func(*config.Config)) *Server {
	t.Helper()

	passwordHash, err := security.HashPassword("changeme123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	cfg := config.Config{
		App: config.App{
			Name:        "test-api",
			Environment: "test",
			Version:     "test",
		},
		HTTP: config.HTTP{
			Host:            "127.0.0.1",
			Port:            8080,
			ReadTimeoutSec:  15,
			WriteTimeoutSec: 15,
			IdleTimeoutSec:  30,
			CORSOrigins:     []string{"http://localhost:3000"},
			RateLimit: config.RateLimit{
				Global: config.RateLimitRule{
					Enabled:   false,
					Requests:  60,
					WindowSec: 60,
				},
				AuthLogin: config.RateLimitRule{
					Enabled:   true,
					Requests:  5,
					WindowSec: 60,
				},
				AuthRefresh: config.RateLimitRule{
					Enabled:   true,
					Requests:  10,
					WindowSec: 60,
				},
			},
		},
	}
	if mutate != nil {
		mutate(&cfg)
	}

	registry := prometheus.NewRegistry()
	metrics, err := observability.NewMetrics(registry)
	if err != nil {
		t.Fatalf("new metrics: %v", err)
	}

	user := entity.User{
		ID:           uuid.New(),
		Email:        "admin@example.com",
		DisplayName:  "Admin",
		PasswordHash: passwordHash,
	}
	sessions := newRateLimitSessionRepoStub()
	tokenManager := security.NewTokenManager("issuer", "secret", time.Minute, time.Hour)

	return NewServer(Dependencies{
		Config:          cfg,
		Logger:          zerolog.Nop(),
		MetricsRegistry: registry,
		Metrics:         metrics,
		TracerProvider:  noop.NewTracerProvider(),
		Health:          health.NewService(),
		Greeting:        greeting.NewService(),
		Auth:            authusecase.NewService(rateLimitUserRepoStub{user: user}, sessions, tokenManager),
		TokenManager:    tokenManager,
	})
}

func performRequest(t *testing.T, srv *Server, method, path string, body []byte, remoteAddr string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.RemoteAddr = remoteAddr
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	rr := httptest.NewRecorder()
	srv.server.Handler.ServeHTTP(rr, req)
	return rr
}

func decodeJSON(t *testing.T, rr *httptest.ResponseRecorder, out any) {
	t.Helper()

	if err := json.Unmarshal(rr.Body.Bytes(), out); err != nil {
		t.Fatalf("decode json: %v", err)
	}
}

func mustMarshal(t *testing.T, value any) []byte {
	t.Helper()

	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal json: %v", err)
	}
	return data
}

func TestTelegramUserIDFromAuth(t *testing.T) {
	init := "query_id=AAH&user=" + url.QueryEscape(`{"id":123456,"first_name":"A"}`) + "&auth_date=1&hash=abc"
	if got := telegramUserIDFromAuth("tma " + init); got != 123456 {
		t.Fatalf("got %d", got)
	}
	for _, h := range []string{"", "Bearer x", "tma ", "tma user=notjson", "tma user=%7B%22id%22%3A-1%7D"} {
		if got := telegramUserIDFromAuth(h); got != 0 {
			t.Fatalf("%q: got %d", h, got)
		}
	}
}

func TestPerUserMiddlewareSeparatesUsersOnOneIP(t *testing.T) {
	l := newRateLimiter(config.RateLimitRule{Enabled: true, Requests: 2, WindowSec: 60})
	mw := l.perUserMiddleware("t")
	call := func(uid string) int {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/v1/x", nil)
		req.RemoteAddr = "10.0.0.1:1234"
		if uid != "" {
			req.Header.Set("Authorization", "tma user="+url.QueryEscape(`{"id":`+uid+`}`))
		}
		passed := false
		mw(humatest.NewContext(&huma.Operation{}, req, rec), func(huma.Context) { passed = true })
		if passed {
			return http.StatusOK
		}
		return rec.Code
	}
	// user 1: 2 ta o'tadi, 3-si 429; user 2 (o'sha IP) hali ham o'tadi
	if call("1") != 200 || call("1") != 200 || call("1") != 429 {
		t.Fatal("user 1 quota")
	}
	if call("2") != 200 {
		t.Fatal("user 2 must not share user 1's bucket")
	}
}
