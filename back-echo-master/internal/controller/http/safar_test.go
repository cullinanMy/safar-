package http

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/trace/noop"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/config"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/observability"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/security"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/availability"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/feedback"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/greeting"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/health"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/listing"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/profile"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/subscription"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/tutorial"
)

const testBotToken = "123456:TEST-TOKEN"

type safarClient struct {
	t      *testing.T
	srv    *Server
	signer *security.InitDataValidator
	store  *memory.Store // admin test server only
	subs   *subscription.Service
}

func newSafarTestServer(t *testing.T, environment string, devAuth bool) *safarClient {
	t.Helper()
	cfg := config.Config{
		App:      config.App{Name: "safar-test", Environment: environment, Version: "test"},
		HTTP:     config.HTTP{Host: "127.0.0.1", Port: 8080, CORSOrigins: []string{"http://localhost:5173"}},
		Telegram: config.Telegram{BotToken: testBotToken, InitDataMaxAgeHours: 24, DevAuth: devAuth},
	}
	registry := prometheus.NewRegistry()
	metrics, err := observability.NewMetrics(registry)
	if err != nil {
		t.Fatalf("metrics: %v", err)
	}
	store := memory.NewStore()
	validator := security.NewInitDataValidator(testBotToken, 24*time.Hour)
	srv := NewServer(Dependencies{
		Config:          cfg,
		Logger:          zerolog.Nop(),
		MetricsRegistry: registry,
		Metrics:         metrics,
		TracerProvider:  noop.NewTracerProvider(),
		Health:          health.NewService(),
		Greeting:        greeting.NewService(),
		TokenManager:    security.NewTokenManager("issuer", "secret", time.Minute, time.Hour),
		InitData:        validator,
		Profiles:        profile.NewService(store.Profiles(), store.Listings()),
		Listings:        listing.NewService(store.Listings()),
		Feedback:        feedback.NewService(store.Feedback(), store.Listings()),
		// Hamma endpointlar ro'yxatdan o'tsin: Huma tur nomlari to'qnashsa (masalan, ikkita "CloseInput"),
		// server ishga tushganda panic bo'ladi — buni CI'da shu yerda ushlaymiz.
		Availability: availability.NewService(store.Availability(), nil, "https://safar.test", zerolog.Nop()),
		Tutorials:    tutorial.NewService("", nil, nil, zerolog.Nop()),
	})
	return &safarClient{t: t, srv: srv, signer: validator}
}

func (c *safarClient) initData(telegramID int64, name string) string {
	values := url.Values{}
	values.Set("auth_date", strconv.FormatInt(time.Now().Unix(), 10))
	values.Set("user", `{"id":`+strconv.FormatInt(telegramID, 10)+`,"first_name":"`+name+`","username":"`+name+`","language_code":"uz"}`)
	return c.signer.Sign(values)
}

func (c *safarClient) do(method, path, auth string, body any) *httptest.ResponseRecorder {
	c.t.Helper()
	var reader *bytes.Reader
	if body != nil {
		reader = bytes.NewReader(mustMarshal(c.t, body))
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.RemoteAddr = "203.0.113.5:1000"
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rr := httptest.NewRecorder()
	c.srv.server.Handler.ServeHTTP(rr, req)
	return rr
}

func expectStatus(t *testing.T, rr *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rr.Code != want {
		t.Fatalf("expected %d, got %d: %s", want, rr.Code, rr.Body.String())
	}
}

type problem struct {
	Detail string `json:"detail"`
}

func expectProblem(t *testing.T, rr *httptest.ResponseRecorder, status int, detail string) {
	t.Helper()
	expectStatus(t, rr, status)
	var p problem
	decodeJSON(t, rr, &p)
	if p.Detail != detail {
		t.Fatalf("expected detail %q, got %q", detail, p.Detail)
	}
}

func TestTelegramAuthDenied(t *testing.T) {
	c := newSafarTestServer(t, "production", false)

	expectStatus(t, c.do(http.MethodGet, "/v1/me", "", nil), http.StatusUnauthorized)
	expectStatus(t, c.do(http.MethodGet, "/v1/me", "Bearer abc", nil), http.StatusUnauthorized)

	other := security.NewInitDataValidator("999:OTHER", time.Hour)
	values := url.Values{}
	values.Set("auth_date", strconv.FormatInt(time.Now().Unix(), 10))
	values.Set("user", `{"id":7,"first_name":"x"}`)
	expectStatus(t, c.do(http.MethodGet, "/v1/me", "tma "+other.Sign(values), nil), http.StatusUnauthorized)

	// Dev shortcut must not work outside local, even if the flag is on.
	prod := newSafarTestServer(t, "production", true)
	expectStatus(t, prod.do(http.MethodGet, "/v1/me", "tma dev:7", nil), http.StatusUnauthorized)
}

func TestTelegramDevAuthInLocal(t *testing.T) {
	c := newSafarTestServer(t, "local", true)
	rr := c.do(http.MethodGet, "/v1/me", "tma dev:7", nil)
	expectStatus(t, rr, http.StatusOK)
	var me profileDTO
	decodeJSON(t, rr, &me)
	if me.TelegramID != 7 {
		t.Fatalf("unexpected profile %+v", me)
	}
}

func TestSafarRideFlow(t *testing.T) {
	c := newSafarTestServer(t, "production", false)
	driver := "tma " + c.initData(1001, "driver")
	passenger := "tma " + c.initData(2002, "passenger")

	// First visit creates a profile that still needs onboarding.
	rr := c.do(http.MethodGet, "/v1/me", driver, nil)
	expectStatus(t, rr, http.StatusOK)
	var me profileDTO
	decodeJSON(t, rr, &me)
	if me.Onboarded || me.TelegramID != 1001 || me.Username != "driver" {
		t.Fatalf("unexpected fresh profile %+v", me)
	}

	offer := map[string]any{
		"kind":        "offer",
		"from_region": "toshkent_sh",
		"to_region":   "samarqand",
		"departs_at":  time.Now().Add(3 * time.Hour).UTC().Format(time.RFC3339),
		"seats":       3,
		"price":       150000,
		"comment":     "Konditsioner bor",
	}

	// No phone yet.
	expectProblem(t, c.do(http.MethodPost, "/v1/listings", driver, offer), http.StatusConflict, codePhoneRequired)

	expectProblem(t, c.do(http.MethodPut, "/v1/me", driver, map[string]any{"role": "driver", "phone": "12"}), http.StatusUnprocessableEntity, codeInvalidPhone)
	rr = c.do(http.MethodPut, "/v1/me", driver, map[string]any{"role": "driver", "phone": "90 123 45 67", "car_model": "Cobalt, oq"})
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &me)
	if !me.Onboarded || me.Phone != "+998901234567" {
		t.Fatalf("unexpected onboarded profile %+v", me)
	}

	expectStatus(t, c.do(http.MethodPut, "/v1/me", passenger, map[string]any{"role": "passenger", "phone": "+998931112233"}), http.StatusOK)

	// Passengers cannot offer seats.
	expectProblem(t, c.do(http.MethodPost, "/v1/listings", passenger, offer), http.StatusForbidden, codeDriverOnly)

	// Validation errors point at the field.
	bad := map[string]any{}
	for k, v := range offer {
		bad[k] = v
	}
	bad["to_region"] = "moskva"
	expectProblem(t, c.do(http.MethodPost, "/v1/listings", driver, bad), http.StatusUnprocessableEntity, codeValidation)

	rr = c.do(http.MethodPost, "/v1/listings", driver, offer)
	expectStatus(t, rr, http.StatusCreated)
	var created listingDTO
	decodeJSON(t, rr, &created)
	if !created.IsMine || created.Phone != "+998901234567" || created.Owner.CarModel != "Cobalt, oq" {
		t.Fatalf("unexpected created listing %+v", created)
	}

	// Passenger finds it with the driver's phone.
	rr = c.do(http.MethodGet, "/v1/listings?kind=offer&from=toshkent_sh&to=samarqand", passenger, nil)
	expectStatus(t, rr, http.StatusOK)
	var page struct {
		Items []listingDTO `json:"items"`
		Total int64        `json:"total"`
	}
	decodeJSON(t, rr, &page)
	if page.Total != 1 || page.Items[0].ID != created.ID || page.Items[0].IsMine || page.Items[0].Phone != "+998901234567" {
		t.Fatalf("unexpected search page %+v", page)
	}

	// Other routes and requests don't match.
	rr = c.do(http.MethodGet, "/v1/listings?kind=offer&to=buxoro", passenger, nil)
	decodeJSON(t, rr, &page)
	if page.Total != 0 {
		t.Fatal("expected no listings to Buxoro")
	}
	expectProblem(t, c.do(http.MethodGet, "/v1/listings?kind=offer&date=04-11-2026", passenger, nil), http.StatusUnprocessableEntity, "validation failed")

	// Passenger posts a request; drivers can see it.
	request := map[string]any{}
	for k, v := range offer {
		request[k] = v
	}
	request["kind"] = "request"
	request["seats"] = 2
	expectStatus(t, c.do(http.MethodPost, "/v1/listings", passenger, request), http.StatusCreated)
	rr = c.do(http.MethodGet, "/v1/listings?kind=request", driver, nil)
	decodeJSON(t, rr, &page)
	if page.Total != 1 || page.Items[0].Phone != "+998931112233" {
		t.Fatalf("driver should see passenger request, got %+v", page)
	}

	// Only the owner can close.
	expectProblem(t, c.do(http.MethodPost, "/v1/listings/"+created.ID+"/close", passenger, nil), http.StatusForbidden, codeForbidden)
	rr = c.do(http.MethodPost, "/v1/listings/"+created.ID+"/close", driver, nil)
	expectStatus(t, rr, http.StatusOK)
	var closed listingDTO
	decodeJSON(t, rr, &closed)
	if closed.Status != "closed" {
		t.Fatalf("expected closed, got %s", closed.Status)
	}
	expectProblem(t, c.do(http.MethodPost, "/v1/listings/"+created.ID+"/close", driver, nil), http.StatusConflict, codeAlreadyClosed)

	rr = c.do(http.MethodGet, "/v1/listings?kind=offer", passenger, nil)
	decodeJSON(t, rr, &page)
	if page.Total != 0 {
		t.Fatal("closed offer must not be listed")
	}

	// Owner still sees it in "my listings".
	rr = c.do(http.MethodGet, "/v1/me/listings", driver, nil)
	var mine struct {
		Items []listingDTO `json:"items"`
	}
	decodeJSON(t, rr, &mine)
	if len(mine.Items) != 1 || mine.Items[0].Status != "closed" {
		t.Fatalf("unexpected my listings %+v", mine)
	}

	expectProblem(t, c.do(http.MethodGet, "/v1/listings/00000000-0000-0000-0000-000000000000", driver, nil), http.StatusNotFound, codeNotFound)
}

func TestAmenitiesFlow(t *testing.T) {
	c := newSafarTestServer(t, "production", false)
	driver := "tma " + c.initData(1001, "driver")
	passenger := "tma " + c.initData(2002, "passenger")

	rr := c.do(http.MethodPut, "/v1/me", driver, map[string]any{
		"role": "driver", "phone": "901234567", "car_brand": "chevrolet", "car_model": "Cobalt",
		"amenities": []string{"petrol", "air_conditioner"},
	})
	expectStatus(t, rr, http.StatusOK)
	var me profileDTO
	decodeJSON(t, rr, &me)
	if me.CarBrand != "chevrolet" || len(me.Amenities) != 2 {
		t.Fatalf("unexpected driver profile %+v", me)
	}
	expectProblem(t, c.do(http.MethodPut, "/v1/me", driver, map[string]any{"role": "driver", "phone": "901234567", "amenities": []string{"sauna"}}), http.StatusUnprocessableEntity, codeValidation)
	expectStatus(t, c.do(http.MethodPut, "/v1/me", passenger, map[string]any{"role": "passenger", "phone": "931112233"}), http.StatusOK)

	offer := map[string]any{
		"kind": "offer", "from_region": "toshkent_sh", "to_region": "samarqand",
		"departs_at": time.Now().Add(3 * time.Hour).UTC().Format(time.RFC3339), "seats": 3,
	}
	rr = c.do(http.MethodPost, "/v1/listings", driver, offer)
	expectStatus(t, rr, http.StatusCreated)
	var created listingDTO
	decodeJSON(t, rr, &created)
	if len(created.Amenities) != 2 || created.Owner.CarBrand != "chevrolet" {
		t.Fatalf("offer should carry car amenities and brand: %+v", created)
	}

	var page struct {
		Total int64 `json:"total"`
	}
	rr = c.do(http.MethodGet, "/v1/listings?kind=offer&amenities=air_conditioner,petrol", passenger, nil)
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &page)
	if page.Total != 1 {
		t.Fatalf("expected match, got %d", page.Total)
	}
	rr = c.do(http.MethodGet, "/v1/listings?kind=offer&amenities=pets", passenger, nil)
	decodeJSON(t, rr, &page)
	if page.Total != 0 {
		t.Fatal("expected no match for pets")
	}

	rr = c.do(http.MethodGet, "/v1/catalog", "", nil)
	expectStatus(t, rr, http.StatusOK)
}

func TestRegionsArePublic(t *testing.T) {
	c := newSafarTestServer(t, "production", false)
	rr := c.do(http.MethodGet, "/v1/regions", "", nil)
	expectStatus(t, rr, http.StatusOK)
	var out struct {
		Items []string `json:"items"`
	}
	decodeJSON(t, rr, &out)
	if len(out.Items) != 14 {
		t.Fatalf("expected 14 regions, got %d", len(out.Items))
	}
}
