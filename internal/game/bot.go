package game

import (
	"math"
)

// Bot plays like an attentive person: it keeps away from creatures, darts
// and wet creature ink, shoots the nearest threat, dashes out of trouble
// and swirls when darts close in. Tests and the screenshot tool use it.
func Bot(r *Run) Input {
	p := &r.P
	in := Input{Fire: true, AimX: p.X + math.Cos(p.Aim)*10, AimY: p.Y + math.Sin(p.Aim)*10}
	// Aim at the nearest creature, leading it a little.
	var best *Creature
	bd := math.Inf(1)
	for _, c := range r.Creatures {
		d := hypot(c.X-p.X, c.Y-p.Y) - c.R
		switch c.Kind {
		case Quill, Spinner:
			d -= 8 // the shooters matter more
		case Well:
			d -= 14 // and the wells most
		}
		if d < bd {
			best, bd = c, d
		}
	}
	if best != nil {
		lead := hypot(best.X-p.X, best.Y-p.Y) / r.Kit.ShotSpeed
		in.AimX, in.AimY = best.X+best.VX*lead, best.Y+best.VY*lead
	}
	// Move: pushed away from danger, pulled gently to the middle.
	mx, my := (96-p.X)*0.01, (60-p.Y)*0.01
	close := 0
	for _, c := range r.Creatures {
		dx, dy := p.X-c.X, p.Y-c.Y
		d := math.Max(hypot(dx, dy)-c.R, 0.5)
		if d < 22 {
			mx += dx / d / d * 18
			my += dy / d / d * 18
		}
		if d < 5 {
			close++
		}
	}
	// Close in on a far target: shots only reach so far.
	if best != nil {
		dx, dy := best.X-p.X, best.Y-p.Y
		if d := hypot(dx, dy); d > r.Kit.ShotSpeed*ShotLife*0.7 {
			mx += dx / d * 1.2
			my += dy / d * 1.2
		}
	}
	// Keep clear of the boss's arms and its slams.
	if r.Boss != nil {
		for _, a := range r.Boss.Arms {
			if a.Cut {
				continue
			}
			for j := 4; j < ArmSegs; j += 2 {
				dx, dy := p.X-a.P[j][0], p.Y-a.P[j][1]
				d := math.Max(hypot(dx, dy), 0.5)
				if d < 10 {
					mx += dx / d / d * 10
					my += dy / d / d * 10
				}
			}
			if a.Slam > 0 {
				dx, dy := p.X-a.SlamX, p.Y-a.SlamY
				d := math.Max(hypot(dx, dy), 0.5)
				if d < SlamRadius+3 {
					mx += dx / d * 3
					my += dy / d * 3
				}
			}
		}
	}
	darts := 0
	for _, d := range r.Darts {
		if d.Gold {
			continue
		}
		dx, dy := p.X-d.X, p.Y-d.Y
		dist := math.Max(hypot(dx, dy), 0.5)
		if dist < 16 {
			darts++
			// Sidestep across the dart's path.
			sp := math.Max(hypot(d.VX, d.VY), 1)
			vx, vy := d.VX/sp, d.VY/sp
			side := dx*-vy + dy*vx
			s := 1.0
			if side < 0 {
				s = -1
			}
			mx += -vy * s * 12 / dist
			my += vx * s * 12 / dist
		}
	}
	// Climb out of wet creature ink.
	h0 := r.Ink.HostileAt(p.X, p.Y)
	if h0 > 0.05 {
		gx := r.Ink.HostileAt(p.X+2, p.Y) - r.Ink.HostileAt(p.X-2, p.Y)
		gy := r.Ink.HostileAt(p.X, p.Y+2) - r.Ink.HostileAt(p.X, p.Y-2)
		mx -= gx * 6
		my -= gy * 6
	}
	// Away from the edges.
	const m = 10.0
	if p.X < m {
		mx += (m - p.X) * 0.2
	}
	if p.X > 192-m {
		mx -= (p.X - (192 - m)) * 0.2
	}
	if p.Y < m {
		my += (m - p.Y) * 0.2
	}
	if p.Y > 120-m {
		my -= (p.Y - (120 - m)) * 0.2
	}
	if l := hypot(mx, my); l > 0.15 {
		in.MoveX, in.MoveY = mx/l, my/l
	}
	in.Swirl = darts >= 2 || close >= 2
	in.Dash = close >= 1 || darts >= 3 || h0 > 0.6
	return in
}

// Human is a bot with a person's limits: it looks and decides five times
// a second, and its aim wobbles. Balance is tuned against it.
type Human struct {
	last Input
	t    int
	r    *Rand
}

// NewHuman makes a human-like bot.
func NewHuman(seed uint64) *Human { return &Human{r: NewRand(seed)} }

// Play returns this tick's input.
func (h *Human) Play(r *Run) Input {
	if h.t%12 == 0 {
		in := Bot(r)
		in.AimX += h.r.Range(-4, 4)
		in.AimY += h.r.Range(-4, 4)
		h.last = in
	} else {
		// Presses are one tick long.
		h.last.Swirl, h.last.Dash = false, false
	}
	h.t++
	return h.last
}
