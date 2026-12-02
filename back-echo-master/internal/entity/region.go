package entity

// Regions are the 14 top-level regions of Uzbekistan. Codes are stable API values;
// display names live in the frontend translations.
var Regions = []string{
	"toshkent_sh",
	"toshkent_v",
	"andijon",
	"buxoro",
	"fargona",
	"jizzax",
	"xorazm",
	"namangan",
	"navoiy",
	"qashqadaryo",
	"qoraqalpogiston",
	"samarqand",
	"sirdaryo",
	"surxondaryo",
}

var regionSet = func() map[string]struct{} {
	set := make(map[string]struct{}, len(Regions))
	for _, code := range Regions {
		set[code] = struct{}{}
	}
	return set
}()

func IsRegion(code string) bool {
	_, ok := regionSet[code]
	return ok
}
