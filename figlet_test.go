package main

import (
	"strings"
	"testing"
)

// The expected text is patorjk.com's taag output for "12:00" in slant.
func TestSlantMatchesFiglet(t *testing.T) {
	want := strings.Join([]string{
		`   ______     ____  ____ `,
		`  <  /__ \ _ / __ \/ __ \`,
		`  / /__/ /(_) / / / / / /`,
		` / // __/_ / /_/ / /_/ / `,
		`/_//____(_)\____/\____/  `,
	}, "\n")
	got := strings.Join(renderSlant("12:00"), "\n")
	if trim(got) != trim(want) {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func trim(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n")
}
