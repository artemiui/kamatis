package main

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Theme colors by role. Bg is nil for monochrome, which keeps the terminal's
// own background. Faint sits halfway between the background and Muted, for
// days still ahead.
type Theme struct {
	Name                                      string
	Bg, Fg, Muted, Faint, Accent, Focus, Rest color.Color
	Heat                                      [4]color.Color
}

func newTheme(name, bg, fg, muted, accent, focus, rest string) Theme {
	t := Theme{
		Name:   name,
		Bg:     lipgloss.Color(bg),
		Fg:     lipgloss.Color(fg),
		Muted:  lipgloss.Color(muted),
		Accent: lipgloss.Color(accent),
		Focus:  lipgloss.Color(focus),
		Rest:   lipgloss.Color(rest),
	}
	t.Heat = heat(t.Bg, t.Focus)
	t.Faint = lipgloss.Blend1D(3, t.Bg, t.Muted)[1]
	return t
}

// heat fades the focus color in from the background over four steps.
func heat(from, to color.Color) [4]color.Color {
	ramp := lipgloss.Blend1D(6, from, to)
	return [4]color.Color{ramp[2], ramp[3], ramp[4], ramp[5]}
}

func monochrome(dark bool) Theme {
	t := newTheme("monochrome", "#ffffff", "#303030", "#9a9a9a", "#000000", "#101010", "#606060")
	if dark {
		t = newTheme("monochrome", "#121212", "#d0d0d0", "#6e6e6e", "#ffffff", "#f0f0f0", "#a8a8a8")
	}
	t.Bg = nil
	return t
}

func themes(dark bool) []Theme {
	return []Theme{
		monochrome(dark),
		newTheme("catppuccin mocha", "#1e1e2e", "#cdd6f4", "#6c7086", "#cba6f7", "#f38ba8", "#a6e3a1"),
		newTheme("catppuccin latte", "#eff1f5", "#4c4f69", "#9ca0b0", "#8839ef", "#d20f39", "#40a02b"),
		newTheme("gruvbox", "#282828", "#ebdbb2", "#928374", "#fabd2f", "#fb4934", "#b8bb26"),
		newTheme("gruvbox light", "#fbf1c7", "#3c3836", "#928374", "#b57614", "#9d0006", "#79740e"),
		newTheme("nord", "#2e3440", "#d8dee9", "#616e88", "#88c0d0", "#bf616a", "#a3be8c"),
		newTheme("dracula", "#282a36", "#f8f8f2", "#6272a4", "#bd93f9", "#ff5555", "#50fa7b"),
		newTheme("tokyo night", "#1a1b26", "#c0caf5", "#565f89", "#7aa2f7", "#f7768e", "#9ece6a"),
		newTheme("rosé pine", "#191724", "#e0def4", "#6e6a86", "#c4a7e7", "#eb6f92", "#9ccfd8"),
		newTheme("solarized light", "#fdf6e3", "#586e75", "#93a1a1", "#268bd2", "#dc322f", "#859900"),
	}
}
