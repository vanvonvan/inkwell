package game

import (
	"math"

	"github.com/vanvonvan/inkwell/internal/ink"
)

// The Kraken: a great ink body with tentacles. The tentacles seek the koi,
// sweep and slam; each can be cut off, and while most remain the body is
// armoured. On the last page it has a second phase: a whirlpool that drags
// everything round it, and a faster temper.

// Tuning for the boss.
const (
	ArmCount   = 8
	ArmSegs    = 12
	ArmSeg     = 2.6 // cells between joints
	ArmHP      = 110.0
	ArmTouch   = 8.0
	SlamWarn   = 0.9 // seconds of warning before a slam lands
	SlamRadius = 6.0
	SlamHurt   = 24.0
)

// Arm is one of the boss's tentacles: a chain of joints.
type Arm struct {
	P, prev  [ArmSegs][2]float64
	HP       float64
	Cut      bool
	Fade     float64 // seconds since it was cut: it dissolves
	TX, TY   float64 // where its tip reaches for
	Slam     float64 // counting down to a slam; 0 when not slamming
	SlamX    float64
	SlamY    float64
	Angle    float64 // where it grows from, round the body
	Hit      float64 // seconds since last hit
	sweep    float64
	sweeping bool
}

// riseBoss brings the boss up from the sheet.
func (r *Run) riseBoss() {
	c := r.addCreature(Kraken, ink.W/2, ink.H*0.32)
	if r.Page == Pages {
		c.HP *= 1.5
		c.MaxHP = c.HP
	}
	c.Arms = make([]Arm, ArmCount)
	for i := range c.Arms {
		a := &c.Arms[i]
		a.Angle = float64(i) * 2 * math.Pi / ArmCount
		a.HP = ArmHP * (1 + 0.4*float64(r.Page/10))
		for j := range a.P {
			d := c.R + float64(j)*ArmSeg*0.6
			a.P[j] = [2]float64{c.X + math.Cos(a.Angle)*d, c.Y + math.Sin(a.Angle)*d}
			a.prev[j] = a.P[j]
		}
		a.TX, a.TY = a.P[ArmSegs-1][0], a.P[ArmSegs-1][1]
	}
	c.fire = 2.5
	r.Boss = c
	r.wave.boss = false
	r.bossUp = true
	r.Ink.Soak(c.X, c.Y, 30, 0.8)
	r.Ink.Splat(c.X, c.Y, 10, c.Pig, 2.2, 1)
	r.Ink.Burst(c.X, c.Y, 30, 80, 60)
	r.emit(EvBossRise, c.X, c.Y, c.R, Kraken)
}

// ArmsLeft is how many tentacles the boss still has.
func (c *Creature) ArmsLeft() int {
	n := 0
	for i := range c.Arms {
		if !c.Arms[i].Cut {
			n++
		}
	}
	return n
}

// Armoured reports whether hits on the body are softened.
func (c *Creature) Armoured() bool { return c.Kind == Kraken && c.ArmsLeft() > ArmCount/2 }

// krakenAI moves the boss and its arms, and chooses its attacks. It
// returns the body's wanted velocity.
func (r *Run) krakenAI(c *Creature, dx, dy, dist float64) (float64, float64) {
	p := &r.P
	fury := 1.0
	if c.Phase == 1 {
		fury = 1.45
	}
	// Phase two on the last page, below half health.
	if r.Page == Pages && c.Phase == 0 && c.HP < c.MaxHP/2 {
		c.Phase = 1
		r.Ink.Burst(c.X, c.Y, 40, 90, 120)
		r.Ink.Splat(c.X, c.Y, 14, ink.Violet, 2, 1)
		r.emit(EvBossPhase, c.X, c.Y, c.R, Kraken)
	}
	if c.Phase == 1 {
		// The whirlpool: the water turns round the body, dragging the koi.
		r.Ink.Burst(c.X, c.Y, 34, 0, 26*Dt*60/60)
		px, py := c.X-p.X, c.Y-p.Y
		pd := math.Max(hypot(px, py), 1)
		if pd < 45 {
			pull := 9 * (1 - pd/45)
			p.X += px / pd * pull * Dt
			p.Y += py / pd * pull * Dt
		}
	}

	// Attacks, in turn.
	c.fire -= Dt * fury
	if c.fire <= 0 {
		switch (int(c.T*7) + c.ID) % 4 {
		case 0, 1:
			r.krakenSlam(c)
			c.fire = 2.2
		case 2:
			// Ink rain: a spiral of droplets.
			n := 14
			for i := range n {
				a := c.T*2 + float64(i)*2*math.Pi/float64(n)
				r.Darts = append(r.Darts, &Dart{X: c.X, Y: c.Y, VX: math.Cos(a) * 26, VY: math.Sin(a) * 26,
					Life: 2.8, Dmg: 10, Pig: c.Pig, Big: true})
			}
			r.Ink.Burst(c.X, c.Y, 10, 40, 60)
			r.emit(EvDart, c.X, c.Y, 3, Kraken)
			c.fire = 2.6
		case 3:
			if len(r.Creatures) > 7 {
				r.krakenSlam(c)
				c.fire = 2.2
				break
			}
			// It calls up its brood.
			for i := range 3 {
				a := c.T + float64(i)*2.1
				k := Blot
				if i == 2 {
					k = Quill
				}
				b := r.addCreature(k, c.X+math.Cos(a)*(c.R+3), c.Y+math.Sin(a)*(c.R+3))
				b.Enter = 0.2
				r.Ink.Splat(b.X, b.Y, 2, b.Pig, 0.7, 0.7)
				r.emit(EvSpawn, b.X, b.Y, b.R, k)
			}
			c.fire = 3.0
		}
	}

	r.stepArms(c, fury)

	// The body keeps its distance, drifting round the upper middle.
	tx := ink.W/2 + math.Sin(c.T*0.21)*50
	ty := ink.H*0.35 + math.Sin(c.T*0.33)*14
	if dist < 22 {
		tx, ty = c.X-dx, c.Y-dy // back away from a koi that comes close
	}
	wx, wy := tx-c.X, ty-c.Y
	l := math.Max(hypot(wx, wy), 1e-6)
	sp := math.Min(c.info().Speed*fury, l)
	// It stains the water around it.
	if r.r.Float() < 0.5 {
		a := r.r.Range(0, 2*math.Pi)
		r.Ink.Splat(c.X+math.Cos(a)*c.R*0.8, c.Y+math.Sin(a)*c.R*0.8, 2.2, c.Pig, 0.15, 0.3)
	}
	return wx / l * sp, wy / l * sp
}

// krakenSlam raises a tentacle over where the koi is; it lands after a
// warning.
func (r *Run) krakenSlam(c *Creature) {
	best := -1
	bd := math.Inf(1)
	for i := range c.Arms {
		a := &c.Arms[i]
		if a.Cut || a.Slam > 0 {
			continue
		}
		tip := a.P[ArmSegs-1]
		if d := hypot(tip[0]-r.P.X, tip[1]-r.P.Y); d < bd {
			best, bd = i, d
		}
	}
	if best < 0 {
		return
	}
	a := &c.Arms[best]
	a.Slam = SlamWarn
	a.SlamX, a.SlamY = r.P.X+r.P.VX*0.3, r.P.Y+r.P.VY*0.3
	a.SlamX, a.SlamY = clampSheet(a.SlamX, a.SlamY, 2)
}

// stepArms moves the tentacles: verlet chains rooted on the body, their
// tips reaching for a target.
func (r *Run) stepArms(c *Creature, fury float64) {
	p := &r.P
	for i := range c.Arms {
		a := &c.Arms[i]
		a.Hit += Dt
		if a.Cut {
			a.Fade += Dt
			continue
		}
		// Choose where the tip reaches.
		reach := float64(ArmSegs) * ArmSeg * 0.92
		root := [2]float64{c.X + math.Cos(a.Angle+c.T*0.15)*c.R*0.8, c.Y + math.Sin(a.Angle+c.T*0.15)*c.R*0.8}
		switch {
		case a.Slam > 0:
			a.Slam -= Dt * fury
			// Lifted, poised over the target, then down.
			a.TX, a.TY = a.SlamX, a.SlamY
			if a.Slam <= 0 {
				a.Slam = 0
				r.Ink.Splat(a.SlamX, a.SlamY, SlamRadius, c.Pig, 1.6, 1)
				r.Ink.Burst(a.SlamX, a.SlamY, SlamRadius*2.5, 70, 0)
				r.emit(EvBossSlam, a.SlamX, a.SlamY, SlamRadius, Kraken)
				if hypot(p.X-a.SlamX, p.Y-a.SlamY) < SlamRadius {
					r.hurt(SlamHurt, p.X, p.Y)
				}
			}
		default:
			// Idle arms sway; some reach for the koi.
			wave := math.Sin(c.T*1.3*fury + float64(i)*1.7)
			out := a.Angle + c.T*0.15 + wave*0.5
			a.TX = root[0] + math.Cos(out)*reach*0.85
			a.TY = root[1] + math.Sin(out)*reach*0.85
			if i%4 == int(c.T/3)%4 {
				kx, ky := p.X-root[0], p.Y-root[1]
				if d := hypot(kx, ky); d < reach*1.2 {
					a.TX, a.TY = p.X, p.Y
				}
			}
		}
		// Verlet: carry on moving, drift with the water.
		for j := 1; j < ArmSegs; j++ {
			q := &a.P[j]
			vx, vy := (q[0]-a.prev[j][0])*0.9, (q[1]-a.prev[j][1])*0.9
			a.prev[j] = *q
			fx, fy := r.Ink.VelAt(q[0], q[1])
			q[0] += vx + fx*Dt*0.4
			q[1] += vy + fy*Dt*0.4
		}
		// Pull the tip toward its target.
		tip := &a.P[ArmSegs-1]
		k := 0.045 * fury
		if a.Slam > 0 && a.Slam < 0.25 {
			k = 0.5 // the strike
		}
		tip[0] += (a.TX - tip[0]) * k
		tip[1] += (a.TY - tip[1]) * k
		// Keep the joints apart, rooted to the body.
		a.P[0] = root
		for range 4 {
			for j := 1; j < ArmSegs; j++ {
				q0, q1 := &a.P[j-1], &a.P[j]
				ex, ey := q1[0]-q0[0], q1[1]-q0[1]
				d := math.Max(hypot(ex, ey), 1e-6)
				f := (d - ArmSeg) / d
				if j == 1 {
					q1[0] -= ex * f
					q1[1] -= ey * f
				} else {
					q0[0] += ex * f * 0.5
					q0[1] += ey * f * 0.5
					q1[0] -= ex * f * 0.5
					q1[1] -= ey * f * 0.5
				}
			}
			a.P[0] = root
		}
		// The arm drags ink and stirs the water.
		j := 2 + r.r.Intn(ArmSegs-2)
		q, pq := a.P[j], a.prev[j]
		r.Ink.Push(q[0], q[1], 2.2, (q[0]-pq[0])/Dt*0.3, (q[1]-pq[1])/Dt*0.3)
		if r.r.Float() < 0.3 {
			r.Ink.Splat(q[0], q[1], 1.2, c.Pig, 0.1, 0.2)
		}
		// Touching an arm hurts.
		for j := 5; j < ArmSegs; j++ {
			q := a.P[j]
			if hypot(q[0]-p.X, q[1]-p.Y) < 1.1+PlayerRadius*0.6 {
				r.hurt(ArmTouch, p.X, p.Y)
				break
			}
		}
	}
}

// hitArm checks a shot against the boss's arms; it reports a hit.
func (r *Run) hitArm(c *Creature, x, y, dmg float64) bool {
	for i := range c.Arms {
		a := &c.Arms[i]
		if a.Cut {
			continue
		}
		for j := 2; j < ArmSegs; j++ {
			q := a.P[j]
			if hypot(q[0]-x, q[1]-y) < 1.5 {
				a.HP -= dmg
				a.Hit = 0
				r.emit(EvHit, x, y, dmg, Kraken)
				if a.HP <= 0 {
					a.Cut = true
					a.Slam = 0
					// The severed arm bursts along its length.
					for k := 2; k < ArmSegs; k += 3 {
						r.Ink.Splat(a.P[k][0], a.P[k][1], 3, c.Pig, 0.9, 1)
					}
					r.Ink.Burst(q[0], q[1], 12, 60, 40)
					c.HP -= c.MaxHP * 0.06
					r.Score += 150
					r.emit(EvKill, q[0], q[1], 3, Kraken)
				}
				return true
			}
		}
	}
	return false
}
