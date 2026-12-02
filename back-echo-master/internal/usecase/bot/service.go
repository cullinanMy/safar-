// Package bot decides how the Telegram bot answers. It has no network code.
//
// Uzbek texts use the 2026 Latin alphabet (ö, ğ, ş, ç; tutuq belgisi ʼ).
package bot

import (
	"fmt"
	"strings"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/referral"
)

type Reply struct {
	Text       string
	ButtonText string // empty = no Mini App button
	WebAppURL  string
}

type Service struct {
	webAppURL string
}

func NewService(webAppURL string) *Service {
	return &Service{webAppURL: strings.TrimRight(webAppURL, "/")}
}

func (s *Service) MenuButtonText() string { return "Safar" }

func (s *Service) WebAppURL() string { return s.webAppURL }

// Handle returns the reply for an incoming text message, or ok=false to stay silent.
func (s *Service) Handle(text, languageCode string, userID int64) (Reply, bool) {
	command := strings.Fields(strings.TrimSpace(text))
	if len(command) == 0 {
		return Reply{}, false
	}
	// "/start@SafarBot payload" -> "/start"
	name, _, _ := strings.Cut(command[0], "@")

	ru := strings.HasPrefix(languageCode, "ru")
	switch name {
	case "/start", "/app":
		// Kanal tugmasi yoki ulashilgan havola: t.me/<bot>?start=l_<id> — shu e'lonni ochamiz
		if len(command) > 1 {
			// Do'st taklifi: t.me/<bot>?start=r_<code> — ilova ?ref=<code> bilan ochiladi, u yerda hisoblanadi
			if code, ok := strings.CutPrefix(command[1], referral.StartPrefix); ok && referral.ValidCode(code) {
				return Reply{Text: welcome(ru), ButtonText: openButton(ru), WebAppURL: s.webAppURL + "/?ref=" + code}, true
			}
			if id, ok := strings.CutPrefix(command[1], "l_"); ok && len(id) == 36 {
				return Reply{Text: pick(ru, "Объявление в Safar 👇", "Safardagi eʼlon 👇"),
					ButtonText: pick(ru, "Открыть объявление", "Eʼlonni oçiş"), WebAppURL: s.webAppURL + "/listings/" + id}, true
			}
		}
		return Reply{Text: welcome(ru), ButtonText: openButton(ru), WebAppURL: s.webAppURL}, true
	case "/myid", "/id":
		// Admin panel uchun: .env dagi ADMIN_TELEGRAM_IDS ga shu raqam yoziladi
		return Reply{Text: fmt.Sprintf(pick(ru, "Ваш Telegram ID: %d", "Sizning Telegram ID: %d"), userID)}, true
	case "/help":
		return Reply{Text: help(ru), ButtonText: openButton(ru), WebAppURL: s.webAppURL}, true
	default:
		return Reply{Text: fallback(ru), ButtonText: openButton(ru), WebAppURL: s.webAppURL}, true
	}
}

func pick(ru bool, ruText, uzText string) string {
	if ru {
		return ruText
	}
	return uzText
}

func welcome(ru bool) string {
	if ru {
		return "Safar — междугородние поездки по Узбекистану.\n\n🚕 Водители публикуют поездки со свободными местами.\n🙋 Пассажиры оставляют заявки.\n📞 Найдите подходящее объявление и позвоните напрямую."
	}
	return "Safar — Özbekiston böylab şaharlararo safarlar.\n\n🚕 Haydovçilar böş joyli safarlarni eʼlon qiladi.\n🙋 Yölovçilar buyurtma qoldiradi.\n📞 Mos eʼlonni toping va töğridan-töğri qönğiroq qiling."
}

func help(ru bool) string {
	if ru {
		return "Откройте приложение кнопкой ниже: выберите маршрут и дату, затем позвоните водителю или пассажиру."
	}
	return "Pastdagi tugma orqali ilovani oçing: yönaliş va sanani tanlang, keyin haydovçi yoki yölovçiga qönğiroq qiling."
}

func fallback(ru bool) string {
	if ru {
		return "Все объявления — в приложении 👇"
	}
	return "Barça eʼlonlar ilovada 👇"
}

func openButton(ru bool) string {
	if ru {
		return "🚕 Открыть Safar"
	}
	return "🚕 Safarni oçiş"
}
