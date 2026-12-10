// Package store keeps Inkwell's settings and best runs in one JSON file,
// and the paintings in a folder beside it.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Result is one finished run.
type Result struct {
	Score   int    `json:"score"`
	Page    int    `json:"page"`    // the page reached
	Kills   int    `json:"kills"`   // creatures painted out
	Seconds int    `json:"seconds"` // time played
	Won     bool   `json:"won"`
	Daily   bool   `json:"daily"` // the daily run
	Date    string `json:"date"`  // YYYY-MM-DD it was played
	Seed    uint64 `json:"seed"`
	Title   string `json:"title,omitempty"` // the painting's title
	File    string `json:"file,omitempty"`  // the painting's file name, in Paintings
}

// Data is everything that is saved.
type Data struct {
	Version    int     `json:"version"`
	Volume     float64 `json:"volume"` // 0 to 1
	Muted      bool    `json:"muted"`
	NoMusic    bool    `json:"noMusic"`
	Fullscreen bool    `json:"fullscreen"`
	Width      int     `json:"width,omitempty"`
	Height     int     `json:"height,omitempty"`
	SeenHelp   bool    `json:"seenHelp"`
	// Controls maps each action to up to two keys or mouse buttons, by name.
	// Missing actions use the defaults.
	Controls map[string][]string `json:"controls,omitempty"`
	Runs     int                 `json:"runs"`  // runs finished
	Best     []Result            `json:"best"`  // the ten best, best first
	Daily    []Result            `json:"daily"` // the best daily run of each recent day
}

const version = 1

// Keep is how many best runs and daily results are kept.
const Keep = 10

// Store is the saved data and where it lives.
type Store struct {
	Data
	path string
}

// Path returns where the file is kept. INKWELL_DATA overrides the folder.
func Path() (string, error) {
	if dir := os.Getenv("INKWELL_DATA"); dir != "" {
		return filepath.Join(dir, "inkwell.json"), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Inkwell", "inkwell.json"), nil
}

// Paintings is the folder the run paintings are saved in, or "" if this
// store never saves.
func (s *Store) Paintings() string {
	if s.path == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(s.path), "paintings")
}

// Defaults are the settings of a first start.
func Defaults() Data { return Data{Version: version, Volume: 0.8} }

// Fresh returns a store with default settings that saves to path ("" never saves).
func Fresh(path string) *Store { return &Store{path: path, Data: Defaults()} }

// Open reads the file. It always returns a usable store. A damaged file is
// set aside, not deleted, and the error says so in plain words.
func Open(path string) (*Store, error) {
	s := Fresh(path)
	if path == "" {
		return s, nil
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		s.path = ""
		return s, fmt.Errorf("Your saved runs can't be read, so nothing will be saved this time.")
	}
	if err := json.Unmarshal(raw, &s.Data); err != nil {
		s = Fresh(path)
		if os.Rename(path, path+".damaged") != nil {
			s.path = ""
		}
		return s, fmt.Errorf("Your saved runs were damaged, so Inkwell is starting fresh. The old file was kept beside the new one.")
	}
	if s.Version > version {
		s.path = ""
		return s, fmt.Errorf("Your saved runs are from a newer Inkwell. They won't be changed.")
	}
	s.tidy()
	return s, nil
}

func (s *Store) tidy() {
	s.Version = version
	if s.Volume != s.Volume || s.Volume < 0 || s.Volume > 1 {
		s.Volume = 0.8
	}
	if s.Width < 0 || s.Height < 0 || s.Width > 20000 || s.Height > 20000 {
		s.Width, s.Height = 0, 0
	}
	sortResults(s.Best)
	if len(s.Best) > Keep {
		s.Best = s.Best[:Keep]
	}
	if len(s.Daily) > Keep {
		s.Daily = s.Daily[len(s.Daily)-Keep:]
	}
	if s.Runs < len(s.Best) {
		s.Runs = len(s.Best)
	}
}

func sortResults(r []Result) {
	sort.SliceStable(r, func(i, j int) bool { return r[i].Score > r[j].Score })
}

// Add records a finished run and returns its place among the best (1 is the
// best ever), or 0 if it didn't make the list.
func (s *Store) Add(r Result) int {
	s.Runs++
	if r.Daily {
		found := false
		for i := range s.Daily {
			if s.Daily[i].Date == r.Date {
				found = true
				if r.Score > s.Daily[i].Score {
					s.Daily[i] = r
				}
			}
		}
		if !found {
			s.Daily = append(s.Daily, r)
			if len(s.Daily) > Keep {
				s.Daily = s.Daily[1:]
			}
		}
	}
	place := 0
	for i, b := range s.Best {
		if r.Score > b.Score {
			place = i + 1
			break
		}
	}
	if place == 0 && len(s.Best) < Keep {
		place = len(s.Best) + 1
	}
	if place == 0 {
		return 0
	}
	s.Best = append(s.Best, Result{})
	copy(s.Best[place:], s.Best[place-1:])
	s.Best[place-1] = r
	if len(s.Best) > Keep {
		s.Best = s.Best[:Keep]
	}
	return place
}

// DailyBest is the best daily run played on date, if any.
func (s *Store) DailyBest(date string) (Result, bool) {
	for _, d := range s.Daily {
		if d.Date == date {
			return d, true
		}
	}
	return Result{}, false
}

// Save writes the file. It writes a new file and swaps it in, so a crash
// can't leave half a file behind.
func (s *Store) Save() error {
	if s.path == "" {
		return nil
	}
	raw, err := json.MarshalIndent(s.Data, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".new"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Today is the date in the form results use.
func Today(t time.Time) string { return t.Format("2006-01-02") }

// DailySeed is the seed of a day's run: the same everywhere.
func DailySeed(date string) uint64 {
	h := fnv.New64a()
	h.Write([]byte("inkwell daily " + date))
	return h.Sum64()
}

// File is where this store saves, or "" if it never does.
func (s *Store) File() string { return s.path }
