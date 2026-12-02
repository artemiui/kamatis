package main

import (
	"fmt"
	"time"
)

type Phase int

const (
	Focus Phase = iota
	ShortBreak
	LongBreak
)

func (p Phase) String() string {
	return [...]string{"focus", "short break", "long break"}[p]
}

type Plan struct {
	Focus, Short, Long time.Duration
	Every              int
}

func (p Plan) Length(ph Phase) time.Duration {
	return [...]time.Duration{p.Focus, p.Short, p.Long}[ph]
}

type State int

const (
	Ready State = iota
	Running
	Paused
)

// Timer counts down one phase at a time. Round is the focus session's place
// in the current cycle, from 1 to Plan.Every.
type Timer struct {
	Plan   Plan
	Phase  Phase
	Round  int
	State  State
	left   time.Duration
	endsAt time.Time
}

func NewTimer(p Plan) Timer {
	return Timer{Plan: p, Round: 1, left: p.Focus}
}

func (t Timer) Remaining(now time.Time) time.Duration {
	if t.State == Running {
		return max(t.endsAt.Sub(now), 0)
	}
	return t.left
}

func (t Timer) Progress(now time.Time) float64 {
	return 1 - float64(t.Remaining(now))/float64(t.Plan.Length(t.Phase))
}

func (t Timer) Finished(now time.Time) bool {
	return t.State == Running && !now.Before(t.endsAt)
}

func (t *Timer) Toggle(now time.Time) {
	if t.State == Running {
		t.left = t.Remaining(now)
		t.State = Paused
		return
	}
	t.endsAt = now.Add(t.left)
	t.State = Running
}

func (t *Timer) Reset() {
	t.State = Ready
	t.left = t.Plan.Length(t.Phase)
}

func (t *Timer) Next() {
	switch t.Phase {
	case Focus:
		t.Phase = ShortBreak
		if t.Round >= t.Plan.Every {
			t.Phase = LongBreak
		}
	case ShortBreak:
		t.Phase = Focus
		t.Round++
	case LongBreak:
		t.Phase = Focus
		t.Round = 1
	}
	t.Reset()
}

// clock shows whole seconds rounded up, so a fresh 25 minute timer reads
// 25:00 and 00:00 never shows while time is left.
func clock(d time.Duration) string {
	s := int((d + time.Second - 1) / time.Second)
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}
