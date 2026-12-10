// Package ink simulates watercolour on a sheet of paper: water that flows
// (a stable-fluids solver with vorticity), pigments carried by it while wet,
// paper that dries, and pigment that settles into the paper as it does.
//
// Everything is on one grid of W × H cells. Positions are in cells: (0, 0)
// is the top-left corner of the sheet, (W, H) the bottom-right.
package ink

import "math"

// The size of the sheet, in cells.
const (
	W = 192
	H = 120
	N = W * H
)

// The water's velocity lives on a coarser grid, two sheet cells to a side:
// the pressure solve is four times cheaper there and settles far better.
const (
	VS = 2 // sheet cells per velocity cell
	VW = W / VS
	VH = H / VS
	VN = VW * VH
)

// Pigment is one colour of ink.
type Pigment int

// The pigments. Gold is the player's; the others belong to the creatures.
const (
	Gold Pigment = iota
	Crimson
	Indigo
	Violet
	Viridian
	Sepia
	NumPigments
)

// Names of the pigments, as a painter would say them.
var Names = [NumPigments]string{"gold", "crimson", "indigo", "violet", "viridian", "sepia"}

// Tuning. Times are in seconds.
const (
	// Drag slows the water: a little on wet paper, a lot on dry.
	DragWet = 1.2
	DragDry = 7.0
	// Vorticity keeps swirls alive.
	Vorticity = 9.0
	// Evaporation is how fast wet paper dries, per second.
	Evaporation = 0.16
	// Settle is how fast pigment sinks into the paper. It is quicker as
	// the paper dries.
	Settle = 0.35
	// Bleed spreads pigment through wet paper, for soft edges and blooms.
	Bleed = 0.9
	// WashRate is how fast gold cancels creature ink where they meet.
	WashRate = 3.0
	// SolverPasses is how many relaxation passes the pressure solve makes.
	SolverPasses = 30
)

// Sim is a sheet of paper with water and ink on it.
type Sim struct {
	U, V   []float32 // the water's velocity on the coarse grid, sheet cells per second
	Water  []float32 // how wet the paper is, 0 dry to 1 soaked
	Wet    [NumPigments][]float32
	Dry    [NumPigments][]float32
	Drying float32 // multiplies settling and evaporation (an upgrade can raise it)

	u0, v0, p, div, curl, vw []float32 // coarse grid
	tmp, fu, fv              []float32 // sheet grid
}

// New returns a clean, dry sheet.
func New() *Sim {
	s := &Sim{Drying: 1}
	mk := func() []float32 { return make([]float32, N) }
	mv := func() []float32 { return make([]float32, VN) }
	s.U, s.V = mv(), mv()
	s.u0, s.v0, s.p, s.div, s.curl, s.vw = mv(), mv(), mv(), mv(), mv(), mv()
	s.Water, s.tmp, s.fu, s.fv = mk(), mk(), mk(), mk()
	for i := range s.Wet {
		s.Wet[i], s.Dry[i] = mk(), mk()
	}
	return s
}

// Clear makes the sheet new again.
func (s *Sim) Clear() {
	for _, a := range [][]float32{s.U, s.V, s.Water, s.p} {
		clear(a)
	}
	for i := range s.Wet {
		clear(s.Wet[i])
		clear(s.Dry[i])
	}
}

func idx(x, y int) int { return y*W + x }

// footprint calls f for every cell within r of (x, y) with a weight that
// falls smoothly from 1 at the centre to 0 at r.
func footprint(x, y, r float64, f func(i int, w, dx, dy float32)) {
	footprintOn(W, H, x, y, r, f)
}

// footprintOn is footprint on a grid of gw × gh cells.
func footprintOn(gw, gh int, x, y, r float64, f func(i int, w, dx, dy float32)) {
	x0, x1 := max(0, int(x-r)), min(gw-1, int(x+r)+1)
	y0, y1 := max(0, int(y-r)), min(gh-1, int(y+r)+1)
	r2 := r * r
	for cy := y0; cy <= y1; cy++ {
		dy := float64(cy) + 0.5 - y
		for cx := x0; cx <= x1; cx++ {
			dx := float64(cx) + 0.5 - x
			d2 := dx*dx + dy*dy
			if d2 >= r2 {
				continue
			}
			t := 1 - d2/r2
			f(cy*gw+cx, float32(t*t), float32(dx), float32(dy))
		}
	}
}

// Splat drops ink: amount of pigment and some water, in a soft disc.
func (s *Sim) Splat(x, y, r float64, p Pigment, amount, water float64) {
	wet := s.Wet[p]
	footprint(x, y, r, func(i int, w, _, _ float32) {
		wet[i] = min(wet[i]+float32(amount)*w, 4)
		s.Water[i] = min(1, s.Water[i]+float32(water)*w)
	})
}

// Wet soaks the paper without colour.
func (s *Sim) Soak(x, y, r, water float64) {
	footprint(x, y, r, func(i int, w, _, _ float32) {
		s.Water[i] = min(1, s.Water[i]+float32(water)*w)
	})
}

// Push moves the water in a soft disc by (fx, fy) cells per second.
func (s *Sim) Push(x, y, r, fx, fy float64) {
	footprintOn(VW, VH, x/VS, y/VS, math.Max(1.2, r/VS), func(i int, w, _, _ float32) {
		s.U[i] += float32(fx) * w
		s.V[i] += float32(fy) * w
	})
}

// Burst throws the water outward from (x, y) in a ring of short jets and
// spins it: out is the jets' speed, spin the speed round (positive is
// clockwise on screen). Water can't simply flow out of a point, so each jet
// becomes a pair of little whirls that carries ink outward in a petal.
func (s *Sim) Burst(x, y, r, out, spin float64) {
	const jets = 7
	a0 := spin * 0.01
	for j := range jets {
		a := a0 + float64(j)*2*math.Pi/jets + 0.35*math.Sin(float64(j)*2.7+x)
		c, sn := math.Cos(a), math.Sin(a)
		k := 0.75 + 0.5*math.Abs(math.Sin(float64(j)*1.9+y))
		jx, jy := x+c*r*0.35, y+sn*r*0.35
		s.Push(jx, jy, r*0.32, (c*out-sn*spin*0.4)*k, (sn*out+c*spin*0.4)*k)
	}
	if spin != 0 {
		rv := math.Max(1.5, r/VS)
		footprintOn(VW, VH, x/VS, y/VS, rv, func(i int, w, dx, dy float32) {
			d := float32(math.Sqrt(float64(dx*dx+dy*dy))) + 1e-3
			k := w * min(1, d/float32(rv*0.3))
			s.U[i] += -dy / d * float32(spin) * k * 0.6
			s.V[i] += dx / d * float32(spin) * k * 0.6
		})
	}
	s.Soak(x, y, r, 0.35)
}

// sample reads a field at a point in cells, bilinearly, clamped to the sheet.
func sample(f []float32, x, y float64) float32 { return sampleOn(f, W, H, x, y) }

// sampleOn reads a field on a grid of gw × gh cells.
func sampleOn(f []float32, gw, gh int, x, y float64) float32 {
	x -= 0.5
	y -= 0.5
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x > float64(gw)-1.001 {
		x = float64(gw) - 1.001
	}
	if y > float64(gh)-1.001 {
		y = float64(gh) - 1.001
	}
	ix, iy := int(x), int(y)
	fx, fy := float32(x-float64(ix)), float32(y-float64(iy))
	i := iy*gw + ix
	a := f[i] + (f[i+1]-f[i])*fx
	b := f[i+gw] + (f[i+gw+1]-f[i+gw])*fx
	return a + (b-a)*fy
}

// VelAt is the water's velocity at a point.
func (s *Sim) VelAt(x, y float64) (float64, float64) {
	return float64(sampleOn(s.U, VW, VH, x/VS, y/VS)), float64(sampleOn(s.V, VW, VH, x/VS, y/VS))
}

// WetAt is how much wet pigment p there is at a point.
func (s *Sim) WetAt(x, y float64, p Pigment) float64 { return float64(sample(s.Wet[p], x, y)) }

// WaterAt is how wet the paper is at a point.
func (s *Sim) WaterAt(x, y float64) float64 { return float64(sample(s.Water, x, y)) }

// HostileAt is how much wet creature ink there is at a point: all the
// pigments but gold.
func (s *Sim) HostileAt(x, y float64) float64 {
	t := 0.0
	for p := Crimson; p < NumPigments; p++ {
		t += s.WetAt(x, y, p)
	}
	return t
}

// Total is all the pigment p on the sheet, wet and dry.
func (s *Sim) Total(p Pigment) float64 {
	t := 0.0
	for i := range N {
		t += float64(s.Wet[p][i] + s.Dry[p][i])
	}
	return t
}

// Step moves the water and the ink on by dt seconds.
func (s *Sim) Step(dt float64) {
	d := float32(dt)
	s.coarseWater()
	s.confine(d)
	s.drag(d)
	s.walls()
	s.project()
	copy(s.u0, s.U)
	copy(s.v0, s.V)
	s.advectV(s.U, s.u0, d)
	s.advectV(s.V, s.v0, d)
	s.walls()
	s.project()
	s.upsample()
	for p := range s.Wet {
		copy(s.tmp, s.Wet[p])
		s.advect(s.Wet[p], s.tmp, d)
		conserve(s.Wet[p], s.tmp)
	}
	copy(s.tmp, s.Water)
	s.advect(s.Water, s.tmp, d)
	s.bleed(d)
	s.wash(d)
	s.dry(d)
}

// drag slows the water, much more where the paper is dry.
func (s *Sim) drag(dt float32) {
	for i := range VN {
		k := DragDry + (DragWet-DragDry)*s.vw[i]
		f := 1 / (1 + k*dt)
		s.U[i] *= f
		s.V[i] *= f
	}
}

// walls stop the water at the edges of the sheet.
func (s *Sim) walls() {
	for x := range VW {
		s.V[x] = 0
		s.V[(VH-1)*VW+x] = 0
	}
	for y := range VH {
		s.U[y*VW] = 0
		s.U[y*VW+VW-1] = 0
	}
}

// coarseWater averages the paper's wetness onto the velocity grid.
func (s *Sim) coarseWater() {
	for y := range VH {
		for x := range VW {
			i := idx(x*VS, y*VS)
			s.vw[y*VW+x] = 0.25 * (s.Water[i] + s.Water[i+1] + s.Water[i+W] + s.Water[i+W+1])
		}
	}
}

// upsample spreads the coarse velocity over the sheet, for carrying ink.
func (s *Sim) upsample() {
	for y := range H {
		fy := (float64(y) + 0.5) / VS
		for x := range W {
			fx := (float64(x) + 0.5) / VS
			i := idx(x, y)
			s.fu[i] = sampleOn(s.U, VW, VH, fx, fy)
			s.fv[i] = sampleOn(s.V, VW, VH, fx, fy)
		}
	}
}

// confine adds back the small swirls that the solver smooths away.
func (s *Sim) confine(dt float32) {
	const w = VW
	for y := 1; y < VH-1; y++ {
		for x := 1; x < VW-1; x++ {
			i := y*w + x
			s.curl[i] = 0.5 * ((s.V[i+1] - s.V[i-1]) - (s.U[i+w] - s.U[i-w])) / VS
		}
	}
	for y := 2; y < VH-2; y++ {
		for x := 2; x < VW-2; x++ {
			i := y*w + x
			gx := 0.5 * (abs(s.curl[i+1]) - abs(s.curl[i-1]))
			gy := 0.5 * (abs(s.curl[i+w]) - abs(s.curl[i-w]))
			l := float32(math.Sqrt(float64(gx*gx+gy*gy))) + 1e-5
			gx, gy = gx/l, gy/l
			c := s.curl[i] * Vorticity * dt * s.vw[i] * VS
			s.U[i] += gy * c
			s.V[i] -= gx * c
		}
	}
}

func abs(f float32) float32 {
	if f < 0 {
		return -f
	}
	return f
}

// project makes the flow free of divergence: water neither appears nor
// vanishes, it swirls. Red-black Gauss-Seidel with over-relaxation.
func (s *Sim) project() {
	for y := range VH {
		for x := range VW {
			i := y*VW + x
			var r, l, d, u float32
			if x < VW-1 {
				r = s.U[i+1]
			}
			if x > 0 {
				l = s.U[i-1]
			}
			if y < VH-1 {
				d = s.V[i+VW]
			}
			if y > 0 {
				u = s.V[i-VW]
			}
			s.div[i] = -0.5 * (r - l + d - u)
		}
	}
	const omega = 1.75
	p := s.p
	for range SolverPasses {
		for parity := range 2 {
			for y := range VH {
				x0 := (y + parity) & 1
				for x := x0; x < VW; x += 2 {
					i := y*VW + x
					var sum float32
					n := float32(0)
					if x > 0 {
						sum += p[i-1]
						n++
					}
					if x < VW-1 {
						sum += p[i+1]
						n++
					}
					if y > 0 {
						sum += p[i-VW]
						n++
					}
					if y < VH-1 {
						sum += p[i+VW]
						n++
					}
					g := (s.div[i] + sum) / n
					p[i] += omega * (g - p[i])
				}
			}
		}
	}
	for y := range VH {
		for x := range VW {
			i := y*VW + x
			pc := p[i]
			pr, pl, pd, pu := pc, pc, pc, pc
			if x < VW-1 {
				pr = p[i+1]
			}
			if x > 0 {
				pl = p[i-1]
			}
			if y < VH-1 {
				pd = p[i+VW]
			}
			if y > 0 {
				pu = p[i-VW]
			}
			s.U[i] -= 0.5 * (pr - pl)
			s.V[i] -= 0.5 * (pd - pu)
		}
	}
}

// advect carries field src along the flow into dst, looking back in time.
func (s *Sim) advect(dst, src []float32, dt float32) {
	for y := range H {
		for x := range W {
			i := idx(x, y)
			px := float32(x) - dt*s.fu[i]
			py := float32(y) - dt*s.fv[i]
			if px < 0 {
				px = 0
			}
			if py < 0 {
				py = 0
			}
			if px > W-1.001 {
				px = W - 1.001
			}
			if py > H-1.001 {
				py = H - 1.001
			}
			ix, iy := int(px), int(py)
			fx, fy := px-float32(ix), py-float32(iy)
			j := idx(ix, iy)
			a := src[j] + (src[j+1]-src[j])*fx
			b := src[j+W] + (src[j+W+1]-src[j+W])*fx
			dst[i] = a + (b-a)*fy
		}
	}
}

// conserve scales a carried field so it holds as much as before: looking
// back along the flow is not exact, and ink pressed against an edge would
// otherwise fade away.
func conserve(f, before []float32) {
	var a, b float64
	for i := range f {
		a += float64(before[i])
		b += float64(f[i])
	}
	if a < 1e-6 || b < 1e-6 {
		return
	}
	k := float32(math.Max(0.8, math.Min(1.25, a/b)))
	if k > 0.9999 && k < 1.0001 {
		return
	}
	for i := range f {
		f[i] *= k
	}
}

// advectV carries a coarse velocity component along the coarse flow.
func (s *Sim) advectV(dst, src []float32, dt float32) {
	k := dt / VS
	for y := range VH {
		for x := range VW {
			i := y*VW + x
			px := float32(x) - k*s.u0[i]
			py := float32(y) - k*s.v0[i]
			px = max(0, min(px, VW-1.001))
			py = max(0, min(py, VH-1.001))
			ix, iy := int(px), int(py)
			fx, fy := px-float32(ix), py-float32(iy)
			j := iy*VW + ix
			a := src[j] + (src[j+1]-src[j])*fx
			b := src[j+VW] + (src[j+VW+1]-src[j+VW])*fx
			dst[i] = a + (b-a)*fy
		}
	}
}

// bleed lets wet pigment creep through wet paper.
func (s *Sim) bleed(dt float32) {
	for p := range s.Wet {
		f := s.Wet[p]
		copy(s.tmp, f)
		for y := 1; y < H-1; y++ {
			for x := 1; x < W-1; x++ {
				i := idx(x, y)
				w := s.Water[i]
				if w < 0.05 {
					continue
				}
				avg := 0.25 * (s.tmp[i-1] + s.tmp[i+1] + s.tmp[i-W] + s.tmp[i+W])
				k := min(1, Bleed*dt*w*w*4)
				f[i] += (avg - s.tmp[i]) * k
			}
		}
	}
}

// wash lets gold cancel creature ink where both are wet.
func (s *Sim) wash(dt float32) {
	g := s.Wet[Gold]
	for i := range N {
		if g[i] < 1e-3 {
			continue
		}
		var hostile float32
		for p := Crimson; p < NumPigments; p++ {
			hostile += s.Wet[p][i]
		}
		if hostile < 1e-3 {
			continue
		}
		m := min(g[i], hostile) * min(1, WashRate*dt)
		k := 1 - m/hostile
		for p := Crimson; p < NumPigments; p++ {
			s.Wet[p][i] *= k
		}
		g[i] -= m * 0.35
	}
}

// dry evaporates water and settles pigment into the paper.
func (s *Sim) dry(dt float32) {
	ev := Evaporation * dt * s.Drying
	rate := s.tmp
	k := Settle * dt * s.Drying
	for i, w := range s.Water {
		rate[i] = min(1, k*(1.25-w))
		s.Water[i] = max(0, w-ev)
	}
	for p := range s.Wet {
		wet, dry := s.Wet[p], s.Dry[p]
		for i, r := range rate {
			m := wet[i] * r
			wet[i] -= m
			dry[i] = min(dry[i]+m, 6)
		}
	}
}
