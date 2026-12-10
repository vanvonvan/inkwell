// Package game is Inkwell's rules: the koi, the creatures, the pages and
// the run. It runs headless; the ink it spills is real, in an ink.Sim.
package game

import (
	"math"

	"github.com/vanvonvan/inkwell/internal/ink"
)

// Dt is one tick: the game runs sixty steps a second.
const Dt = 1.0 / 60

// Pages in a run. Bosses rise on pages 5 and 10.
const Pages = 10

// Input is what the player does in one tick.
type Input struct {
	MoveX, MoveY float64 // -1 to 1 each
	AimX, AimY   float64 // where the cursor is, on the sheet
	Fire         bool    // held
	Swirl        bool    // pressed this tick
	Dash         bool    // pressed this tick
}

// EventKind is something that happened, for sound and pictures.
type EventKind int

// What can happen.
const (
	EvShot EventKind = iota
	EvHit
	EvKill
	EvHurt
	EvSwirl
	EvDash
	EvDart
	EvSpawn
	EvDeflect
	EvPageClear
	EvBossRise
	EvBossPhase
	EvBossSlam
	EvDeath
	EvHeal
)

// Event is one happening, where it happened.
type Event struct {
	Kind EventKind
	X, Y float64
	Size float64 // how big: a creature's radius, a hit's damage
	Who  Kind    // which creature, for EvKill, EvSpawn, EvHit
}

// Rand is a small, fast, seedable random source (splitmix64).
type Rand struct{ s uint64 }

// NewRand seeds a source.
func NewRand(seed uint64) *Rand { return &Rand{seed*0x9E3779B97F4A7C15 + 1} }

// U64 returns the next number.
func (r *Rand) U64() uint64 {
	r.s += 0x9E3779B97F4A7C15
	z := r.s
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// Float is in [0, 1).
func (r *Rand) Float() float64 { return float64(r.U64()>>11) / (1 << 53) }

// Range is in [a, b).
func (r *Rand) Range(a, b float64) float64 { return a + (b-a)*r.Float() }

// Intn is in [0, n).
func (r *Rand) Intn(n int) int { return int(r.U64() % uint64(n)) }

func hypot(x, y float64) float64 { return math.Sqrt(x*x + y*y) }

// clampSheet keeps a point of radius r on the sheet.
func clampSheet(x, y, r float64) (float64, float64) {
	return math.Max(r, math.Min(ink.W-r, x)), math.Max(r, math.Min(ink.H-r, y))
}

// angleTo turns a toward b by at most step, the short way.
func angleTo(a, b, step float64) float64 {
	d := math.Mod(b-a+3*math.Pi, 2*math.Pi) - math.Pi
	if d > step {
		d = step
	}
	if d < -step {
		d = -step
	}
	return a + d
}
