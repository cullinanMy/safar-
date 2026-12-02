package admin

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestDailyReportOncePerDayAfterEight(t *testing.T) {
	svc, store, bot, _ := setup(t)
	ctx := context.Background()
	svc.WithDailyReport(store.Settings(), []int64{1, 2})

	at := func(s string) { // Toshkent vaqti
		tm, err := time.ParseInLocation("2006-01-02 15:04", s, tashkent)
		if err != nil {
			t.Fatal(err)
		}
		svc.now = func() time.Time { return tm }
	}

	at("2030-05-10 07:55")
	svc.DailyTick(ctx)
	if len(bot.texts) != 0 {
		t.Fatalf("before 08:00 nothing must be sent, got %d", len(bot.texts))
	}

	at("2030-05-10 08:05")
	svc.DailyTick(ctx)
	if len(bot.texts) != 2 {
		t.Fatalf("report must go to both admins, got %d", len(bot.texts))
	}
	if !strings.Contains(bot.texts[0], "09.05.2030") || !strings.Contains(bot.texts[0], "Yangi eʼlonlar") {
		t.Fatalf("unexpected text:\n%s", bot.texts[0])
	}

	at("2030-05-10 15:00")
	svc.DailyTick(ctx)
	if len(bot.texts) != 2 {
		t.Fatalf("second report on the same day: got %d messages", len(bot.texts))
	}

	at("2030-05-11 08:01")
	svc.DailyTick(ctx)
	if len(bot.texts) != 4 {
		t.Fatalf("next day report missing: got %d messages", len(bot.texts))
	}
}

func TestDailyReportOffWithoutAdmins(t *testing.T) {
	svc, store, bot, _ := setup(t)
	svc.WithDailyReport(store.Settings(), nil)
	svc.now = func() time.Time { return time.Date(2030, 5, 10, 12, 0, 0, 0, tashkent) }
	svc.DailyTick(context.Background())
	if len(bot.texts) != 0 {
		t.Fatalf("no admins = no report, got %d", len(bot.texts))
	}
}
