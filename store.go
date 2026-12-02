package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Store keeps kamatis data in one folder: sessions.jsonl gets a line per
// finished focus session, and settings.json remembers the theme and view.
type Store struct {
	dir string
}

type Settings struct {
	Theme string `json:"theme"`
	View  string `json:"view"`
}

func OpenStore(dir string) (Store, error) {
	return Store{dir}, os.MkdirAll(dir, 0o755)
}

func DefaultDir() (string, error) {
	base, err := os.UserConfigDir()
	return filepath.Join(base, "kamatis"), err
}

func (s Store) sessionsPath() string { return filepath.Join(s.dir, "sessions.jsonl") }
func (s Store) settingsPath() string { return filepath.Join(s.dir, "settings.json") }

// LoadHistory skips lines it can't parse rather than refusing to start.
func (s Store) LoadHistory() (History, error) {
	h := History{}
	f, err := os.Open(s.sessionsPath())
	if errors.Is(err, fs.ErrNotExist) {
		return h, nil
	}
	if err != nil {
		return h, err
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		var sess Session
		if json.Unmarshal(lines.Bytes(), &sess) == nil && !sess.End.IsZero() {
			h.Add(sess)
		}
	}
	return h, lines.Err()
}

func (s Store) Append(sess Session) error {
	line, err := json.Marshal(sess)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(s.sessionsPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(append(line, '\n'))
	return errors.Join(err, f.Close())
}

func (s Store) LoadSettings() Settings {
	var set Settings
	if b, err := os.ReadFile(s.settingsPath()); err == nil {
		_ = json.Unmarshal(b, &set)
	}
	return set
}

func (s Store) SaveSettings(set Settings) error {
	b, err := json.MarshalIndent(set, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.settingsPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.settingsPath())
}
