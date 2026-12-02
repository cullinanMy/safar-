package admin

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
)

type fakeBot struct {
	mu      sync.Mutex
	sent    []int64
	texts   []string
	fail    map[int64]bool
	uploads int
	media   []Media
}

func (b *fakeBot) SendMedia(_ context.Context, chatID int64, m Media, _, _, _ string) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.fail[chatID] {
		return "", errors.New("blocked by user")
	}
	if len(m.Data) > 0 {
		b.uploads++
	}
	b.media = append(b.media, m)
	b.sent = append(b.sent, chatID)
	return "tg-file-1", nil
}

func (b *fakeBot) SendWebAppMessage(_ context.Context, chatID int64, text, _, _ string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.fail[chatID] {
		return errors.New("blocked by user")
	}
	b.sent = append(b.sent, chatID)
	b.texts = append(b.texts, text)
	return nil
}

func setup(t *testing.T) (*Service, *memory.Store, *fakeBot, map[string]entity.Profile) {
	t.Helper()
	store := memory.NewStore()
	ctx := context.Background()
	people := map[string]entity.Profile{}
	for _, p := range []struct {
		name string
		tg   int64
		role entity.Role
	}{{"admin", 1, entity.RoleDriver}, {"driver", 2, entity.RoleDriver}, {"pass", 3, entity.RolePassenger}, {"pass2", 4, entity.RolePassenger}} {
		pr, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: p.tg, FirstName: p.name})
		pr, _ = store.Profiles().UpdateDetails(ctx, repo.UpdateProfileParams{ID: pr.ID, Role: p.role, Phone: "+99890000000" + string(rune('0'+p.tg))})
		people[p.name] = pr
	}
	bot := &fakeBot{fail: map[int64]bool{}}
	svc := NewService(store.Admin(), store.Profiles(), bot, "https://safar.test", func(id int64) bool { return id == 1 }, zerolog.Nop())
	svc.pause = func(time.Duration) {}
	return svc, store, bot, people
}

func TestStatsAndUserSearch(t *testing.T) {
	svc, _, _, _ := setup(t)
	st, err := svc.Stats(context.Background())
	if err != nil || st.UsersTotal != 4 || st.Drivers != 2 || st.Passengers != 2 {
		t.Fatalf("unexpected stats %+v err=%v", st, err)
	}
	users, total, _ := svc.Users(context.Background(), "passenger", "", false, 1, 20)
	if total != 2 || len(users) != 2 {
		t.Fatalf("role filter: total=%d", total)
	}
	users, total, _ = svc.Users(context.Background(), "", "2", false, 1, 20) // exact telegram id / phone digit
	if total == 0 || len(users) == 0 {
		t.Fatal("search by id should find the user")
	}
	if got := cleanSearch(" @driver "); got != "driver" {
		t.Fatalf("cleanSearch @: %q", got)
	}
	if got := cleanSearch("+998 90 123-45-67"); got != "998901234567" {
		t.Fatalf("cleanSearch phone: %q", got)
	}
	// faqat bloklanganlar filtri
	if _, err := svc.SetBlocked(context.Background(), users[0].ID, true, "test"); err != nil {
		t.Fatal(err)
	}
	if got, n, _ := svc.Users(context.Background(), "", "", true, 1, 20); n != 1 || len(got) != 1 || !got[0].Blocked() {
		t.Fatalf("only blocked: n=%d got=%+v", n, got)
	}
}

func TestBlockingRules(t *testing.T) {
	svc, _, _, people := setup(t)
	ctx := context.Background()
	if _, err := svc.SetBlocked(ctx, people["admin"].ID, true, ""); !errors.Is(err, ErrCannotBlock) {
		t.Fatalf("admin must not be blockable, got %v", err)
	}
	p, err := svc.SetBlocked(ctx, people["driver"].ID, true, "")
	if err != nil || !p.Blocked() {
		t.Fatalf("block: %v %+v", err, p)
	}
	p, _ = svc.SetBlocked(ctx, people["driver"].ID, false, "")
	if p.Blocked() {
		t.Fatal("unblock failed")
	}
	if _, err := svc.SetBlocked(ctx, uuid.New(), true, ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestBroadcastSkipsBlockedAndCountsFailures(t *testing.T) {
	svc, _, bot, people := setup(t)
	ctx := context.Background()
	_, _ = svc.SetBlocked(ctx, people["pass2"].ID, true, "")
	svc.Wait()
	bot.sent = nil     // blok haqidagi xabar hisobga kirmasin
	bot.fail[3] = true // pass never opened the bot

	n, err := svc.Broadcast(ctx, "passenger", "Salom!", nil)
	if err != nil || n != 1 {
		t.Fatalf("expected 1 passenger queued (one is blocked), n=%d err=%v", n, err)
	}
	svc.Wait()
	r := svc.LastBroadcast()
	if r.Running || r.Total != 1 || r.Failed != 1 || r.Sent != 0 {
		t.Fatalf("unexpected result %+v", r)
	}

	n, _ = svc.Broadcast(ctx, "all", "Yangilik", nil)
	svc.Wait()
	if n != 3 || len(bot.sent) != 2 {
		t.Fatalf("all: queued=%d sent=%v", n, bot.sent)
	}

	for _, bad := range []struct{ aud, text string }{{"all", "   "}, {"admins", "x"}} {
		if _, err := svc.Broadcast(ctx, bad.aud, bad.text, nil); err == nil {
			t.Fatalf("expected validation error for %+v", bad)
		}
	}
}

func TestBroadcastWithoutBot(t *testing.T) {
	store := memory.NewStore()
	svc := NewService(store.Admin(), store.Profiles(), nil, "", func(int64) bool { return false }, zerolog.Nop())
	if _, err := svc.Broadcast(context.Background(), "all", "x", nil); !errors.Is(err, ErrNoMessenger) {
		t.Fatalf("expected ErrNoMessenger, got %v", err)
	}
}

func TestCloseAnyListing(t *testing.T) {
	svc, store, _, people := setup(t)
	ctx := context.Background()
	l, _ := store.Listings().Create(ctx, repo.CreateListingParams{
		ID: uuid.New(), OwnerID: people["driver"].ID, Kind: entity.ListingOffer, FromRegion: "jizzax", ToRegion: "samarqand",
		DepartsAt: time.Now().Add(time.Hour), Seats: 2, Phone: "+998900000002",
	})
	if err := svc.CloseListing(ctx, l.ID); err != nil {
		t.Fatalf("close: %v", err)
	}
	if err := svc.CloseListing(ctx, l.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second close should report not found/closed, got %v", err)
	}
	items, total, _ := svc.Listings(ctx, "", "closed", "", "", 1, 20)
	if total != 1 || items[0].ID != l.ID {
		t.Fatalf("closed filter: %d", total)
	}
	// kun bo'yicha: jo'nash kuni (Toshkent) — yopilgan e'lon ham chiqadi; boshqa kun — bo'sh
	day := l.DepartsAt.In(tashkent).Format("2006-01-02")
	if _, n, _ := svc.Listings(ctx, "", "", "", day, 1, 20); n != 1 {
		t.Fatalf("day filter: %d", n)
	}
	other := l.DepartsAt.In(tashkent).AddDate(0, 0, -3).Format("2006-01-02")
	if _, n, _ := svc.Listings(ctx, "", "", "", other, 1, 20); n != 0 {
		t.Fatalf("other day: %d", n)
	}
	if _, _, err := svc.Listings(ctx, "", "", "", "14.11.2026", 1, 20); err == nil {
		t.Fatal("bad day format must fail")
	}
}

func TestBlockReasonIsStoredAndSentToUser(t *testing.T) {
	svc, _, bot, people := setup(t)
	ctx := context.Background()
	p, err := svc.SetBlocked(ctx, people["driver"].ID, true, "  Yolğon eʼlonlar  ")
	if err != nil || p.BlockedReason != "Yolğon eʼlonlar" {
		t.Fatalf("block: %v %+v", err, p)
	}
	svc.Wait()
	if len(bot.texts) != 1 || !strings.Contains(bot.texts[0], "Yolğon eʼlonlar") {
		t.Fatalf("user should be told the reason, got %v", bot.texts)
	}
	p, _ = svc.SetBlocked(ctx, people["driver"].ID, false, "")
	svc.Wait()
	if p.BlockedReason != "" || len(bot.texts) != 2 {
		t.Fatalf("unblock should clear reason and notify: %+v %v", p, bot.texts)
	}
	if _, err := svc.SetBlocked(ctx, people["pass"].ID, true, strings.Repeat("x", 301)); !errors.Is(err, ErrReasonTooLong) {
		t.Fatalf("expected ErrReasonTooLong, got %v", err)
	}
}

func TestMediaBroadcastUploadsOnce(t *testing.T) {
	svc, _, bot, _ := setup(t)
	ctx := context.Background()
	bot.fail[1] = true // birinchi oluvchi botni bloklagan: yuklash keyingisiga o'tadi
	media := &Media{Kind: MediaKindFor("image/png"), Filename: "a.png", Data: []byte("png")}
	n, err := svc.Broadcast(ctx, "all", "Yangi funksiya!", media)
	if err != nil || n != 4 {
		t.Fatalf("broadcast: n=%d err=%v", n, err)
	}
	svc.Wait()
	if bot.uploads != 1 || len(bot.sent) != 3 {
		t.Fatalf("file must be uploaded once and reused: uploads=%d sent=%v", bot.uploads, bot.sent)
	}
	if last := bot.media[len(bot.media)-1]; last.FileID != "tg-file-1" || last.Data != nil {
		t.Fatalf("later sends should reuse file_id: %+v", last)
	}
	if r := svc.LastBroadcast(); r.MediaKind != MediaPhoto || r.Failed != 1 {
		t.Fatalf("status: %+v", r)
	}
	if _, err := svc.Broadcast(ctx, "all", strings.Repeat("x", 1001), media); !errors.Is(err, ErrCaptionTooLong) {
		t.Fatalf("expected caption error, got %v", err)
	}
	big := &Media{Kind: MediaPhoto, Data: make([]byte, MaxPhotoBytes+1)}
	if _, err := svc.Broadcast(ctx, "all", "", big); !errors.Is(err, ErrFileTooBig) {
		t.Fatalf("expected ErrFileTooBig, got %v", err)
	}
	for ct, want := range map[string]MediaKind{"image/jpeg": MediaPhoto, "video/mp4": MediaVideo, "application/pdf": MediaDocument, "image/gif": MediaDocument} {
		if got := MediaKindFor(ct); got != want {
			t.Fatalf("%s: %s", ct, got)
		}
	}
}

func TestUserDetail(t *testing.T) {
	svc, store, _, people := setup(t)
	ctx := context.Background()
	driver, pass := people["driver"], people["pass"]
	lid := uuid.New()
	l, _ := store.Listings().Create(ctx, repo.CreateListingParams{
		ID: lid, OwnerID: driver.ID, Kind: entity.ListingOffer, FromRegion: "jizzax", ToRegion: "samarqand",
		DepartsAt: time.Now().Add(time.Hour), Seats: 2, Phone: "+998900000002",
	})
	if _, err := store.Trips().Rate(ctx, entity.Rating{ID: uuid.New(), FromProfileID: pass.ID, ToProfileID: driver.ID, ListingID: &l.ID, Stars: 2, Tags: []string{entity.TagNoShow}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Reports().Create(ctx, entity.Report{ID: uuid.New(), ReporterID: pass.ID, TargetID: driver.ID, Reason: entity.ReportNoShow, Comment: "kelmadi", Status: "open"}); err != nil {
		t.Fatal(err)
	}

	d, err := svc.User(ctx, driver.ID)
	if err != nil {
		t.Fatalf("user: %v", err)
	}
	st := d.Stats
	if st.ListingsTotal != 1 || st.ListingsActive != 1 || st.RatingCount != 1 || st.Rating != 2 || st.NoShows != 1 || st.ReportsAgainst != 1 {
		t.Fatalf("stats: %+v", st)
	}
	if len(d.Ratings) != 1 || d.Ratings[0].From.ID != pass.ID || d.Ratings[0].FromRegion != "jizzax" || len(d.Ratings[0].Tags) != 1 {
		t.Fatalf("ratings: %+v", d.Ratings)
	}
	if len(d.Listings) != 1 || d.Listings[0].ID != lid || len(d.Reports) != 1 || d.Reports[0].Reporter.ID != pass.ID {
		t.Fatalf("lists: %+v %+v", d.Listings, d.Reports)
	}
	// baho bergan odam: unga qarshi hech narsa yo'q, bergan baholari 1
	p, _ := svc.User(ctx, pass.ID)
	if p.Stats.RatingsGiven != 1 || p.Stats.ReportsBy != 1 || p.Stats.RatingCount != 0 {
		t.Fatalf("pass stats: %+v", p.Stats)
	}
	if _, err := svc.User(ctx, uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
}
