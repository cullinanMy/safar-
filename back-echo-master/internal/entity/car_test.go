package entity

import "testing"

func TestCarCatalog(t *testing.T) {
	for _, code := range CarBrands {
		if code != "other" && CarLabel(code) == "" {
			t.Errorf("car %q has no label", code)
		}
	}
	for _, mk := range CarMakes {
		for _, m := range mk.Models {
			if CarMakeOf(m) != mk.Code {
				t.Errorf("model %q must start with %q_", m, mk.Code)
			}
		}
	}
	cases := []struct {
		car    string
		wanted []string
		ok     bool
	}{
		{"byd_han", nil, true},
		{"byd_han", []string{"byd"}, true},
		{"byd_han", []string{"byd_han"}, true},
		{"byd_han", []string{"byd_tang"}, false},
		{"byd", []string{"byd_han"}, false},
		{"", []string{"byd"}, false},
	}
	for _, c := range cases {
		if got := CarAccepted(c.car, c.wanted); got != c.ok {
			t.Errorf("CarAccepted(%q, %v) = %v", c.car, c.wanted, got)
		}
	}
}
