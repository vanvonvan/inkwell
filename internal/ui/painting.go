package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/vanvonvan/inkwell/internal/game"
	"github.com/vanvonvan/inkwell/internal/ink"
	"github.com/vanvonvan/inkwell/internal/store"
)

var pigmentNames = [ink.NumPigments]string{"Gold", "Crimson", "Indigo", "Violet", "Viridian", "Sepia"}

// Dominant lists the pigments of a sheet, the most used first.
func Dominant(sh game.Sheet) []ink.Pigment {
	var tot [ink.NumPigments]float64
	for p := range ink.NumPigments {
		for _, v := range sh.Dry[p] {
			tot[p] += float64(v)
		}
	}
	order := []ink.Pigment{0, 1, 2, 3, 4, 5}
	sort.SliceStable(order, func(i, j int) bool { return tot[order[i]] > tot[order[j]] })
	return order
}

// Composite layers a run's pages into one painting: the last page as it
// was, the earlier ones beneath it as faint glazes, the oldest faintest.
func Composite(sheets []game.Sheet) game.Sheet {
	if len(sheets) == 0 {
		return game.Sheet{}
	}
	last := sheets[len(sheets)-1]
	out := game.Sheet{Page: last.Page}
	for p := range ink.NumPigments {
		d := make([]float32, ink.N)
		for i, sh := range sheets {
			if len(sh.Dry[p]) != ink.N {
				continue
			}
			w := float32(1)
			if i < len(sheets)-1 {
				w = 0.18 + 0.22*float32(i+1)/float32(len(sheets))
			}
			for j, v := range sh.Dry[p] {
				d[j] += v * w
			}
		}
		out.Dry[p] = d
	}
	return out
}

// PaintingTitle names a run's painting from how it went and the colours
// it left: "Nocturne in Indigo and Gold".
func PaintingTitle(r *game.Run) string {
	if len(r.Sheets) == 0 {
		return "Untitled"
	}
	d := Dominant(Composite(r.Sheets))
	rnd := game.NewRand(r.Seed ^ uint64(r.Kills)*0x9E37)
	pick := func(s ...string) string { return s[rnd.Intn(len(s))] }
	var noun string
	switch {
	case r.Phase == game.Won:
		noun = pick("Triumph", "The Kraken Undone", "Victory of the Koi", "Last Light")
	case r.Page == 5 || r.Page == game.Pages:
		noun = pick("The Kraken's Wake", "Beneath the Kraken", "Deep Water")
	case r.Page <= 2:
		noun = pick("First Study", "Small Study", "Sketch", "Morning Study")
	case r.Kills > 200:
		noun = pick("Tempest", "Storm", "Maelstrom")
	default:
		noun = pick("Nocturne", "Bloom", "Current", "Reverie", "Undertow", "Eddies")
	}
	return fmt.Sprintf("%s in %s and %s", noun, pigmentNames[d[0]], pigmentNames[d[1]])
}

// PaintingFile is the file name a painting is saved under.
func PaintingFile(t time.Time, seed uint64) string {
	return fmt.Sprintf("inkwell-%s-%s.png", t.Format("2006-01-02-150405"), SeedCode(seed))
}

// SheetSim makes an ink sheet holding a kept painting, dry, for the
// renderer.
func SheetSim(sh game.Sheet) *ink.Sim {
	s := ink.New()
	for p := range ink.NumPigments {
		if len(sh.Dry[p]) == ink.N {
			copy(s.Dry[p], sh.Dry[p])
		}
	}
	return s
}

// loadGallery lists the saved paintings, newest first, with their titles
// from the results that made them.
func loadGallery(st *store.Store) []galleryEntry {
	dir := st.Paintings()
	if dir == "" {
		return nil
	}
	names, _ := filepath.Glob(filepath.Join(dir, "inkwell-*.png"))
	titles := map[string]store.Result{}
	for _, r := range append(append([]store.Result{}, st.Best...), st.Daily...) {
		if r.File != "" {
			titles[r.File] = r
		}
	}
	var out []galleryEntry
	for _, n := range names {
		info, err := os.Stat(n)
		if err != nil || info.Size() == 0 {
			continue
		}
		base := filepath.Base(n)
		e := galleryEntry{file: n, title: "Untitled", date: info.ModTime().Format("2 January 2006")}
		if r, ok := titles[base]; ok {
			e.title, e.score = r.Title, r.Score
		} else if t, ok := titleFromName(base); ok {
			e.title = t
		}
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool { return filepath.Base(out[i].file) > filepath.Base(out[j].file) })
	return out
}

// titleFromName reads the date from a painting's file name, for paintings
// whose result is no longer among the best.
func titleFromName(base string) (string, bool) {
	s := strings.TrimSuffix(strings.TrimPrefix(base, "inkwell-"), ".png")
	if len(s) < 17 {
		return "", false
	}
	t, err := time.Parse("2006-01-02-150405", s[:17])
	if err != nil {
		return "", false
	}
	return "A page of " + t.Format("2 January"), true
}
