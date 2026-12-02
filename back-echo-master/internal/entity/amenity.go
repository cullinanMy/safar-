package entity

// Amenities a driver's car offers and a passenger may require.
// Codes are stable API values; labels live in the frontend translations.
var Amenities = []string{
	"air_conditioner", // konditsioner
	"big_trunk",       // katta / bo'sh yukxona
	"petrol",          // benzinda yuradi (gaz emas)
	"charger",         // telefon quvvatlash
	"non_smoking",     // salonda chekilmaydi
	"front_seat",      // oldingi o'rindiq
	"parcels",         // pochta / posilka olib ketadi
	"pets",            // uy hayvoni bilan mumkin
}

// CarMake groups models; a model code is "<make>_<model>" so the make is the part before "_".
// The make code itself means "this make, model not specified" (and in filters: any model of it).
type CarMake struct {
	Code   string
	Models []string
}

// CarMakes most common on intercity routes in Uzbekistan; "other" for the rest.
// Labels live in the frontend; add new models at the end of a make to keep the order stable.
var CarMakes = []CarMake{
	{"chevrolet", []string{
		"chevrolet_cobalt", "chevrolet_gentra", "chevrolet_nexia", "chevrolet_lacetti", "chevrolet_malibu",
		"chevrolet_onix", "chevrolet_monza", "chevrolet_tracker", "chevrolet_captiva", "chevrolet_equinox",
		"chevrolet_orlando", "chevrolet_spark", "chevrolet_damas", "chevrolet_tahoe",
	}},
	{"byd", []string{
		"byd_song_plus", "byd_song_pro", "byd_chazor", "byd_qin_plus", "byd_han", "byd_seagull",
		"byd_e2", "byd_yuan_up", "byd_tang",
	}},
	{"kia", []string{"kia_k5", "kia_sonet", "kia_seltos", "kia_sportage", "kia_carnival"}},
	{"hyundai", []string{"hyundai_elantra", "hyundai_sonata", "hyundai_tucson", "hyundai_staria"}},
	{"toyota", []string{"toyota_camry", "toyota_corolla", "toyota_rav4"}},
	{"chery", []string{"chery_tiggo_7", "chery_tiggo_8", "chery_arrizo_8"}},
	{"haval", []string{"haval_jolion", "haval_h6", "haval_dargo"}},
	{"lada", []string{"lada_vesta", "lada_granta", "lada_largus"}},
	{"daewoo", []string{"daewoo_nexia", "daewoo_matiz"}},
	{"other", nil},
}

// carLabels are proper names, the same in every language (mirrored in the frontend catalog).
var carLabels = map[string]string{
	"chevrolet": "Chevrolet", "chevrolet_cobalt": "Chevrolet Cobalt", "chevrolet_gentra": "Chevrolet Gentra",
	"chevrolet_nexia": "Chevrolet Nexia", "chevrolet_lacetti": "Chevrolet Lacetti", "chevrolet_malibu": "Chevrolet Malibu",
	"chevrolet_onix": "Chevrolet Onix", "chevrolet_monza": "Chevrolet Monza", "chevrolet_tracker": "Chevrolet Tracker",
	"chevrolet_captiva": "Chevrolet Captiva", "chevrolet_equinox": "Chevrolet Equinox", "chevrolet_orlando": "Chevrolet Orlando",
	"chevrolet_spark": "Chevrolet Spark", "chevrolet_damas": "Chevrolet Damas", "chevrolet_tahoe": "Chevrolet Tahoe",
	"byd": "BYD", "byd_song_plus": "BYD Song Plus", "byd_song_pro": "BYD Song Pro", "byd_chazor": "BYD Chazor",
	"byd_qin_plus": "BYD Qin Plus", "byd_han": "BYD Han", "byd_seagull": "BYD Seagull", "byd_e2": "BYD E2",
	"byd_yuan_up": "BYD Yuan Up", "byd_tang": "BYD Tang",
	"kia": "Kia", "kia_k5": "Kia K5", "kia_sonet": "Kia Sonet", "kia_seltos": "Kia Seltos", "kia_sportage": "Kia Sportage", "kia_carnival": "Kia Carnival",
	"hyundai": "Hyundai", "hyundai_elantra": "Hyundai Elantra", "hyundai_sonata": "Hyundai Sonata", "hyundai_tucson": "Hyundai Tucson", "hyundai_staria": "Hyundai Staria",
	"toyota": "Toyota", "toyota_camry": "Toyota Camry", "toyota_corolla": "Toyota Corolla", "toyota_rav4": "Toyota RAV4",
	"chery": "Chery", "chery_tiggo_7": "Chery Tiggo 7", "chery_tiggo_8": "Chery Tiggo 8", "chery_arrizo_8": "Chery Arrizo 8",
	"haval": "Haval", "haval_jolion": "Haval Jolion", "haval_h6": "Haval H6", "haval_dargo": "Haval Dargo",
	"lada": "Lada", "lada_vesta": "Lada Vesta", "lada_granta": "Lada Granta", "lada_largus": "Lada Largus",
	"daewoo": "Daewoo", "daewoo_nexia": "Daewoo Nexia", "daewoo_matiz": "Daewoo Matiz",
}

// CarLabel is the display name of a car code ("" for "other" or unknown).
func CarLabel(code string) string { return carLabels[code] }

// CarBrands lists every accepted car code: makes and their models.
var CarBrands = func() []string {
	var out []string
	for _, mk := range CarMakes {
		out = append(out, mk.Code)
		out = append(out, mk.Models...)
	}
	return out
}()

// CarMakeOf returns the make part of a car code ("chevrolet_cobalt" -> "chevrolet").
func CarMakeOf(code string) string {
	for i := 0; i < len(code); i++ {
		if code[i] == '_' {
			return code[:i]
		}
	}
	return code
}

// CarAccepted reports whether a driver's car fits a passenger's wish list (empty = any car).
func CarAccepted(car string, wanted []string) bool {
	if len(wanted) == 0 {
		return true
	}
	for _, w := range wanted {
		if w == car || (car != "" && w == CarMakeOf(car)) {
			return true
		}
	}
	return false
}

// NormalizeCars drops duplicates and reports the first unknown code.
func NormalizeCars(codes []string) ([]string, string) {
	seen := make(map[string]struct{}, len(codes))
	out := make([]string, 0, len(codes))
	for _, code := range codes {
		if !IsCarBrand(code) {
			return nil, code
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	return out, ""
}

func setOf(values []string) map[string]struct{} {
	set := make(map[string]struct{}, len(values))
	for _, v := range values {
		set[v] = struct{}{}
	}
	return set
}

var (
	amenitySet  = setOf(Amenities)
	carBrandSet = setOf(CarBrands)
)

func IsAmenity(code string) bool {
	_, ok := amenitySet[code]
	return ok
}

func IsCarBrand(code string) bool {
	_, ok := carBrandSet[code]
	return ok
}

// NormalizeAmenities drops duplicates, keeps the canonical order and reports the first unknown code.
func NormalizeAmenities(codes []string) ([]string, string) {
	seen := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		if !IsAmenity(code) {
			return nil, code
		}
		seen[code] = struct{}{}
	}
	out := make([]string, 0, len(seen))
	for _, code := range Amenities {
		if _, ok := seen[code]; ok {
			out = append(out, code)
		}
	}
	return out, ""
}
