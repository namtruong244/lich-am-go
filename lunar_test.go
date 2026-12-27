package main

import "testing"

func TestSolarToLunar(t *testing.T) {
	cases := []struct {
		day, month, year int
		want             LunarDate
	}{
		{10, 2, 2024, LunarDate{1, 1, 2024, false}},
		{9, 2, 2024, LunarDate{30, 12, 2023, false}},
		{29, 1, 2025, LunarDate{1, 1, 2025, false}},
		{17, 2, 2026, LunarDate{1, 1, 2026, false}},
		{22, 3, 2023, LunarDate{1, 2, 2023, true}},
		{29, 9, 2023, LunarDate{15, 8, 2023, false}},
	}
	for _, tc := range cases {
		got := solarToLunar(tc.day, tc.month, tc.year)
		if got != tc.want {
			t.Errorf("%02d/%02d/%d: got %+v, want %+v", tc.day, tc.month, tc.year, got, tc.want)
		}
	}
}
