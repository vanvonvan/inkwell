package ink

import (
	"math"
	"testing"
)

const dt = 1.0 / 60

func centroid(f []float32) (float64, float64, float64) {
	var sx, sy, t float64
	for y := range H {
		for x := range W {
			v := float64(f[idx(x, y)])
			sx += v * (float64(x) + 0.5)
			sy += v * (float64(y) + 0.5)
			t += v
		}
	}
	return sx / t, sy / t, t
}

// maxDivergence is the largest divergence on the velocity grid, as a share
// of the fastest flow.
func maxDivergence(s *Sim) float64 {
	m, top := 0.0, 1e-9
	for y := 1; y < VH-1; y++ {
		for x := 1; x < VW-1; x++ {
			i := y*VW + x
			d := 0.5 * float64(s.U[i+1]-s.U[i-1]+s.V[i+VW]-s.V[i-VW])
			m = math.Max(m, math.Abs(d))
			top = math.Max(top, math.Hypot(float64(s.U[i]), float64(s.V[i])))
		}
	}
	return m / top
}

func TestPushCarriesInkAndStaysDivergenceFree(t *testing.T) {
	s := New()
	s.Soak(96, 60, 40, 1)
	s.Splat(80, 60, 5, Crimson, 1, 1)
	x0, y0, _ := centroid(s.Wet[Crimson])
	for range 30 {
		s.Push(76, 60, 8, 40, 0)
		s.Step(dt)
	}
	x1, y1, _ := centroid(s.Wet[Crimson])
	if x1-x0 < 4 {
		t.Fatalf("pushed right, the ink moved %.2f cells", x1-x0)
	}
	if math.Abs(y1-y0) > 1.5 {
		t.Fatalf("the ink drifted %.2f cells sideways", y1-y0)
	}
	// The solver keeps the flow nearly free of divergence. (A collocated
	// grid can't reach zero in this wide stencil; a tenth is swirling flow.)
	if d := maxDivergence(s); d > 0.1 {
		t.Fatalf("divergence %.3f of the top speed after projection", d)
	}
}

func TestInkDriesIntoThePaper(t *testing.T) {
	s := New()
	s.Splat(50, 50, 6, Indigo, 1, 0.8)
	before := s.Total(Indigo)
	for range 60 * 25 {
		s.Step(dt)
	}
	wet, dry := 0.0, 0.0
	for i := range N {
		wet += float64(s.Wet[Indigo][i])
		dry += float64(s.Dry[Indigo][i])
	}
	if wet > before*0.02 {
		t.Fatalf("after 25 s, %.1f of %.1f is still wet", wet, before)
	}
	if dry < before*0.8 || dry > before*1.2 {
		t.Fatalf("dried %.1f of %.1f", dry, before)
	}
	for i := range N {
		if s.Water[i] > 0.01 {
			t.Fatal("the paper is still wet")
		}
	}
}

func TestWetPaperFlowsAndDryPaperHoldsStill(t *testing.T) {
	speed := func(water float64) float64 {
		s := New()
		if water > 0 {
			s.Soak(96, 60, 50, water)
		}
		s.Push(96, 60, 6, 30, 0)
		for range 30 {
			s.Step(dt)
		}
		u, v := s.VelAt(96, 60)
		return math.Hypot(u, v)
	}
	wet, dry := speed(1), speed(0)
	if wet < dry*3 {
		t.Fatalf("half a second after a push: wet paper %.2f, dry %.2f", wet, dry)
	}
}

// spread is how far ink lies from its centre, on average.
func spread(f []float32) float64 {
	cx, cy, t := centroid(f)
	var m float64
	for y := range H {
		for x := range W {
			v := float64(f[idx(x, y)])
			m += v * math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
		}
	}
	return m / t
}

func TestBurstThrowsInkOutAndSpins(t *testing.T) {
	still, burst := New(), New()
	for _, s := range []*Sim{still, burst} {
		s.Soak(96, 60, 40, 1)
		s.Splat(96, 60, 4, Crimson, 1, 1)
	}
	burst.Burst(96, 60, 12, 70, 40)
	for range 40 {
		still.Step(dt)
		burst.Step(dt)
	}
	a, b := spread(still.Wet[Crimson]), spread(burst.Wet[Crimson])
	if b < a*1.4 {
		t.Fatalf("a burst should throw ink out: spread %.2f against %.2f", b, a)
	}
	// And it spins: clockwise flow is downward on the right of the centre.
	s := New()
	s.Soak(96, 60, 40, 1)
	s.Burst(96, 60, 14, 0, 30)
	if _, v := s.VelAt(102, 60); v < 3 {
		t.Fatalf("no clockwise spin: %.2f", v)
	}
}

func TestGoldWashesCreatureInk(t *testing.T) {
	s := New()
	s.Splat(60, 60, 6, Crimson, 1, 1)
	ref := New()
	ref.Splat(60, 60, 6, Crimson, 1, 1)
	s.Splat(60, 60, 6, Gold, 1.5, 1)
	for range 30 {
		s.Step(dt)
		ref.Step(dt)
	}
	got, want := s.HostileAt(60, 60), ref.HostileAt(60, 60)
	if got > want*0.3 {
		t.Fatalf("gold left %.3f of %.3f crimson", got, want)
	}
	if s.WetAt(60, 60, Gold) <= 0 {
		t.Fatal("the gold was used up entirely")
	}
}

func TestInkStaysOnTheSheet(t *testing.T) {
	s := New()
	s.Soak(10, 60, 20, 1)
	s.Splat(6, 60, 4, Violet, 1, 1)
	before := s.Total(Violet)
	for range 120 {
		s.Push(12, 60, 10, -60, 0) // drive it into the wall
		s.Step(dt)
	}
	after := s.Total(Violet)
	if after < before*0.75 || after > before*1.25 {
		t.Fatalf("ink against a wall went from %.1f to %.1f", before, after)
	}
	for i := range N {
		for p := range s.Wet {
			if math.IsNaN(float64(s.Wet[p][i])) || math.IsNaN(float64(s.U[i%VN])) {
				t.Fatal("NaN in the simulation")
			}
		}
	}
}

func TestSamplingAndClear(t *testing.T) {
	s := New()
	s.Splat(40.5, 30.5, 3, Sepia, 1, 1)
	if s.WetAt(40.5, 30.5, Sepia) < 0.9 || s.WetAt(60, 30, Sepia) != 0 {
		t.Fatal("sampling is off")
	}
	if s.WetAt(-50, 900, Sepia) != 0 {
		t.Fatal("sampling off the sheet should clamp, not panic")
	}
	s.Clear()
	if s.Total(Sepia) != 0 || s.WaterAt(40, 30) != 0 {
		t.Fatal("Clear left something")
	}
}

func BenchmarkStep(b *testing.B) {
	s := New()
	s.Soak(96, 60, 80, 1)
	for p := range NumPigments {
		s.Splat(20+float64(p)*25, 60, 8, p, 1, 1)
	}
	s.Burst(96, 60, 20, 30, 30)
	for b.Loop() {
		s.Step(dt)
	}
}
