package game

import (
	"math"

	"github.com/vanvonvan/inkwell/internal/ink"
)

// spawnAt is one creature due to come onto the sheet.
type spawnAt struct {
	t    float64
	kind Kind
	x, y float64
}

// wave is a page's plan: who comes, when, and from where.
type wave struct {
	due  []spawnAt
	boss bool
}

func (w *wave) done() bool { return len(w.due) == 0 && !w.boss }

// Budget is how much creature a page holds.
func Budget(page int) int { return 40 + 26*page + 3*page*page }

// kindsFor lists which creatures can come on a page.
func kindsFor(page int) []Kind {
	ks := []Kind{Blot, Quill}
	if page >= 2 {
		ks = append(ks, Splitter)
	}
	if page >= 3 {
		ks = append(ks, Spinner)
	}
	if page >= 4 {
		ks = append(ks, Well)
	}
	return ks
}

// edgePoint is a point just inside a random edge of the sheet.
func edgePoint(r *Rand) (float64, float64) {
	switch r.Intn(4) {
	case 0:
		return r.Range(8, ink.W-8), 4
	case 1:
		return r.Range(8, ink.W-8), ink.H - 4
	case 2:
		return 4, r.Range(8, ink.H-8)
	}
	return ink.W - 4, r.Range(8, ink.H-8)
}

// planPage lays out a page's creatures. Something comes within the first
// second, and groups follow every few seconds: there is no quiet start.
func planPage(page int, r *Rand) *wave {
	w := &wave{boss: page == 5 || page == Pages}
	budget := Budget(page)
	if w.boss {
		budget = budget * 2 / 5 // the boss brings company, but less of it
	}
	ks := kindsFor(page)
	t := 0.8
	gap := math.Max(1.8, 3.6-0.2*float64(page))
	for budget > 0 {
		// A group from one edge.
		gx, gy := edgePoint(r)
		size := 3 + r.Intn(3+page/2)
		for range size {
			k := ks[r.Intn(len(ks))]
			// Early pages lean on blots.
			if page <= 2 && r.Float() < 0.45 {
				k = Blot
			}
			if Kinds[k].Cost > budget {
				k = Blot
			}
			budget -= Kinds[k].Cost
			x, y := clampSheet(gx+r.Range(-7, 7), gy+r.Range(-7, 7), 4)
			w.due = append(w.due, spawnAt{t: t + r.Range(0, 0.9), kind: k, x: x, y: y})
			if budget <= 0 {
				break
			}
		}
		t += gap * r.Range(0.75, 1.25)
	}
	return w
}

// spawn brings on the creatures whose time has come, each bleeding in
// with a splash of its ink.
func (r *Run) spawn() {
	w := r.wave
	keep := w.due[:0]
	for _, s := range w.due {
		// Don't let a page flood the sheet: wait while it is crowded.
		if s.t > r.PageTime || len(r.Creatures) > 14+r.Page {
			keep = append(keep, s)
			continue
		}
		c := r.addCreature(s.kind, s.x, s.y)
		r.Ink.Splat(c.X, c.Y, c.R*1.6, c.Pig, 0.9, 0.9)
		r.emit(EvSpawn, c.X, c.Y, c.R, c.Kind)
	}
	w.due = keep
	if w.boss && !r.bossUp && r.PageTime > 1.5 {
		r.riseBoss()
	}
}
