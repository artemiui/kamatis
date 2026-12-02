package main

import (
	"fmt"
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	sideWidth    = 28
	wideWidth    = 62
	historyBox   = 13
	todayBox     = 5
	timerMinimum = 10
)

func (m model) View() tea.View {
	th := m.themes[m.theme]
	v := tea.NewView(m.render(th))
	v.AltScreen = true
	v.WindowTitle = m.title()
	if th.Bg != nil {
		v.BackgroundColor, v.ForegroundColor = th.Bg, th.Fg
	}
	if m.terminal {
		v.ProgressBar = m.progressBar()
	}
	return v
}

func (m model) title() string {
	left := clock(m.timer.Remaining(m.now))
	switch m.timer.State {
	case Running:
		return left + " · " + m.timer.Phase.String()
	case Paused:
		return left + " · paused"
	}
	return "kamatis"
}

func (m model) progressBar() *tea.ProgressBar {
	pct := int(m.timer.Progress(m.now) * 100)
	switch m.timer.State {
	case Running:
		return tea.NewProgressBar(tea.ProgressBarDefault, pct)
	case Paused:
		return tea.NewProgressBar(tea.ProgressBarWarning, pct)
	}
	return nil
}

func (m model) render(th Theme) string {
	w, h := m.width, m.height
	if w < 30 || h < 10 {
		return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, ink(th.Muted, ansi.Truncate("window too small", w, "")))
	}
	body := m.stacked(th, w, h-1)
	if w >= wideWidth {
		body = lipgloss.JoinHorizontal(lipgloss.Top, m.timerBox(th, w-sideWidth, h-1), m.side(th, h-1))
	}
	frame := body + "\n" + m.keybar(th, w)
	switch m.popup {
	case helpPopup:
		return overlay(frame, m.helpBox(th), w, h)
	case themePopup:
		return overlay(frame, m.themeBox(th), w, h)
	}
	return frame
}

func (m model) side(th Theme, h int) string {
	switch {
	case h >= historyBox+todayBox:
		return m.historyBox(th, sideWidth, h-todayBox) + "\n" + m.todayBox(th, sideWidth, todayBox)
	case h >= historyBox:
		return m.historyBox(th, sideWidth, h)
	}
	return m.todayBox(th, sideWidth, h)
}

// stacked is the narrow layout: the timer on top and whichever other panels
// still fit below it.
func (m model) stacked(th Theme, w, h int) string {
	switch {
	case h >= timerMinimum+historyBox+todayBox:
		return strings.Join([]string{
			m.timerBox(th, w, h-historyBox-todayBox),
			m.historyBox(th, w, historyBox),
			m.todayBox(th, w, todayBox),
		}, "\n")
	case h >= timerMinimum+historyBox:
		return m.timerBox(th, w, h-historyBox) + "\n" + m.historyBox(th, w, historyBox)
	}
	return m.timerBox(th, w, h)
}

func ink(c color.Color, s string) string {
	return lipgloss.NewStyle().Foreground(c).Render(s)
}

func center(s string, width int) string {
	return strings.Repeat(" ", max((width-lipgloss.Width(s))/2, 0)) + s
}

// box draws a lazygit style panel with its title set into the top border.
func box(th Theme, title string, lines []string, w, h int, active bool) string {
	edge := th.Muted
	if active {
		edge = th.Accent
	}
	line := lipgloss.NewStyle().Foreground(edge)
	inner := w - 4
	title = ansi.Truncate(title, w-3, "")
	rows := []string{line.Render("╭─") + line.Bold(active).Render(title) + line.Render(strings.Repeat("─", w-3-lipgloss.Width(title))+"╮")}
	for i := range h - 2 {
		s := ""
		if i < len(lines) {
			s = ansi.Truncate(lines[i], inner, "")
		}
		rows = append(rows, line.Render("│")+" "+s+strings.Repeat(" ", inner-lipgloss.Width(s))+" "+line.Render("│"))
	}
	rows = append(rows, line.Render("╰"+strings.Repeat("─", w-2)+"╯"))
	return strings.Join(rows, "\n")
}

func (m model) timerBox(th Theme, w, h int) string {
	return box(th, "[1] timer", m.timerLines(th, w-4, h-2), w, h, m.focus == timerPanel)
}

// timerLines pins the digits' left edge to where 00:00 would start, so the
// countdown doesn't wobble as glyph widths change.
func (m model) timerLines(th Theme, width, height int) []string {
	t := m.timer
	text := clock(t.Remaining(m.now))
	tone := th.Focus
	if t.Phase != Focus {
		tone = th.Rest
	}
	if t.State == Paused {
		tone = th.Muted
	}
	digits := renderSlant(text)
	span := len(renderSlant(strings.Map(func(r rune) rune {
		if r == ':' {
			return r
		}
		return '0'
	}, text))[0])
	if span > width {
		digits, span = []string{text}, len(text)
	}
	block := max(span, min(width, 20))
	indent := strings.Repeat(" ", (width-block)/2)
	style := lipgloss.NewStyle().Foreground(tone).Bold(len(digits) == 1)
	var lines []string
	for _, d := range digits {
		lines = append(lines, indent+style.Render(d))
	}
	if height > len(digits)+2 {
		lines = append(lines, "")
	}
	lines = append(lines, indent+m.status(th, tone), indent+m.bar(th, tone, block))
	return append(make([]string, max((height-len(lines))/2, 0)), lines...)
}

func (m model) status(th Theme, tone color.Color) string {
	t := m.timer
	s := ink(tone, t.Phase.String())
	if t.Phase == Focus {
		s += ink(th.Muted, fmt.Sprintf(" · %d of %d", t.Round, t.Plan.Every))
	}
	switch t.State {
	case Ready:
		s += ink(th.Muted, " · ready")
	case Paused:
		s += ink(th.Muted, " · paused")
	}
	return s
}

func (m model) bar(th Theme, tone color.Color, width int) string {
	p := m.timer.Progress(m.now)
	pct := fmt.Sprintf(" %3d%%", int(p*100))
	n := width - len(pct)
	fill := min(max(int(p*float64(n)+0.5), 0), n)
	return ink(tone, strings.Repeat("━", fill)) + ink(th.Muted, strings.Repeat("─", n-fill)+pct)
}

func (m model) historyBox(th Theme, w, h int) string {
	active := m.focus == historyPanel
	lines := m.monthLines(th, w-4, active)
	if m.week {
		lines = m.weekLines(th, w-4, active)
	}
	return box(th, "[2] history", lines, w, h, active)
}

func (m model) monthLines(th Theme, width int, active bool) []string {
	c, today := m.cursor, DateOf(m.now)
	offset := (int(Date{c.Year, c.Month, 1}.Time().Weekday()) + 6) % 7
	last := daysIn(c.Year, c.Month)
	lines := []string{
		center(m.pager(th, fmt.Sprintf("%s %d", strings.ToLower(c.Month.String()), c.Year)), width),
		center(ink(th.Muted, " m  t  w  t  f  s  s "), width),
	}
	for row := range 6 {
		var b strings.Builder
		for col := range 7 {
			day := row*7 + col - offset + 1
			if day < 1 || day > last {
				b.WriteString("   ")
				continue
			}
			b.WriteString(m.cell(th, Date{c.Year, c.Month, day}, today, active))
		}
		lines = append(lines, center(b.String(), width))
	}
	return append(lines, "", center(m.detail(th), width), center(m.legend(th), width))
}

func (m model) weekLines(th Theme, width int, active bool) []string {
	start, today := m.cursor.Monday(), DateOf(m.now)
	end := start.AddDays(6)
	label := start.Short() + " – " + end.Short()
	if start.Month == end.Month {
		label = fmt.Sprintf("%s – %d", start.Short(), end.Day)
	}
	lines := []string{center(m.pager(th, label), width)}
	room := width - 9
	for i := range 7 {
		d := start.AddDays(i)
		row := " "
		if d == m.cursor {
			row = ink(edge(th, active), "›")
		}
		n := m.history[d].Sessions
		switch {
		case today.Before(d):
			row += ink(th.Faint, d.Weekday())
		case n == 0:
			row += ink(th.Fg, d.Weekday()) + "  " + ink(th.Muted, "·")
		default:
			bar := min(n, room)
			row += ink(th.Fg, d.Weekday()) + "  " + ink(level(th, n), strings.Repeat("■", bar)) +
				strings.Repeat(" ", room-bar) + ink(th.Fg, fmt.Sprintf(" %2d", n))
		}
		lines = append(lines, row)
	}
	return append(lines, "", center(m.detail(th), width), center(m.legend(th), width))
}

func (m model) pager(th Theme, label string) string {
	return ink(th.Muted, "‹  ") + ink(th.Fg, label) + ink(th.Muted, "  ›")
}

func edge(th Theme, active bool) color.Color {
	if active {
		return th.Accent
	}
	return th.Muted
}

func (m model) cell(th Theme, d, today Date, active bool) string {
	glyph := ink(th.Faint, "·")
	if n := m.history[d].Sessions; n > 0 {
		glyph = ink(level(th, n), "■")
	} else if !today.Before(d) {
		glyph = ink(th.Muted, "·")
	}
	if d != m.cursor {
		return " " + glyph + " "
	}
	return ink(edge(th, active), "[") + glyph + ink(edge(th, active), "]")
}

func level(th Theme, n int) color.Color {
	switch {
	case n >= 6:
		return th.Heat[3]
	case n >= 4:
		return th.Heat[2]
	case n >= 2:
		return th.Heat[1]
	}
	return th.Heat[0]
}

func (m model) detail(th Theme) string {
	d := m.cursor
	return ink(th.Fg, d.Weekday()+" "+d.Short()) + ink(th.Muted, " · "+sessions(m.history[d].Sessions))
}

func (m model) legend(th Theme) string {
	s := ink(th.Muted, "less ·")
	for _, c := range th.Heat {
		s += " " + ink(c, "■")
	}
	return s + ink(th.Muted, " more")
}

func (m model) todayBox(th Theme, w, h int) string {
	today := DateOf(m.now)
	day := m.history[today]
	week := m.history.Total(today.Monday(), today)
	word := " sessions · "
	if day.Sessions == 1 {
		word = " session · "
	}
	lines := []string{
		ink(th.Fg, fmt.Sprint(day.Sessions)) + ink(th.Muted, word) + ink(th.Fg, hoursMinutes(day.Minutes)),
		ink(th.Fg, fmt.Sprint(m.history.Streak(today))) + ink(th.Muted, " day streak"),
		ink(th.Fg, fmt.Sprint(week.Sessions)) + ink(th.Muted, " this week"),
	}
	return box(th, "today", lines, w, h, false)
}

type hint struct{ key, label string }

func (m model) hints() []hint {
	if m.focus == historyPanel {
		if m.week {
			return []hint{{"↑↓", "day"}, {"←→", "week"}, {"v", "month view"}, {".", "today"}, {"?", "keys"}, {"q", "quit"}}
		}
		return []hint{{"←→", "day"}, {"↑↓", "week"}, {"[ ]", "month"}, {"v", "week view"}, {".", "today"}, {"?", "keys"}, {"q", "quit"}}
	}
	action := [...]string{Ready: "start", Running: "pause", Paused: "resume"}[m.timer.State]
	return []hint{{"space", action}, {"r", "reset"}, {"n", "skip"}, {"t", "theme"}, {"?", "keys"}, {"q", "quit"}}
}

func (m model) keybar(th Theme, width int) string {
	right := ink(th.Muted, "kamatis ")
	if m.err != nil {
		right = ink(th.Focus, "couldn't save: "+m.err.Error()+" ")
	}
	left := ""
	for _, h := range m.hints() {
		next := left + "  " + ink(th.Accent, h.key) + " " + ink(th.Muted, h.label)
		if lipgloss.Width(next) > width {
			break
		}
		left = next
	}
	left = strings.TrimPrefix(left, " ")
	if gap := width - lipgloss.Width(left) - lipgloss.Width(right); gap > 0 {
		return left + strings.Repeat(" ", gap) + right
	}
	return left
}

func (m model) helpBox(th Theme) string {
	group := func(s string) string { return ink(th.Accent, s) }
	row := func(k, l string) string { return ink(th.Fg, fmt.Sprintf("%-9s", k)) + ink(th.Muted, l) }
	return popupBox(th, "keys", []string{
		group("timer"),
		row("space", "start · pause · resume"),
		row("r", "reset this phase"),
		row("n", "skip to the next phase"),
		"",
		group("history"),
		row("← → ↑ ↓", "move between days"),
		row("h j k l", "the same, vim style"),
		row("[ ]", "previous · next month"),
		row("v", "month · week view"),
		row(".", "back to today"),
		"",
		group("general"),
		row("1 2 tab", "switch panel"),
		row("t", "pick a theme"),
		row("?", "close this"),
		row("q", "quit"),
	})
}

func (m model) themeBox(th Theme) string {
	var lines []string
	for i, t := range m.themes {
		if i == m.theme {
			lines = append(lines, ink(th.Accent, "› "+t.Name))
		} else {
			lines = append(lines, ink(th.Fg, "  "+t.Name))
		}
	}
	return popupBox(th, "theme", append(lines, "", ink(th.Muted, "↑↓ preview · enter keep · esc cancel")))
}

func popupBox(th Theme, title string, lines []string) string {
	w := lipgloss.Width(title) + 4
	for _, l := range lines {
		w = max(w, lipgloss.Width(l)+4)
	}
	return box(th, title, lines, w, len(lines)+2, true)
}

func overlay(base, top string, w, h int) string {
	x := max((w-lipgloss.Width(top))/2, 0)
	y := max((h-lipgloss.Height(top))/2, 0)
	layers := lipgloss.NewCompositor(lipgloss.NewLayer(base), lipgloss.NewLayer(top).X(x).Y(y).Z(1))
	return lipgloss.NewCanvas(w, h).Compose(layers).Render()
}
