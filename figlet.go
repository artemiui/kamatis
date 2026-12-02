package main

import (
	"slices"
	"strings"
)

// Digits and colon from figlet's slant.flf by Glenn Chappell, unmodified.
// The sixth (always blank) row of each glyph is omitted.
var slant = map[rune][]string{
	'0': {`   ____ `, `  / __ \`, ` / / / /`, `/ /_/ / `, `\____/  `},
	'1': {`   ___`, `  <  /`, `  / / `, ` / /  `, `/_/   `},
	'2': {`   ___ `, `  |__ \`, `  __/ /`, ` / __/ `, `/____/ `},
	'3': {`   _____`, `  |__  /`, `   /_ < `, ` ___/ / `, `/____/  `},
	'4': {`   __ __`, `  / // /`, ` / // /_`, `/__  __/`, `  /_/   `},
	'5': {`    ______`, `   / ____/`, `  /___ \  `, ` ____/ /  `, `/_____/   `},
	'6': {`   _____`, `  / ___/`, ` / __ \ `, `/ /_/ / `, `\____/  `},
	'7': {` _____`, `/__  /`, `  / / `, ` / /  `, `/_/   `},
	'8': {`   ____ `, `  ( __ )`, ` / __  |`, `/ /_/ / `, `\____/  `},
	'9': {`   ____ `, `  / __ \`, ` / /_/ /`, ` \__, / `, `/____/  `},
	':': {`     `, `   _ `, `  (_)`, ` _   `, `(_)  `},
}

// renderSlant lays out text the way figlet does for slant: each glyph slides
// left until it touches its neighbour, and touching characters merge under
// figlet's smushing rules 1 to 4.
func renderSlant(text string) []string {
	var rows []string
	for _, ch := range text {
		glyph, ok := slant[ch]
		if !ok {
			continue
		}
		if rows == nil {
			rows = slices.Clone(glyph)
			continue
		}
		n := overlap(rows, glyph)
		for r := range rows {
			line := []byte(rows[r])
			for k := range n {
				col := len(line) - n + k
				if col < 0 {
					continue
				}
				if c, ok := smush(line[col], glyph[r][k]); ok {
					line[col] = c
				} else {
					line[col] = glyph[r][k]
				}
			}
			rows[r] = string(line) + glyph[r][n:]
		}
	}
	return rows
}

func overlap(rows, glyph []string) int {
	best := len(glyph[0])
	for r := range rows {
		left, right := rows[r], glyph[r]
		end := len(strings.TrimRight(left, " "))
		start := len(right) - len(strings.TrimLeft(right, " "))
		amount := len(left) - end + start
		if end > 0 && start < len(right) {
			if _, ok := smush(left[end-1], right[start]); ok {
				amount++
			}
		}
		best = min(best, amount)
	}
	return best
}

const hierarchy = `|/\[]{}()<>`

var classes = []string{"|", `/\`, "[]", "{}", "()", "<>"}

func smush(l, r byte) (byte, bool) {
	switch {
	case l == ' ':
		return r, true
	case r == ' ':
		return l, true
	case l == r:
		return l, true
	case l == '_' && strings.IndexByte(hierarchy, r) >= 0:
		return r, true
	case r == '_' && strings.IndexByte(hierarchy, l) >= 0:
		return l, true
	}
	a, b := class(l), class(r)
	if a >= 0 && b >= 0 && a != b {
		if a > b {
			return l, true
		}
		return r, true
	}
	switch string([]byte{l, r}) {
	case "[]", "][", "{}", "}{", "()", ")(":
		return '|', true
	}
	return 0, false
}

func class(c byte) int {
	return slices.IndexFunc(classes, func(s string) bool { return strings.IndexByte(s, c) >= 0 })
}
