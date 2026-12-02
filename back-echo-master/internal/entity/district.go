package entity

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// districts.json is generated from districts.raw.json (scripts/gen_districts.py):
// every region's districts and cities of regional subordination with uz (2026 Latin alphabet) and ru names.
//
//go:embed districts.json
var districtsJSON []byte

type District struct {
	Code   string `json:"code"`
	Region string `json:"region"`
	Type   string `json:"type"` // "district" | "city"
	UZ     string `json:"uz"`
	RU     string `json:"ru"`
}

type regionDistricts struct {
	UZ    string     `json:"uz"`
	RU    string     `json:"ru"`
	Items []District `json:"items"`
}

var (
	districtsByCode  map[string]District
	districtsOrdered map[string][]District
)

func init() {
	var data struct {
		Order   []string                   `json:"order"`
		Regions map[string]regionDistricts `json:"regions"`
	}
	if err := json.Unmarshal(districtsJSON, &data); err != nil {
		panic(fmt.Sprintf("entity: districts.json: %v", err))
	}
	districtsByCode = map[string]District{}
	districtsOrdered = map[string][]District{}
	for region, r := range data.Regions {
		if !IsRegion(region) {
			panic("entity: districts.json: unknown region " + region)
		}
		for _, d := range r.Items {
			d.Region = region
			if _, dup := districtsByCode[d.Code]; dup {
				panic("entity: districts.json: duplicate code " + d.Code)
			}
			districtsByCode[d.Code] = d
			districtsOrdered[region] = append(districtsOrdered[region], d)
		}
	}
}

// IsDistrictOf reports whether code is a district (or regional city) of region. Empty code means "whole region".
func IsDistrictOf(region, code string) bool {
	if code == "" {
		return true
	}
	d, ok := districtsByCode[code]
	return ok && d.Region == region
}

func DistrictByCode(code string) (District, bool) {
	d, ok := districtsByCode[code]
	return d, ok
}

// Districts returns a region's districts in display order (centre first).
func Districts(region string) []District { return districtsOrdered[region] }

// DistrictCount is the total number of districts and regional cities.
func DistrictCount() int { return len(districtsByCode) }
