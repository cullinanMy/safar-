// Command bot runs the Safar Telegram bot with long polling.
// It greets users, opens the Mini App, and handles the after-trip buttons
// ("did the trip happen?", ratings) — for that it talks to the same database as the API.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/rs/zerolog"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/config"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/observability"
	platformpostgres "github.com/your-org/ai-native-backend-go-echo-template/internal/platform/postgres"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/platform/telegram"
	repopostgres "github.com/your-org/ai-native-backend-go-echo-template/internal/repo/postgres"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/sqlc"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/bot"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/channel"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/notification"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/recurring"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/relay"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/trip"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/verification"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load(config.DefaultConfigPath())
	if err != nil {
		panic(err)
	}
	if err := run(ctx, cfg); err != nil && !errors.Is(err, context.Canceled) {
		panic(err)
	}
}

func run(ctx context.Context, cfg config.Config) error {
	logger := observability.NewLogger(cfg.Observability.LogLevel)
	if cfg.Telegram.BotToken == "" || cfg.Telegram.WebAppURL == "" {
		return fmt.Errorf("bot: TELEGRAM_BOT_TOKEN and TELEGRAM_WEB_APP_URL are required")
	}

	client := telegram.NewClient(cfg.Telegram.BotToken, cfg.Telegram.APIBaseURL)
	replies := bot.NewService(cfg.Telegram.WebAppURL)

	// Tugmalar (Bo'ldimi? / baho) uchun baza kerak; bo'lmasa bot faqat /start ga javob beradi.
	var trips *trip.Service
	var verify *verification.Service
	var regular *recurring.Service
	var relaySvc *relay.Service
	if cfg.Database.DSN != "" {
		pool, err := platformpostgres.NewPool(ctx, cfg.Database)
		if err != nil {
			return fmt.Errorf("bot: database: %w", err)
		}
		defer pool.Close()
		queries := sqlc.New(pool)
		listings := repopostgres.NewListingRepository(queries)
		profiles := repopostgres.NewProfileRepository(queries)
		bell := notification.NewService(repopostgres.NewNotificationRepository(queries), logger)
		// Doimiy reys: bot faqat javobni yozadi, e'lonni API joylaydi
		regular = recurring.NewService(repopostgres.NewRecurringTripRepository(queries), profiles, nil, nil, cfg.Telegram.WebAppURL, logger)
		trips = trip.NewService(repopostgres.NewTripRepository(queries), listings, profiles, nil, cfg.Telegram.WebAppURL, logger).WithNotifier(bell)
		// Botga yozilgan oddiy matn → adminlarga; admin reply → foydalanuvchiga
		relaySvc = relay.NewService(profiles, textSender{client}, cfg.Telegram.AdminIDs, logger).WithStore(repopostgres.NewInboxRepository(queries))
		// Haydovchi hujjatlari: /start verify → rasmlar → adminga xabar
		verify = verification.NewService(repopostgres.NewVerificationRepository(queries), profiles, repopostgres.NewAdminRepository(queries),
			verifyBot{client}, client, cfg.Telegram.AdminIDs, cfg.Telegram.BotUsername, cfg.Telegram.WebAppURL, logger).WithNotifier(bell)
		defer verify.Wait()
		if cfg.Telegram.ChannelID != "" {
			username := cfg.Telegram.BotUsername
			if username == "" {
				if me, err := client.GetMe(ctx); err == nil {
					username = me.Username
				}
			}
			ch := channel.NewService(listings, client, cfg.Telegram.ChannelID, username, logger)
			trips.OnClosed(ch.ListingClosed)
			defer ch.Wait()
		}
	}

	if err := client.SetMenuButton(ctx, replies.MenuButtonText(), replies.WebAppURL()); err != nil {
		logger.Warn().Err(err).Msg("set menu button")
	}
	logger.Info().Bool("callbacks", trips != nil).Msg("bot started (long polling)")

	var offset int64
	for {
		updates, err := client.GetUpdates(ctx, offset, 50)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			logger.Warn().Err(err).Msg("get updates")
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(3 * time.Second):
			}
			continue
		}

		for _, update := range updates {
			offset = update.UpdateID + 1
			if cq := update.CallbackQuery; cq != nil && cq.From != nil {
				if strings.HasPrefix(cq.Data, "vf:") {
					handleVerifyCallback(ctx, client, verify, cq, logger)
				} else if strings.HasPrefix(cq.Data, recurring.CallbackPrefix) {
					handleRecurringCallback(ctx, client, regular, cq, logger)
				} else {
					handleCallback(ctx, client, trips, cq, logger)
				}
				continue
			}
			msg := update.Message
			if msg == nil || msg.From == nil {
				continue
			}
			// Faqat shaxsiy chat. Bot guruhda (masalan, kanal izohlari guruhida) bo'lsa, u yerdagi xabarlar
			// "botga xabar" bo'lib admin panelga tushib qolardi — javob esa yetib bormasdi (odam botni boshlamagan).
			if msg.Chat.Type != "" && msg.Chat.Type != "private" {
				continue
			}
			if verify != nil {
				// /start verify — hujjat yuborishni boshlash
				if fields := strings.Fields(msg.Text); len(fields) == 2 && strings.HasPrefix(fields[0], "/start") && fields[1] == verification.StartPayload {
					reply, _ := verify.Start(ctx, msg.From.ID, msg.From.LanguageCode)
					sendVerifyReply(ctx, client, msg.Chat.ID, reply, logger)
					continue
				}
				// Rasm keldi — ochiq so'rov bo'lsa unga qo'shiladi
				if fileID := msg.ImageFileID(); fileID != "" {
					reply, handled, err := verify.AddPhoto(ctx, msg.From.ID, fileID, msg.From.LanguageCode)
					if err != nil && handled {
						logger.Warn().Err(err).Msg("verification: add photo")
					}
					if handled {
						sendVerifyReply(ctx, client, msg.Chat.ID, reply, logger)
						continue
					}
				}
			}
			if relaySvc != nil && msg.Text != "" && !strings.HasPrefix(msg.Text, "/") {
				var replyTo string
				if msg.ReplyToMessage != nil {
					replyTo = msg.ReplyToMessage.Text
				}
				if answer, handled := relaySvc.Incoming(ctx, msg.From.ID, msg.From.FirstName, msg.From.Username, msg.From.LanguageCode, msg.Text, replyTo); handled {
					if answer != "" {
						if err := client.SendMessage(ctx, telegram.SendMessage{ChatID: msg.Chat.ID, Text: answer}); err != nil {
							logger.Warn().Err(err).Msg("relay: reply")
						}
					}
					continue
				}
			}
			reply, ok := replies.Handle(msg.Text, msg.From.LanguageCode, msg.From.ID)
			if !ok {
				continue
			}
			out := telegram.SendMessage{ChatID: msg.Chat.ID, Text: reply.Text}
			if reply.ButtonText != "" {
				out.ReplyMarkup = &telegram.InlineKeyboardMarkup{InlineKeyboard: [][]telegram.InlineKeyboardButton{{
					{Text: reply.ButtonText, WebApp: &telegram.WebAppInfo{URL: reply.WebAppURL}},
				}}}
			}
			if err := client.SendMessage(ctx, out); err != nil {
				logger.Warn().Err(err).Int64("chat_id", msg.Chat.ID).Msg("send message")
			}
		}
	}
}

func sendVerifyReply(ctx context.Context, client *telegram.Client, chatID int64, reply verification.Reply, logger zerolog.Logger) {
	if reply.Text == "" {
		return
	}
	if err := (verifyBot{client}).SendButtons(ctx, chatID, reply.Text, reply.Rows); err != nil {
		logger.Warn().Err(err).Int64("chat_id", chatID).Msg("verification: send")
	}
}

func handleVerifyCallback(ctx context.Context, client *telegram.Client, verify *verification.Service, cq *telegram.CallbackQuery, logger zerolog.Logger) {
	if verify == nil || cq.Message == nil {
		_ = client.AnswerCallback(ctx, cq.ID, "")
		return
	}
	reply, err := verify.HandleCallback(ctx, cq.From.ID, cq.Data, cq.From.LanguageCode)
	if err != nil {
		logger.Debug().Err(err).Str("data", cq.Data).Msg("verification: callback")
	}
	_ = client.AnswerCallback(ctx, cq.ID, reply.Toast)
	if reply.Text == "" {
		return
	}
	if err := client.EditMessage(ctx, cq.Message.Chat.ID, cq.Message.MessageID, reply.Text, verifyMarkup(reply.Rows)); err != nil {
		logger.Warn().Err(err).Msg("verification: edit message")
	}
}

func handleRecurringCallback(ctx context.Context, client *telegram.Client, regular *recurring.Service, cq *telegram.CallbackQuery, logger zerolog.Logger) {
	if regular == nil || cq.Message == nil {
		_ = client.AnswerCallback(ctx, cq.ID, "")
		return
	}
	reply, err := regular.HandleCallback(ctx, cq.From.ID, cq.Data)
	if err != nil {
		logger.Warn().Err(err).Str("data", cq.Data).Msg("recurring: callback")
		_ = client.AnswerCallback(ctx, cq.ID, "⚠️")
		return
	}
	_ = client.AnswerCallback(ctx, cq.ID, reply.Toast)
	if reply.Text == "" {
		return
	}
	markup := &telegram.InlineKeyboardMarkup{InlineKeyboard: [][]telegram.InlineKeyboardButton{}}
	for _, row := range reply.Rows {
		line := make([]telegram.InlineKeyboardButton, 0, len(row))
		for _, b := range row {
			btn := telegram.InlineKeyboardButton{Text: b.Text, CallbackData: b.Data}
			if b.URL != "" {
				btn.WebApp = &telegram.WebAppInfo{URL: b.URL}
			}
			line = append(line, btn)
		}
		markup.InlineKeyboard = append(markup.InlineKeyboard, line)
	}
	if err := client.EditMessage(ctx, cq.Message.Chat.ID, cq.Message.MessageID, reply.Text, markup); err != nil {
		logger.Warn().Err(err).Msg("recurring: edit message")
	}
}

// textSender adapts the Telegram client to the relay usecase.
type textSender struct{ *telegram.Client }

func (t textSender) SendText(ctx context.Context, chatID int64, text string) error {
	return t.Client.SendMessage(ctx, telegram.SendMessage{ChatID: chatID, Text: text})
}

// verifyBot adapts the Telegram client to the verification usecase.
type verifyBot struct{ *telegram.Client }

func (b verifyBot) SendButtons(ctx context.Context, chatID int64, text string, rows [][]verification.Button) error {
	return b.Client.SendKeyboard(ctx, chatID, text, verifyMarkup(rows))
}

func verifyMarkup(rows [][]verification.Button) *telegram.InlineKeyboardMarkup {
	out := &telegram.InlineKeyboardMarkup{InlineKeyboard: [][]telegram.InlineKeyboardButton{}}
	for _, row := range rows {
		line := make([]telegram.InlineKeyboardButton, 0, len(row))
		for _, b := range row {
			btn := telegram.InlineKeyboardButton{Text: b.Text, CallbackData: b.Data}
			if b.URL != "" {
				btn.WebApp = &telegram.WebAppInfo{URL: b.URL}
			}
			line = append(line, btn)
		}
		out.InlineKeyboard = append(out.InlineKeyboard, line)
	}
	return out
}

func handleCallback(ctx context.Context, client *telegram.Client, trips *trip.Service, cq *telegram.CallbackQuery, logger zerolog.Logger) {
	if trips == nil || cq.Message == nil {
		_ = client.AnswerCallback(ctx, cq.ID, "")
		return
	}
	reply, err := trips.HandleCallback(ctx, cq.From.ID, cq.Data)
	if err != nil {
		logger.Warn().Err(err).Str("data", cq.Data).Msg("callback")
		_ = client.AnswerCallback(ctx, cq.ID, "⚠️")
		return
	}
	_ = client.AnswerCallback(ctx, cq.ID, reply.Toast)
	if err := client.EditMessage(ctx, cq.Message.Chat.ID, cq.Message.MessageID, reply.Text, keyboard(reply.Rows)); err != nil {
		logger.Warn().Err(err).Msg("edit message")
	}
}

// keyboard converts trip buttons to Telegram's (callback or Mini App).
func keyboard(rows [][]trip.Button) *telegram.InlineKeyboardMarkup {
	if len(rows) == 0 {
		return &telegram.InlineKeyboardMarkup{InlineKeyboard: [][]telegram.InlineKeyboardButton{}}
	}
	out := make([][]telegram.InlineKeyboardButton, 0, len(rows))
	for _, row := range rows {
		line := make([]telegram.InlineKeyboardButton, 0, len(row))
		for _, b := range row {
			btn := telegram.InlineKeyboardButton{Text: b.Text, CallbackData: b.Data}
			if b.URL != "" {
				btn.WebApp = &telegram.WebAppInfo{URL: b.URL}
			}
			line = append(line, btn)
		}
		out = append(out, line)
	}
	return &telegram.InlineKeyboardMarkup{InlineKeyboard: out}
}
