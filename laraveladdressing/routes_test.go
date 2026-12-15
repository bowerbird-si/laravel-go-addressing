package laraveladdressing

import "testing"

func TestAreaLabel(t *testing.T) {
	for _, tc := range []struct {
		area, singular, plural string
	}{
		{"", "State", "States"},
		{"area", "Area", "Areas"},
		{"canton", "Canton", "Cantons"},
		{"county", "County", "Counties"},
		{"department", "Department", "Departments"},
		{"district", "District", "Districts"},
		{"do_si", "Do_si", "Do_sis"},
		{"emirate", "Emirate", "Emirates"},
		{"island", "Island", "Islands"},
		{"parish", "Parish", "Parishes"},
		{"prefecture", "Prefecture", "Prefectures"},
		{"province", "Province", "Provinces"},
		{"region", "Region", "Regions"},
		{"state", "State", "States"},
	} {
		for _, count := range []int{0, 1, 2} {
			want := tc.plural
			if count == 1 {
				want = tc.singular
			}
			if got := areaLabel(tc.area, count); got != want {
				t.Errorf("areaLabel(%q, %d) = %q, want %q", tc.area, count, got, want)
			}
		}
	}
}
