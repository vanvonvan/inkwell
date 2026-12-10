package render

import (
	_ "embed"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/inkwell/internal/game"
	"github.com/vanvonvan/inkwell/internal/ink"
)

//go:embed brush.kage
var brushSrc []byte

// Shapes the brush shader knows.
const (
	shDisc = iota
	shBlot
	shQuill
	shSpinner
	shSplitter
	shWell
	shMantle
	shFin
	shRing
	shDart
	shFlat
	shLift
	shStroke
)

// Absorb is each pigment's absorbance of red, green and blue light, as in
// the paint shader.
var Absorb = [ink.NumPigments][3]float32{
	ink.Gold:     {0.04, 0.32, 1.45},
	ink.Crimson:  {0.10, 1.55, 1.10},
	ink.Indigo:   {1.35, 0.95, 0.28},
	ink.Violet:   {0.75, 1.30, 0.32},
	ink.Viridian: {1.30, 0.30, 0.85},
	ink.Sepia:    {0.60, 0.88, 1.20},
}

var (
	koiOrange = [3]float32{0.05, 0.72, 1.85}
	koiSpot   = [3]float32{0.08, 1.55, 1.45}
	koiFin    = [3]float32{0.03, 0.40, 1.25}
	shadowInk = [3]float32{0.55, 0.55, 0.5}
	sumi      = [3]float32{1.6, 1.6, 1.5}
)

// glazeMin keeps the darkest of overlapping marks, so a body built of
// many discs reads as one wash.
var glazeMin = ebiten.Blend{
	BlendFactorSourceRGB:        ebiten.BlendFactorOne,
	BlendFactorSourceAlpha:      ebiten.BlendFactorOne,
	BlendFactorDestinationRGB:   ebiten.BlendFactorOne,
	BlendFactorDestinationAlpha: ebiten.BlendFactorOne,
	BlendOperationRGB:           ebiten.BlendOperationMin,
	BlendOperationAlpha:         ebiten.BlendOperationMax,
}

// multiply lays a transmittance over what is already drawn.
var multiply = ebiten.Blend{
	BlendFactorSourceRGB:        ebiten.BlendFactorZero,
	BlendFactorSourceAlpha:      ebiten.BlendFactorZero,
	BlendFactorDestinationRGB:   ebiten.BlendFactorSourceColor,
	BlendFactorDestinationAlpha: ebiten.BlendFactorOne,
	BlendOperationRGB:           ebiten.BlendOperationAdd,
	BlendOperationAlpha:         ebiten.BlendOperationAdd,
}

// effect is a short-lived mark: a ring that grows and fades.
type effect struct {
	x, y     float64
	r0, r1   float64 // radius from and to, cells
	age, end float64
	pig      [3]float32
	density  float32
}

// Painter remembers what the pictures need between frames: the koi's
// path, the effects in flight, the shake.
type Painter struct {
	trail   [][2]float64
	phase   float64 // the koi's swimming stroke
	effects []effect
	trauma  float64
	ShakeX  float64 // pixels, applied by the caller
	ShakeY  float64
	ghosts  []ghost
	t       float64
	lift    *batch // where the koi's lift goes, while drawing
}

type ghost struct {
	x, y, heading, age float64
}

// NewPainter starts a painter for a new page.
func NewPainter() *Painter { return &Painter{} }

// Feed takes one tick's events and advances the effects by dt.
func (p *Painter) Feed(r *game.Run, dt float64) {
	p.t += dt
	for _, e := range r.Events {
		switch e.Kind {
		case game.EvSwirl:
			p.effects = append(p.effects, effect{e.X, e.Y, 2, e.Size, 0, 0.4, Absorb[ink.Gold], 1.6})
			p.effects = append(p.effects, effect{e.X, e.Y, 1, e.Size * 0.7, 0, 0.3, Absorb[ink.Indigo], 0.5})
			p.trauma += 0.15
		case game.EvKill:
			pig := Absorb[game.Kinds[e.Who].Pig]
			p.effects = append(p.effects, effect{e.X, e.Y, e.Size, e.Size*3.2 + 2, 0, 0.45, pig, 1.4})
			p.trauma += 0.05 + 0.02*e.Size
		case game.EvHurt:
			p.effects = append(p.effects, effect{e.X, e.Y, 1, 7, 0, 0.35, Absorb[ink.Crimson], 1.8})
			p.trauma += 0.4
		case game.EvBossSlam:
			p.effects = append(p.effects, effect{e.X, e.Y, e.Size * 0.5, e.Size * 2.2, 0, 0.5, Absorb[ink.Indigo], 2})
			p.trauma += 0.45
		case game.EvBossRise, game.EvBossPhase:
			p.effects = append(p.effects, effect{e.X, e.Y, 4, 40, 0, 0.9, Absorb[ink.Indigo], 1.4})
			p.trauma += 0.7
		case game.EvDeflect:
			p.effects = append(p.effects, effect{e.X, e.Y, 0.5, 2.5, 0, 0.2, Absorb[ink.Gold], 1.5})
		case game.EvPageClear:
			p.effects = append(p.effects, effect{e.X, e.Y, 3, 60, 0, 1.2, Absorb[ink.Gold], 1.0})
		}
	}
	keep := p.effects[:0]
	for _, f := range p.effects {
		f.age += dt
		if f.age < f.end {
			keep = append(keep, f)
		}
	}
	p.effects = keep

	// The koi's path, for its body to follow.
	k := &r.P
	if len(p.trail) == 0 || math.Hypot(k.X-p.trail[0][0], k.Y-p.trail[0][1]) > 0.12 {
		p.trail = append([][2]float64{{k.X, k.Y}}, p.trail...)
		if len(p.trail) > 80 {
			p.trail = p.trail[:80]
		}
	} else {
		p.trail[0] = [2]float64{k.X, k.Y}
	}
	sp := math.Hypot(k.VX, k.VY)
	p.phase += dt * (4 + sp*0.35)
	if k.DashLeft > 0 {
		p.ghosts = append(p.ghosts, ghost{k.X, k.Y, k.Heading, 0})
	}
	gk := p.ghosts[:0]
	for _, g := range p.ghosts {
		g.age += dt
		if g.age < 0.3 {
			gk = append(gk, g)
		}
	}
	p.ghosts = gk

	// Shake: trauma squared, decaying.
	p.trauma = math.Min(1, p.trauma)
	s := p.trauma * p.trauma * 9
	p.ShakeX = s * (math.Sin(p.t*71) + 0.5*math.Sin(p.t*113))
	p.ShakeY = s * (math.Cos(p.t*83) + 0.5*math.Sin(p.t*97))
	p.trauma = math.Max(0, p.trauma-dt*1.8)
}

// Reset forgets the koi's path, for a new page.
func (p *Painter) Reset() {
	p.trail, p.effects, p.ghosts, p.trauma = nil, nil, nil, 0
}

// spine samples the koi's path into n points spaced gap apart.
func (p *Painter) spine(k *game.Player, n int, gap float64) [][2]float64 {
	out := make([][2]float64, 0, n)
	out = append(out, [2]float64{k.X, k.Y})
	// Walk the trail.
	prev := [2]float64{k.X, k.Y}
	need := gap
	for _, q := range p.trail[min(1, len(p.trail)):] {
		for len(out) < n {
			d := math.Hypot(q[0]-prev[0], q[1]-prev[1])
			if d < need {
				need -= d
				prev = q
				break
			}
			f := need / d
			prev = [2]float64{prev[0] + (q[0]-prev[0])*f, prev[1] + (q[1]-prev[1])*f}
			out = append(out, prev)
			need = gap
		}
	}
	// If the trail is short, carry on straight back.
	hx, hy := math.Cos(k.Heading), math.Sin(k.Heading)
	for len(out) < n {
		l := out[len(out)-1]
		if len(out) >= 2 {
			a, b := out[len(out)-2], out[len(out)-1]
			dx, dy := b[0]-a[0], b[1]-a[1]
			if d := math.Hypot(dx, dy); d > 1e-6 {
				hx, hy = -dx/d, -dy/d
			}
		}
		out = append(out, [2]float64{l[0] - hx*gap, l[1] - hy*gap})
	}
	return out
}

// batch collects quads for one draw. Sheet cells map to screen pixels as
// ox + x*scale, oy + y*scale.
type batch struct {
	vs     []ebiten.Vertex
	is     []uint16
	scale  float64
	ox, oy float64
}

func (r *Renderer) newBatch(vs []ebiten.Vertex, is []uint16, shakeX, shakeY float64) *batch {
	return &batch{vs: vs[:0], is: is[:0], scale: r.Scale, ox: r.OffX + shakeX, oy: r.OffY + shakeY}
}

// quad adds a body at sheet position x, y with radius rad (cells), turned
// to angle; ext is how far the quad reaches, in radii.
func (b *batch) quad(x, y, rad, angle, ext float64, ab [3]float32, density float32, shape int, seed, flash, spin float64) {
	if density <= 0 || rad <= 0 {
		return
	}
	b.quadPx(b.ox+x*b.scale, b.oy+y*b.scale, rad*ext*b.scale, rad*ext*b.scale, ext, ext, angle, ab, density, shape, seed, flash, spin)
}

// quadPx adds a quad centred at cx, cy in pixels, sx by sy pixels from its
// centre, its local coordinates reaching ex by ey.
func (b *batch) quadPx(cx, cy, sx, sy, ex, ey, angle float64, ab [3]float32, density float32, shape int, seed, flash, spin float64) {
	c, sn := math.Cos(angle), math.Sin(angle)
	base := uint16(len(b.vs))
	for _, k := range [4][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		lx, ly := k[0]*sx, k[1]*sy
		b.vs = append(b.vs, ebiten.Vertex{
			DstX: float32(cx + lx*c - ly*sn), DstY: float32(cy + lx*sn + ly*c),
			SrcX: float32(k[0] * ex), SrcY: float32(k[1] * ey),
			ColorR: ab[0], ColorG: ab[1], ColorB: ab[2], ColorA: density,
			Custom0: float32(shape), Custom1: float32(seed), Custom2: float32(flash), Custom3: float32(spin),
		})
	}
	b.is = append(b.is, base, base+1, base+2, base+1, base+3, base+2)
}

var shapeOf = [game.NumKinds]int{
	game.Blot: shBlot, game.Quill: shQuill, game.Spinner: shSpinner, game.Splitter: shSplitter,
	game.Mite: shBlot, game.Well: shWell, game.Kraken: shMantle,
}

// DrawActors paints the creatures, the koi, the shots and darts and the
// effects over the sheet.
func (r *Renderer) DrawActors(dst *ebiten.Image, run *game.Run, p *Painter) {
	r.ensureBrush()
	b := r.newBatch(r.vbuf, r.ibuf, p.ShakeX, p.ShakeY)
	lift := r.newBatch(r.lvbuf, r.libuf, p.ShakeX, p.ShakeY)
	t := r.Time

	// The boss's arms first, beneath its body.
	if run.Boss != nil {
		c := run.Boss
		for i := range c.Arms {
			a := &c.Arms[i]
			fade := 1.0
			if a.Cut {
				fade = math.Max(0, 1-a.Fade)
				if fade <= 0 {
					continue
				}
			}
			flash := 0.0
			if a.Hit < 0.1 {
				flash = 1 - a.Hit/0.1
			}
			ab := Absorb[c.Pig]
			if a.Slam > 0 {
				// A raised arm darkens, readying.
				ab = [3]float32{ab[0] * 1.3, ab[1] * 1.3, ab[2] * 1.4}
			}
			last := float64(len(a.P) - 1)
			for j := len(a.P) - 1; j >= 1; j-- {
				q, q0 := a.P[j], a.P[j-1]
				// Discs close enough that the arm reads as one stroke.
				tipRad := 2.1 - 1.6*float64(j)/last
				step := math.Min(0.5, tipRad*0.35/game.ArmSeg)
				for h := 0.0; h < 1; h += step {
					f := (float64(j) - h) / last
					rad := 2.1 - 1.6*f
					x, y := q[0]+(q0[0]-q[0])*h, q[1]+(q0[1]-q[1])*h
					b.quad(x, y, rad, 0, 1.2, ab, float32(2.0*fade), shFlat, 0, flash, 0)
				}
				lift.quad(q[0], q[1], (2.1-1.6*float64(j)/last)*1.8, 0, 1, ab, float32(0.3*fade), shLift, 0, 0, 0)
			}
			// A slam to come: a shadow that darkens as it nears.
			if a.Slam > 0 && !a.Cut {
				k := 1 - a.Slam/game.SlamWarn
				b.quad(a.SlamX, a.SlamY, game.SlamRadius*(1.3-0.3*k), 0, 1.2, Absorb[ink.Indigo], float32(0.6+1.4*k), shRing, 1, 0, 0)
				b.quad(a.SlamX, a.SlamY, game.SlamRadius, 0, 1.2, shadowInk, float32(0.35*k), shDisc, 2, 0, 0)
			}
		}
	}

	for _, c := range run.Creatures {
		flash := 0.0
		if c.Hit < 0.09 {
			flash = 1 - c.Hit/0.09
		}
		// Bleeding in as it arrives.
		in := math.Min(1, c.Enter/0.45)
		face := math.Atan2(run.P.Y-c.Y, run.P.X-c.X)
		spin := c.T * 2.2
		rad := c.R * 1.3
		switch c.Kind {
		case game.Spinner:
			face = 0
		case game.Splitter:
			spin = c.T * 0.8
		case game.Kraken:
			face = 0
			rad = c.R * 1.2
		case game.Well:
			face = c.T * 0.3
		case game.Quill:
			rad = c.R * 1.6
		}
		den := float32(1.9 * in)
		ab := Absorb[c.Pig]
		if c.Kind == game.Kraken {
			den = 2.3 * float32(in)
			ab = [3]float32{ab[0] * 1.2, ab[1] * 1.25, ab[2] * 1.4}
		}
		lift.quad(c.X, c.Y, rad*1.9, 0, 1, Absorb[0], float32(0.55*in), shLift, 0, 0, 0)
		b.quad(c.X+0.35, c.Y+0.55, rad*0.85, face, 1.4, shadowInk, float32(0.07*in), shFlat, 0, 0, 0)
		b.quad(c.X, c.Y, rad, face, 1.4, ab, den, shapeOf[c.Kind], float64(c.ID%17)*0.37, flash, spin)
		if c.Kind == game.Kraken && c.Armoured() {
			// Its armour: a dark ring that the cut arms break.
			b.quad(c.X, c.Y, rad*1.18, 0, 1.2, sumi, 0.25+0.1*float32(math.Sin(t*3)), shRing, 3, 0, 0)
		}
	}

	// Darts and shots.
	for _, d := range run.Darts {
		ab := Absorb[d.Pig]
		if d.Gold {
			ab = Absorb[ink.Gold]
		}
		a := math.Atan2(d.VY, d.VX)
		if d.Big {
			b.quad(d.X, d.Y, 0.95, a, 1.3, ab, 1.9, shDisc, d.X, 0, 0)
			b.quad(d.X, d.Y, 0.3, a, 1.3, ab, 0.2, shDisc, d.Y, 1, 0)
		} else {
			b.quad(d.X, d.Y, 1.6, a, 1.1, ab, 2.4, shDart, 0, 0, 0)
		}
	}
	for _, s := range run.Shots {
		a := math.Atan2(s.VY, s.VX)
		b.quad(s.X, s.Y, 0.95, a, 1.3, koiOrange, 1.6, shDisc, s.X, 0, 0)
		b.quad(s.X-math.Cos(a)*1.3, s.Y-math.Sin(a)*1.3, 0.6, a, 1.3, Absorb[ink.Gold], 1.0, shFlat, s.Y, 0, 0)
	}

	// The koi's dash ghosts.
	for _, g := range p.ghosts {
		f := 1 - g.age/0.3
		b.quad(g.X(), g.Y(), game.PlayerRadius*1.1, g.heading, 1.3, Absorb[ink.Gold], float32(0.7*f), shDisc, 4, 0, 0)
	}
	p.lift = lift
	koi(b, &run.P, p, t)
	p.lift = nil

	for _, f := range p.effects {
		k := f.age / f.end
		e := 1 - (1-k)*(1-k)
		rad := f.r0 + (f.r1-f.r0)*e
		b.quad(f.x, f.y, rad, 0, 1.15, f.pig, f.density*float32(1-k), shRing, f.x, 0, 0)
	}

	if len(b.vs) == 0 {
		return
	}
	if len(lift.vs) > 0 {
		lop := &ebiten.DrawTrianglesShaderOptions{}
		lop.Uniforms = map[string]any{"Time": float32(t)}
		dst.DrawTrianglesShader(lift.vs, lift.is, r.brush, lop)
	}
	r.lvbuf, r.libuf = lift.vs, lift.is
	r.glazeOnto(dst, b)
	r.vbuf, r.ibuf = b.vs, b.is
}

func (g ghost) X() float64 { return g.x }
func (g ghost) Y() float64 { return g.y }

// koi paints the gold koi: a body that follows its path and undulates,
// spots, fins, a fanned tail and two eyes.
func koi(b *batch, k *game.Player, p *Painter, now float64) {
	const n = 9
	sp := p.spine(k, n, game.PlayerRadius*0.95)
	flash := 0.0
	if k.Guard > 0 && k.DashLeft <= 0 && math.Sin(now*40) > 0 {
		flash = 0.55
	}
	if k.Hurt < 0.12 {
		flash = 1
	}
	prof := [n]float64{0.8, 0.95, 0.98, 0.92, 0.8, 0.66, 0.52, 0.4, 0.3}
	// Wave the spine side to side, more toward the tail.
	pts := make([][2]float64, n)
	ang := make([]float64, n)
	for i := range n {
		var dx, dy float64
		if i == 0 {
			dx, dy = sp[0][0]-sp[1][0], sp[0][1]-sp[1][1]
		} else {
			dx, dy = sp[i-1][0]-sp[i][0], sp[i-1][1]-sp[i][1]
		}
		a := math.Atan2(dy, dx)
		if math.Hypot(dx, dy) < 1e-6 {
			a = k.Heading
		}
		ang[i] = a
		w := math.Sin(p.phase*2.2-float64(i)*0.75) * 0.1 * float64(i)
		pts[i] = [2]float64{sp[i][0] - math.Sin(a)*w, sp[i][1] + math.Cos(a)*w}
	}
	R := game.PlayerRadius * 1.25
	// Lift the paint round the koi so it always reads.
	for i := 0; i < n && p.lift != nil; i += 2 {
		p.lift.quad(pts[i][0], pts[i][1], R*prof[i]*2.2, 0, 1, koiFin, 0.4, shLift, 0, 0, 0)
	}
	// Shadow beneath.
	// The body as a smooth stroke: discs between the spine's points too.
	type dab struct{ x, y, r, a float64 }
	var body []dab
	for i := 0; i < n-1; i++ {
		for h := 0.0; h < 1; h += 0.25 {
			body = append(body, dab{
				pts[i][0] + (pts[i+1][0]-pts[i][0])*h, pts[i][1] + (pts[i+1][1]-pts[i][1])*h,
				R * (prof[i] + (prof[i+1]-prof[i])*h), ang[i],
			})
		}
	}
	body = append(body, dab{pts[n-1][0], pts[n-1][1], R * prof[n-1], ang[n-1]})
	for _, d := range body {
		b.quad(d.x+0.4, d.y+0.6, d.r*0.9, d.a, 1.2, shadowInk, 0.08, shFlat, 0, 0, 0)
	}
	// Tail and fins under the body.
	tail := pts[n-1]
	ta := ang[n-1] + math.Pi + math.Sin(p.phase*2.2-7)*0.35
	b.quad(tail[0], tail[1], R*2.0, ta, 1.1, koiFin, 1.6, shFin, 1, flash, 0)
	for _, side := range []float64{-1, 1} {
		a := ang[2] + math.Pi + side*(1.85+0.3*math.Sin(p.phase*1.6+side))
		b.quad(pts[2][0], pts[2][1], R*1.5, a, 1.1, koiFin, 1.4, shFin, 2, flash, 0)
	}
	for _, d := range body {
		b.quad(d.x, d.y, d.r, d.a, 1.2, koiOrange, 1.2, shFlat, 0, flash, 0)
	}
	// Vermilion spots, as on a real koi.
	for _, s := range [][3]float64{{1, 0.35, 0.5}, {3, -0.3, 0.55}, {5, 0.2, 0.45}} {
		i := int(s[0])
		q, a := pts[i], ang[i]
		x := q[0] - math.Sin(a)*s[1]*R
		y := q[1] + math.Cos(a)*s[1]*R
		b.quad(x, y, R*s[2], a, 1.3, koiSpot, 1.5, shFlat, s[0]*3.1, flash, 0)
	}
	// Eyes.
	h := ang[0]
	for _, side := range []float64{-1, 1} {
		ex := pts[0][0] + math.Cos(h)*R*0.45 - math.Sin(h)*side*R*0.48
		ey := pts[0][1] + math.Sin(h)*R*0.45 + math.Cos(h)*side*R*0.48
		b.quad(ex, ey, R*0.17, 0, 1.3, sumi, 3, shDisc, 9, 0, 0)
	}
}

// glazeOnto paints a batch into the glaze, keeping the darkest of
// overlaps, then multiplies the glaze onto dst.
func (r *Renderer) glazeOnto(dst *ebiten.Image, b *batch) {
	r.ensureBrush()
	if len(b.vs) == 0 {
		return
	}
	// Only the part of the screen the batch touches.
	bd := dst.Bounds()
	x0, y0, x1, y1 := float32(math.Inf(1)), float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.Inf(-1))
	for _, v := range b.vs {
		x0, y0 = min(x0, v.DstX), min(y0, v.DstY)
		x1, y1 = max(x1, v.DstX), max(y1, v.DstY)
	}
	area := image.Rect(int(x0)-1, int(y0)-1, int(x1)+2, int(y1)+2).Intersect(bd)
	if area.Empty() {
		return
	}
	if r.glaze == nil || r.glaze.Bounds().Dx() < bd.Dx() || r.glaze.Bounds().Dy() < bd.Dy() {
		if r.glaze != nil {
			r.glaze.Deallocate()
		}
		r.glaze = ebiten.NewImage(bd.Dx(), bd.Dy())
	}
	// The glaze is used at the same place as dst, less dst's corner.
	local := area.Sub(bd.Min)
	g := r.glaze.SubImage(local).(*ebiten.Image)
	g.Fill(color.White)
	dx, dy := float32(bd.Min.X), float32(bd.Min.Y)
	if dx != 0 || dy != 0 {
		for i := range b.vs {
			b.vs[i].DstX -= dx
			b.vs[i].DstY -= dy
		}
	}
	op := &ebiten.DrawTrianglesShaderOptions{Blend: glazeMin}
	op.Uniforms = map[string]any{"Time": float32(r.Time)}
	g.DrawTrianglesShader(b.vs, b.is, r.brush, op)
	gop := &ebiten.DrawImageOptions{Blend: multiply}
	gop.GeoM.Translate(float64(area.Min.X), float64(area.Min.Y))
	dst.DrawImage(g, gop)
}

func (r *Renderer) ensureBrush() {
	if r.brush == nil {
		sh, err := ebiten.NewShader(brushSrc)
		if err != nil {
			panic(err)
		}
		r.brush = sh
	}
}

// Stroke paints a brush stroke w by h pixels centred at x, y, turned by
// angle, straight onto dst: a menu's highlight, a bar of health.
func (r *Renderer) Stroke(dst *ebiten.Image, x, y, w, h, angle float64, pig ink.Pigment, density float64, seed float64) {
	r.StrokeAbsorb(dst, x, y, w, h, angle, Absorb[pig], density, seed)
}

// StrokeAbsorb is Stroke with any colour of pigment.
func (r *Renderer) StrokeAbsorb(dst *ebiten.Image, x, y, w, h, angle float64, ab [3]float32, density float64, seed float64) {
	r.ensureBrush()
	b := &batch{}
	b.quadPx(x, y, w/2, h/2, 1, 1, angle, ab, float32(density), shStroke, seed, 0, w/h)
	op := &ebiten.DrawTrianglesShaderOptions{Blend: multiply}
	op.Uniforms = map[string]any{"Time": float32(r.Time)}
	dst.DrawTrianglesShader(b.vs, b.is, r.brush, op)
}

// Blot paints a round drop of pigment, r pixels across, at x, y.
func (r *Renderer) Blot(dst *ebiten.Image, x, y, rad float64, pig ink.Pigment, density float64) {
	b := &batch{scale: 1, ox: x, oy: y}
	b.quad(0, 0, rad, 0, 1.3, Absorb[pig], float32(density), shDisc, x*0.01, 0, 0)
	r.glazeOnto(dst, b)
}

// Icon paints one creature, or the koi (kind < 0), at x, y in pixels, with
// px pixels to a cell.
func (r *Renderer) Icon(dst *ebiten.Image, kind game.Kind, x, y, px, facing float64) {
	b := &batch{scale: px, ox: x, oy: y}
	if kind < 0 {
		k := &game.Player{Heading: facing, Hurt: 1}
		koi(b, k, &Painter{phase: r.Time * 3}, r.Time)
	} else {
		info := &game.Kinds[kind]
		b.scale = px * math.Min(1, 2.6/info.R) // big creatures are drawn smaller
		rad := info.R * 1.3
		if kind == game.Quill {
			rad = info.R * 1.6
		}
		b.quad(0, 0, rad, facing, 1.4, Absorb[info.Pig], 1.9, shapeOf[kind], float64(kind)*0.37, 0, r.Time*2.2)
	}
	r.glazeOnto(dst, b)
}
