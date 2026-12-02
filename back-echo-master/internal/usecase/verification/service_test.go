package verification

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/memory"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/security"
)

type fakeBot struct {
	sent map[int64][]string
}

func (b *fakeBot) SendButtons(_ context.Context, chatID int64, text string, _ [][]Button) error {
	if b.sent == nil {
		b.sent = map[int64][]string{}
	}
	b.sent[chatID] = append(b.sent[chatID], text)
	return nil
}

type fakeFiles struct{}

func (fakeFiles) DownloadFile(_ context.Context, fileID string) ([]byte, string, error) {
	return []byte("img:" + fileID), "image/jpeg", nil
}

func setup(t *testing.T) (*Service, *memory.Store, *fakeBot, entity.Profile) {
	t.Helper()
	store := memory.NewStore()
	bot := &fakeBot{}
	svc := NewService(store.Verifications(), store.Profiles(), store.Admin(), bot, fakeFiles{}, []int64{7001}, "SafarBot", "https://app.test", zerolog.Nop())
	ctx := context.Background()
	p, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: 11, FirstName: "Jasur", LanguageCode: "uz"})
	p, _ = store.Profiles().UpdateDetails(ctx, repo.UpdateProfileParams{ID: p.ID, Role: entity.RoleDriver, Phone: "+998901112233", CarBrand: "chevrolet_cobalt", Amenities: []string{}})
	return svc, store, bot, p
}

func TestFullFlowApprove(t *testing.T) {
	svc, store, bot, driver := setup(t)
	ctx := context.Background()

	if link := svc.BotLink(); link != "https://t.me/SafarBot?start=verify" {
		t.Fatalf("bot link: %s", link)
	}
	st, _ := svc.StateFor(ctx, driver)
	if st.Status != "" || st.Verified {
		t.Fatalf("fresh state: %+v", st)
	}

	reply, err := svc.Start(ctx, 11, "uz")
	if err != nil || !strings.Contains(reply.Text, "Haydovçilik guvohnomasi") {
		t.Fatalf("start: %v %q", err, reply.Text)
	}
	// birinchi rasmdan keyin "Yuboriş" tugmasi hali yo'q
	reply, handled, err := svc.AddPhoto(ctx, 11, "f1", "uz")
	if err != nil || !handled || hasSubmit(reply) {
		t.Fatalf("photo 1: %v handled=%v submit=%v", err, handled, hasSubmit(reply))
	}
	if _, err := svc.HandleCallback(ctx, 11, CallbackSubmit, "uz"); !errors.Is(err, ErrTooFewPhotos) {
		t.Fatalf("submit with 1 photo: %v", err)
	}
	reply, _, _ = svc.AddPhoto(ctx, 11, "f2", "uz")
	if !hasSubmit(reply) {
		t.Fatal("submit button expected after 2 photos")
	}
	if _, err := svc.HandleCallback(ctx, 11, CallbackSubmit, "uz"); err != nil {
		t.Fatalf("submit: %v", err)
	}
	svc.Wait()
	if len(bot.sent[7001]) != 1 || !strings.Contains(bot.sent[7001][0], "Jasur") {
		t.Fatalf("admin not notified: %+v", bot.sent)
	}
	st, _ = svc.StateFor(ctx, driver)
	if st.Status != entity.VerificationPending || st.Photos != 2 {
		t.Fatalf("pending state: %+v", st)
	}
	// rasm kelsa endi qabul qilinmaydi (pending)
	if _, handled, _ := svc.AddPhoto(ctx, 11, "f3", "uz"); handled {
		t.Fatal("photos must not be accepted while pending")
	}
	// qayta /start verify -> kutilmoqda
	if _, err := svc.Start(ctx, 11, "uz"); !errors.Is(err, ErrPending) {
		t.Fatalf("start while pending: %v", err)
	}

	items, total, err := svc.List(ctx, "", 1, 20)
	if err != nil || total != 1 || len(items) != 1 || items[0].FirstName != "Jasur" || len(items[0].FileIDs) != 2 {
		t.Fatalf("admin list: %v %d %+v", err, total, items)
	}
	data, ct, err := svc.Photo(ctx, items[0].ID, 1)
	if err != nil || string(data) != "img:f2" || ct != "image/jpeg" {
		t.Fatalf("photo: %v %s %s", err, data, ct)
	}
	if _, _, err := svc.Photo(ctx, items[0].ID, 5); !errors.Is(err, ErrNoPhoto) {
		t.Fatalf("photo out of range: %v", err)
	}

	if _, err := svc.Approve(ctx, items[0].ID, true); err != nil {
		t.Fatalf("approve: %v", err)
	}
	svc.Wait()
	p, _ := store.Profiles().GetByID(ctx, driver.ID)
	if !p.Verified || p.VerifiedAt == nil || !p.Licensed {
		t.Fatalf("driver not verified: %+v", p)
	}
	if len(bot.sent[11]) != 1 || !strings.Contains(bot.sent[11][0], "tasdiqlandi") {
		t.Fatalf("driver not notified: %+v", bot.sent[11])
	}
	if _, err := svc.Approve(ctx, items[0].ID, false); !errors.Is(err, ErrNotPending) {
		t.Fatalf("second approve: %v", err)
	}
	if _, err := svc.Start(ctx, 11, "uz"); !errors.Is(err, ErrAlready) {
		t.Fatalf("start when verified: %v", err)
	}
	if err := svc.Revoke(ctx, driver.ID); err != nil {
		t.Fatal(err)
	}
	p, _ = store.Profiles().GetByID(ctx, driver.ID)
	if p.Verified {
		t.Fatal("revoke failed")
	}
}

func TestRejectAndRetry(t *testing.T) {
	svc, _, bot, driver := setup(t)
	ctx := context.Background()
	_, _ = svc.Start(ctx, 11, "ru")
	_, _, _ = svc.AddPhoto(ctx, 11, "a", "ru")
	_, _, _ = svc.AddPhoto(ctx, 11, "b", "ru")
	_, _ = svc.HandleCallback(ctx, 11, CallbackSubmit, "ru")
	items, _, _ := svc.List(ctx, entity.VerificationPending, 1, 10)
	if _, err := svc.Reject(ctx, items[0].ID, strings.Repeat("x", 301)); !errors.Is(err, ErrReasonLong) {
		t.Fatalf("long reason: %v", err)
	}
	if _, err := svc.Reject(ctx, items[0].ID, "Rasm xira"); err != nil {
		t.Fatalf("reject: %v", err)
	}
	svc.Wait()
	st, _ := svc.StateFor(ctx, driver)
	if st.Status != entity.VerificationRejected || st.RejectReason != "Rasm xira" || st.Verified {
		t.Fatalf("rejected state: %+v", st)
	}
	if got := bot.sent[11]; len(got) != 1 || !strings.Contains(got[0], "Rasm xira") {
		t.Fatalf("driver message: %+v", got)
	}
	// qaytadan boshlash mumkin
	if _, err := svc.Start(ctx, 11, "ru"); err != nil {
		t.Fatalf("restart: %v", err)
	}
	if _, err := svc.HandleCallback(ctx, 11, CallbackCancel, "ru"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	st, _ = svc.StateFor(ctx, driver)
	if st.Status != entity.VerificationRejected {
		t.Fatalf("after cancel latest should be the rejected one: %+v", st)
	}
}

func TestOnlyDrivers(t *testing.T) {
	svc, store, _, _ := setup(t)
	ctx := context.Background()
	p, _ := store.Profiles().UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{ID: 22, FirstName: "Malika"})
	_, _ = store.Profiles().UpdateDetails(ctx, repo.UpdateProfileParams{ID: p.ID, Role: entity.RolePassenger, Phone: "+998900000000", Amenities: []string{}})
	if _, err := svc.Start(ctx, 22, "uz"); !errors.Is(err, ErrNotDriver) {
		t.Fatalf("passenger: %v", err)
	}
	if _, handled, _ := svc.AddPhoto(ctx, 22, "x", "uz"); handled {
		t.Fatal("random photo from passenger must be ignored")
	}
	if reply, err := svc.Start(ctx, 999, "uz"); err != nil || !strings.Contains(reply.Text, "röyxatdan") {
		t.Fatalf("unknown user: %v %q", err, reply.Text)
	}
}

func TestMaxPhotos(t *testing.T) {
	svc, _, _, _ := setup(t)
	ctx := context.Background()
	_, _ = svc.Start(ctx, 11, "uz")
	for i := 0; i < MaxPhotos; i++ {
		if _, _, err := svc.AddPhoto(ctx, 11, "f", "uz"); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := svc.AddPhoto(ctx, 11, "extra", "uz"); !errors.Is(err, ErrTooManyPhotos) {
		t.Fatalf("over limit: %v", err)
	}
}

func hasSubmit(r Reply) bool {
	for _, row := range r.Rows {
		for _, b := range row {
			if b.Data == CallbackSubmit {
				return true
			}
		}
	}
	return false
}

func TestInAppUploadFlow(t *testing.T) {
	svc, store, bot, driver := setup(t)
	ctx := context.Background()
	jpeg := []byte("\xff\xd8\xff\xe0 fake jpeg")
	png := []byte("\x89PNG\r\n\x1a\npng-2")
	webp := []byte("RIFF\x00\x00\x00\x00WEBPwebp-3")

	// declared type is ignored, bytes decide: an HTML file called "image/jpeg" is refused
	if _, err := svc.Upload(ctx, driver, "image/jpeg", []byte("<html><script>alert(1)</script>")); !errors.Is(err, ErrBadImage) {
		t.Fatalf("html as jpeg: %v", err)
	}
	if _, err := svc.Upload(ctx, driver, "application/pdf", jpeg); err != nil {
		t.Fatalf("real jpeg with odd declared type must pass: %v", err)
	}
	if _, err := svc.RemovePhoto(ctx, driver, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Upload(ctx, driver, "image/jpeg", make([]byte, MaxUploadBytes+1)); !errors.Is(err, ErrTooBig) {
		t.Fatalf("too big: %v", err)
	}
	st, err := svc.Upload(ctx, driver, "image/jpeg", jpeg)
	if err != nil || st.Status != entity.VerificationDraft || st.Photos != 1 {
		t.Fatalf("upload 1: %v %+v", err, st)
	}
	if _, err := svc.Submit(ctx, driver); !errors.Is(err, ErrTooFewPhotos) {
		t.Fatalf("submit 1 photo: %v", err)
	}
	_, _ = svc.Upload(ctx, driver, "image/png", png)
	st, _ = svc.Upload(ctx, driver, "image/webp", webp)
	if st.Photos != 3 {
		t.Fatalf("photos: %+v", st)
	}
	data, ct, err := svc.OwnPhoto(ctx, driver, 1)
	if err != nil || string(data) != string(png) || ct != "image/png" {
		t.Fatalf("own photo: %v %q %s", err, data, ct)
	}
	st, err = svc.RemovePhoto(ctx, driver, 1)
	if err != nil || st.Photos != 2 {
		t.Fatalf("remove: %v %+v", err, st)
	}
	if data, _, _ := svc.OwnPhoto(ctx, driver, 1); string(data) != string(webp) {
		t.Fatalf("after remove, photo 1 = %q", data)
	}
	st, err = svc.Submit(ctx, driver)
	if err != nil || st.Status != entity.VerificationPending {
		t.Fatalf("submit: %v %+v", err, st)
	}
	svc.Wait()
	if len(bot.sent[7001]) != 1 {
		t.Fatal("admin not notified")
	}
	if _, err := svc.Upload(ctx, driver, "image/jpeg", jpeg); !errors.Is(err, ErrPending) {
		t.Fatalf("upload while pending: %v", err)
	}
	if _, err := svc.RemovePhoto(ctx, driver, 0); !errors.Is(err, ErrNoDraft) {
		t.Fatalf("remove while pending: %v", err)
	}
	// admin sees the db photos too
	items, _, _ := svc.List(ctx, entity.VerificationPending, 1, 10)
	if data, _, err := svc.Photo(ctx, items[0].ID, 0); err != nil || string(data) != string(jpeg) {
		t.Fatalf("admin photo: %v %q", err, data)
	}
	if _, err := svc.Approve(ctx, items[0].ID, false); err != nil {
		t.Fatal(err)
	}
	// after the decision the bytes are gone, only the count remains
	if _, _, err := svc.Photo(ctx, items[0].ID, 0); !errors.Is(err, ErrNoPhoto) {
		t.Fatalf("photo after approve must be purged: %v", err)
	}
	done, _, _ := svc.List(ctx, entity.VerificationApproved, 1, 10)
	if len(done) != 1 || len(done[0].FileIDs) != 0 || done[0].PhotosCount != 2 {
		t.Fatalf("approved row: %+v", done)
	}
	p, _ := store.Profiles().GetByID(ctx, driver.ID)
	if _, err := svc.Upload(ctx, p, "image/jpeg", jpeg); !errors.Is(err, ErrAlready) {
		t.Fatalf("upload when verified: %v", err)
	}
	passenger := entity.Profile{ID: uuid.New(), Role: entity.RolePassenger}
	if _, err := svc.Upload(ctx, passenger, "image/jpeg", jpeg); !errors.Is(err, ErrNotDriver) {
		t.Fatalf("passenger upload: %v", err)
	}
}

func TestEncryptedAtRest(t *testing.T) {
	svc, store, _, driver := setup(t)
	fc, _ := security.NewFileCipher(strings.Repeat("0f", 32))
	svc.WithCipher(fc)
	ctx := context.Background()
	jpeg := []byte("\xff\xd8\xff secret licence number 123")
	if _, err := svc.Upload(ctx, driver, "image/jpeg", jpeg); err != nil {
		t.Fatal(err)
	}
	// raw bytes in the store are not the document
	for _, f := range store.RawVerificationFiles() {
		if !f.Encrypted || bytes.Contains(f.Data, []byte("licence")) {
			t.Fatalf("stored plaintext: enc=%v", f.Encrypted)
		}
	}
	data, _, err := svc.OwnPhoto(ctx, driver, 0)
	if err != nil || !bytes.Equal(data, jpeg) {
		t.Fatalf("decrypt: %v", err)
	}
	// a server without the key cannot show it
	svc.cipher = nil
	if _, _, err := svc.OwnPhoto(ctx, driver, 0); !errors.Is(err, ErrNoKey) {
		t.Fatalf("no key: %v", err)
	}
	blocked := driver
	blocked.BlockedAt = ptrTime()
	if _, err := svc.Upload(ctx, blocked, "image/jpeg", jpeg); !errors.Is(err, ErrBlocked) {
		t.Fatalf("blocked: %v", err)
	}
}

func ptrTime() *time.Time { now := time.Now(); return &now }
