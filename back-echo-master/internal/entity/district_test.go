package entity

import (
	"strings"
	"testing"
)

func TestDistrictCatalogCoversEveryRegion(t *testing.T) {
	if DistrictCount() < 200 {
		t.Fatalf("expected the full list of districts, got %d", DistrictCount())
	}
	for _, region := range Regions {
		if len(Districts(region)) == 0 {
			t.Fatalf("region %s has no districts", region)
		}
	}
	if n := len(Districts("toshkent_sh")); n != 12 {
		t.Fatalf("Tashkent city should have 12 districts, got %d", n)
	}
}

func TestDistrictBelongsToItsRegion(t *testing.T) {
	if !IsDistrictOf("samarqand", "urgut") || !IsDistrictOf("toshkent_sh", "chilonzor") {
		t.Fatal("expected known districts to belong to their region")
	}
	if IsDistrictOf("buxoro", "urgut") {
		t.Fatal("Urgut is not in Bukhara")
	}
	if IsDistrictOf("samarqand", "no_such_place") {
		t.Fatal("unknown code must be rejected")
	}
	if !IsDistrictOf("samarqand", "") {
		t.Fatal("empty district means the whole region")
	}
}

func TestDistrictNamesUseNewAlphabet(t *testing.T) {
	for _, region := range Regions {
		for _, d := range Districts(region) {
			for _, old := range []string{"ʻ", "sh", "ch", "Sh", "Ch"} {
				if strings.Contains(d.UZ, old) {
					t.Fatalf("%s: %q still uses old spelling %q", d.Code, d.UZ, old)
				}
			}
			if d.RU == "" {
				t.Fatalf("%s: missing Russian name", d.Code)
			}
		}
	}
	if d, _ := DistrictByCode("qarshi_sh"); d.UZ != "Qarşi şahri" {
		t.Fatalf("unexpected name %q", d.UZ)
	}
}
