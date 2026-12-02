package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var thursday = time.Date(2026, 12, 3, 9, 30, 0, 0, time.Local)

func fixture(t *testing.T) model {
	h := History{}
	for i, n := range []int{3, 0, 5, 1, 7, 2, 0, 4, 6, 2, 0, 0, 3, 8, 1, 4} {
		for range n {
			h.Add(Session{End: DateOf(thursday).AddDays(-i).Time().Add(8 * time.Hour), Minutes: 25})
		}
	}
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return newModel(classic, s, h, Settings{}, func() time.Time { return thursday })
}

func send(m model, msgs ...tea.Msg) model {
	for _, msg := range msgs {
		next, _ := m.Update(msg)
		m = next.(model)
	}
	return m
}

func press(keys ...string) []tea.Msg {
	var msgs []tea.Msg
	for _, k := range keys {
		code := []rune(k)[0]
		switch k {
		case "space":
			msgs = append(msgs, tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
			continue
		case "esc":
			code = tea.KeyEscape
		case "enter":
			code = tea.KeyEnter
		case "tab":
			code = tea.KeyTab
		case "left":
			code = tea.KeyLeft
		case "down":
			code = tea.KeyDown
		}
		text := ""
		if len(k) == 1 {
			text = k
		}
		msgs = append(msgs, tea.KeyPressMsg{Code: code, Text: text})
	}
	return msgs
}

func frame(m model, w, h int) string {
	m = send(m, tea.WindowSizeMsg{Width: w, Height: h})
	return m.View().Content
}

func TestFramesFitTheWindow(t *testing.T) {
	base := fixture(t)
	states := map[string]model{
		"ready":   base,
		"running": send(base, append(press("space"), tickMsg(thursday.Add(7*time.Minute+12*time.Second)))...),
		"week":    send(base, press("v", "left")...),
		"help":    send(base, press("?")...),
		"themes":  send(base, press("t", "down", "down")...),
	}
	for name, m := range states {
		for _, size := range [][2]int{{120, 32}, {80, 24}, {62, 19}, {50, 40}, {40, 12}, {20, 6}} {
			w, h := size[0], size[1]
			lines := strings.Split(frame(m, w, h), "\n")
			if len(lines) > h {
				t.Errorf("%s %dx%d: %d lines", name, w, h, len(lines))
			}
			for i, l := range lines {
				if lipgloss.Width(l) > w {
					t.Errorf("%s %dx%d: line %d is %d wide", name, w, h, i, lipgloss.Width(l))
				}
			}
		}
	}
}

func TestFinishingFocusRecordsASession(t *testing.T) {
	m := send(fixture(t), press("space")...)
	before := m.history[DateOf(thursday)].Sessions
	m = send(m, tickMsg(thursday.Add(25*time.Minute)))
	if got := m.history[DateOf(thursday)].Sessions; got != before+1 {
		t.Fatalf("sessions today: got %d, want %d", got, before+1)
	}
	if m.timer.Phase != ShortBreak || m.timer.State != Ready {
		t.Fatalf("after focus: phase %v state %v, want a ready short break", m.timer.Phase, m.timer.State)
	}
	h, _ := m.store.LoadHistory()
	if h[DateOf(thursday)].Sessions != 0 {
		t.Fatal("the append runs as a command, so it should not have happened inside Update")
	}
}

func TestSkippedFocusIsNotRecorded(t *testing.T) {
	m := send(fixture(t), press("space", "n")...)
	m = send(m, tickMsg(thursday.Add(time.Hour)))
	if got := m.history[DateOf(thursday)].Sessions; got != 3 {
		t.Fatalf("sessions today: got %d, want the fixture's 3", got)
	}
}

func TestCursorNeverPassesToday(t *testing.T) {
	m := send(fixture(t), press("l", "l", "j", "]")...)
	if m.cursor != DateOf(thursday) {
		t.Fatalf("cursor moved into the future: %v", m.cursor)
	}
	m = send(m, press("h", "k", "[")...)
	if want := DateOf(thursday).AddDays(-8).AddMonths(-1); m.cursor != want {
		t.Fatalf("cursor %v, want %v", m.cursor, want)
	}
}

func TestThemePickerPreviewsAndCancels(t *testing.T) {
	m := send(fixture(t), press("t", "down", "down")...)
	if m.themes[m.theme].Name != "catppuccin latte" {
		t.Fatalf("preview theme %q", m.themes[m.theme].Name)
	}
	m = send(m, press("esc")...)
	if m.themes[m.theme].Name != "monochrome" || m.popup != noPopup {
		t.Fatalf("esc should restore monochrome, got %q", m.themes[m.theme].Name)
	}
}

// KAMATIS_SNAPSHOTS=dir go test -run Snapshots writes plain text frames to look at.
func TestSnapshots(t *testing.T) {
	dir := os.Getenv("KAMATIS_SNAPSHOTS")
	if dir == "" {
		t.Skip("set KAMATIS_SNAPSHOTS to write frames")
	}
	base := fixture(t)
	running := send(base, append(press("space"), tickMsg(thursday.Add(7*time.Minute+12*time.Second)))...)
	shots := []struct {
		name string
		m    model
		w, h int
	}{
		{"ready-100x24", base, 100, 24},
		{"running-80x24", running, 80, 24},
		{"paused-80x24", send(running, press("space")...), 80, 24},
		{"week-80x24", send(base, press("v", "up")...), 80, 24},
		{"history-focus-80x24", send(base, press("2", "h", "h")...), 80, 24},
		{"help-80x24", send(base, press("?")...), 80, 24},
		{"themes-80x24", send(base, press("t", "down")...), 80, 24},
		{"narrow-50x34", running, 50, 34},
		{"short-80x14", running, 80, 14},
		{"tiny-40x12", running, 40, 12},
	}
	for _, s := range shots {
		out := ansi.Strip(frame(s.m, s.w, s.h))
		path := fmt.Sprintf("%s/%s.txt", dir, s.name)
		if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
