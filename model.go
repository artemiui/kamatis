package main

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

type panel int

const (
	timerPanel panel = iota
	historyPanel
)

type popup int

const (
	noPopup popup = iota
	helpPopup
	themePopup
)

type model struct {
	timer   Timer
	history History
	store   Store
	clock   func() time.Time
	now     time.Time

	width, height int
	focus         panel
	popup         popup
	cursor        Date
	week          bool

	themes     []Theme
	theme      int
	savedTheme int

	terminal bool // Windows Terminal, which shows a progress ring on the tab
	err      error
}

type tickMsg time.Time

type savedMsg struct{ err error }

func newModel(plan Plan, store Store, history History, set Settings, clock func() time.Time) model {
	now := clock()
	m := model{
		timer:   NewTimer(plan),
		history: history,
		store:   store,
		clock:   clock,
		now:     now,
		cursor:  DateOf(now),
		week:    set.View == "week",
		themes:  themes(true),
	}
	for i, t := range m.themes {
		if t.Name == set.Theme {
			m.theme = i
		}
	}
	m.savedTheme = m.theme
	return m
}

func tick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Init() tea.Cmd {
	return tea.Batch(tick(), tea.RequestBackgroundColor)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.BackgroundColorMsg:
		m.themes[0] = monochrome(msg.IsDark())
	case tickMsg:
		return m.tick(time.Time(msg))
	case savedMsg:
		m.err = msg.err
	case tea.KeyPressMsg:
		m.setNow(m.clock())
		return m.key(msg.String())
	}
	return m, nil
}

// setNow moves the clock forward. A cursor parked on today follows it past
// midnight.
func (m *model) setNow(now time.Time) {
	if m.cursor == DateOf(m.now) {
		m.cursor = DateOf(now)
	}
	m.now = now
}

func (m model) tick(now time.Time) (tea.Model, tea.Cmd) {
	m.setNow(now)
	if !m.timer.Finished(now) {
		return m, tick()
	}
	done, end := m.timer.Phase, m.timer.endsAt
	m.timer.Next()
	cmds := []tea.Cmd{tick(), tea.Raw("\a"), announce(done, m.timer.Phase)}
	if done == Focus {
		s := Session{End: end, Minutes: int(m.timer.Plan.Focus / time.Minute)}
		m.history.Add(s)
		cmds = append(cmds, m.save(func() error { return m.store.Append(s) }))
	}
	return m, tea.Batch(cmds...)
}

func announce(done, next Phase) tea.Cmd {
	body := "break over · ready to focus"
	if done == Focus {
		body = "focus done · take a " + next.String()
	}
	return func() tea.Msg {
		_ = notify("kamatis", body)
		return nil
	}
}

func (m model) save(write func() error) tea.Cmd {
	return func() tea.Msg { return savedMsg{write()} }
}

func (m model) saveSettings() tea.Cmd {
	set := Settings{Theme: m.themes[m.theme].Name, View: "month"}
	if m.week {
		set.View = "week"
	}
	return m.save(func() error { return m.store.SaveSettings(set) })
}

func (m model) key(k string) (tea.Model, tea.Cmd) {
	if k == "ctrl+c" {
		return m, tea.Quit
	}
	switch m.popup {
	case helpPopup:
		switch k {
		case "?", "esc", "q", "enter":
			m.popup = noPopup
		}
		return m, nil
	case themePopup:
		return m.themeKey(k)
	}
	switch k {
	case "q":
		return m, tea.Quit
	case "space":
		m.timer.Toggle(m.now)
	case "r":
		m.timer.Reset()
	case "n":
		m.timer.Next()
	case "t":
		m.popup, m.savedTheme = themePopup, m.theme
	case "?":
		m.popup = helpPopup
	case "1":
		m.focus = timerPanel
	case "2":
		m.focus = historyPanel
	case "tab", "shift+tab":
		m.focus = 1 - m.focus
	case "v":
		m.week, m.focus = !m.week, historyPanel
		return m, m.saveSettings()
	default:
		if c, ok := m.move(k); ok {
			m.cursor, m.focus = c, historyPanel
		}
	}
	return m, nil
}

// move maps a key to the day it selects. The month grid moves by day across
// and by week down. The week list moves by day down and by week across.
func (m model) move(k string) (Date, bool) {
	c, today := m.cursor, DateOf(m.now)
	across, down, page := 1, 7, func(n int) Date { return c.AddMonths(n) }
	if m.week {
		across, down, page = 7, 1, func(n int) Date { return c.AddDays(7 * n) }
	}
	switch k {
	case "left", "h":
		c = c.AddDays(-across)
	case "right", "l":
		c = c.AddDays(across)
	case "up", "k":
		c = c.AddDays(-down)
	case "down", "j":
		c = c.AddDays(down)
	case "[":
		c = page(-1)
	case "]":
		c = page(1)
	case ".":
		c = today
	default:
		return c, false
	}
	if today.Before(c) {
		c = today
	}
	return c, true
}

func (m model) themeKey(k string) (tea.Model, tea.Cmd) {
	n := len(m.themes)
	switch k {
	case "up", "k":
		m.theme = (m.theme + n - 1) % n
	case "down", "j", "t":
		m.theme = (m.theme + 1) % n
	case "enter", "space":
		m.popup = noPopup
		return m, m.saveSettings()
	case "esc", "q":
		m.popup, m.theme = noPopup, m.savedTheme
	}
	return m, nil
}
