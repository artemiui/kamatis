// kamatis is a pomodoro timer for the terminal with a slant figlet countdown
// and a calendar of finished focus sessions.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
)

func main() {
	focus := flag.Int("focus", 25, "")
	short := flag.Int("short", 5, "")
	long := flag.Int("long", 15, "")
	every := flag.Int("every", 4, "")
	dir, dirErr := DefaultDir()
	flag.Usage = func() { usage(dir) }
	flag.Parse()

	if *focus < 1 || *short < 1 || *long < 1 || *every < 1 {
		fail(fmt.Errorf("every flag needs a whole number of at least 1"))
	}
	if dirErr != nil {
		fail(dirErr)
	}
	store, err := OpenStore(dir)
	if err != nil {
		fail(err)
	}
	history, err := store.LoadHistory()
	if err != nil {
		fail(err)
	}

	plan := Plan{
		Focus: time.Duration(*focus) * time.Minute,
		Short: time.Duration(*short) * time.Minute,
		Long:  time.Duration(*long) * time.Minute,
		Every: *every,
	}
	m := newModel(plan, store, history, store.LoadSettings(), time.Now)
	m.terminal = os.Getenv("WT_SESSION") != ""
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fail(err)
	}
}

func usage(dir string) {
	fmt.Fprintf(os.Stderr, `kamatis · a pomodoro timer for the terminal

usage
  kamatis [--focus 25] [--short 5] [--long 15] [--every 4]

flags
  --focus   minutes of focus                  25
  --short   minutes of a short break           5
  --long    minutes of a long break           15
  --every   focus sessions per long break      4

press ? inside kamatis for every key.
history and settings live in %s
`, dir)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "kamatis:", err)
	os.Exit(1)
}
