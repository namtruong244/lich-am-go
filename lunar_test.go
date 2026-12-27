package main

import (
	"testing"
	"time"
)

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

func TestLunarDayAtNewMoonBoundary(t *testing.T) {
	for _, date := range [][3]int{{7, 5, 2054}, {9, 4, 2062}} {
		got := solarToLunar(date[0], date[1], date[2])
		if got.Day < 1 || got.Day > 30 {
			t.Errorf("%v: invalid lunar day %+v", date, got)
		}
	}
}

func TestMidAutumnLeapMonth(t *testing.T) {
	for _, tc := range []struct {
		day, month int
		leap       bool
	}{{9, 9, false}, {8, 10, true}} {
		got := solarToLunar(tc.day, tc.month, 1995)
		if got.Day != 15 || got.Month != 8 || got.Leap != tc.leap {
			t.Errorf("%d/%d/1995: got %+v", tc.day, tc.month, got)
		}
	}
}

func TestLunarRangeAllSupportedDates(t *testing.T) {
	for year := 1900; year <= 2100; year++ {
		for month := 1; month <= 12; month++ {
			last := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, vietnamLocation).Day()
			for day := 1; day <= last; day++ {
				l := solarToLunar(day, month, year)
				if l.Day < 1 || l.Day > 30 || l.Month < 1 || l.Month > 12 {
					t.Fatalf("%d/%d/%d: %+v", day, month, year, l)
				}
			}
		}
	}
}
