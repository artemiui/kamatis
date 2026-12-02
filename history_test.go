package main

import (
	"testing"
	"time"
)

func day(y int, m time.Month, d int) Date { return Date{y, m, d} }

func TestStreakSurvivesAnEmptyToday(t *testing.T) {
	h := History{}
	for _, d := range []Date{day(2026, 11, 29), day(2026, 11, 30), day(2026, 12, 1), day(2026, 12, 2)} {
		h.Add(Session{End: d.Time().Add(10 * time.Hour), Minutes: 25})
	}
	if got := h.Streak(day(2026, 12, 3)); got != 4 {
		t.Fatalf("streak through yesterday: got %d, want 4", got)
	}
	if got := h.Streak(day(2026, 12, 4)); got != 0 {
		t.Fatalf("streak after a missed day: got %d, want 0", got)
	}
}

func TestAddMonthsClampsDay(t *testing.T) {
	if got := day(2026, 1, 31).AddMonths(1); got != day(2026, 2, 28) {
		t.Fatalf("jan 31 + 1 month = %v", got)
	}
	if got := day(2026, 3, 31).AddMonths(-1); got != day(2026, 2, 28) {
		t.Fatalf("mar 31 - 1 month = %v", got)
	}
}

func TestMonday(t *testing.T) {
	if got := day(2026, 12, 3).Monday(); got != day(2026, 11, 30) {
		t.Fatalf("monday of thu dec 3 2026 = %v", got)
	}
	if got := day(2026, 11, 30).Monday(); got != day(2026, 11, 30) {
		t.Fatalf("monday of a monday = %v", got)
	}
}

func TestStoreRoundTrip(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	end := time.Date(2026, 12, 3, 10, 0, 0, 0, time.Local)
	for range 3 {
		if err := s.Append(Session{End: end, Minutes: 25}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SaveSettings(Settings{Theme: "nord", View: "week"}); err != nil {
		t.Fatal(err)
	}
	h, err := s.LoadHistory()
	if err != nil {
		t.Fatal(err)
	}
	if got := h[DateOf(end)]; got != (Day{Sessions: 3, Minutes: 75}) {
		t.Fatalf("loaded %+v", got)
	}
	if got := s.LoadSettings(); got != (Settings{Theme: "nord", View: "week"}) {
		t.Fatalf("settings %+v", got)
	}
}
