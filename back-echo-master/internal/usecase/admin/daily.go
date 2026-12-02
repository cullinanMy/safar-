package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/matching"
)

// Har kuni ertalab adminlarga bot orqali kechagi kun hisoboti.
const (
	dailyReportHour = 8 // Toshkent vaqti bilan shu soatdan keyingi birinchi tekshiruvda yuboriladi
	dailyReportKey  = "daily_report_last"
	dailyTopMisses  = 3
	// NoShowAlertMin: "Kelmadi" shu sondan ko'p bo'lsa admin ko'radi
	NoShowAlertMin = 2
)

var tashkent = time.FixedZone("Asia/Tashkent", 5*60*60)

// WithDailyReport turns on the morning report: sent once a day to adminIDs.
// The last sent date is kept in settings so a restart does not send it twice.
func (s *Service) WithDailyReport(settings repo.SettingsRepository, adminIDs []int64) *Service {
	s.settings = settings
	s.reportTo = append([]int64(nil), adminIDs...)
	return s
}

// DailyTick is called by the housekeeping ticker (every few minutes).
func (s *Service) DailyTick(ctx context.Context) {
	if s.settings == nil || s.messenger == nil || len(s.reportTo) == 0 {
		return
	}
	now := s.now().In(tashkent)
	if now.Hour() < dailyReportHour {
		return
	}
	today := now.Format(time.DateOnly)
	last, err := s.settings.Get(ctx, dailyReportKey)
	if err != nil && !errors.Is(err, repo.ErrNotFound) {
		s.logger.Warn().Err(err).Msg("admin: daily report state")
		return
	}
	var lastDay string
	_ = json.Unmarshal(last, &lastDay) // sozlamalar jadvali JSON saqlaydi: "2026-11-13"
	if lastDay == today {
		return
	}
	mark, _ := json.Marshal(today)
	// avval belgilaymiz: yuborish yarmida xato bo'lsa ham ikki marta ketmasin
	if err := s.settings.Set(ctx, dailyReportKey, mark); err != nil {
		s.logger.Warn().Err(err).Msg("admin: daily report mark")
		return
	}
	text, err := s.DailyReport(ctx, now)
	if err != nil {
		s.logger.Warn().Err(err).Msg("admin: daily report")
		return
	}
	sent := 0
	for _, id := range s.reportTo {
		if err := s.messenger.SendWebAppMessage(ctx, id, text, "📊 Admin panel", s.webAppURL+"/admin"); err != nil {
			s.logger.Warn().Err(err).Int64("admin", id).Msg("admin: daily report send")
			continue
		}
		sent++
	}
	s.logger.Info().Int("sent", sent).Str("day", today).Msg("admin: daily report")
}

// DailyReport builds the text for the day before `now` (Tashkent calendar day).
func (s *Service) DailyReport(ctx context.Context, now time.Time) (string, error) {
	to := entity.StartOfDay(now)
	from := to.AddDate(0, 0, -1)
	st, err := s.admin.Daily(ctx, from, to, now.Add(-visibleAfterTrip))
	if err != nil {
		return "", err
	}
	if n, err := s.admin.SharesInRange(ctx, from, to); err == nil {
		st.Shares = n
	}
	if marks, drivers, err := s.admin.FreeDriversInRange(ctx, from, to); err == nil {
		st.FreeMarks, st.FreeDrivers = marks, drivers
	}
	if fd, err := s.admin.FreeDrivers(ctx, now, now); err == nil {
		st.FreeNow = fd.FreeNow
	}
	if alerts, err := s.admin.NoShows(ctx, now.AddDate(0, 0, -30), NoShowAlertMin); err == nil {
		st.NoShows = alerts
	}
	misses, err := s.admin.SearchMisses(ctx, from)
	if err == nil {
		if len(misses) > dailyTopMisses {
			misses = misses[:dailyTopMisses]
		}
		st.TopMisses = misses
	}
	return FormatDailyReport(st), nil
}

// FormatDailyReport: Uzbek, 2026 Latin alphabet.
func FormatDailyReport(st entity.DailyStats) string {
	var b strings.Builder
	fmt.Fprintf(&b, "📊 Safar — kecha (%s)\n\n", st.From.In(tashkent).Format("02.01.2006"))
	fmt.Fprintf(&b, "👥 Yangi foydalanuvçilar: %d", st.UsersNew)
	if st.UsersNew > 0 {
		fmt.Fprintf(&b, " (🚕 %d · 🙋 %d)", st.DriversNew, st.PassengersNew)
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "📝 Yangi eʼlonlar: %d (🚕 %d safar · 🙋 %d buyurtma)\n", st.OffersNew+st.RequestsNew, st.OffersNew, st.RequestsNew)
	fmt.Fprintf(&b, "📞 Qönğiroq bosildi: %d\n", st.Contacts)
	fmt.Fprintf(&b, "✅ Safar orqali topildi: %d\n", st.FoundViaSafar)
	fmt.Fprintf(&b, "⭐ Baholar: %d\n", st.Ratings)
	fmt.Fprintf(&b, "↗️ Eʼlon ulaşildi: %d\n", st.Shares)
	fmt.Fprintf(&b, "🚖 «Hozir böşman»: %d marta (%d haydovçi)\n", st.FreeMarks, st.FreeDrivers)
	fmt.Fprintf(&b, "🔍 Natijasiz qidiruv: %d\n", st.Misses)
	if len(st.TopMisses) > 0 {
		b.WriteString("   Talab bor, eʼlon yöq:\n")
		for _, m := range st.TopMisses {
			who := "haydovçi"
			if m.Kind == entity.ListingRequest {
				who = "yölovçi"
			}
			fmt.Fprintf(&b, "   • %s → %s — %d kişi %s qidirdi\n", matching.RegionName(m.FromRegion, "uz"), matching.RegionName(m.ToRegion, "uz"), m.People, who)
		}
	}
	b.WriteString("\nHozir:\n")
	fmt.Fprintf(&b, "👥 Jami: %d (🚕 %d · 🙋 %d)\n", st.UsersTotal, st.Drivers, st.Passengers)
	fmt.Fprintf(&b, "📋 Faol eʼlonlar: 🚕 %d · 🙋 %d\n", st.OffersActive, st.RequestsActive)
	fmt.Fprintf(&b, "🚖 Hozir böş haydovçilar: %d\n", st.FreeNow)
	if len(st.NoShows) > 0 {
		b.WriteString("\n🚫 «Kelmadi» deb bir necha marta belgilanganlar (30 kun):\n")
		for _, x := range st.NoShows {
			name := strings.TrimSpace(x.FirstName + " " + x.LastName)
			if x.Username != "" {
				name += " @" + x.Username
			}
			fmt.Fprintf(&b, "   • %s — %d marta\n", name, x.Total)
		}
	}
	if st.VerificationsPending > 0 || st.ReportsOpen > 0 {
		b.WriteString("\n⚠️ Sizni kutmoqda:\n")
		if st.VerificationsPending > 0 {
			fmt.Fprintf(&b, "   • Hujjat tekşiruvi: %d\n", st.VerificationsPending)
		}
		if st.ReportsOpen > 0 {
			fmt.Fprintf(&b, "   • Şikoyatlar: %d\n", st.ReportsOpen)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}
