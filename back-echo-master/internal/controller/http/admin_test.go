package http

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/trace/noop"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/config"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/observability"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/security"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/admin"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/feedback"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/greeting"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/health"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/listing"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/notification"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/profile"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/report"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/subscription"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/support"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/trip"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/verification"
)

const adminTelegramID = 9000

func newAdminTestServer(t *testing.T) *safarClient {
	t.Helper()
	cfg := config.Config{
		App:      config.App{Name: "safar-test", Environment: "production", Version: "test"},
		HTTP:     config.HTTP{Host: "127.0.0.1", Port: 8080},
		Telegram: config.Telegram{BotToken: testBotToken, InitDataMaxAgeHours: 24, AdminIDs: []int64{adminTelegramID}},
	}
	registry := prometheus.NewRegistry()
	metrics, err := observability.NewMetrics(registry)
	if err != nil {
		t.Fatalf("metrics: %v", err)
	}
	store := memory.NewStore()
	bell := notification.NewService(store.Notifications(), zerolog.Nop())
	subSvc := subscription.NewService(store.Subscriptions(), nil, "", zerolog.Nop()).WithNotifier(bell)
	validator := security.NewInitDataValidator(testBotToken, 24*time.Hour)
	srv := NewServer(Dependencies{
		Config: cfg, Logger: zerolog.Nop(), MetricsRegistry: registry, Metrics: metrics,
		TracerProvider: noop.NewTracerProvider(), Health: health.NewService(), Greeting: greeting.NewService(),
		TokenManager:  security.NewTokenManager("issuer", "secret", time.Minute, time.Hour),
		InitData:      validator,
		Profiles:      profile.NewService(store.Profiles(), store.Listings()),
		Listings:      listing.NewService(store.Listings(), subSvc),
		Feedback:      feedback.NewService(store.Feedback(), store.Listings()),
		Trips:         trip.NewService(store.Trips(), store.Listings(), store.Profiles(), nil, "", zerolog.Nop()).WithNotifier(bell),
		Reports:       report.NewService(store.Reports(), store.Listings(), store.Profiles()),
		Verifications: verification.NewService(store.Verifications(), store.Profiles(), store.Admin(), nil, testFiles{}, cfg.Telegram.AdminIDs, "SafarBot", "", zerolog.Nop()),
		Subscriptions: subSvc,
		Notifications: bell,
		Support:       support.NewService(store.Settings()),
		Admin:         admin.NewService(store.Admin(), store.Profiles(), nil, "", cfg.Telegram.IsAdmin, zerolog.Nop()),
	})
	return &safarClient{t: t, srv: srv, signer: validator, store: store, subs: subSvc}
}

func TestAdminPanelFlow(t *testing.T) {
	c := newAdminTestServer(t)
	adminAuth := "tma " + c.initData(adminTelegramID, "boss")
	driver := "tma " + c.initData(1001, "driver")

	var me profileDTO
	decodeJSON(t, c.do(http.MethodGet, "/v1/me", adminAuth, nil), &me)
	if !me.IsAdmin {
		t.Fatal("configured admin must get is_admin=true")
	}
	rr := c.do(http.MethodGet, "/v1/me", driver, nil)
	decodeJSON(t, rr, &me)
	if me.IsAdmin {
		t.Fatal("regular user must not be admin")
	}
	expectStatus(t, c.do(http.MethodPut, "/v1/me", driver, map[string]any{"role": "driver", "phone": "901234567"}), http.StatusOK)
	offer := map[string]any{"kind": "offer", "from_region": "toshkent_sh", "to_region": "samarqand",
		"departs_at": time.Now().Add(3 * time.Hour).UTC().Format(time.RFC3339), "seats": 3}
	expectStatus(t, c.do(http.MethodPost, "/v1/listings", driver, offer), http.StatusCreated)

	// Non-admins are rejected everywhere under /v1/admin.
	expectProblem(t, c.do(http.MethodGet, "/v1/admin/stats", driver, nil), http.StatusForbidden, codeAdminOnly)
	expectStatus(t, c.do(http.MethodGet, "/v1/admin/stats", "", nil), http.StatusUnauthorized)

	var stats struct {
		UsersTotal   int64 `json:"users_total"`
		OffersActive int64 `json:"offers_active"`
	}
	rr = c.do(http.MethodGet, "/v1/admin/stats", adminAuth, nil)
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &stats)
	if stats.UsersTotal != 2 || stats.OffersActive != 1 {
		t.Fatalf("unexpected stats %+v", stats)
	}

	var users struct {
		Items []adminUserDTO `json:"items"`
		Total int64          `json:"total"`
	}
	rr = c.do(http.MethodGet, "/v1/admin/users?role=driver", adminAuth, nil)
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &users)
	if users.Total != 1 || users.Items[0].ListingsCount != 1 {
		t.Fatalf("unexpected users %+v", users)
	}
	driverID := users.Items[0].ID

	// Admins cannot block themselves or other admins.
	rr = c.do(http.MethodGet, "/v1/admin/users?search=boss", adminAuth, nil)
	decodeJSON(t, rr, &users)
	expectProblem(t, c.do(http.MethodPost, "/v1/admin/users/"+users.Items[0].ID+"/block", adminAuth, nil), http.StatusConflict, codeCannotBlock)

	expectStatus(t, c.do(http.MethodPost, "/v1/admin/users/"+driverID+"/block", adminAuth, nil), http.StatusOK)
	expectProblem(t, c.do(http.MethodPost, "/v1/listings", driver, offer), http.StatusForbidden, codeBlocked)
	var page struct {
		Total int64 `json:"total"`
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/listings?kind=offer", adminAuth, nil), &page)
	if page.Total != 0 {
		t.Fatal("blocked driver's listing must be hidden")
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/me", driver, nil), &me)
	if !me.Blocked {
		t.Fatal("profile must report blocked=true")
	}
	expectStatus(t, c.do(http.MethodPost, "/v1/admin/users/"+driverID+"/unblock", adminAuth, nil), http.StatusOK)

	var listings struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Total int64 `json:"total"`
	}
	rr = c.do(http.MethodGet, "/v1/admin/listings?status=active", adminAuth, nil)
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &listings)
	if listings.Total != 1 {
		t.Fatalf("expected 1 active listing, got %d", listings.Total)
	}
	expectStatus(t, c.do(http.MethodPost, "/v1/admin/listings/"+listings.Items[0].ID+"/close", adminAuth, nil), http.StatusOK)
	expectProblem(t, c.do(http.MethodPost, "/v1/admin/listings/"+listings.Items[0].ID+"/close", adminAuth, nil), http.StatusConflict, codeAlreadyClosed)
	// yopilish sababi böyiça filtr
	for q, want := range map[string]int64{"closed:admin": 1, "closed:found_safar": 0, "closed": 1} {
		rr = c.do(http.MethodGet, "/v1/admin/listings?status="+q, adminAuth, nil)
		expectStatus(t, rr, http.StatusOK)
		decodeJSON(t, rr, &listings)
		if listings.Total != want {
			t.Fatalf("status=%s: want %d, got %d", q, want, listings.Total)
		}
	}

	// No bot token in tests -> broadcasting is reported as not configured.
	expectProblem(t, c.do(http.MethodPost, "/v1/admin/broadcast", adminAuth, map[string]any{"audience": "all", "text": "Salom"}), http.StatusConflict, codeNoBot)
}

func TestSupportCardEndpoints(t *testing.T) {
	c := newAdminTestServer(t)
	adminAuth := "tma " + c.initData(adminTelegramID, "boss")

	var card supportCardDTO
	decodeJSON(t, c.do(http.MethodGet, "/v1/support", "", nil), &card)
	if card.Enabled || card.CardNumber != "" {
		t.Fatalf("nothing configured yet: %+v", card)
	}
	expectProblem(t, c.do(http.MethodPut, "/v1/admin/support", adminAuth, map[string]any{"enabled": true, "card_number": "1234"}),
		http.StatusUnprocessableEntity, codeInvalidCard)
	expectStatus(t, c.do(http.MethodPut, "/v1/admin/support", adminAuth,
		map[string]any{"enabled": true, "card_number": "9860 1701 0489 9548"}), http.StatusOK)

	rr := c.do(http.MethodGet, "/v1/support", "", nil)
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &card)
	if card.CardNumber != "9860170104899548" || card.Network != "Humo" {
		t.Fatalf("unexpected public card %+v", card)
	}
}

func TestTripFeaturesOverHTTP(t *testing.T) {
	c := newAdminTestServer(t)
	adminAuth := "tma " + c.initData(adminTelegramID, "boss")
	passenger := "tma " + c.initData(2002, "yolovchi")

	// ism tahrirlash
	var me profileDTO
	rr := c.do(http.MethodPut, "/v1/me", passenger, map[string]any{"name": "Malika Karimova", "role": "passenger", "phone": "931112233"})
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &me)
	if me.FirstName != "Malika Karimova" {
		t.Fatalf("name not saved: %+v", me)
	}

	// pochta + nuqta + mashinalar
	at := time.Now().Add(4 * time.Hour).UTC().Format(time.RFC3339)
	var l listingDTO
	rr = c.do(http.MethodPost, "/v1/listings", passenger, map[string]any{
		"kind": "request", "from_region": "toshkent_sh", "to_region": "samarqand", "departs_at": at, "seats": 1,
		"price": 80000, "parcel": true, "car_brands": []string{"byd"}, "pickup_lat": 41.3, "pickup_lng": 69.2,
	})
	expectStatus(t, rr, http.StatusCreated)
	decodeJSON(t, rr, &l)
	if !l.Parcel || l.Pickup == nil || l.Pickup.Lat != 41.3 || len(l.CarBrands) != 1 {
		t.Fatalf("unexpected listing %+v", l)
	}

	// "Topdim" + baho
	rr = c.do(http.MethodPost, "/v1/listings/"+l.ID+"/close", passenger, map[string]any{"reason": "found_safar"})
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &l)
	if l.Status != "closed" || l.CloseReason != "found_safar" {
		t.Fatalf("close reason: %+v", l)
	}
	expectStatus(t, c.do(http.MethodPost, "/v1/feedback", passenger, map[string]any{"rating": 5, "comment": "Zör", "listing_id": l.ID}), http.StatusCreated)
	expectStatus(t, c.do(http.MethodPost, "/v1/feedback", passenger, map[string]any{"rating": 9}), http.StatusUnprocessableEntity)

	var fb struct {
		Items []struct {
			Rating     int    `json:"rating"`
			AuthorName string `json:"author_name"`
		} `json:"items"`
		Total int64 `json:"total"`
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/admin/feedback", adminAuth, nil), &fb)
	if fb.Total != 1 || fb.Items[0].AuthorName != "Malika Karimova" {
		t.Fatalf("admin feedback: %+v", fb)
	}

	// bloklash sababi
	var user adminUserDTO
	rr = c.do(http.MethodPost, "/v1/admin/users/"+me.ID+"/block", adminAuth, map[string]any{"reason": "Yolğon eʼlon"})
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &user)
	if !user.Blocked || user.BlockedReason != "Yolğon eʼlon" || user.ID != me.ID {
		t.Fatalf("block response: %+v", user)
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/me", passenger, nil), &me)
	if me.BlockedReason != "Yolğon eʼlon" {
		t.Fatalf("user must see the reason: %+v", me)
	}

	// fayl bilan xabar: bot sozlanmagan
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, _ := w.CreateFormFile("file", "a.png")
	_, _ = part.Write([]byte("png"))
	_ = w.WriteField("audience", "all")
	_ = w.WriteField("text", "Salom")
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/broadcast/media", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", adminAuth)
	req.RemoteAddr = "203.0.113.5:1000"
	res := httptest.NewRecorder()
	c.srv.server.Handler.ServeHTTP(res, req)
	expectProblem(t, res, http.StatusConflict, codeNoBot)
}

func TestTripAndReportEndpoints(t *testing.T) {
	c := newAdminTestServer(t)
	adminAuth := "tma " + c.initData(adminTelegramID, "boss")
	driver := "tma " + c.initData(3001, "Jasur")
	passenger := "tma " + c.initData(3002, "Malika")
	expectStatus(t, c.do(http.MethodPut, "/v1/me", driver, map[string]any{"role": "driver", "phone": "901112233", "car_brand": "chevrolet_cobalt"}), http.StatusOK)
	expectStatus(t, c.do(http.MethodPut, "/v1/me", passenger, map[string]any{"role": "passenger", "phone": "931112233"}), http.StatusOK)
	var me profileDTO
	decodeJSON(t, c.do(http.MethodGet, "/v1/me", driver, nil), &me)
	driverID := me.ID

	var offer listingDTO
	rr := c.do(http.MethodPost, "/v1/listings", driver, map[string]any{"kind": "offer", "from_region": "toshkent_sh", "to_region": "samarqand",
		"departs_at": time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339), "seats": 3})
	expectStatus(t, rr, http.StatusCreated)
	decodeJSON(t, rr, &offer)

	// yo'lovchi qo'ng'iroq tugmasini bosdi -> contact
	expectStatus(t, c.do(http.MethodPost, "/v1/listings/"+offer.ID+"/contact", passenger, nil), http.StatusOK)

	// körganlar: yo'lovçi 2 marta oçdi, egasining özi hisoblanmaydi
	expectStatus(t, c.do(http.MethodPost, "/v1/listings/"+offer.ID+"/view", passenger, nil), http.StatusOK)
	expectStatus(t, c.do(http.MethodPost, "/v1/listings/"+offer.ID+"/view", passenger, nil), http.StatusOK)
	expectStatus(t, c.do(http.MethodPost, "/v1/listings/"+offer.ID+"/view", driver, nil), http.StatusOK)
	expectStatus(t, c.do(http.MethodPost, "/v1/listings/"+offer.ID+"/view", adminAuth, nil), http.StatusOK) // admin ham hisoblanmaydi
	expectStatus(t, c.do(http.MethodPost, "/v1/listings/00000000-0000-0000-0000-000000000000/view", passenger, nil), http.StatusNotFound)
	var aud audienceDTO
	rr = c.do(http.MethodGet, "/v1/admin/listings/"+offer.ID+"/audience", adminAuth, nil)
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &aud)
	if aud.ViewersTotal != 1 || aud.Opens != 2 || aud.ContactsTotal != 1 || len(aud.Viewers) != 1 || aud.Viewers[0].Count != 2 ||
		aud.Viewers[0].FirstName != "Malika" || len(aud.Contacts) != 1 || aud.Contacts[0].FirstName != "Malika" {
		t.Fatalf("audience: %+v", aud)
	}
	expectStatus(t, c.do(http.MethodGet, "/v1/admin/listings/"+offer.ID+"/audience", passenger, nil), http.StatusForbidden)
	// egasi özining eʼlonini köradi, boşqa odam — yöq
	var own audienceDTO
	rr = c.do(http.MethodGet, "/v1/listings/"+offer.ID+"/audience", driver, nil)
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &own)
	if own.ViewersTotal != 1 || own.ContactsTotal != 1 || len(own.Viewers) != 1 {
		t.Fatalf("owner audience: %+v", own)
	}
	expectStatus(t, c.do(http.MethodGet, "/v1/listings/"+offer.ID+"/audience", passenger, nil), http.StatusForbidden)
	// haydovchini baholadi (uning e'loni bo'yicha)
	var rated struct {
		Rating      float64 `json:"rating"`
		RatingCount int64   `json:"rating_count"`
	}
	rr = c.do(http.MethodPost, "/v1/ratings", passenger, map[string]any{"to_profile_id": driverID, "listing_id": offer.ID, "stars": 4, "comment": "Yaxşi"})
	expectStatus(t, rr, http.StatusCreated)
	decodeJSON(t, rr, &rated)
	if rated.Rating != 4 || rated.RatingCount != 1 {
		t.Fatalf("rating: %+v", rated)
	}
	expectProblem(t, c.do(http.MethodPost, "/v1/ratings", driver, map[string]any{"to_profile_id": driverID, "listing_id": offer.ID, "stars": 5}), http.StatusUnprocessableEntity, codeSelfRating)
	decodeJSON(t, c.do(http.MethodGet, "/v1/listings/"+offer.ID, passenger, nil), &offer)
	if offer.Owner.Rating != 4 || offer.Owner.RatingCount != 1 {
		t.Fatalf("owner rating on listing: %+v", offer.Owner)
	}
	// haydovchi o'z e'lonining counterparts ro'yxatida yo'lovchini ko'radi
	var cps struct {
		Items []counterpartDTO `json:"items"`
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/listings/"+offer.ID+"/counterparts", driver, nil), &cps)
	if len(cps.Items) != 1 || cps.Items[0].FirstName != "Malika" {
		t.Fatalf("counterparts: %+v", cps)
	}
	expectStatus(t, c.do(http.MethodGet, "/v1/listings/"+offer.ID+"/counterparts", passenger, nil), http.StatusForbidden)

	// shikoyat
	expectStatus(t, c.do(http.MethodPost, "/v1/reports", passenger, map[string]any{"listing_id": offer.ID, "reason": "wrong_phone", "comment": "javob bermadi"}), http.StatusCreated)
	expectStatus(t, c.do(http.MethodPost, "/v1/reports", passenger, map[string]any{"reason": "other"}), http.StatusUnprocessableEntity)
	var reports struct {
		Items []struct {
			ID            string `json:"id"`
			TargetName    string `json:"target_name"`
			TargetReports int64  `json:"target_reports"`
		} `json:"items"`
		Total int64 `json:"total"`
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/admin/reports", adminAuth, nil), &reports)
	if reports.Total != 1 || reports.Items[0].TargetName != "Jasur" {
		t.Fatalf("admin reports: %+v", reports)
	}
	expectStatus(t, c.do(http.MethodPost, "/v1/admin/reports/"+reports.Items[0].ID+"/resolve", adminAuth, nil), http.StatusOK)
	expectStatus(t, c.do(http.MethodPost, "/v1/admin/reports/"+reports.Items[0].ID+"/resolve", adminAuth, nil), http.StatusNotFound)
	var stats struct {
		ReportsOpen int64 `json:"reports_open"`
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/admin/stats", adminAuth, nil), &stats)
	if stats.ReportsOpen != 0 {
		t.Fatalf("open reports after resolve: %d", stats.ReportsOpen)
	}
}

type testFiles struct{}

func (testFiles) DownloadFile(_ context.Context, fileID string) ([]byte, string, error) {
	return []byte("JPEG:" + fileID), "image/jpeg", nil
}

func TestVerificationAndSubscriptionEndpoints(t *testing.T) {
	c := newAdminTestServer(t)
	adminAuth := "tma " + c.initData(adminTelegramID, "boss")
	driver := "tma " + c.initData(4001, "Jasur")
	passenger := "tma " + c.initData(4002, "Malika")
	expectStatus(t, c.do(http.MethodPut, "/v1/me", driver, map[string]any{"role": "driver", "phone": "901112233", "car_brand": "chevrolet_cobalt"}), http.StatusOK)
	expectStatus(t, c.do(http.MethodPut, "/v1/me", passenger, map[string]any{"role": "passenger", "phone": "931112233"}), http.StatusOK)

	// --- verification state before anything
	var st verificationStateDTO
	decodeJSON(t, c.do(http.MethodGet, "/v1/me/verification", driver, nil), &st)
	if st.Verified || st.Status != "" || st.BotLink != "https://t.me/SafarBot?start=verify" {
		t.Fatalf("state: %+v", st)
	}
	// simulate the bot flow directly on the store
	ctx := context.Background()
	var me profileDTO
	decodeJSON(t, c.do(http.MethodGet, "/v1/me", driver, nil), &me)
	driverID := uuid.MustParse(me.ID)
	v, _ := c.store.Verifications().Create(ctx, uuid.New(), driverID)
	_, _ = c.store.Verifications().AddFile(ctx, v.ID, "lic")
	_, _ = c.store.Verifications().AddFile(ctx, v.ID, "car")
	_, _ = c.store.Verifications().Submit(ctx, v.ID)

	decodeJSON(t, c.do(http.MethodGet, "/v1/me/verification", driver, nil), &st)
	if st.Status != "pending" || st.Photos != 2 {
		t.Fatalf("pending state: %+v", st)
	}
	// passenger cannot see admin endpoints
	expectStatus(t, c.do(http.MethodGet, "/v1/admin/verifications", passenger, nil), http.StatusForbidden)

	var list struct {
		Items []struct {
			ID        string `json:"id"`
			FirstName string `json:"first_name"`
			Photos    int    `json:"photos"`
			Status    string `json:"status"`
		} `json:"items"`
		Total int64 `json:"total"`
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/admin/verifications", adminAuth, nil), &list)
	if list.Total != 1 || list.Items[0].FirstName != "Jasur" || list.Items[0].Photos != 2 {
		t.Fatalf("admin list: %+v", list)
	}
	rr := c.do(http.MethodGet, "/v1/admin/verifications/"+v.ID.String()+"/photos/1", adminAuth, nil)
	expectStatus(t, rr, http.StatusOK)
	if rr.Header().Get("Content-Type") != "image/jpeg" || rr.Body.String() != "JPEG:car" {
		t.Fatalf("photo: %s %q", rr.Header().Get("Content-Type"), rr.Body.String())
	}
	expectStatus(t, c.do(http.MethodGet, "/v1/admin/verifications/"+v.ID.String()+"/photos/7", adminAuth, nil), http.StatusNotFound)

	var stats struct {
		VerificationsPending int64 `json:"verifications_pending"`
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/admin/stats", adminAuth, nil), &stats)
	if stats.VerificationsPending != 1 {
		t.Fatalf("stats: %+v", stats)
	}

	expectStatus(t, c.do(http.MethodPost, "/v1/admin/verifications/"+v.ID.String()+"/approve", adminAuth, map[string]any{}), http.StatusOK)
	expectProblem(t, c.do(http.MethodPost, "/v1/admin/verifications/"+v.ID.String()+"/reject", adminAuth, map[string]any{"reason": "late"}), http.StatusConflict, codeNotPending)
	decodeJSON(t, c.do(http.MethodGet, "/v1/me", driver, nil), &me)
	if !me.Verified {
		t.Fatal("driver should be verified")
	}
	// badge on listings + verified filter
	var offer listingDTO
	rr = c.do(http.MethodPost, "/v1/listings", driver, map[string]any{"kind": "offer", "from_region": "toshkent_sh", "to_region": "samarqand",
		"departs_at": time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339), "seats": 3})
	expectStatus(t, rr, http.StatusCreated)
	decodeJSON(t, rr, &offer)
	if !offer.Owner.Verified {
		t.Fatalf("owner badge missing: %+v", offer.Owner)
	}
	var page struct {
		Total int64 `json:"total"`
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/listings?kind=offer&verified=true", passenger, nil), &page)
	if page.Total != 1 {
		t.Fatalf("verified filter: %+v", page)
	}
	expectStatus(t, c.do(http.MethodPost, "/v1/admin/users/"+me.ID+"/unverify", adminAuth, nil), http.StatusOK)
	decodeJSON(t, c.do(http.MethodGet, "/v1/listings?kind=offer&verified=true", passenger, nil), &page)
	if page.Total != 0 {
		t.Fatalf("after revoke: %+v", page)
	}

	// --- subscriptions
	var sub subscriptionDTO
	rr = c.do(http.MethodPost, "/v1/subscriptions", passenger, map[string]any{"kind": "offer", "from_region": "toshkent_sh", "to_region": "buxoro"})
	expectStatus(t, rr, http.StatusCreated)
	decodeJSON(t, rr, &sub)
	expectProblem(t, c.do(http.MethodPost, "/v1/subscriptions", passenger, map[string]any{"kind": "offer", "from_region": "buxoro", "to_region": "buxoro"}), http.StatusUnprocessableEntity, codeSameRegions)
	var subs struct {
		Items []subscriptionDTO `json:"items"`
		Max   int               `json:"max"`
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/subscriptions", passenger, nil), &subs)
	if len(subs.Items) != 1 || subs.Max != subscription.MaxPerUser || subs.Items[0].ToRegion != "buxoro" {
		t.Fatalf("subs: %+v", subs)
	}
	// someone else's id -> 404
	expectStatus(t, c.do(http.MethodDelete, "/v1/subscriptions/"+sub.ID, driver, nil), http.StatusNotFound)
	expectStatus(t, c.do(http.MethodDelete, "/v1/subscriptions/"+sub.ID, passenger, nil), http.StatusOK)
	decodeJSON(t, c.do(http.MethodGet, "/v1/subscriptions", passenger, nil), &subs)
	if len(subs.Items) != 0 {
		t.Fatalf("after delete: %+v", subs)
	}
}

func TestNotificationsBell(t *testing.T) {
	c := newAdminTestServer(t)
	driver := "tma " + c.initData(5001, "Jasur")
	passenger := "tma " + c.initData(5002, "Malika")
	expectStatus(t, c.do(http.MethodPut, "/v1/me", driver, map[string]any{"role": "driver", "phone": "901112233", "car_brand": "chevrolet_cobalt"}), http.StatusOK)
	expectStatus(t, c.do(http.MethodPut, "/v1/me", passenger, map[string]any{"role": "passenger", "phone": "931112233"}), http.StatusOK)
	var me profileDTO
	decodeJSON(t, c.do(http.MethodGet, "/v1/me", driver, nil), &me)

	var unread struct {
		Unread int64 `json:"unread"`
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/notifications/unread", driver, nil), &unread)
	if unread.Unread != 0 {
		t.Fatalf("fresh unread: %d", unread.Unread)
	}

	// passenger subscribes to the route, driver posts -> passenger gets a bell item (no bot needed)
	expectStatus(t, c.do(http.MethodPost, "/v1/subscriptions", passenger, map[string]any{"kind": "offer", "from_region": "toshkent_sh", "to_region": "samarqand"}), http.StatusCreated)
	var offer listingDTO
	rr := c.do(http.MethodPost, "/v1/listings", driver, map[string]any{"kind": "offer", "from_region": "toshkent_sh", "to_region": "samarqand",
		"departs_at": time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339), "seats": 3})
	expectStatus(t, rr, http.StatusCreated)
	decodeJSON(t, rr, &offer)
	c.subs.Wait()

	// passenger taps call -> driver gets "contact"; rates -> driver gets "rating"
	expectStatus(t, c.do(http.MethodPost, "/v1/listings/"+offer.ID+"/contact", passenger, nil), http.StatusOK)
	expectStatus(t, c.do(http.MethodPost, "/v1/listings/"+offer.ID+"/contact", passenger, nil), http.StatusOK) // second tap: no duplicate
	expectStatus(t, c.do(http.MethodPost, "/v1/ratings", passenger, map[string]any{"to_profile_id": me.ID, "listing_id": offer.ID, "stars": 5, "comment": "Zör"}), http.StatusCreated)

	var list struct {
		Items  []notificationDTO `json:"items"`
		Unread int64             `json:"unread"`
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/notifications", driver, nil), &list)
	if list.Unread != 2 || len(list.Items) != 2 || list.Items[0].Kind != "rating" || list.Items[1].Kind != "contact" {
		t.Fatalf("driver bell: %+v", list)
	}
	if list.Items[1].URL != "/listings/"+offer.ID || !strings.Contains(list.Items[1].Title, "Malika") {
		t.Fatalf("contact item: %+v", list.Items[1])
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/notifications", passenger, nil), &list)
	if list.Unread != 1 || list.Items[0].Kind != "subscription" || list.Items[0].URL != "/listings/"+offer.ID {
		t.Fatalf("passenger bell: %+v", list)
	}
	expectStatus(t, c.do(http.MethodPost, "/v1/notifications/"+list.Items[0].ID+"/read", passenger, nil), http.StatusOK)
	decodeJSON(t, c.do(http.MethodGet, "/v1/notifications/unread", passenger, nil), &unread)
	if unread.Unread != 0 {
		t.Fatalf("after read: %d", unread.Unread)
	}
	var marked struct {
		Marked int64 `json:"marked"`
	}
	decodeJSON(t, c.do(http.MethodPost, "/v1/notifications/read-all", driver, nil), &marked)
	if marked.Marked != 2 {
		t.Fatalf("read-all: %+v", marked)
	}
}

func TestVerificationUploadOverHTTP(t *testing.T) {
	c := newAdminTestServer(t)
	adminAuth := "tma " + c.initData(adminTelegramID, "boss")
	driver := "tma " + c.initData(6001, "Jasur")
	expectStatus(t, c.do(http.MethodPut, "/v1/me", driver, map[string]any{"role": "driver", "phone": "901112233", "car_brand": "chevrolet_cobalt"}), http.StatusOK)

	upload := func(name, contentType string, data []byte) *httptest.ResponseRecorder {
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", `form-data; name="file"; filename="`+name+`"`)
		h.Set("Content-Type", contentType)
		part, _ := w.CreatePart(h)
		_, _ = part.Write(data)
		_ = w.Close()
		req := httptest.NewRequest(http.MethodPost, "/v1/me/verification/photos", &body)
		req.Header.Set("Content-Type", w.FormDataContentType())
		req.Header.Set("Authorization", driver)
		rr := httptest.NewRecorder()
		c.srv.server.Handler.ServeHTTP(rr, req)
		return rr
	}
	var st verificationStateDTO
	rr := upload("a.jpg", "image/jpeg", []byte("\xff\xd8\xff jpeg-one"))
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &st)
	if st.Status != "draft" || st.Photos != 1 || st.MinPhotos != 2 {
		t.Fatalf("after 1: %+v", st)
	}
	expectProblem(t, upload("x.pdf", "application/pdf", []byte("%PDF")), http.StatusUnprocessableEntity, "bad_image")
	expectProblem(t, c.do(http.MethodPost, "/v1/me/verification/submit", driver, nil), http.StatusUnprocessableEntity, "too_few_photos")
	expectStatus(t, upload("b.png", "image/png", []byte("\x89PNG\r\n\x1a\npng-two")), http.StatusOK)

	rr = c.do(http.MethodGet, "/v1/me/verification/photos/1", driver, nil)
	expectStatus(t, rr, http.StatusOK)
	if !strings.HasSuffix(rr.Body.String(), "png-two") || rr.Header().Get("Content-Type") != "image/png" || rr.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("preview: %q %s", rr.Body.String(), rr.Header().Get("Content-Type"))
	}
	expectStatus(t, upload("c.png", "image/png", []byte("\x89PNG\r\n\x1a\npng-three")), http.StatusOK)
	rr = c.do(http.MethodDelete, "/v1/me/verification/photos/2", driver, nil)
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &st)
	if st.Photos != 2 {
		t.Fatalf("after delete: %+v", st)
	}
	rr = c.do(http.MethodPost, "/v1/me/verification/submit", driver, nil)
	expectStatus(t, rr, http.StatusOK)
	decodeJSON(t, rr, &st)
	if st.Status != "pending" {
		t.Fatalf("submit: %+v", st)
	}
	var list struct {
		Items []struct {
			ID     string `json:"id"`
			Photos int    `json:"photos"`
		} `json:"items"`
	}
	decodeJSON(t, c.do(http.MethodGet, "/v1/admin/verifications", adminAuth, nil), &list)
	if len(list.Items) != 1 || list.Items[0].Photos != 2 {
		t.Fatalf("admin: %+v", list)
	}
	rr = c.do(http.MethodGet, "/v1/admin/verifications/"+list.Items[0].ID+"/photos/0", adminAuth, nil)
	expectStatus(t, rr, http.StatusOK)
	if !strings.Contains(rr.Body.String(), "jpeg-one") {
		t.Fatalf("admin photo: %q", rr.Body.String())
	}
}
