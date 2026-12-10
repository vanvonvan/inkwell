package game

import (
	"math"

	"github.com/vanvonvan/inkwell/internal/ink"
)

// Kind is a kind of creature.
type Kind int

// The creatures.
const (
	Blot     Kind = iota // crimson: chases, in flocks
	Quill                // indigo: keeps away and throws darts
	Spinner              // violet: circles and sprays rings of droplets
	Splitter             // viridian: bursts into three mites
	Mite                 // viridian: small and quick
	Well                 // sepia: leaks ink and sends out blots
	Kraken               // the boss
	NumKinds
)

// KindInfo is what a kind of creature is like.
type KindInfo struct {
	Name    string
	HP      float64
	R       float64 // radius, cells
	Speed   float64
	Touch   float64 // damage on contact
	Pig     ink.Pigment
	Score   int
	Cost    int     // how much of a page's budget it takes
	Inkload float64 // how much ink it bursts into
}

// Kinds describes every creature.
var Kinds = [NumKinds]KindInfo{
	Blot:     {"blot", 20, 1.6, 23, 14, ink.Crimson, 10, 4, 1.4},
	Quill:    {"quill", 24, 1.5, 15, 10, ink.Indigo, 20, 7, 1.3},
	Spinner:  {"spinner", 34, 1.9, 0, 12, ink.Violet, 30, 10, 1.7},
	Splitter: {"splitter", 42, 2.5, 11, 14, ink.Viridian, 25, 9, 1.4},
	Mite:     {"mite", 8, 1.0, 29, 8, ink.Viridian, 5, 2, 0.7},
	Well:     {"well", 95, 3.3, 3, 16, ink.Sepia, 60, 16, 3.0},
	Kraken:   {"kraken", 1400, 6.5, 6, 22, ink.Indigo, 2000, 0, 6},
}

// Creature is one ink creature on the sheet.
type Creature struct {
	ID     int
	Kind   Kind
	X, Y   float64
	VX, VY float64
	HP     float64
	MaxHP  float64
	R      float64
	Pig    ink.Pigment
	T      float64 // its own clock
	Hit    float64 // seconds since last hit, for the flash
	Enter  float64 // seconds since it came on; it can't hurt for the first half second
	Orbit  float64 // spinner: its angle round the koi; quill: its preferred side
	Phase  int     // the boss's phase
	Arms   []Arm   // the boss's tentacles
	fire   float64
	brood  int // blots a well has sent out
}

// WellBrood is how many blots one well can send out.
const WellBrood = 4

func (c *Creature) info() *KindInfo { return &Kinds[c.Kind] }

// mass is how hard a creature is to push.
func (c *Creature) mass() float64 { return c.R * c.R / 2.5 }

func (r *Run) addCreature(k Kind, x, y float64) *Creature {
	info := &Kinds[k]
	r.nextID++
	c := &Creature{ID: r.nextID, Kind: k, X: x, Y: y, HP: info.HP, MaxHP: info.HP, R: info.R, Pig: info.Pig,
		Orbit: r.r.Range(0, 2*math.Pi), fire: r.r.Range(0.6, 1.6)}
	if k != Kraken {
		// Creatures toughen page by page.
		c.HP *= 1 + 0.15*float64(r.Page-1)
		c.MaxHP = c.HP
	}
	r.Creatures = append(r.Creatures, c)
	return c
}

// damage hurts a creature.
func (r *Run) damage(c *Creature, d, x, y float64) {
	if c.HP <= 0 {
		return
	}
	if c.Armoured() {
		d *= 0.25 // its arms guard it: cut them first
	}
	c.HP -= d
	c.Hit = 0
	r.emit(EvHit, x, y, d, c.Kind)
}

func (r *Run) stepCreatures() {
	p := &r.P
	for _, c := range r.Creatures {
		c.T += Dt
		c.Hit += Dt
		c.Enter += Dt
		info := c.info()
		dx, dy := p.X-c.X, p.Y-c.Y
		dist := math.Max(hypot(dx, dy), 1e-6)
		ux, uy := dx/dist, dy/dist
		var wx, wy float64 // where it wants to go, as a velocity
		switch c.Kind {
		case Blot, Mite:
			wx, wy = ux*info.Speed, uy*info.Speed
			// Keep a little apart from the flock.
			for _, o := range r.Creatures {
				if o == c || (o.Kind != Blot && o.Kind != Mite) {
					continue
				}
				ox, oy := c.X-o.X, c.Y-o.Y
				d := hypot(ox, oy)
				if d < 4 && d > 1e-6 {
					wx += ox / d * 14 * (1 - d/4)
					wy += oy / d * 14 * (1 - d/4)
				}
			}
			// Weave so they don't come in a straight line.
			s := math.Sin(c.T*3 + c.Orbit)
			wx += -uy * s * 6
			wy += ux * s * 6
		case Quill:
			// Hold a distance, drift sideways, throw darts.
			want := 36.0
			k := (dist - want) / 10
			k = math.Max(-1, math.Min(1, k))
			side := math.Cos(c.Orbit)
			wx = ux*k*info.Speed - uy*side*info.Speed*0.6
			wy = uy*k*info.Speed + ux*side*info.Speed*0.6
			c.fire -= Dt
			if c.fire <= 0 && c.Enter > 1 {
				c.fire = r.r.Range(1.5, 2.2) - 0.05*float64(r.Page)
				a := math.Atan2(dy, dx) + r.r.Range(-0.08, 0.08)
				r.Darts = append(r.Darts, &Dart{X: c.X, Y: c.Y, VX: math.Cos(a) * 54, VY: math.Sin(a) * 54,
					Life: 2.4, Dmg: 12, Pig: c.Pig})
				r.emit(EvDart, c.X, c.Y, 1, c.Kind)
			}
			if c.T > 6 {
				c.Orbit += math.Pi
				c.T = 0
			}
		case Spinner:
			// Circle the koi at a distance, spraying rings of droplets.
			c.Orbit += 0.55 * Dt
			ox, oy := p.X+math.Cos(c.Orbit)*30, p.Y+math.Sin(c.Orbit)*24
			tx, ty := ox-c.X, oy-c.Y
			l := math.Max(hypot(tx, ty), 1e-6)
			sp := math.Min(22, l*2)
			wx, wy = tx/l*sp, ty/l*sp
			c.fire -= Dt
			if c.fire <= 0 && c.Enter > 1.2 {
				c.fire = 2.4 - 0.06*float64(r.Page)
				n := 8
				a0 := c.T * 1.7
				for i := range n {
					a := a0 + float64(i)*2*math.Pi/float64(n)
					r.Darts = append(r.Darts, &Dart{X: c.X, Y: c.Y, VX: math.Cos(a) * 24, VY: math.Sin(a) * 24,
						Life: 2.4, Dmg: 9, Pig: c.Pig, Big: true})
				}
				r.Ink.Burst(c.X, c.Y, 6, 30, 30)
				r.emit(EvDart, c.X, c.Y, 2, c.Kind)
			}
		case Splitter:
			wx, wy = ux*info.Speed, uy*info.Speed
		case Well:
			// Drift slowly, leak ink, send out blots.
			// Wander round the middle of the sheet, never into a corner.
			hx := ink.W/2 + math.Cos(c.T*0.13+c.Orbit)*55
			hy := ink.H/2 + math.Sin(c.T*0.17+c.Orbit)*30
			tx, ty := hx-c.X, hy-c.Y
			l := math.Max(hypot(tx, ty), 1)
			wx, wy = tx/l*info.Speed*2, ty/l*info.Speed*2
			if r.r.Float() < 0.35 {
				a := r.r.Range(0, 2*math.Pi)
				d := r.r.Range(c.R, c.R+5)
				r.Ink.Splat(c.X+math.Cos(a)*d, c.Y+math.Sin(a)*d, 1.6, c.Pig, 0.22, 0.4)
			}
			c.fire -= Dt
			if c.fire <= 0 && c.Enter > 2 && c.brood < WellBrood && len(r.Creatures) < 12+r.Page {
				c.brood++
				c.fire = 5.5 - 0.15*float64(r.Page)
				a := r.r.Range(0, 2*math.Pi)
				b := r.addCreature(Blot, c.X+math.Cos(a)*(c.R+1.5), c.Y+math.Sin(a)*(c.R+1.5))
				b.Enter = 0.5
				r.Ink.Splat(b.X, b.Y, 2.2, b.Pig, 0.8, 0.8)
				r.emit(EvSpawn, b.X, b.Y, b.R, Blot)
			}
		case Kraken:
			wx, wy = r.krakenAI(c, dx, dy, dist)
		}
		// Steer toward the wanted velocity; knockback fades.
		f := 1 - math.Exp(-4*Dt)
		c.VX += (wx - c.VX) * f
		c.VY += (wy - c.VY) * f
		fx, fy := r.Ink.VelAt(c.X, c.Y)
		carry := 0.6 / c.mass()
		c.X += (c.VX + fx*math.Min(1, carry)) * Dt
		c.Y += (c.VY + fy*math.Min(1, carry)) * Dt
		c.X, c.Y = clampSheet(c.X, c.Y, c.R*0.6)
		// Creatures stir the water as they move and drip their ink.
		if c.Kind != Kraken {
			r.Ink.Push(c.X, c.Y, c.R+1, c.VX*0.25, c.VY*0.25)
			if r.r.Float() < 0.12 {
				r.Ink.Splat(c.X, c.Y, c.R*0.7, c.Pig, 0.08, 0.15)
			}
		}
		// Touching the koi hurts it.
		if c.Enter > 0.5 && dist < c.R+PlayerRadius*0.8 && c.Kind != Kraken {
			r.hurt(info.Touch, p.X, p.Y)
			c.VX -= ux * 30 / c.mass()
			c.VY -= uy * 30 / c.mass()
		}
	}
}

// reap removes the dead: each bursts into a bloom of its ink.
func (r *Run) reap() {
	out := r.Creatures[:0]
	var born []*Creature
	for _, c := range r.Creatures {
		if c.HP > 0 {
			out = append(out, c)
			continue
		}
		info := c.info()
		r.Kills++
		r.Score += info.Score
		r.Ink.Splat(c.X, c.Y, c.R*1.7, c.Pig, info.Inkload, 1)
		r.Ink.Burst(c.X, c.Y, c.R*4+4, 60+c.R*6, r.r.Range(-50, 50))
		r.emit(EvKill, c.X, c.Y, c.R, c.Kind)
		if r.Kit.KillHeal > 0 {
			r.P.HP = min(r.Kit.MaxHP, r.P.HP+r.Kit.KillHeal)
		}
		if c.Kind == Splitter {
			for i := range 3 {
				a := float64(i)*2*math.Pi/3 + r.r.Range(0, 1)
				born = append(born, &Creature{Kind: Mite, X: c.X + math.Cos(a)*1.5, Y: c.Y + math.Sin(a)*1.5,
					VX: math.Cos(a) * 30, VY: math.Sin(a) * 30})
			}
		}
		if c == r.Boss {
			r.Boss = nil
		}
	}
	r.Creatures = out
	for _, b := range born {
		m := r.addCreature(b.Kind, b.X, b.Y)
		m.VX, m.VY = b.VX, b.VY
		m.Enter = 0.3
	}
}
