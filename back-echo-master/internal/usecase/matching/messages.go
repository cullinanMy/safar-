package matching

import (
	"fmt"
	"strings"
	"time"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
)

// Bot texts. Uzbek uses the 2026 Latin alphabet (ö, ğ, ş, ç; tutuq belgisi ʼ).

var tashkent = time.FixedZone("Asia/Tashkent", 5*60*60)

type lang int

const (
	uz lang = iota
	ru
)

func langOf(code string) lang {
	if strings.HasPrefix(code, "ru") {
		return ru
	}
	return uz
}

var regionNames = map[string][2]string{
	"toshkent_sh":     {"Toşkent şahri", "Ташкент"},
	"toshkent_v":      {"Toşkent viloyati", "Ташкентская обл."},
	"andijon":         {"Andijon", "Андижан"},
	"buxoro":          {"Buxoro", "Бухара"},
	"fargona":         {"Farğona", "Фергана"},
	"jizzax":          {"Jizzax", "Джизак"},
	"xorazm":          {"Xorazm", "Хорезм"},
	"namangan":        {"Namangan", "Наманган"},
	"navoiy":          {"Navoiy", "Навои"},
	"qashqadaryo":     {"Qaşqadaryo", "Кашкадарья"},
	"qoraqalpogiston": {"Qoraqalpoğiston", "Каракалпакстан"},
	"samarqand":       {"Samarqand", "Самарканд"},
	"sirdaryo":        {"Sirdaryo", "Сырдарья"},
	"surxondaryo":     {"Surxondaryo", "Сурхандарья"},
}

var amenityNames = map[string][2]string{
	"air_conditioner": {"konditsioner", "кондиционер"},
	"big_trunk":       {"katta yukxona", "большой багажник"},
	"petrol":          {"benzinda", "на бензине"},
	"charger":         {"quvvatlagiç", "зарядка"},
	"non_smoking":     {"çekilmaydi", "не курят"},
	"front_seat":      {"oldingi örindiq", "переднее сиденье"},
	"parcels":         {"poçta", "посылки"},
	"pets":            {"uy hayvoni", "с животными"},
}

func pick(l lang, uzText, ruText string) string {
	if l == ru {
		return ruText
	}
	return uzText
}

func route(l entity.Listing, lg lang) string {
	point := func(region, district, place string) string {
		name := regionNames[region][lg]
		if name == "" {
			name = region
		}
		if d, ok := entity.DistrictByCode(district); ok {
			name += ", " + pick(lg, d.UZ, d.RU)
		}
		if place != "" {
			name += " (" + place + ")"
		}
		return name
	}
	return point(l.FromRegion, l.FromDistrict, l.FromPlace) + " → " + point(l.ToRegion, l.ToDistrict, l.ToPlace)
}

func when(t time.Time, now time.Time, lg lang) string {
	local, today := t.In(tashkent), now.In(tashkent)
	day := local.Format("02.01")
	switch local.Format("2006-01-02") {
	case today.Format("2006-01-02"):
		day = pick(lg, "Bugun", "Сегодня") + " (" + day + ")"
	case today.AddDate(0, 0, 1).Format("2006-01-02"):
		day = pick(lg, "Ertaga", "Завтра") + " (" + day + ")"
	}
	return day + ", " + local.Format("15:04")
}

func price(p int64, lg lang) string {
	if p == 0 {
		return pick(lg, "narx kelişiladi", "цена договорная")
	}
	s := fmt.Sprintf("%d", p)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String() + pick(lg, " söm", " сум")
}

func amenities(codes []string, lg lang) string {
	names := make([]string, 0, len(codes))
	for _, c := range codes {
		if n, ok := amenityNames[c]; ok {
			names = append(names, n[lg])
		}
	}
	return strings.Join(names, ", ")
}

func car(o entity.ListingOwner) string {
	return strings.TrimSpace(entity.CarLabel(o.CarBrand) + " " + o.CarModel)
}

func formatPhone(phone string) string {
	d := strings.TrimPrefix(phone, "+")
	if len(d) != 12 {
		return phone
	}
	return fmt.Sprintf("+%s %s %s %s %s", d[0:3], d[3:5], d[5:8], d[8:10], d[10:12])
}

// MatchMessage tells the owner of an existing listing about a new one that fits it.
func MatchMessage(newListing entity.Listing, languageCode string, now time.Time) (text, button string) {
	lg := langOf(languageCode)
	var b strings.Builder
	if newListing.Kind == entity.ListingOffer {
		b.WriteString(pick(lg, "🚕 Sizga mos haydovçi topildi!", "🚕 Нашёлся подходящий водитель!"))
	} else {
		if newListing.Parcel {
			b.WriteString(pick(lg, "📦 Yönalişingizda poçta jönatiladi!", "📦 По вашему направлению отправляют посылку!"))
		} else {
			b.WriteString(pick(lg, "🙋 Yönalişingizda yangi yölovçi!", "🙋 Новый пассажир по вашему направлению!"))
		}
	}
	b.WriteString("\n\n📍 " + route(newListing, lg))
	b.WriteString("\n🗓 " + when(newListing.DepartsAt, now, lg))
	if newListing.Kind == entity.ListingOffer {
		b.WriteString(fmt.Sprintf("\n💺 %s: %d · %s", pick(lg, "Böş joy", "Свободных мест"), newListing.Seats, price(newListing.Price, lg)))
		if c := car(newListing.Owner); c != "" {
			b.WriteString("\n🚗 " + c)
		}
		if a := amenities(newListing.Amenities, lg); a != "" {
			b.WriteString("\n✨ " + a)
		}
	} else {
		if newListing.Parcel {
			b.WriteString("\n📦 " + pick(lg, "Poçta / posilka", "Посылка"))
		} else {
			b.WriteString(fmt.Sprintf("\n👥 %s: %d", pick(lg, "Kişi", "Человек"), newListing.Seats))
		}
		if newListing.Price > 0 {
			b.WriteString(" · " + price(newListing.Price, lg))
		}
		if newListing.PickupLat != nil && newListing.PickupLng != nil {
			b.WriteString(fmt.Sprintf("\n📌 %s: https://yandex.uz/maps/?pt=%.6f,%.6f&z=16", pick(lg, "Olib ketiş nuqtasi", "Точка посадки"), *newListing.PickupLng, *newListing.PickupLat))
		}
		if a := amenities(newListing.Amenities, lg); a != "" {
			b.WriteString("\n✨ " + pick(lg, "Kerak: ", "Нужно: ") + a)
		}
	}
	if newListing.Comment != "" {
		b.WriteString("\n💬 " + newListing.Comment)
	}
	b.WriteString(fmt.Sprintf("\n\n👤 %s · 📞 %s", newListing.Owner.FirstName, formatPhone(newListing.Phone)))
	return b.String(), pick(lg, "Eʼlonni körish", "Открыть объявление")
}

// SummaryMessage tells the author of a new listing who is already waiting on the route.
func SummaryMessage(kind entity.ListingKind, matches []entity.Listing, languageCode string, now time.Time) (text, button string) {
	lg := langOf(languageCode)
	var b strings.Builder
	if kind == entity.ListingOffer {
		b.WriteString(fmt.Sprintf(pick(lg, "✅ Eʼloningiz joylandi. Yönalişingizda %d ta yölovçi kutmoqda — ularga ham xabar berdik:", "✅ Объявление размещено. По направлению ждут пассажиров: %d — мы им сообщили:"), len(matches)))
	} else {
		b.WriteString(fmt.Sprintf(pick(lg, "✅ Buyurtmangiz joylandi. Sizga mos %d ta haydovçi bor — ularga ham xabar berdik:", "✅ Заявка размещена. Подходящих водителей: %d — мы им сообщили:"), len(matches)))
	}
	for i, m := range matches {
		if i == 3 {
			b.WriteString(pick(lg, "\n… va boşqalar ilovada", "\n… и другие в приложении"))
			break
		}
		b.WriteString(fmt.Sprintf("\n\n• %s\n  %s · %s", when(m.DepartsAt, now, lg), m.Owner.FirstName, formatPhone(m.Phone)))
	}
	return b.String(), pick(lg, "Ilovada körish", "Открыть в приложении")
}

// ChannelText is the public post for the Telegram channel: Uzbek first, the key line in Russian.
// No phone number — people open the listing in the app (and the post can be marked closed).
func ChannelText(l entity.Listing, now time.Time) string {
	var b strings.Builder
	switch {
	case l.Kind == entity.ListingOffer:
		b.WriteString("🚕 HAYDOVÇI · ВОДИТЕЛЬ")
	case l.Parcel:
		b.WriteString("📦 POÇTA · ПОСЫЛКА")
	default:
		b.WriteString("🙋 YÖLOVÇI · ПАССАЖИР")
	}
	b.WriteString("\n\n📍 " + route(l, uz))
	b.WriteString("\n🗓 " + when(l.DepartsAt, now, uz))
	if l.Kind == entity.ListingOffer {
		b.WriteString(fmt.Sprintf("\n💺 Böş joy: %d · %s", l.Seats, price(l.Price, uz)))
		if c := car(l.Owner); c != "" {
			b.WriteString("\n🚗 " + c)
		}
		if a := amenities(l.Amenities, uz); a != "" {
			b.WriteString("\n✨ " + a)
		}
	} else {
		if !l.Parcel {
			b.WriteString(fmt.Sprintf("\n👥 Kişi: %d", l.Seats))
			if l.Price > 0 {
				b.WriteString(" · " + price(l.Price, uz))
			}
		} else if l.Price > 0 {
			b.WriteString("\n💵 " + price(l.Price, uz))
		}
		if names := carNames(l.CarBrands); names != "" {
			b.WriteString("\n🚗 " + names)
		}
	}
	if l.Comment != "" {
		b.WriteString("\n💬 " + l.Comment)
	}
	b.WriteString("\n\n👤 " + l.Owner.FirstName)
	if l.Owner.Gender == entity.GenderFemale {
		b.WriteString(" 👩")
	}
	b.WriteString("\n📞 Telefon raqami ilovada · Номер телефона в приложении")
	return b.String()
}

func carNames(codes []string) string {
	names := make([]string, 0, len(codes))
	for _, c := range codes {
		if n := entity.CarLabel(c); n != "" {
			names = append(names, n)
		}
	}
	return strings.Join(names, ", ")
}

// RegionName in the user's language (uz/ru), falling back to the code.
func RegionName(code, languageCode string) string {
	if n := regionNames[code][langOf(languageCode)]; n != "" {
		return n
	}
	return code
}

// Route is "Navoiy, Karmana → Toşkent şahri" in the user's language (districts and places included).
func Route(l entity.Listing, languageCode string) string { return route(l, langOf(languageCode)) }

// When formats a departure for bot texts ("Bugun (08.11), 14:00").
func When(t, now time.Time, languageCode string) string { return when(t, now, langOf(languageCode)) }

// CarText is "Chevrolet Cobalt oq" for a driver, "" when unknown.
func CarText(carBrand, carModel string) string {
	return strings.TrimSpace(entity.CarLabel(carBrand) + " " + carModel)
}

// SubscriptionMessage announces a new listing to someone subscribed to its route.
func SubscriptionMessage(l entity.Listing, languageCode string, now time.Time) (text, button string) {
	lg := langOf(languageCode)
	var b strings.Builder
	if l.Kind == entity.ListingOffer {
		b.WriteString(pick(lg, "🔔 Obunangiz böyiça yangi safar!", "🔔 Новая поездка по вашей подписке!"))
	} else if l.Parcel {
		b.WriteString(pick(lg, "🔔 Obunangiz böyiça yangi poçta buyurtmasi!", "🔔 Новая посылка по вашей подписке!"))
	} else {
		b.WriteString(pick(lg, "🔔 Obunangiz böyiça yangi yölovçi!", "🔔 Новый пассажир по вашей подписке!"))
	}
	b.WriteString("\n\n📍 " + route(l, lg))
	b.WriteString("\n🗓 " + when(l.DepartsAt, now, lg))
	if l.Kind == entity.ListingOffer {
		b.WriteString(fmt.Sprintf("\n💺 %s: %d · %s", pick(lg, "Böş joy", "Свободных мест"), l.Seats, price(l.Price, lg)))
		if c := car(l.Owner); c != "" {
			b.WriteString("\n🚗 " + c)
		}
	} else {
		if l.Parcel {
			b.WriteString("\n📦 " + pick(lg, "Poçta / posilka", "Посылка"))
		} else {
			b.WriteString(fmt.Sprintf("\n👥 %s: %d", pick(lg, "Kişi", "Человек"), l.Seats))
		}
		if l.Price > 0 {
			b.WriteString(" · " + price(l.Price, lg))
		}
	}
	return b.String(), pick(lg, "Eʼlonni oçiş", "Открыть объявление")
}
