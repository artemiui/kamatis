package main

import (
	"testing"
	"time"
)

var classic = Plan{Focus: 25 * time.Minute, Short: 5 * time.Minute, Long: 15 * time.Minute, Every: 4}

func TestCycleEndsInLongBreak(t *testing.T) {
	tm := NewTimer(classic)
	var got []string
	for range 9 {
		got = append(got, tm.Phase.String())
		tm.Next()
	}
	want := []string{"focus", "short break", "focus", "short break", "focus", "short break", "focus", "long break", "focus"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("step %d: got %q, want %q (all: %v)", i, got[i], want[i], got)
		}
	}
	if tm.Round != 1 {
		t.Fatalf("after a long break the cycle restarts at round 1, got %d", tm.Round)
	}
}

func TestPauseKeepsRemainingTime(t *testing.T) {
	start := time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local)
	tm := NewTimer(classic)
	tm.Toggle(start)
	tm.Toggle(start.Add(10 * time.Minute))
	if got := clock(tm.Remaining(start.Add(time.Hour))); got != "15:00" {
		t.Fatalf("paused timer should hold 15:00, got %s", got)
	}
	tm.Toggle(start.Add(time.Hour))
	if tm.Finished(start.Add(time.Hour + 14*time.Minute)) {
		t.Fatal("finished a minute early")
	}
	if !tm.Finished(start.Add(time.Hour + 15*time.Minute)) {
		t.Fatal("not finished after the full 25 minutes of running")
	}
}

func TestClockRoundsUp(t *testing.T) {
	for d, want := range map[time.Duration]string{
		25 * time.Minute:                  "25:00",
		25*time.Minute - time.Millisecond: "25:00",
		time.Millisecond:                  "00:01",
		0:                                 "00:00",
		125 * time.Minute:                 "125:00",
	} {
		if got := clock(d); got != want {
			t.Errorf("clock(%v) = %s, want %s", d, got, want)
		}
	}
}
