package app

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/config"
	httptransport "github.com/your-org/ai-native-backend-go-echo-template/internal/controller/http"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/observability"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/platform/objectstorage"
	platformpostgres "github.com/your-org/ai-native-backend-go-echo-template/internal/platform/postgres"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/platform/telegram"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/media"
	repopostgres "github.com/your-org/ai-native-backend-go-echo-template/internal/repo/postgres"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/sqlc"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/security"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/admin"
	authusecase "github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/auth"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/availability"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/channel"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/feedback"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/greeting"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/health"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/inbox"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/listing"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/matching"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/notification"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/photo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/profile"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/recurring"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/referral"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/report"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/subscription"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/support"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/trip"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/tutorial"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/verification"
)

type Application struct {
	server         *httptransport.Server
	matching       *matching.Service // nil when notifications are off
	channel        *channel.Service  // nil when no channel configured
	subs           *subscription.Service
	verify         *verification.Service
	trips          *trip.Service
	recurring      *recurring.Service
	avail          *availability.Service
	stopTrips      context.CancelFunc
	admin          *admin.Service
	tracerShutdown func(context.Context) error
	dbPool         *pgxpool.Pool
}

func New(ctx context.Context, cfg config.Config) (*Application, error) {
	logger := observability.NewLogger(cfg.Observability.LogLevel)

	registry := prometheus.NewRegistry()
	metrics, err := observability.NewMetrics(registry)
	if err != nil {
		return nil, fmt.Errorf("app: metrics: %w", err)
	}

	tracerProvider, tracerShutdown, err := observability.NewTracerProvider(ctx, cfg.App.Name, cfg.Observability.Tracing)
	if err != nil {
		return nil, fmt.Errorf("app: tracer: %w", err)
	}

	initData, err := newInitDataValidator(cfg)
	if err != nil {
		return nil, err
	}

	dbPool, err := platformpostgres.NewPool(ctx, cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("app: database: %w", err)
	}

	queries := sqlc.New(dbPool)
	userRepo := repopostgres.NewUserRepository(queries)
	sessionRepo := repopostgres.NewSessionRepository(queries)
	profileRepo := repopostgres.NewProfileRepository(queries)
	listingRepo := repopostgres.NewListingRepository(queries)

	// Bot client is shared by match notifications and admin broadcasts (nil without a token).
	var bot *telegram.Client
	var botMessenger admin.Messenger
	if cfg.Telegram.BotToken != "" {
		bot = telegram.NewClient(cfg.Telegram.BotToken, cfg.Telegram.APIBaseURL)
		botMessenger = adminBot{bot}
	}

	// Admin panel "Xabarlar": botga yozganlar va javoblar (javob bot orqali ketadi)
	var inboxSender inbox.Sender
	if bot != nil {
		inboxSender = textSender{bot}
	}
	inboxSvc := inbox.NewService(repopostgres.NewInboxRepository(queries), inboxSender, logger)

	// Qo'llanma videolari: rol tanlanganda mos video bir marta; ilovadagi "Yordam"dan istalgan payt
	var tutorials *tutorial.Service
	if bot != nil {
		tutorials = tutorial.NewService(cfg.Media.TutorialsDir, bot, repopostgres.NewTutorialRepository(queries), logger)
		if !tutorials.Enabled() {
			logger.Warn().Str("dir", cfg.Media.TutorialsDir).Msg("tutorial videos not found — disabled")
		}
	}

	// Ilova ichidagi qo'ng'iroqcha: bot xabarlarining nusxasi
	bell := notification.NewService(repopostgres.NewNotificationRepository(queries), logger)

	var matcher *matching.Service
	var channelSvc *channel.Service
	var listingHooks []listing.CreatedHook
	if cfg.Telegram.NotificationsEnabled() {
		matcher = matching.NewService(listingRepo, bot, cfg.Telegram.WebAppURL, logger).WithNotifier(bell)
		listingHooks = append(listingHooks, matcher)
	} else {
		logger.Info().Msg("bot notifications disabled (need telegram.notifications, bot_token and web_app_url)")
	}
	if cfg.Telegram.ChannelID != "" && bot != nil {
		username := cfg.Telegram.BotUsername
		if username == "" {
			if me, err := bot.GetMe(ctx); err == nil {
				username = me.Username
			} else {
				logger.Warn().Err(err).Msg("channel: getMe failed, set TELEGRAM_BOT_USERNAME")
			}
		}
		if username != "" {
			channelSvc = channel.NewService(listingRepo, bot, cfg.Telegram.ChannelID, username, logger)
			listingHooks = append(listingHooks, channelSvc)
			logger.Info().Str("channel", cfg.Telegram.ChannelID).Msg("channel posts enabled")
		}
	}

	tokenManager := security.NewTokenManager(
		cfg.Auth.Issuer,
		cfg.Auth.SigningKey,
		time.Duration(cfg.Auth.AccessTokenTTLMinutes)*time.Minute,
		time.Duration(cfg.Auth.RefreshTokenTTLHours)*time.Hour,
	)

	if len(cfg.Telegram.AdminIDs) == 0 {
		logger.Info().Msg("admin panel: ADMIN_TELEGRAM_IDS is empty — nobody can open /admin (bot /myid shows your id)")
	}
	adminSvc := admin.NewService(repopostgres.NewAdminRepository(queries), profileRepo, botMessenger,
		cfg.Telegram.WebAppURL, cfg.Telegram.IsAdmin, logger).WithNotifier(bell)
	var tripMessenger trip.Messenger
	if bot != nil {
		tripMessenger = tripBot{bot}
	}
	tripSvc := trip.NewService(repopostgres.NewTripRepository(queries), listingRepo, profileRepo, tripMessenger, cfg.Telegram.WebAppURL, logger).WithNotifier(bell)

	// Yo'nalishga obuna: yangi e'lon chiqsa bot xabar beradi (bot bo'lmasa faqat ro'yxat saqlanadi)
	var subMessenger subscription.Messenger
	if cfg.Telegram.NotificationsEnabled() {
		subMessenger = bot
	}
	subSvc := subscription.NewService(repopostgres.NewSubscriptionRepository(queries), subMessenger, cfg.Telegram.WebAppURL, logger).WithNotifier(bell)
	listingHooks = append(listingHooks, subSvc)

	// "Hozir bo'shman": yo'nalishsiz bo'sh haydovchi — yangi buyurtma chiqsa shu hududdagilarga bot yozadi
	var availMessenger availability.Messenger
	if cfg.Telegram.NotificationsEnabled() {
		availMessenger = bot
	}
	availSvc := availability.NewService(repopostgres.NewAvailabilityRepository(queries), availMessenger, cfg.Telegram.WebAppURL, logger).WithNotifier(bell).
		WithRatings(repopostgres.NewTripRepository(queries), profileRepo)
	listingHooks = append(listingHooks, availSvc)

	// Haydovchini tasdiqlash: hujjatlar bot orqali, qaror admin panelda
	var verifyMessenger verification.Messenger
	var verifyFiles verification.FileFetcher
	if bot != nil {
		verifyMessenger, verifyFiles = verifyBot{bot}, bot
	}
	botUsername := cfg.Telegram.BotUsername
	if botUsername == "" && bot != nil {
		if me, err := bot.GetMe(ctx); err == nil {
			botUsername = me.Username
		}
	}
	verifySvc := verification.NewService(repopostgres.NewVerificationRepository(queries), profileRepo, repopostgres.NewAdminRepository(queries),
		verifyMessenger, verifyFiles, cfg.Telegram.AdminIDs, botUsername, cfg.Telegram.WebAppURL, logger).WithNotifier(bell)
	// Hujjat rasmlari bazada shifrlangan holda yotadi; kalit faqat serverdagi .env da
	if cfg.Telegram.DocsEncryptionKey != "" {
		fc, err := security.NewFileCipher(cfg.Telegram.DocsEncryptionKey)
		if err != nil {
			dbPool.Close()
			return nil, fmt.Errorf("app: DOCS_ENCRYPTION_KEY: %w", err)
		}
		verifySvc.WithCipher(fc)
	} else if cfg.App.Environment != "local" {
		dbPool.Close()
		return nil, fmt.Errorf("app: DOCS_ENCRYPTION_KEY is required outside local (openssl rand -hex 32)")
	} else {
		logger.Warn().Msg("DOCS_ENCRYPTION_KEY is empty: driver documents are stored unencrypted (local only)")
	}

	listingSvc := listing.NewService(listingRepo, listingHooks...)

	// Rasmlar: MEDIA_STORAGE=minio bo'lsa MinIO'da, aks holda diskda (MEDIA_DIR, Docker volume)
	var mediaStore repo.MediaStore
	if cfg.Media.Storage == "minio" {
		client, err := objectstorage.NewClient(cfg.Integrations.MinIO)
		if err != nil {
			dbPool.Close()
			return nil, fmt.Errorf("app: minio: %w", err)
		}
		if err := objectstorage.EnsureBucket(ctx, client, cfg.Integrations.MinIO.Bucket); err != nil {
			dbPool.Close()
			return nil, fmt.Errorf("app: minio bucket: %w", err)
		}
		mediaStore = media.NewMinIOStore(client, cfg.Integrations.MinIO.Bucket)
	} else {
		disk, err := media.NewDiskStore(cfg.Media.Dir)
		if err != nil {
			dbPool.Close()
			return nil, err
		}
		mediaStore = disk
	}
	photoSvc := photo.NewService(repopostgres.NewPhotoRepository(queries), mediaStore, logger)
	listingSvc.RecordMisses(repopostgres.NewSearchMissRepository(queries))
	if channelSvc != nil {
		listingSvc.OnClosed(channelSvc)
		adminSvc.OnListingClosed(channelSvc.ListingClosed)
		tripSvc.OnClosed(channelSvc.ListingClosed)
	}
	// Safardan keyin "Bo'ldimi?" so'rash va eski e'lonlarni yopish
	tripCtx, stopTrips := context.WithCancel(context.Background())
	tripSvc.OnTick(bell.Cleanup)
	tripSvc.OnTick(verifySvc.Cleanup)
	tripSvc.OnTick(availSvc.Cleanup)
	// Har kuni 08:00 dan keyin adminlarga kechagi kun hisoboti
	adminSvc.WithDailyReport(repopostgres.NewSettingsRepository(queries), cfg.Telegram.AdminIDs)
	tripSvc.OnTick(adminSvc.DailyTick)
	tripSvc.Start(tripCtx)

	// Doimiy reys: kechqurun "Ertaga yurasizmi?", "Ha" bo'lsa e'lon shu yerda joylanadi (hooklar ishlaydi)
	var recurringMessenger recurring.Messenger
	if bot != nil {
		recurringMessenger = recurringBot{bot}
	}
	recurringSvc := recurring.NewService(repopostgres.NewRecurringTripRepository(queries), profileRepo, listingSvc,
		recurringMessenger, cfg.Telegram.WebAppURL, logger).WithNotifier(bell)
	recurringSvc.Start(tripCtx)

	server := httptransport.NewServer(httptransport.Dependencies{
		Config:          cfg,
		Logger:          logger,
		MetricsRegistry: registry,
		Metrics:         metrics,
		TracerProvider:  tracerProvider,
		Health:          health.NewService(),
		Greeting:        greeting.NewService(),
		Auth:            authusecase.NewService(userRepo, sessionRepo, tokenManager),
		TokenManager:    tokenManager,
		InitData:        initData,
		Profiles:        profile.NewService(profileRepo, listingRepo).WithOnRole(tutorials.AfterRole),
		Listings:        listingSvc,
		Support:         support.NewService(repopostgres.NewSettingsRepository(queries)),
		Admin:           adminSvc,
		Feedback:        feedback.NewService(repopostgres.NewFeedbackRepository(queries), listingRepo),
		Trips:           tripSvc,
		Reports:         report.NewService(repopostgres.NewReportRepository(queries), listingRepo, profileRepo),
		Verifications:   verifySvc,
		Subscriptions:   subSvc,
		Referrals:       referral.NewService(repopostgres.NewReferralRepository(queries), botUsername, cfg.Telegram.WebAppURL, logger).WithNotifier(bell),
		Recurring:       recurringSvc,
		Photos:          photoSvc,
		Availability:    availSvc,
		Notifications:   bell,
		Inbox:           inboxSvc,
		Tutorials:       tutorials,
	})

	return &Application{
		server:         server,
		matching:       matcher,
		channel:        channelSvc,
		trips:          tripSvc,
		recurring:      recurringSvc,
		avail:          availSvc,
		subs:           subSvc,
		verify:         verifySvc,
		stopTrips:      stopTrips,
		admin:          adminSvc,
		tracerShutdown: tracerShutdown,
		dbPool:         dbPool,
	}, nil
}

func (a *Application) Run(ctx context.Context) error {
	defer a.dbPool.Close()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = a.tracerShutdown(shutdownCtx)
	}()

	err := a.server.Run(ctx)
	if a.subs != nil {
		a.subs.Wait()
	}
	a.avail.Wait()
	if a.verify != nil {
		a.verify.Wait()
	}
	if a.matching != nil {
		a.matching.Wait() // let in-flight notifications finish
	}
	if a.stopTrips != nil {
		a.stopTrips()
		a.trips.Wait()
		a.recurring.Wait()
	}
	if a.channel != nil {
		a.channel.Wait()
	}
	a.admin.Wait() // finish a running broadcast
	return err
}

// newInitDataValidator requires a bot token unless local dev auth is on.
func newInitDataValidator(cfg config.Config) (*security.InitDataValidator, error) {
	if cfg.Telegram.BotToken == "" {
		if cfg.Telegram.DevAuthEnabled(cfg.App.Environment) {
			return nil, nil
		}
		return nil, fmt.Errorf("app: TELEGRAM_BOT_TOKEN is required (or enable telegram.dev_auth in local)")
	}
	maxAge := time.Duration(cfg.Telegram.InitDataMaxAgeHours) * time.Hour
	return security.NewInitDataValidator(cfg.Telegram.BotToken, maxAge), nil
}

// textSender adapts the Telegram client to plain-text senders (inbox replies).
type textSender struct{ *telegram.Client }

func (t textSender) SendText(ctx context.Context, chatID int64, text string) error {
	return t.Client.SendMessage(ctx, telegram.SendMessage{ChatID: chatID, Text: text})
}

func (t textSender) SendHTML(ctx context.Context, chatID int64, text string) error {
	return t.Client.SendMessage(ctx, telegram.SendMessage{ChatID: chatID, Text: text, ParseMode: "HTML"})
}

// adminBot adapts the Telegram client to the admin usecase's Messenger (media broadcasts).
type adminBot struct{ *telegram.Client }

func (b adminBot) SendMedia(ctx context.Context, chatID int64, m admin.Media, caption, buttonText, buttonURL string) (string, error) {
	return b.Client.SendMedia(ctx, chatID, string(m.Kind), m.FileID, m.Filename, m.Data, caption, buttonText, buttonURL)
}

// verifyBot adapts the Telegram client to the verification usecase.
type verifyBot struct{ *telegram.Client }

func (b verifyBot) SendButtons(ctx context.Context, chatID int64, text string, rows [][]verification.Button) error {
	markup := &telegram.InlineKeyboardMarkup{InlineKeyboard: [][]telegram.InlineKeyboardButton{}}
	for _, row := range rows {
		line := make([]telegram.InlineKeyboardButton, 0, len(row))
		for _, btn := range row {
			tb := telegram.InlineKeyboardButton{Text: btn.Text, CallbackData: btn.Data}
			if btn.URL != "" {
				tb.WebApp = &telegram.WebAppInfo{URL: btn.URL}
			}
			line = append(line, tb)
		}
		markup.InlineKeyboard = append(markup.InlineKeyboard, line)
	}
	return b.Client.SendKeyboard(ctx, chatID, text, markup)
}

// recurringBot adapts the Telegram client to the recurring usecase.
type recurringBot struct{ *telegram.Client }

func (b recurringBot) SendButtons(ctx context.Context, chatID int64, text string, rows [][]recurring.Button) error {
	markup := &telegram.InlineKeyboardMarkup{}
	for _, row := range rows {
		line := make([]telegram.InlineKeyboardButton, 0, len(row))
		for _, btn := range row {
			tb := telegram.InlineKeyboardButton{Text: btn.Text, CallbackData: btn.Data}
			if btn.URL != "" {
				tb.WebApp = &telegram.WebAppInfo{URL: btn.URL}
			}
			line = append(line, tb)
		}
		markup.InlineKeyboard = append(markup.InlineKeyboard, line)
	}
	return b.Client.SendKeyboard(ctx, chatID, text, markup)
}

// tripBot adapts the Telegram client to the trip usecase (inline callback keyboards).
type tripBot struct{ *telegram.Client }

func (b tripBot) SendButtons(ctx context.Context, chatID int64, text string, rows [][]trip.Button) error {
	markup := &telegram.InlineKeyboardMarkup{}
	for _, row := range rows {
		line := make([]telegram.InlineKeyboardButton, 0, len(row))
		for _, btn := range row {
			tb := telegram.InlineKeyboardButton{Text: btn.Text, CallbackData: btn.Data}
			if btn.URL != "" {
				tb.WebApp = &telegram.WebAppInfo{URL: btn.URL}
			}
			line = append(line, tb)
		}
		markup.InlineKeyboard = append(markup.InlineKeyboard, line)
	}
	return b.Client.SendKeyboard(ctx, chatID, text, markup)
}
