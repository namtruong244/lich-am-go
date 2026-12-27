package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCalendarHandler(t *testing.T) {
	cases := []struct {
		path   string
		status int
		want   []string
	}{
		{"/?year=2024&month=2", http.StatusOK, []string{"Tháng 2", "Tết Nguyên Đán", "/?year=2024&amp;month=1", "/?year=2024&amp;month=3"}},
		{"/?year=2023&month=3", http.StatusOK, []string{"Tháng 3", "1/2 N"}},
		{"/?year=2024&month=13", http.StatusBadRequest, nil},
		{"/?year=1800", http.StatusBadRequest, nil},
		{"/other", http.StatusNotFound, nil},
	}
	for _, tc := range cases {
		r := httptest.NewRequest(http.MethodGet, tc.path, nil)
		w := httptest.NewRecorder()
		calendarHandler(w, r)
		if w.Code != tc.status {
			t.Errorf("%s: status %d, want %d", tc.path, w.Code, tc.status)
		}
		for _, text := range tc.want {
			if !strings.Contains(w.Body.String(), text) {
				t.Errorf("%s: response missing %q", tc.path, text)
			}
		}
	}
}

func TestMidAutumnIsOnlyInRegularMonth(t *testing.T) {
	for _, tc := range []struct {
		path string
		want bool
	}{{"/?year=1995&month=9", true}, {"/?year=1995&month=10", false}} {
		w := httptest.NewRecorder()
		calendarHandler(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if got := strings.Contains(w.Body.String(), "Trung Thu"); got != tc.want {
			t.Errorf("%s: Trung Thu present = %t, want %t", tc.path, got, tc.want)
		}
	}
}

func TestCalendarArrowsAtSupportedYearLimits(t *testing.T) {
	for _, tc := range []struct {
		path, forbidden string
	}{{"/?year=1900&month=1", "year=1899"}, {"/?year=2100&month=12", "year=2101"}} {
		w := httptest.NewRecorder()
		calendarHandler(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if strings.Contains(w.Body.String(), tc.forbidden) {
			t.Errorf("%s: invalid navigation link %q", tc.path, tc.forbidden)
		}
	}
}
