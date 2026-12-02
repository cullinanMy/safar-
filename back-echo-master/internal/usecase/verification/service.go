// Package verification lets a driver prove who they are: they send photos of their
// documents to the bot, an admin looks at them in the Mini App and approves or rejects.
// Approved drivers get a "verified" badge on their listings.
//
// Photos never touch our storage — Telegram keeps them, we keep file_ids and proxy
// them to the admin panel on demand.
//
// Uzbek texts use the 2026 Latin alphabet (ö, ğ, ş, ç; tutuq belgisi ʼ).
package verification

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/security"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/notification"
)

const (
	// MinPhotos a driver must send before submitting (licence + car at least).
	MinPhotos = 2
	// MaxPhotos keeps the admin view short.
	MaxPhotos = 6
	// StartPayload is the /start parameter the Mini App uses: t.me/<bot>?start=verify
	StartPayload = "verify"
	maxReason    = 300
	sendTimeout  = 20 * time.Second

	// Callback data of the bot buttons.
	CallbackSubmit = "vf:submit"
	CallbackCancel = "vf:cancel"
)

var (
	ErrNotFound      = errors.New("verification: not found")
	ErrNotDriver     = errors.New("verification: only drivers can be verified")
	ErrAlready       = errors.New("verification: already verified")
	ErrPending       = errors.New("verification: already waiting for review")
	ErrNoDraft       = errors.New("verification: no documents are being collected")
	ErrTooFewPhotos  = errors.New("verification: send more photos first")
	ErrTooManyPhotos = errors.New("verification: enough photos")
	ErrNotPending    = errors.New("verification: request is not pending")
	ErrReasonLong    = errors.New("verification: reason is too long")
	ErrNoPhoto       = errors.New("verification: no such photo")
)

// Button is one inline button under a bot message.
type Button struct {
	Text string
	Data string // callback_data
	URL  string // Mini App link instead of callback
}

// Reply is what the bot should send/edit.
type Reply struct {
	Text  string
	Rows  [][]Button
	Toast string
}

// Messenger: bot messages with buttons (admins get a Mini App link, drivers get callbacks).
type Messenger interface {
	SendButtons(ctx context.Context, chatID int64, text string, rows [][]Button) error
}

// FileFetcher downloads a Telegram file by file_id (the bot client).
type FileFetcher interface {
	DownloadFile(ctx context.Context, fileID string) (data []byte, contentType string, err error)
}

// State is what the Mini App shows on the profile page.
type State struct {
	Verified     bool
	Status       entity.VerificationStatus // "" when the driver never applied
	RejectReason string
	Photos       int
	// BotLink opens the bot with the verify payload.
	BotLink string
}

type Service struct {
	verifications repo.VerificationRepository
	profiles      repo.ProfileRepository
	admins        repo.AdminRepository
	messenger     Messenger // nil in tests without a bot
	files         FileFetcher
	adminIDs      []int64
	botUsername   string
	webAppURL     string
	logger        zerolog.Logger
	newID         func() uuid.UUID
	notifier      notification.Notifier
	// cipher encrypts uploaded documents at rest; nil = plaintext (local dev only).
	cipher *security.FileCipher
	wg     sync.WaitGroup
}

func NewService(verifications repo.VerificationRepository, profiles repo.ProfileRepository, admins repo.AdminRepository,
	messenger Messenger, files FileFetcher, adminIDs []int64, botUsername, webAppURL string, logger zerolog.Logger) *Service {
	return &Service{
		verifications: verifications, profiles: profiles, admins: admins, messenger: messenger, files: files,
		adminIDs: adminIDs, botUsername: strings.TrimPrefix(botUsername, "@"), webAppURL: strings.TrimRight(webAppURL, "/"),
		logger: logger, newID: uuid.New,
	}
}

// WithCipher turns on encryption at rest for documents uploaded through the app.
func (s *Service) WithCipher(c *security.FileCipher) *Service {
	s.cipher = c
	return s
}

// Encrypted reports whether stored documents are encrypted.
func (s *Service) Encrypted() bool { return s.cipher != nil }

func (s *Service) WithNotifier(n notification.Notifier) *Service {
	s.notifier = n
	return s
}

// Wait lets background bot messages finish (shutdown, tests).
func (s *Service) Wait() { s.wg.Wait() }

// BotLink is the deep link that starts the document flow in the bot.
func (s *Service) BotLink() string {
	if s.botUsername == "" {
		return ""
	}
	return "https://t.me/" + s.botUsername + "?start=" + StartPayload
}

// StateFor tells the Mini App where the driver stands.
func (s *Service) StateFor(ctx context.Context, p entity.Profile) (State, error) {
	st := State{Verified: p.Verified, BotLink: s.BotLink()}
	v, err := s.verifications.Latest(ctx, p.ID)
	if errors.Is(err, repo.ErrNotFound) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	st.Status, st.RejectReason, st.Photos = v.Status, v.RejectReason, max(len(v.FileIDs), v.PhotosCount)
	return st, nil
}

// ---- bot side -------------------------------------------------------------

// Start handles "/start verify": opens (or resumes) a draft and explains what to send.
func (s *Service) Start(ctx context.Context, telegramID int64, lang string) (Reply, error) {
	p, err := s.profiles.GetByTelegramID(ctx, telegramID)
	if errors.Is(err, repo.ErrNotFound) {
		return Reply{Text: t(lang, "Avval ilovada röyxatdan öting (haydovçi sifatida), keyin qaytib keling.", "Сначала зарегистрируйтесь в приложении как водитель, затем вернитесь."),
			Rows: s.openAppRow(lang, "/profile")}, nil
	}
	if err != nil {
		return Reply{}, err
	}
	if p.Role != entity.RoleDriver {
		return Reply{Text: t(lang, "Tasdiqlaş faqat haydovçilar uçun. Ilovada rolni «Haydovçi» qiling.", "Проверка только для водителей. Выберите роль «Водитель» в приложении."),
			Rows: s.openAppRow(lang, "/profile")}, ErrNotDriver
	}
	if p.Verified {
		return Reply{Text: t(lang, "✅ Siz allaqaçon tasdiqlangansiz.", "✅ Вы уже подтверждены.")}, ErrAlready
	}
	v, err := s.verifications.Open(ctx, p.ID)
	if errors.Is(err, repo.ErrNotFound) {
		v, err = s.verifications.Create(ctx, s.newID(), p.ID)
	}
	if err != nil {
		return Reply{}, err
	}
	if v.Status == entity.VerificationPending {
		return Reply{Text: t(lang, "⏳ Hujjatlaringiz körib çiqilmoqda. Natijani şu yerga yozamiz.", "⏳ Документы на проверке. Результат пришлём сюда.")}, ErrPending
	}
	return Reply{Text: instructions(lang, len(v.FileIDs)), Rows: s.draftRows(lang, len(v.FileIDs))}, nil
}

// AddPhoto stores one photo the driver sent. ok=false means we are not collecting photos from this user.
func (s *Service) AddPhoto(ctx context.Context, telegramID int64, fileID, lang string) (Reply, bool, error) {
	p, err := s.profiles.GetByTelegramID(ctx, telegramID)
	if err != nil {
		return Reply{}, false, nil
	}
	v, err := s.verifications.Open(ctx, p.ID)
	if err != nil || v.Status != entity.VerificationDraft {
		return Reply{}, false, nil
	}
	if len(v.FileIDs) >= MaxPhotos {
		return Reply{Text: t(lang, fmt.Sprintf("Yetarli (%d ta). «Yuboriş»ni bosing.", MaxPhotos), fmt.Sprintf("Достаточно (%d). Нажмите «Отправить».", MaxPhotos)),
			Rows: s.draftRows(lang, len(v.FileIDs))}, true, ErrTooManyPhotos
	}
	v, err = s.verifications.AddFile(ctx, v.ID, fileID)
	if err != nil {
		return Reply{}, true, err
	}
	n := len(v.FileIDs)
	text := t(lang, fmt.Sprintf("📷 Qabul qilindi (%d ta).", n), fmt.Sprintf("📷 Принято (%d).", n))
	if n < MinPhotos {
		text += t(lang, fmt.Sprintf(" Yana kamida %d ta rasm yuboring.", MinPhotos-n), fmt.Sprintf(" Пришлите ещё минимум %d фото.", MinPhotos-n))
	} else {
		text += t(lang, " Yana qöşişingiz yoki «Yuboriş»ni bosişingiz mumkin.", " Можно добавить ещё или нажать «Отправить».")
	}
	return Reply{Text: text, Rows: s.draftRows(lang, n)}, true, nil
}

// HandleCallback processes the Submit/Cancel buttons.
func (s *Service) HandleCallback(ctx context.Context, telegramID int64, data, lang string) (Reply, error) {
	p, err := s.profiles.GetByTelegramID(ctx, telegramID)
	if err != nil {
		return Reply{Toast: "⚠️"}, ErrNotFound
	}
	switch data {
	case CallbackCancel:
		if _, err := s.verifications.CancelDraft(ctx, p.ID); err != nil {
			return Reply{}, err
		}
		return Reply{Text: t(lang, "Bekor qilindi. Xohlagan vaqtda qaytadan boşlaşingiz mumkin.", "Отменено. Можно начать заново в любое время."), Toast: "OK"}, nil
	case CallbackSubmit:
		v, err := s.verifications.Open(ctx, p.ID)
		if errors.Is(err, repo.ErrNotFound) || (err == nil && v.Status != entity.VerificationDraft) {
			return Reply{Text: t(lang, "Oçiq sörov yöq.", "Нет открытой заявки."), Toast: "⚠️"}, ErrNoDraft
		}
		if err != nil {
			return Reply{}, err
		}
		if len(v.FileIDs) < MinPhotos {
			return Reply{Text: instructions(lang, len(v.FileIDs)), Rows: s.draftRows(lang, len(v.FileIDs)),
				Toast: t(lang, fmt.Sprintf("Kamida %d ta rasm kerak", MinPhotos), fmt.Sprintf("Нужно минимум %d фото", MinPhotos))}, ErrTooFewPhotos
		}
		if _, err := s.verifications.Submit(ctx, v.ID); err != nil {
			return Reply{}, err
		}
		s.notifyAdmins(p, len(v.FileIDs))
		return Reply{Text: t(lang, "✅ Hujjatlar yuborildi. Admin körib çiqqaç natijani şu yerga yozamiz (odatda 1 kun içida).",
			"✅ Документы отправлены. Как только админ проверит, напишем сюда (обычно в течение дня)."), Toast: "✅"}, nil
	}
	return Reply{Toast: "⚠️"}, ErrNotFound
}

// ---- Mini App side --------------------------------------------------------

// MaxUploadBytes per photo; the app compresses to ~0.3 MB before sending.
const MaxUploadBytes = 6 << 20

const dbRef = "db:"

var (
	ErrBadImage = errors.New("verification: only jpg, png or webp photos")
	ErrTooBig   = errors.New("verification: photo is too big")
	ErrBlocked  = errors.New("verification: user is blocked")
	ErrNoKey    = errors.New("verification: stored photo cannot be decrypted with the current key")
)

// sniffImage recognises JPEG, PNG and WebP by their magic bytes.
func sniffImage(data []byte) (string, bool) {
	switch {
	case len(data) > 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "image/jpeg", true
	case len(data) > 8 && string(data[:8]) == "\x89PNG\r\n\x1a\n":
		return "image/png", true
	case len(data) > 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image/webp", true
	}
	return "", false
}

// draftFor returns the driver's open draft, creating one if needed.
func (s *Service) draftFor(ctx context.Context, p entity.Profile) (entity.Verification, error) {
	if p.Role != entity.RoleDriver {
		return entity.Verification{}, ErrNotDriver
	}
	if p.Verified {
		return entity.Verification{}, ErrAlready
	}
	v, err := s.verifications.Open(ctx, p.ID)
	if errors.Is(err, repo.ErrNotFound) {
		return s.verifications.Create(ctx, s.newID(), p.ID)
	}
	if err != nil {
		return v, err
	}
	if v.Status == entity.VerificationPending {
		return v, ErrPending
	}
	return v, nil
}

// Upload adds one photo picked in the Mini App to the draft.
// The declared content type is ignored: the real format is read from the bytes.
func (s *Service) Upload(ctx context.Context, p entity.Profile, _ string, data []byte) (State, error) {
	if len(data) > MaxUploadBytes {
		return State{}, ErrTooBig
	}
	contentType, ok := sniffImage(data)
	if !ok {
		return State{}, ErrBadImage
	}
	if p.Blocked() {
		return State{}, ErrBlocked
	}
	v, err := s.draftFor(ctx, p)
	if err != nil {
		return State{}, err
	}
	if len(v.FileIDs) >= MaxPhotos {
		return State{}, ErrTooManyPhotos
	}
	fid := s.newID()
	stored, encrypted := data, false
	if s.cipher != nil {
		sealed, err := s.cipher.Seal(data)
		if err != nil {
			return State{}, err
		}
		stored, encrypted = sealed, true
	}
	if err := s.verifications.SaveFile(ctx, fid, v.ID, contentType, stored, encrypted); err != nil {
		return State{}, err
	}
	if _, err := s.verifications.AddFile(ctx, v.ID, dbRef+fid.String()); err != nil {
		return State{}, err
	}
	return s.StateFor(ctx, p)
}

// RemovePhoto deletes the n-th photo from the draft.
func (s *Service) RemovePhoto(ctx context.Context, p entity.Profile, n int) (State, error) {
	v, err := s.verifications.Open(ctx, p.ID)
	if errors.Is(err, repo.ErrNotFound) || (err == nil && v.Status != entity.VerificationDraft) {
		return State{}, ErrNoDraft
	}
	if err != nil {
		return State{}, err
	}
	if n < 0 || n >= len(v.FileIDs) {
		return State{}, ErrNoPhoto
	}
	if _, err := s.verifications.RemoveFile(ctx, v.ID, v.FileIDs[n]); err != nil {
		return State{}, err
	}
	return s.StateFor(ctx, p)
}

// Submit sends the draft to the admins (same as the bot's "Yuborish").
func (s *Service) Submit(ctx context.Context, p entity.Profile) (State, error) {
	v, err := s.verifications.Open(ctx, p.ID)
	if errors.Is(err, repo.ErrNotFound) || (err == nil && v.Status != entity.VerificationDraft) {
		return State{}, ErrNoDraft
	}
	if err != nil {
		return State{}, err
	}
	if len(v.FileIDs) < MinPhotos {
		return State{}, ErrTooFewPhotos
	}
	if _, err := s.verifications.Submit(ctx, v.ID); err != nil {
		return State{}, err
	}
	s.notifyAdmins(p, len(v.FileIDs))
	return s.StateFor(ctx, p)
}

// OwnPhoto lets the driver see the photos of their latest request.
func (s *Service) OwnPhoto(ctx context.Context, p entity.Profile, n int) ([]byte, string, error) {
	v, err := s.verifications.Latest(ctx, p.ID)
	if errors.Is(err, repo.ErrNotFound) {
		return nil, "", ErrNoPhoto
	}
	if err != nil {
		return nil, "", err
	}
	return s.photoOf(ctx, v, n)
}

// Cleanup removes drafts that were never submitted (photos go with them).
func (s *Service) Cleanup(ctx context.Context) {
	if n, err := s.verifications.DeleteStaleDrafts(ctx); err != nil {
		s.logger.Warn().Err(err).Msg("verification: stale drafts")
	} else if n > 0 {
		s.logger.Info().Int64("deleted", n).Msg("verification: stale drafts removed")
	}
}

// ---- admin side -----------------------------------------------------------

func (s *Service) List(ctx context.Context, status entity.VerificationStatus, page, limit int) ([]entity.AdminVerification, int64, error) {
	if status == "" {
		status = entity.VerificationPending
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.admins.Verifications(ctx, status, limit, (page-1)*limit)
}

// Photo streams the n-th document photo (0-based) for the admin panel.
func (s *Service) Photo(ctx context.Context, id uuid.UUID, n int) ([]byte, string, error) {
	v, err := s.verifications.Get(ctx, id)
	if errors.Is(err, repo.ErrNotFound) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	return s.photoOf(ctx, v, n)
}

// photoOf returns bytes of the n-th photo: db refs come from our table, the rest from Telegram.
func (s *Service) photoOf(ctx context.Context, v entity.Verification, n int) ([]byte, string, error) {
	if n < 0 || n >= len(v.FileIDs) {
		return nil, "", ErrNoPhoto
	}
	ref := v.FileIDs[n]
	if id, ok := strings.CutPrefix(ref, dbRef); ok {
		fid, err := uuid.Parse(id)
		if err != nil {
			return nil, "", ErrNoPhoto
		}
		data, ct, encrypted, err := s.verifications.GetFile(ctx, fid)
		if errors.Is(err, repo.ErrNotFound) {
			return nil, "", ErrNoPhoto
		}
		if err != nil {
			return nil, "", err
		}
		if encrypted {
			if s.cipher == nil {
				return nil, "", ErrNoKey
			}
			if data, err = s.cipher.Open(data); err != nil {
				return nil, "", ErrNoKey
			}
		}
		return data, ct, nil
	}
	if s.files == nil {
		return nil, "", ErrNoPhoto
	}
	return s.files.DownloadFile(ctx, ref)
}

// Approve marks the driver verified and tells them through the bot.
// Approve gives the badge; licensed = the admin also saw a taxi licence among the photos
// (an extra «Litsenziyali» badge).
func (s *Service) Approve(ctx context.Context, id uuid.UUID, licensed bool) (entity.Verification, error) {
	v, err := s.review(ctx, id, entity.VerificationApproved, "")
	if err != nil {
		return v, err
	}
	if _, err := s.profiles.SetVerified(ctx, v.ProfileID, true, licensed); err != nil {
		return v, err
	}
	s.notifyDriver(v.ProfileID, func(lang string) string {
		text := t(lang, "✅ Tabriklaymiz! Hujjatlaringiz tasdiqlandi — endi eʼlonlaringizda «Tasdiqlangan haydovçi» belgisi turadi.",
			"✅ Поздравляем! Документы подтверждены — теперь на ваших объявлениях значок «Проверенный водитель».")
		return text
	})
	return v, nil
}

// Reject closes the request with a reason the driver will read in the bot and in the app.
func (s *Service) Reject(ctx context.Context, id uuid.UUID, reason string) (entity.Verification, error) {
	reason = strings.TrimSpace(reason)
	if len([]rune(reason)) > maxReason {
		return entity.Verification{}, ErrReasonLong
	}
	v, err := s.review(ctx, id, entity.VerificationRejected, reason)
	if err != nil {
		return v, err
	}
	s.notifyDriver(v.ProfileID, func(lang string) string {
		text := t(lang, "❌ Hujjatlar tasdiqlanmadi.", "❌ Документы не подтверждены.")
		if reason != "" {
			text += t(lang, "\nSabab: ", "\nПричина: ") + reason
		}
		return text + t(lang, "\n\nQaytadan yuboriş uçun: /start verify", "\n\nЧтобы отправить заново: /start verify")
	})
	return v, nil
}

// Revoke takes the badge away (admin found a problem later).
func (s *Service) Revoke(ctx context.Context, profileID uuid.UUID) error {
	_, err := s.profiles.SetVerified(ctx, profileID, false, false)
	return err
}

func (s *Service) review(ctx context.Context, id uuid.UUID, status entity.VerificationStatus, reason string) (entity.Verification, error) {
	v, err := s.verifications.Review(ctx, id, status, reason)
	if err == nil {
		// The decision is made: the documents are not needed any more. Drop the bytes and the
		// Telegram references; only the count stays for the admin list.
		if perr := s.verifications.PurgeFiles(ctx, v.ID); perr != nil {
			s.logger.Warn().Err(perr).Str("verification_id", v.ID.String()).Msg("verification: purge files")
		}
	}
	if errors.Is(err, repo.ErrNotFound) {
		// either no such row or it is not pending any more
		if _, getErr := s.verifications.Get(ctx, id); errors.Is(getErr, repo.ErrNotFound) {
			return entity.Verification{}, ErrNotFound
		}
		return entity.Verification{}, ErrNotPending
	}
	return v, err
}

// ---- messages -------------------------------------------------------------

func (s *Service) notifyAdmins(p entity.Profile, photos int) {
	if s.messenger == nil || len(s.adminIDs) == 0 {
		return
	}
	text := fmt.Sprintf("🪪 Yangi tasdiqlaş sörovi\n\n%s %s\n📞 %s\n🚗 %s\n📷 %d ta rasm", p.FirstName, p.LastName, p.Phone, carText(p), photos)
	rows := [][]Button{{{Text: "Körib çiqiş", URL: s.webAppURL + "/admin?tab=verify"}}}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
		defer cancel()
		for _, id := range s.adminIDs {
			if err := s.messenger.SendButtons(ctx, id, text, rows); err != nil {
				s.logger.Debug().Err(err).Int64("chat_id", id).Msg("verification: notify admin")
			}
		}
	}()
}

func (s *Service) notifyDriver(profileID uuid.UUID, text func(lang string) string) {
	if s.messenger == nil && s.notifier == nil {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
		defer cancel()
		p, err := s.profiles.GetByID(ctx, profileID)
		if err != nil {
			return
		}
		if s.notifier != nil {
			s.notifier.Push(ctx, p.ID, entity.NotifyVerification, text(p.LanguageCode), "/profile")
		}
		if s.messenger == nil || p.TelegramID == 0 {
			return
		}
		if err := s.messenger.SendButtons(ctx, p.TelegramID, text(p.LanguageCode), s.openAppRow(p.LanguageCode, "/profile")); err != nil {
			s.logger.Debug().Err(err).Int64("chat_id", p.TelegramID).Msg("verification: notify driver")
		}
	}()
}

func (s *Service) openAppRow(lang, path string) [][]Button {
	if s.webAppURL == "" {
		return nil
	}
	return [][]Button{{{Text: t(lang, "Ilovani oçiş", "Открыть приложение"), URL: s.webAppURL + path}}}
}

func (s *Service) draftRows(lang string, photos int) [][]Button {
	rows := [][]Button{}
	if photos >= MinPhotos {
		rows = append(rows, []Button{{Text: t(lang, "✅ Yuboriş", "✅ Отправить"), Data: CallbackSubmit}})
	}
	rows = append(rows, []Button{{Text: t(lang, "Bekor qiliş", "Отменить"), Data: CallbackCancel}})
	return rows
}

func instructions(lang string, photos int) string {
	var b strings.Builder
	b.WriteString(t(lang, "🪪 Haydovçini tasdiqlaş\n\nQuyidagi hujjatlarni rasmga olib şu yerga yuboring (har birini alohida rasm qilib):",
		"🪪 Подтверждение водителя\n\nСфотографируйте и отправьте сюда документы (каждый отдельным фото):"))
	b.WriteString(t(lang, "\n1️⃣ Haydovçilik guvohnomasi\n2️⃣ Maşina texpasporti\n3️⃣ Maşina (davlat raqami körinsin)\n4️⃣ Taksi litsenziyasi",
		"\n1️⃣ Водительское удостоверение\n2️⃣ Техпаспорт автомобиля\n3️⃣ Автомобиль (чтобы был виден госномер)\n4️⃣ Лицензия такси"))
	b.WriteString(t(lang, "\n\nRasmlar faqat adminga körinadi va tasdiqlaşdan keyin kerak bölmaydi.",
		"\n\nФото видит только админ, после проверки они не нужны."))
	if photos > 0 {
		b.WriteString(t(lang, fmt.Sprintf("\n\nHozircha %d ta rasm bor.", photos), fmt.Sprintf("\n\nПока получено фото: %d.", photos)))
	}
	return b.String()
}

func carText(p entity.Profile) string {
	parts := []string{}
	if p.CarBrand != "" {
		parts = append(parts, entity.CarLabel(p.CarBrand))
	}
	if p.CarModel != "" {
		parts = append(parts, p.CarModel)
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, " · ")
}

func t(lang, uz, ru string) string {
	if strings.HasPrefix(lang, "ru") {
		return ru
	}
	return uz
}
