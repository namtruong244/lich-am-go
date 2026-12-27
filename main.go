package main

import (
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

//go:embed templates/calendar.html
var calendarFiles embed.FS

var calendarTemplate = template.Must(template.New("calendar.html").Funcs(template.FuncMap{"mod7": func(n int) int { return n % 7 }}).ParseFS(calendarFiles, "templates/calendar.html"))
var vietnamLocation = time.FixedZone("ICT", 7*60*60)

type calendarDay struct {
	Solar   int
	Lunar   LunarDate
	Today   bool
	Special string
}

type calendarPage struct {
	Month, Year int
	Cells       []calendarDay
	Prev, Next  string
	TodayURL    string
	LunarStart  LunarDate
}

func monthURL(year, month int) string {
	return fmt.Sprintf("/?year=%d&month=%d", year, month)
}

func calendarHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	now := time.Now().In(vietnamLocation)
	year, month := now.Year(), int(now.Month())
	if value := r.URL.Query().Get("year"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1900 || parsed > 2100 {
			http.Error(w, "year must be between 1900 and 2100", http.StatusBadRequest)
			return
		}
		year = parsed
	}
	if value := r.URL.Query().Get("month"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 12 {
			http.Error(w, "month must be between 1 and 12", http.StatusBadRequest)
			return
		}
		month = parsed
	}
	first := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, vietnamLocation)
	last := first.AddDate(0, 1, -1)
	// Monday is the first day of the week. Empty cells align the first week.
	padding := (int(first.Weekday()) + 6) % 7
	page := calendarPage{
		Year: year, Month: month,
		Cells:      make([]calendarDay, padding, padding+last.Day()+6),
		Prev:       monthURL(first.AddDate(0, -1, 0).Year(), int(first.AddDate(0, -1, 0).Month())),
		Next:       monthURL(first.AddDate(0, 1, 0).Year(), int(first.AddDate(0, 1, 0).Month())),
		TodayURL:   monthURL(now.Year(), int(now.Month())),
		LunarStart: solarToLunar(1, month, year),
	}
	if year == 1900 && month == 1 {
		page.Prev = ""
	}
	if year == 2100 && month == 12 {
		page.Next = ""
	}
	for day := 1; day <= last.Day(); day++ {
		lunar := solarToLunar(day, month, year)
		special := ""
		if lunar.Day == 1 && lunar.Month == 1 && !lunar.Leap {
			special = "Tết Nguyên Đán"
		} else if lunar.Day == 15 && lunar.Month == 8 && !lunar.Leap {
			special = "Trung Thu"
		}
		page.Cells = append(page.Cells, calendarDay{
			Solar: day, Lunar: lunar,
			Today:   day == now.Day() && month == int(now.Month()) && year == now.Year(),
			Special: special,
		})
	}
	for len(page.Cells)%7 != 0 {
		page.Cells = append(page.Cells, calendarDay{})
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if err := calendarTemplate.Execute(w, page); err != nil {
		log.Printf("render calendar: %v", err)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/", calendarHandler)
	log.Printf("Lịch âm: http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
