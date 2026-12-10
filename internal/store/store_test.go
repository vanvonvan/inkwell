package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFreshAndSaved(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "inkwell.json")
	s, err := Open(p)
	if err != nil || s.Volume != 0.8 || s.SeenHelp {
		t.Fatalf("a first start should have defaults: %+v %v", s.Data, err)
	}
	s.SeenHelp, s.Muted, s.Volume = true, true, 0.5
	s.Add(Result{Score: 3020, Page: 3, Kills: 20})
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(p)
	if err != nil || !s2.SeenHelp || !s2.Muted || s2.Volume != 0.5 || len(s2.Best) != 1 || s2.Runs != 1 {
		t.Fatalf("settings should come back: %+v %v", s2.Data, err)
	}
	if _, err := os.Stat(p + ".new"); err == nil {
		t.Fatal("no temporary file should be left")
	}
}

func TestDamagedFileIsKept(t *testing.T) {
	p := filepath.Join(t.TempDir(), "inkwell.json")
	os.WriteFile(p, []byte("{not json"), 0o644)
	s, err := Open(p)
	if err == nil || s.Volume != 0.8 {
		t.Fatal("a damaged file should give defaults and say so")
	}
	if _, err := os.Stat(p + ".damaged"); err != nil {
		t.Fatal("the damaged file should be set aside")
	}
}

func TestNewerFileIsLeftAlone(t *testing.T) {
	p := filepath.Join(t.TempDir(), "inkwell.json")
	os.WriteFile(p, []byte(`{"version": 99, "volume": 0.3}`), 0o644)
	s, err := Open(p)
	if err == nil {
		t.Fatal("should warn about a newer file")
	}
	s.Save()
	raw, _ := os.ReadFile(p)
	if string(raw) != `{"version": 99, "volume": 0.3}` {
		t.Fatal("a newer file must not be overwritten")
	}
}

func TestTidy(t *testing.T) {
	p := filepath.Join(t.TempDir(), "inkwell.json")
	os.WriteFile(p, []byte(`{"version": 1, "volume": 7, "width": -5, "best": [{"score": 1}, {"score": 9}]}`), 0o644)
	s, _ := Open(p)
	if s.Volume != 0.8 || s.Width != 0 || s.Best[0].Score != 9 {
		t.Fatalf("bad values should be repaired: %+v", s.Data)
	}
}

func TestBestList(t *testing.T) {
	s := Fresh("")
	for i := 1; i <= 12; i++ {
		s.Add(Result{Score: i * 100})
	}
	if len(s.Best) != Keep || s.Best[0].Score != 1200 || s.Best[Keep-1].Score != 300 {
		t.Fatalf("the list should keep the ten best, best first: %v", s.Best)
	}
	if place := s.Add(Result{Score: 50}); place != 0 {
		t.Fatal("a low score doesn't make the list")
	}
	if place := s.Add(Result{Score: 1250}); place != 1 {
		t.Fatalf("a new best is first, got %d", place)
	}
	if place := s.Add(Result{Score: 700}); place < 2 || s.Best[place-1].Score != 700 {
		t.Fatal("a middling score goes in its place")
	}
	if s.Runs != 15 {
		t.Fatalf("every run counts, %d", s.Runs)
	}
}

func TestDaily(t *testing.T) {
	s := Fresh("")
	today := Today(time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC))
	if today != "2026-12-09" {
		t.Fatal(today)
	}
	if DailySeed(today) != DailySeed("2026-12-09") || DailySeed(today) == DailySeed("2026-12-10") {
		t.Fatal("a day's seed is fixed and each day differs")
	}
	if _, ok := s.DailyBest(today); ok {
		t.Fatal("nothing played yet")
	}
	s.Add(Result{Score: 2000, Daily: true, Date: today})
	s.Add(Result{Score: 1000, Daily: true, Date: today})
	s.Add(Result{Score: 3000, Daily: true, Date: today})
	if b, _ := s.DailyBest(today); b.Score != 3000 || len(s.Daily) != 1 {
		t.Fatalf("one entry a day, the best: %v", s.Daily)
	}
	for d := 1; d <= 12; d++ {
		s.Add(Result{Score: d, Daily: true, Date: Today(time.Date(2027, 1, d, 0, 0, 0, 0, time.UTC))})
	}
	if len(s.Daily) != Keep {
		t.Fatal("only recent days are kept")
	}
}

func TestPathFollowsEnv(t *testing.T) {
	d := t.TempDir()
	t.Setenv("INKWELL_DATA", d)
	p, err := Path()
	if err != nil || p != filepath.Join(d, "inkwell.json") {
		t.Fatalf("INKWELL_DATA should choose the folder: %s", p)
	}
}

func TestPaintingsFolder(t *testing.T) {
	p := filepath.Join(t.TempDir(), "inkwell.json")
	if got := Fresh(p).Paintings(); got != filepath.Join(filepath.Dir(p), "paintings") {
		t.Fatalf("paintings in %q", got)
	}
	if Fresh("").Paintings() != "" {
		t.Fatal("a store that never saves has no paintings folder")
	}
}
