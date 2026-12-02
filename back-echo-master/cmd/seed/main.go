// Command seed fills the database with demo drivers, passengers, listings and ratings so the
// Mini App can be tried without real users. Demo users have Telegram IDs 990000000..990999999;
// nobody gets bot messages because the data is written straight to the database.
//
//	go run ./cmd/seed           # add demo data (removes the previous demo data first)
//	go run ./cmd/seed -clear    # only remove demo data
package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/config"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	platformpostgres "github.com/your-org/ai-native-backend-go-echo-template/internal/platform/postgres"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
	repopostgres "github.com/your-org/ai-native-backend-go-echo-template/internal/repo/postgres"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo/sqlc"
)

const firstDemoID = 990000001

var tashkent = time.FixedZone("Asia/Tashkent", 5*60*60)

var (
	maleNames   = []string{"Jasur", "Bekzod", "Sardor", "Aziz", "Otabek", "Şerzod", "Dilşod", "Jamşid", "Rustam", "Farrux", "Uluğbek", "Javlon", "Bobur", "Akmal", "Şoxrux"}
	femaleNames = []string{"Malika", "Dilnoza", "Nigora", "Madina", "Zarina", "Gulnoza", "Şahnoza", "Kamola", "Sevara", "Nodira"}
	surnames    = []string{"Karimov", "Toşmatov", "Rahimov", "Yusupov", "Aliyev", "Ergashev", "Nazarov", "Saidov", "Qodirov", "Xolmatov"}
	colors      = []string{"oq", "qora", "kumuş", "kulrang", "kök", "qizil"}
	comments    = []string{
		"", "", "", "Yukxona böş, sumka siğadi", "Uyidan olib ketaman", "Yölda töxtab ötamiz", "Vaqtida çiqamiz, keçikmang",
		"Metro yonidan olib ketaman", "Konditsioner işlaydi", "Ayollar uçun old örindiq bor",
	}
	requestComments = []string{"", "", "Ikki sumka bor", "Bola bilan", "Ertalabroq bölsa yaxşi", "Şoşilinç", "Uyimdan olib ketsangiz"}
	feedbackTexts   = []string{"Zör ilova, tez topdim!", "Haydovçi juda yaxşi ekan", "Qulay, rahmat", "Tumanlar böyiça qidiruv yoqdi", "", "Narx körinib tursa yaxşi bölardi"}
)

// Busy routes get most listings, like in real life.
var routes = [][2]string{
	{"toshkent_sh", "samarqand"}, {"samarqand", "toshkent_sh"}, {"toshkent_sh", "buxoro"}, {"buxoro", "toshkent_sh"},
	{"toshkent_sh", "fargona"}, {"fargona", "toshkent_sh"}, {"toshkent_sh", "andijon"}, {"andijon", "toshkent_sh"},
	{"toshkent_sh", "namangan"}, {"namangan", "toshkent_sh"}, {"toshkent_sh", "qashqadaryo"}, {"qashqadaryo", "toshkent_sh"},
	{"toshkent_sh", "jizzax"}, {"samarqand", "buxoro"}, {"toshkent_sh", "surxondaryo"}, {"toshkent_sh", "xorazm"},
	{"toshkent_sh", "navoiy"}, {"jizzax", "samarqand"}, {"toshkent_sh", "sirdaryo"},
}

// Region centers for demo pickup points.
var centers = map[string][2]float64{
	"toshkent_sh": {41.3111, 69.2797}, "samarqand": {39.6542, 66.9597}, "buxoro": {39.7747, 64.4286},
	"fargona": {40.3864, 71.7864}, "andijon": {40.7821, 72.3442}, "namangan": {41.0011, 71.6683},
	"qashqadaryo": {38.8610, 65.7847}, "jizzax": {40.1158, 67.8422}, "navoiy": {40.0844, 65.3792},
	"xorazm": {41.5500, 60.6333}, "surxondaryo": {37.2242, 67.2783}, "sirdaryo": {40.4897, 68.7842},
}

func main() {
	clearOnly := flag.Bool("clear", false, "only delete demo data")
	drivers := flag.Int("drivers", 14, "demo drivers")
	passengers := flag.Int("passengers", 12, "demo passengers")
	flag.Parse()

	if err := run(context.Background(), *clearOnly, *drivers, *passengers); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, clearOnly bool, nDrivers, nPassengers int) error {
	cfg, err := config.Load(config.DefaultConfigPath())
	if err != nil {
		return err
	}
	pool, err := platformpostgres.NewPool(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()
	q := sqlc.New(pool)

	removed, err := q.DeleteDemoProfiles(ctx)
	if err != nil {
		return fmt.Errorf("clear: %w", err)
	}
	fmt.Printf("Eski demo foydalanuvçilar öçirildi: %d\n", removed)
	if clearOnly {
		return nil
	}

	profiles := repopostgres.NewProfileRepository(q)
	listings := repopostgres.NewListingRepository(q)
	feedback := repopostgres.NewFeedbackRepository(q)
	rnd := rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 7))
	now := time.Now()

	var people []entity.Profile
	add := func(i int, role entity.Role) (entity.Profile, error) {
		name, gender := maleNames[rnd.IntN(len(maleNames))], entity.GenderMale
		if (role == entity.RolePassenger && rnd.IntN(2) == 0) || (role == entity.RoleDriver && rnd.IntN(8) == 0) {
			name, gender = femaleNames[rnd.IntN(len(femaleNames))], entity.GenderFemale
		}
		p, err := profiles.UpsertIdentity(ctx, uuid.New(), entity.TelegramIdentity{
			ID: int64(firstDemoID + i), FirstName: name, LastName: surnames[rnd.IntN(len(surnames))], LanguageCode: "uz",
		})
		if err != nil {
			return p, err
		}
		params := repo.UpdateProfileParams{
			ID: p.ID, Role: role, Phone: fmt.Sprintf("+9989%d%07d", []int{0, 1, 3, 4, 5, 7, 8, 9}[rnd.IntN(8)], rnd.IntN(10_000_000)),
			Amenities: []string{}, Gender: gender,
		}
		if role == entity.RoleDriver {
			mk := entity.CarMakes[weighted(rnd, []int{50, 20, 6, 6, 4, 4, 4, 3, 3, 0})]
			params.CarBrand = mk.Code
			if len(mk.Models) > 0 {
				params.CarBrand = mk.Models[rnd.IntN(min(len(mk.Models), 6))]
			}
			params.CarModel = colors[rnd.IntN(len(colors))]
			for _, a := range entity.Amenities {
				if rnd.IntN(100) < 45 {
					params.Amenities = append(params.Amenities, a)
				}
			}
		}
		return profiles.UpdateDetails(ctx, params)
	}
	for i := 0; i < nDrivers; i++ {
		p, err := add(i, entity.RoleDriver)
		if err != nil {
			return fmt.Errorf("driver: %w", err)
		}
		people = append(people, p)
	}
	for i := 0; i < nPassengers; i++ {
		p, err := add(nDrivers+i, entity.RolePassenger)
		if err != nil {
			return fmt.Errorf("passenger: %w", err)
		}
		people = append(people, p)
	}

	offers, requests := 0, 0
	for _, p := range people {
		count := 1 + rnd.IntN(3)
		for j := 0; j < count; j++ {
			route := routes[weighted(rnd, routeWeights())]
			params := repo.CreateListingParams{
				ID: uuid.New(), OwnerID: p.ID, FromRegion: route[0], ToRegion: route[1],
				DepartsAt: departure(rnd, now), Phone: p.Phone, Amenities: []string{},
			}
			if rnd.IntN(3) == 0 {
				params.FromDistrict = randomDistrict(rnd, route[0])
			}
			if rnd.IntN(4) == 0 {
				params.ToDistrict = randomDistrict(rnd, route[1])
			}
			if p.Role == entity.RoleDriver {
				params.Kind = entity.ListingOffer
				params.Seats = 1 + rnd.IntN(4)
				params.Price = int64(80+rnd.IntN(18)*10) * 1000
				params.Amenities = p.Amenities
				params.Comment = comments[rnd.IntN(len(comments))]
				offers++
			} else {
				params.Kind = entity.ListingRequest
				params.Seats = 1 + weighted(rnd, []int{60, 25, 10, 5})
				params.Comment = requestComments[rnd.IntN(len(requestComments))]
				if rnd.IntN(2) == 0 {
					params.Price = int64(70+rnd.IntN(12)*10) * 1000
				}
				if rnd.IntN(5) == 0 { // pochta
					params.Parcel, params.Seats = true, 1
					params.Amenities = []string{"parcels"}
					params.Comment = "Kiçik posilka, hujjatlar"
				}
				if rnd.IntN(3) == 0 {
					params.CarBrands = [][]string{{"chevrolet"}, {"byd"}, {"chevrolet_malibu", "byd_song_plus"}, {"chevrolet_cobalt", "chevrolet_gentra"}}[rnd.IntN(4)]
				}
				if c, ok := centers[route[0]]; ok && rnd.IntN(2) == 0 {
					lat, lng := c[0]+(rnd.Float64()-0.5)*0.06, c[1]+(rnd.Float64()-0.5)*0.08
					params.PickupLat, params.PickupLng = &lat, &lng
				}
				requests++
			}
			if _, err := listings.Create(ctx, params); err != nil {
				return fmt.Errorf("listing: %w", err)
			}
		}
	}

	for i := 0; i < 8; i++ {
		p := people[rnd.IntN(len(people))]
		if _, err := feedback.Create(ctx, repo.CreateFeedbackParams{
			ID: uuid.New(), ProfileID: p.ID, Rating: 3 + weighted(rnd, []int{1, 3, 6}), Comment: feedbackTexts[rnd.IntN(len(feedbackTexts))],
		}); err != nil {
			return fmt.Errorf("feedback: %w", err)
		}
	}

	fmt.Printf("Demo: %d haydovçi, %d yölovçi, %d safar, %d buyurtma, 8 ta baho qöşildi.\n", nDrivers, nPassengers, offers, requests)
	fmt.Println("Öçiriş: ./dev.sh --seed-clear yoki go run ./cmd/seed -clear")
	return nil
}

// departure picks a time in the next 6 days between 05:00 and 21:30 Tashkent time, on a 15-minute grid.
func departure(rnd *rand.Rand, now time.Time) time.Time {
	for {
		day := now.In(tashkent).AddDate(0, 0, rnd.IntN(6))
		y, m, d := day.Date()
		t := time.Date(y, m, d, 5+rnd.IntN(17), rnd.IntN(4)*15, 0, 0, tashkent)
		if t.After(now.Add(30 * time.Minute)) {
			return t
		}
	}
}

func randomDistrict(rnd *rand.Rand, region string) string {
	ds := entity.Districts(region)
	if len(ds) == 0 {
		return ""
	}
	return ds[rnd.IntN(len(ds))].Code
}

func routeWeights() []int {
	w := make([]int, len(routes))
	for i := range w {
		w[i] = len(routes) - i // first routes are the busiest
	}
	return w
}

func weighted(rnd *rand.Rand, weights []int) int {
	total := 0
	for _, w := range weights {
		total += w
	}
	n := rnd.IntN(total)
	for i, w := range weights {
		if n < w {
			return i
		}
		n -= w
	}
	return len(weights) - 1
}
