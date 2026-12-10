package game

import (
	"math"

	"github.com/vanvonvan/inkwell/internal/ink"
)

// Phase is where the run is.
type Phase int

// The phases of a run.
const (
	Playing  Phase = iota // a page is being fought
	Choosing              // the page is clear: pick an upgrade
	Won                   // all ten pages
	Lost                  // the koi is spent
)

// Tuning for the koi and the ink.
const (
	PlayerRadius = 1.6
	DashSpeed    = 92.0
	DashTime     = 0.17
	DashGuard    = 0.28 // invulnerable this long from the start of a dash
	HurtGuard    = 0.45 // invulnerable this long after a hit
	InkBurn      = 38.0 // damage a second from creature ink at full strength
	InkFloor     = 0.18 // ink thinner than this doesn't burn
	ShotLife     = 0.9
	DartCarry    = 1.0 // how much the current carries a dart
	ShotCarry    = 0.25
	PageHeal     = 0.25 // share of lost health healed between pages
)

// Player is the gold koi.
type Player struct {
	X, Y, VX, VY float64
	Heading      float64 // where the body points
	Aim          float64 // where the brush points
	HP           float64
	FireT        float64 // seconds until the next volley
	SwirlT       float64 // seconds until the swirl is ready
	DashT        float64 // seconds until the dash is ready
	DashLeft     float64 // seconds left in a dash
	DashX, DashY float64
	Guard        float64 // invulnerable while above 0
	Hurt         float64 // seconds since last hurt, for the picture
	Burning      float64 // how strongly creature ink is burning, for the picture
}

// Shot is a pellet of gold ink.
type Shot struct {
	X, Y, VX, VY float64
	Life, Dmg    float64
	Pierce       int
	hit          []int // creatures already passed through
}

// Dart is a creature's missile: carried by the currents, leaving a thin
// wet trail. A thrown-back dart is gold and hurts creatures instead.
type Dart struct {
	X, Y, VX, VY float64
	Life, Dmg    float64
	Pig          ink.Pigment
	Big          bool // a droplet: bursts into a pool when it lands
	Gold         bool // thrown back by Undertow
}

// Sheet is one page's finished painting.
type Sheet struct {
	Page int
	Dry  [ink.NumPigments][]float32
}

// Run is a whole game: up to ten pages.
type Run struct {
	Seed      uint64
	Page      int
	Phase     Phase
	Ink       *ink.Sim
	P         Player
	Kit       Kit
	Taken     [NumUpgrades]int
	Offer     []Upgrade
	Creatures []*Creature
	Shots     []*Shot
	Darts     []*Dart
	Events    []Event
	Sheets    []Sheet

	Score    int
	Kills    int
	Time     float64 // seconds played
	PageTime float64
	PageHurt float64 // damage taken this page
	Boss     *Creature
	bossUp   bool
	nextID   int
	r        *Rand
	wave     *wave
}

// NewRun starts a run from a seed.
func NewRun(seed uint64) *Run {
	r := &Run{Seed: seed, Ink: ink.New(), Kit: BaseKit(), r: NewRand(seed)}
	r.P.HP = r.Kit.MaxHP
	r.startPage(1)
	return r
}

func (r *Run) emit(k EventKind, x, y, size float64, who Kind) {
	r.Events = append(r.Events, Event{k, x, y, size, who})
}

// SkipWave forgets the creatures still due on this page, for tests.
func (r *Run) SkipWave() { r.wave.due, r.wave.boss = nil, false }

// Begin jumps to a page, for the fight behind the title.
func (r *Run) Begin(page int) { r.startPage(page) }

// startPage lays a fresh sheet and plans the page's creatures.
func (r *Run) startPage(page int) {
	r.Page = page
	r.Phase = Playing
	r.Ink.Clear()
	r.Ink.Drying = float32(r.Kit.Drying)
	r.Creatures, r.Shots, r.Darts = nil, nil, nil
	r.Boss, r.bossUp = nil, false
	r.PageTime, r.PageHurt = 0, 0
	r.P.X, r.P.Y = ink.W/2, ink.H/2
	r.P.VX, r.P.VY = 0, 0
	r.P.Heading, r.P.Aim = -math.Pi/2, -math.Pi/2
	r.P.Guard = 1.0
	r.P.FireT, r.P.SwirlT, r.P.DashT, r.P.DashLeft = 0, 0, 0, 0
	// A wet wash across the sheet to swim in.
	r.Ink.Soak(ink.W/2, ink.H/2, 70, 0.55)
	r.wave = planPage(page, r.r)
}

// Step plays one tick. It reports whether the phase changed.
func (r *Run) Step(in Input) bool {
	r.Events = r.Events[:0]
	if r.Phase != Playing {
		return false
	}
	r.Time += Dt
	r.PageTime += Dt
	r.stepPlayer(in)
	r.spawn()
	r.stepCreatures()
	r.stepShots()
	r.stepDarts()
	r.Ink.Step(Dt)
	r.burn()
	r.reap()
	if r.P.HP <= 0 {
		r.P.HP = 0
		r.Phase = Lost
		r.emit(EvDeath, r.P.X, r.P.Y, 3, 0)
		r.keepSheet()
		return true
	}
	if r.wave.done() && len(r.Creatures) == 0 {
		r.clearPage()
		return true
	}
	return false
}

// clearPage ends a page in victory: score it, keep the painting, and offer
// upgrades (or end the run on the last page).
func (r *Run) clearPage() {
	r.Score += 500 * r.Page
	if r.PageHurt == 0 {
		r.Score += 300 * r.Page
	}
	r.emit(EvPageClear, r.P.X, r.P.Y, float64(r.Page), 0)
	r.keepSheet()
	if r.Page == Pages {
		r.Phase = Won
		r.Score += int(r.P.HP) * 20
		return
	}
	r.Phase = Choosing
	r.Offer = r.offer(3)
}

// keepSheet keeps this page's painting, wet ink and all, as if it dried.
func (r *Run) keepSheet() {
	var sh Sheet
	sh.Page = r.Page
	for p := range ink.NumPigments {
		d := make([]float32, ink.N)
		for i := range d {
			d[i] = r.Ink.Dry[p][i] + r.Ink.Wet[p][i]
		}
		sh.Dry[p] = d
	}
	r.Sheets = append(r.Sheets, sh)
}

// offer picks n different upgrades that can still be taken.
func (r *Run) offer(n int) []Upgrade {
	var pool []Upgrade
	for u := range NumUpgrades {
		if r.Taken[u] < Upgrades[u].Max {
			pool = append(pool, u)
		}
	}
	var out []Upgrade
	for len(out) < n && len(pool) > 0 {
		i := r.r.Intn(len(pool))
		out = append(out, pool[i])
		pool = append(pool[:i], pool[i+1:]...)
	}
	return out
}

// Choose takes offered upgrade i and starts the next page.
func (r *Run) Choose(i int) bool {
	if r.Phase != Choosing || i < 0 || i >= len(r.Offer) {
		return false
	}
	u := r.Offer[i]
	r.Taken[u]++
	Upgrades[u].apply(&r.Kit, &r.P)
	r.P.HP = min(r.Kit.MaxHP, r.P.HP+(r.Kit.MaxHP-r.P.HP)*PageHeal)
	r.Offer = nil
	r.startPage(r.Page + 1)
	return true
}

// hurt harms the koi unless it is guarded.
func (r *Run) hurt(d float64, x, y float64) {
	if r.P.Guard > 0 || d <= 0 {
		return
	}
	r.P.HP -= d
	r.PageHurt += d
	r.P.Guard = HurtGuard
	r.P.Hurt = 0
	r.emit(EvHurt, x, y, d, 0)
	// A splash of gold where it was hit.
	r.Ink.Splat(r.P.X, r.P.Y, 2.2, ink.Gold, 0.5, 0.6)
}

func (r *Run) stepPlayer(in Input) {
	p, k := &r.P, &r.Kit
	p.Hurt += Dt
	p.Guard = math.Max(0, p.Guard-Dt)
	p.FireT = math.Max(0, p.FireT-Dt)
	p.SwirlT = math.Max(0, p.SwirlT-Dt)
	p.DashT = math.Max(0, p.DashT-Dt)

	mx, my := in.MoveX, in.MoveY
	if l := hypot(mx, my); l > 1 {
		mx, my = mx/l, my/l
	}
	p.Aim = math.Atan2(in.AimY-p.Y, in.AimX-p.X)

	if in.Dash && p.DashT <= 0 {
		dx, dy := mx, my
		if hypot(dx, dy) < 0.2 {
			dx, dy = math.Cos(p.Aim), math.Sin(p.Aim)
		}
		l := hypot(dx, dy)
		p.DashX, p.DashY = dx/l, dy/l
		p.DashLeft = DashTime
		p.DashT = k.DashWait
		p.Guard = math.Max(p.Guard, DashGuard)
		r.emit(EvDash, p.X, p.Y, 1, 0)
	}
	if p.DashLeft > 0 {
		p.DashLeft -= Dt
		p.VX, p.VY = p.DashX*DashSpeed, p.DashY*DashSpeed
		r.Ink.Push(p.X, p.Y, 3, p.VX*0.7, p.VY*0.7)
		if k.DashGold {
			r.Ink.Splat(p.X, p.Y, 2.6, ink.Gold, 0.5, 0.7)
		}
	} else {
		// Snappy: reach the wanted speed in about a tenth of a second.
		tx, ty := mx*k.Speed, my*k.Speed
		f := 1 - math.Exp(-16*Dt)
		p.VX += (tx - p.VX) * f
		p.VY += (ty - p.VY) * f
	}
	// The water carries the koi a little.
	fx, fy := r.Ink.VelAt(p.X, p.Y)
	p.X += (p.VX + fx*0.15) * Dt
	p.Y += (p.VY + fy*0.15) * Dt
	p.X, p.Y = clampSheet(p.X, p.Y, PlayerRadius)
	sp := hypot(p.VX, p.VY)
	if sp > 3 {
		p.Heading = angleTo(p.Heading, math.Atan2(p.VY, p.VX), 12*Dt)
		// The koi's wake, and a thread of gold.
		r.Ink.Push(p.X, p.Y, 2.5, p.VX*0.35, p.VY*0.35)
		r.Ink.Soak(p.X, p.Y, 3, 0.05)
	}

	if in.Swirl && p.SwirlT <= 0 {
		r.swirl()
	}
	if in.Fire && p.FireT <= 0 {
		p.FireT = 1 / k.FireRate
		r.volley()
	}
	if k.GoldHeal > 0 && r.Ink.WetAt(p.X, p.Y, ink.Gold) > 0.25 {
		before := p.HP
		p.HP = min(k.MaxHP, p.HP+k.GoldHeal*Dt)
		if int(before) != int(p.HP) && int(p.HP)%5 == 0 {
			r.emit(EvHeal, p.X, p.Y, 1, 0)
		}
	}
}

func (r *Run) volley() {
	p, k := &r.P, &r.Kit
	n := k.Shots
	mx, my := p.X+math.Cos(p.Aim)*PlayerRadius, p.Y+math.Sin(p.Aim)*PlayerRadius
	for i := range n {
		a := p.Aim
		if n > 1 {
			a += k.Spread * (float64(i)/float64(n-1)*2 - 1)
		}
		r.Shots = append(r.Shots, &Shot{
			X: mx, Y: my, VX: math.Cos(a) * k.ShotSpeed, VY: math.Sin(a) * k.ShotSpeed,
			Life: ShotLife, Dmg: k.ShotDamage, Pierce: k.Pierce,
		})
	}
	r.Ink.Splat(mx, my, 1.0, ink.Gold, 0.15, 0.2)
	r.emit(EvShot, mx, my, float64(n), 0)
}

// swirl throws the water out in a whirl: darts are flung away, creatures
// pushed back.
func (r *Run) swirl() {
	p, k := &r.P, &r.Kit
	p.SwirlT = k.SwirlWait
	R := k.SwirlRadius
	r.Ink.Burst(p.X, p.Y, R, 85, 70)
	r.Ink.Splat(p.X, p.Y, 3, ink.Gold, 0.6, 0.8)
	r.emit(EvSwirl, p.X, p.Y, R, 0)
	for _, d := range r.Darts {
		dx, dy := d.X-p.X, d.Y-p.Y
		l := hypot(dx, dy)
		if l > R || d.Gold {
			continue
		}
		if l < 1e-3 {
			dx, dy, l = 1, 0, 1
		}
		sp := math.Max(hypot(d.VX, d.VY), 40)
		d.VX, d.VY = dx/l*sp, dy/l*sp
		d.Life = math.Max(d.Life, 1.2)
		if k.Undertow {
			d.Gold = true
			d.Dmg = math.Max(d.Dmg, 14)
		}
		r.emit(EvDeflect, d.X, d.Y, 1, 0)
	}
	for _, c := range r.Creatures {
		dx, dy := c.X-p.X, c.Y-p.Y
		l := hypot(dx, dy)
		if l > R+c.R || c.Kind == Kraken {
			continue
		}
		if l < 1e-3 {
			dx, dy, l = 1, 0, 1
		}
		push := 60 * (1 - l/(R+c.R)) / c.mass()
		c.VX += dx / l * push
		c.VY += dy / l * push
		if k.SwirlHurt > 0 {
			r.damage(c, k.SwirlHurt*(1-l/(R+c.R)*0.5), c.X, c.Y)
		}
	}
}

func (r *Run) stepShots() {
	k := &r.Kit
	out := r.Shots[:0]
	for _, s := range r.Shots {
		s.Life -= Dt
		fx, fy := r.Ink.VelAt(s.X, s.Y)
		s.X += (s.VX + fx*ShotCarry) * Dt
		s.Y += (s.VY + fy*ShotCarry) * Dt
		if k.GoldTrail {
			r.Ink.Splat(s.X, s.Y, 1.3, ink.Gold, 0.12, 0.15)
		}
		dead := s.Life <= 0 || s.X < 0 || s.Y < 0 || s.X > ink.W || s.Y > ink.H
		if !dead && r.Boss != nil && r.hitArm(r.Boss, s.X, s.Y, s.Dmg) {
			r.Ink.Splat(s.X, s.Y, k.Splash, ink.Gold, 0.45, 0.5)
			dead = true
		}
		if !dead {
			for _, c := range r.Creatures {
				if c.HP <= 0 || containsID(s.hit, c.ID) {
					continue
				}
				if hypot(c.X-s.X, c.Y-s.Y) < c.R+0.6 {
					r.damage(c, s.Dmg, s.X, s.Y)
					r.Ink.Splat(s.X, s.Y, k.Splash, ink.Gold, 0.45, 0.5)
					r.Ink.Splat(s.X, s.Y, k.Splash*0.8, c.Pig, 0.35, 0.4)
					r.Ink.Push(s.X, s.Y, 2.5, s.VX*0.4, s.VY*0.4)
					c.VX += s.VX * 0.08 / c.mass()
					c.VY += s.VY * 0.08 / c.mass()
					s.hit = append(s.hit, c.ID)
					if s.Pierce <= 0 {
						dead = true
						break
					}
					s.Pierce--
				}
			}
		}
		if dead {
			if s.Life <= 0 {
				// A spent shot leaves a small drop of gold.
				r.Ink.Splat(s.X, s.Y, 1.4, ink.Gold, 0.25, 0.3)
			}
			continue
		}
		out = append(out, s)
	}
	r.Shots = out
}

func containsID(ids []int, id int) bool {
	for _, i := range ids {
		if i == id {
			return true
		}
	}
	return false
}

func (r *Run) stepDarts() {
	p := &r.P
	out := r.Darts[:0]
	for _, d := range r.Darts {
		d.Life -= Dt
		fx, fy := r.Ink.VelAt(d.X, d.Y)
		carry := DartCarry
		if d.Gold {
			carry = ShotCarry // thrown back, it flies true
		}
		d.X += (d.VX + fx*carry) * Dt
		d.Y += (d.VY + fy*carry) * Dt
		pig := d.Pig
		if d.Gold {
			pig = ink.Gold
		}
		if r.r.Float() < 0.3 {
			r.Ink.Splat(d.X, d.Y, 0.8, pig, 0.07, 0.1)
		}
		dead := d.Life <= 0 || d.X < 0 || d.Y < 0 || d.X > ink.W || d.Y > ink.H
		if !dead && !d.Gold && hypot(d.X-p.X, d.Y-p.Y) < PlayerRadius+0.5 {
			r.hurt(d.Dmg, d.X, d.Y)
			dead = true
		}
		if !dead && d.Gold {
			for _, c := range r.Creatures {
				if c.HP > 0 && hypot(c.X-d.X, c.Y-d.Y) < c.R+0.5 {
					r.damage(c, d.Dmg, d.X, d.Y)
					dead = true
					break
				}
			}
		}
		if dead {
			size, amt := 1.6, 0.6
			if d.Big {
				size, amt = 2.4, 0.45
			}
			r.Ink.Splat(d.X, d.Y, size, pig, amt, 0.6)
			continue
		}
		out = append(out, d)
	}
	r.Darts = out
}

// burn hurts the koi for swimming in wet creature ink.
func (r *Run) burn() {
	p := &r.P
	h := r.Ink.HostileAt(p.X, p.Y)
	p.Burning = math.Max(0, h-InkFloor)
	if p.Burning <= 0 || p.DashLeft > 0 {
		return
	}
	d := InkBurn * math.Min(p.Burning, 1.5) * r.Kit.InkHurt * Dt
	p.HP -= d
	r.PageHurt += d
}
