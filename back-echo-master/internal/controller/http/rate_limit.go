package http

import (
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"golang.org/x/time/rate"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/config"
)

type rateLimiter struct {
	mu         sync.Mutex
	now        func() time.Time
	policy     config.RateLimitRule
	clients    map[string]*rateLimiterClient
	requests   uint64
	staleAfter time.Duration
}

type rateLimiterClient struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func newRateLimiter(policy config.RateLimitRule) *rateLimiter {
	window := time.Duration(policy.WindowSec) * time.Second
	if window <= 0 {
		window = time.Minute
	}

	return &rateLimiter{
		now:        time.Now,
		policy:     policy,
		clients:    make(map[string]*rateLimiterClient),
		staleAfter: 2 * window,
	}
}

func (l *rateLimiter) middleware(scope string) func(huma.Context, func(huma.Context)) {
	if !rateLimitEnabled(l.policy) {
		return func(ctx huma.Context, next func(huma.Context)) {
			next(ctx)
		}
	}

	return func(ctx huma.Context, next func(huma.Context)) {
		key := scope + ":" + clientIPFromContext(ctx)
		retryAfter, ok := l.allow(key)
		if !ok {
			writeTooManyRequests(ctx, retryAfter)
			return
		}

		next(ctx)
	}
}

// ipShareFactor: O'zbekiston mobil operatorlari (CGNAT) minglab abonentni bitta IP ostiga chiqaradi —
// IP bo'yicha limit foydalanuvchi limitidan shuncha marta katta bo'ladi.
const ipShareFactor = 20

// perUserMiddleware limits by Telegram user (from the `tma <initData>` header) and, as a second line,
// by IP with a much larger budget. Unauthenticated requests get only the IP line.
//
// The user id is read from initData WITHOUT checking its signature — that is fine for a quota key:
// a forged id just moves the caller to another bucket, and the IP bucket still caps the total.
func (l *rateLimiter) perUserMiddleware(scope string) func(huma.Context, func(huma.Context)) {
	if !rateLimitEnabled(l.policy) {
		return func(ctx huma.Context, next func(huma.Context)) {
			next(ctx)
		}
	}
	ipPolicy := l.policy
	ipPolicy.Requests *= ipShareFactor
	ipLimiter := newRateLimiter(ipPolicy)
	ipLimiter.now = l.now

	return func(ctx huma.Context, next func(huma.Context)) {
		if retryAfter, ok := ipLimiter.allow(scope + ":ip:" + clientIPFromContext(ctx)); !ok {
			writeTooManyRequests(ctx, retryAfter)
			return
		}
		if uid := telegramUserIDFromAuth(ctx.Header("Authorization")); uid != 0 {
			if retryAfter, ok := l.allow(fmt.Sprintf("%s:u:%d", scope, uid)); !ok {
				writeTooManyRequests(ctx, retryAfter)
				return
			}
		}
		next(ctx)
	}
}

// telegramUserIDFromAuth extracts user.id from "tma <initData>" (unverified, for quota keys only).
func telegramUserIDFromAuth(header string) int64 {
	header = strings.TrimSpace(header)
	if len(header) < 4 || !strings.EqualFold(header[:4], "tma ") {
		return 0
	}
	values, err := url.ParseQuery(header[4:])
	if err != nil {
		return 0
	}
	raw := values.Get("user")
	if raw == "" {
		return 0
	}
	var u struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal([]byte(raw), &u); err != nil || u.ID <= 0 {
		return 0
	}
	return u.ID
}

func (l *rateLimiter) allow(key string) (time.Duration, bool) {
	now := l.now()

	l.mu.Lock()
	defer l.mu.Unlock()

	l.requests++
	if l.requests%100 == 0 {
		l.evictStale(now)
	}

	client, ok := l.clients[key]
	if !ok {
		client = &rateLimiterClient{
			limiter:  rate.NewLimiter(l.limit(), l.burst()),
			lastSeen: now,
		}
		l.clients[key] = client
	}

	client.lastSeen = now
	if client.limiter.AllowN(now, 1) {
		return 0, true
	}

	reservation := client.limiter.ReserveN(now, 1)
	if !reservation.OK() {
		return time.Second, false
	}

	retryAfter := reservation.DelayFrom(now)
	reservation.CancelAt(now)
	return retryAfter, false
}

func (l *rateLimiter) limit() rate.Limit {
	if l.policy.Requests <= 0 || l.policy.WindowSec <= 0 {
		return rate.Inf
	}
	return rate.Every(time.Duration(l.policy.WindowSec) * time.Second / time.Duration(l.policy.Requests))
}

func (l *rateLimiter) burst() int {
	if l.policy.Requests <= 0 {
		return 1
	}
	return l.policy.Requests
}

func (l *rateLimiter) evictStale(now time.Time) {
	for key, client := range l.clients {
		if now.Sub(client.lastSeen) > l.staleAfter {
			delete(l.clients, key)
		}
	}
}

func rateLimitEnabled(policy config.RateLimitRule) bool {
	return policy.Enabled && policy.Requests > 0 && policy.WindowSec > 0
}

func clientIPFromContext(ctx huma.Context) string {
	if forwarded := strings.TrimSpace(ctx.Header("X-Forwarded-For")); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		if len(parts) > 0 {
			if ip := strings.TrimSpace(parts[0]); ip != "" {
				return ip
			}
		}
	}

	if realIP := strings.TrimSpace(ctx.Header("X-Real-IP")); realIP != "" {
		return realIP
	}

	host, _, err := net.SplitHostPort(strings.TrimSpace(ctx.RemoteAddr()))
	if err == nil && host != "" {
		return host
	}

	if addr := strings.TrimSpace(ctx.RemoteAddr()); addr != "" {
		return addr
	}

	return "unknown"
}

func writeTooManyRequests(ctx huma.Context, retryAfter time.Duration) {
	seconds := int(math.Ceil(retryAfter.Seconds()))
	if seconds < 1 {
		seconds = 1
	}

	ctx.SetStatus(http.StatusTooManyRequests)
	ctx.SetHeader("Retry-After", fmt.Sprintf("%d", seconds))
	ctx.SetHeader("Content-Type", "application/problem+json")
	_, _ = fmt.Fprintf(
		ctx.BodyWriter(),
		`{"title":"Too Many Requests","status":429,"detail":"rate limit exceeded","retry_after_seconds":%d}`,
		seconds,
	)
}
