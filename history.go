package main

import (
	"fmt"
	"strings"
	"time"
)

type Session struct {
	End     time.Time `json:"end"`
	Minutes int       `json:"minutes"`
}

type Date struct {
	Year  int
	Month time.Month
	Day   int
}

func DateOf(t time.Time) Date {
	y, m, d := t.Date()
	return Date{y, m, d}
}

func (d Date) Time() time.Time {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.Local)
}

func (d Date) AddDays(n int) Date {
	return DateOf(time.Date(d.Year, d.Month, d.Day+n, 12, 0, 0, 0, time.Local))
}

// AddMonths keeps the day of month when it can and clamps it otherwise, so
// jan 31 plus one month is feb 28.
func (d Date) AddMonths(n int) Date {
	first := Date{d.Year, d.Month, 1}.Time().AddDate(0, n, 0)
	return Date{first.Year(), first.Month(), min(d.Day, daysIn(first.Year(), first.Month()))}
}

func (d Date) Before(o Date) bool {
	return d.Time().Before(o.Time())
}

// Monday returns the monday on or before d.
func (d Date) Monday() Date {
	return d.AddDays(-((int(d.Time().Weekday()) + 6) % 7))
}

func (d Date) Weekday() string {
	return strings.ToLower(d.Time().Weekday().String()[:3])
}

func (d Date) Short() string {
	return fmt.Sprintf("%s %d", monthShort(d.Month), d.Day)
}

func daysIn(y int, m time.Month) int {
	return time.Date(y, m+1, 0, 12, 0, 0, 0, time.Local).Day()
}

func monthShort(m time.Month) string {
	return strings.ToLower(m.String()[:3])
}

type Day struct {
	Sessions, Minutes int
}

type History map[Date]Day

func (h History) Add(s Session) {
	d := DateOf(s.End.Local())
	day := h[d]
	day.Sessions++
	day.Minutes += s.Minutes
	h[d] = day
}

// Streak counts consecutive days with at least one session, ending today or,
// while today is still empty, yesterday.
func (h History) Streak(today Date) int {
	d := today
	if h[d].Sessions == 0 {
		d = d.AddDays(-1)
	}
	n := 0
	for h[d].Sessions > 0 {
		n++
		d = d.AddDays(-1)
	}
	return n
}

func (h History) Total(from, to Date) Day {
	var sum Day
	for d := from; !to.Before(d); d = d.AddDays(1) {
		sum.Sessions += h[d].Sessions
		sum.Minutes += h[d].Minutes
	}
	return sum
}

func sessions(n int) string {
	if n == 1 {
		return "1 session"
	}
	return fmt.Sprintf("%d sessions", n)
}

func hoursMinutes(minutes int) string {
	if minutes < 60 {
		return fmt.Sprintf("%dm", minutes)
	}
	return fmt.Sprintf("%dh %dm", minutes/60, minutes%60)
}
