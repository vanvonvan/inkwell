package sound

import "math"

type vkind uint8

// Voices for the played kinds share their numbers; these are the extra ones.
const (
	pluckV vkind = vkind(numKinds) + iota // a plucked string (Karplus-Strong)
	padV                                  // a soft held note
	tockV                                 // a wooden pulse
	shakeV                                // a shaker
	dripV                                 // a drop of water
)

// lengths in seconds.
var voiceLen = map[vkind]float64{
	vkind(Brush): 0.09, vkind(Splash): 0.18, vkind(Bloom): 0.5, vkind(Swirl): 0.6, vkind(Dash): 0.22,
	vkind(Hurt): 0.45, vkind(Dart): 0.12, vkind(Deflect): 0.35, vkind(Spawn): 0.3, vkind(Rise): 3.2,
	vkind(Slam): 0.9, vkind(Death): 2.4, vkind(Heal): 0.6, vkind(Click): 0.05,
	pluckV: 1.6, padV: 4.2, tockV: 0.12, shakeV: 0.06, dripV: 0.08,
}

// voice is one sound playing.
type voice struct {
	kind             vkind
	pitch, gain, pan float64
	bright           float64 // a pluck's brightness, 0 to 1
	gl, gr           float64
	t, dur, wait     int
	f, f2            svf
	res              [3]resonator
	ph, ph2          float64
	n                brown
	lp               lowpass
	ks               []float64 // the string
	ki               int
}

func (v *voice) init(r *rng) {
	v.dur = int(voiceLen[v.kind] * Rate)
	p := v.pitch
	switch v.kind {
	case pluckV:
		n := max(2, int(Rate/p+0.5))
		v.ks = make([]float64, n)
		// A pluck: a burst of noise, softened for a darker string.
		var lp lowpass
		lp.set(800 + 7000*v.bright)
		for i := range v.ks {
			v.ks[i] = lp.next(r.white())
		}
		v.dur = int((0.6 + 1.0*v.bright) * Rate)
	case vkind(Brush):
		v.res[0].strike((900+r.float()*300)*p, 0.05)
		v.f.set(2600*p, 1.2)
	case vkind(Splash):
		v.f.set((700+r.float()*300)*p, 1.1)
		v.res[0].strike(140*p, 0.08)
	case vkind(Bloom):
		v.f.set(500*p, 0.8)
	case vkind(Swirl):
		v.f.set(300, 3)
	case vkind(Dash):
		v.f.set(3000, 1.5)
	case vkind(Hurt):
		v.res[0].strike(110*p, 0.3)
		v.res[1].strike(233*p, 0.35)
		v.res[2].strike(247*p, 0.35)
	case vkind(Dart):
		v.res[0].strike(1700*p, 0.05)
		v.f.set(1400*p, 1.4)
	case vkind(Deflect):
		v.res[0].strike(1975*p, 0.3)
		v.res[1].strike(2960*p, 0.22)
	case vkind(Spawn):
		v.res[0].strike(180*p, 0.2)
	case vkind(Rise):
		v.f.set(70, 0.7)
	case vkind(Slam):
		v.res[0].strike(60*p, 0.5)
		v.res[1].strike(96*p, 0.3)
		v.f.set(600*p, 0.8)
	case vkind(Death):
		v.f.set(400, 0.7)
	case vkind(Heal):
		v.res[0].strike(1318.5*p, 0.4)
		v.res[1].strike(1760*p, 0.5)
	case vkind(Click):
		v.res[0].strike(2200*p, 0.02)
	case tockV:
		v.res[0].strike(190*p, 0.07)
		v.res[1].strike(480*p, 0.03)
	case shakeV:
		v.f.set(7000, 1.0)
	case dripV:
		v.res[0].strike(1500*p, 0.04)
	}
}

// env is a simple attack and exponential release envelope.
func env(t, attack, decay float64) float64 {
	if t < attack {
		return t / attack
	}
	return math.Exp(-(t - attack) / decay)
}

// next returns the voice's next sample and whether it has finished.
func (v *voice) next(r *rng) (float64, bool) {
	if v.wait > 0 {
		v.wait--
		return 0, false
	}
	t := float64(v.t) / Rate
	v.t++
	done := v.t >= v.dur
	p := v.pitch
	var s float64
	switch v.kind {
	case pluckV:
		n := len(v.ks)
		i, j := v.ki, (v.ki+1)%n
		s = v.ks[i]
		// The string loses its brightness and its energy as it rings.
		decay := 0.996 + 0.0035*v.bright
		v.ks[i] = decay * (0.5*(v.ks[i]+v.ks[j])*(1-0.1*(1-v.bright)) + 0.1*(1-v.bright)*v.ks[i])
		v.ki = j
		s *= 0.9
		// Fade the tail so it ends cleanly.
		if rest := float64(v.dur-v.t) / Rate; rest < 0.15 {
			s *= rest / 0.15
		}
	case vkind(Brush):
		_, b := v.f.next(r.white())
		s = (v.res[0].next(r.white()*env(t, 0.001, 0.008)*0.6)*0.5 + b*0.15) * env(t, 0.002, 0.02)
		s *= 0.35
	case vkind(Splash):
		_, b := v.f.next(r.white())
		s = (b*0.9 + v.res[0].next(r.white()*env(t, 0.001, 0.01))*0.6) * env(t, 0.003, 0.04)
		s *= 0.5
	case vkind(Bloom):
		v.f.set((500+900*math.Exp(-t*9))*p, 0.9)
		low, b := v.f.next(r.white())
		s = (b*0.6 + low*0.4) * env(t, 0.01, 0.12) * 0.55
	case vkind(Swirl):
		// A whoosh that rises and turns.
		hz := 300 + 2400*smoothstep(0, 0.45, t)
		v.f.set(hz, 2.5)
		_, b := v.f.next(r.white())
		v.ph += (3 + 9*t) / Rate
		s = b * env(t, 0.12, 0.18) * (0.7 + 0.3*math.Sin(2*math.Pi*v.ph)) * 0.6
	case vkind(Dash):
		v.f.set(3200-2400*t/0.22, 1.5)
		_, b := v.f.next(r.white())
		s = b * env(t, 0.015, 0.06) * 0.5
	case vkind(Hurt):
		x := r.white() * env(t, 0.001, 0.01)
		s = (v.res[0].next(x)*0.9 + v.res[1].next(x)*0.4 + v.res[2].next(x)*0.4) * env(t, 0.002, 0.15) * 0.8
	case vkind(Dart):
		_, b := v.f.next(r.white())
		s = (b*0.5 + v.res[0].next(r.white()*env(t, 0.001, 0.004))*0.3) * env(t, 0.002, 0.03) * 0.35
	case vkind(Deflect):
		x := r.white() * env(t, 0.0005, 0.002)
		s = (v.res[0].next(x) + v.res[1].next(x)*0.6) * 0.5
	case vkind(Spawn):
		// A drop falling into water: a pitch that rises fast.
		v.ph += (160 + 500*(1-math.Exp(-t*20))) * p / Rate
		s = math.Sin(2*math.Pi*v.ph) * env(t, 0.004, 0.06) * 0.22
	case vkind(Rise):
		// A deep surge that swells, with a groan sliding up.
		low, _ := v.f.next(v.n.next(r.white()))
		v.ph += (38 + 20*t/3.2) / Rate
		g := math.Sin(math.Pi * math.Min(1, t/3.2))
		s = (low*0.8 + math.Sin(2*math.Pi*v.ph)*0.35) * g * 0.9
	case vkind(Slam):
		x := r.white() * env(t, 0.001, 0.015)
		_, b := v.f.next(r.white())
		s = (v.res[0].next(x)*1.2 + v.res[1].next(x)*0.6 + b*0.5*env(t, 0.005, 0.12)) * env(t, 0.002, 0.3) * 0.8
	case vkind(Death):
		low, _ := v.f.next(v.n.next(r.white()))
		s = low * env(t, 0.3, 0.8) * 0.7
	case vkind(Heal):
		x := r.white() * env(t, 0.0005, 0.002)
		s = (v.res[0].next(x) + v.res[1].next(x)*0.7) * 0.25
	case vkind(Click):
		s = v.res[0].next(r.white()*env(t, 0.0005, 0.002)) * 0.4
	case padV:
		v.ph += p / Rate
		v.ph2 += p * 1.003 / Rate
		s = (math.Sin(2*math.Pi*v.ph) + math.Sin(2*math.Pi*v.ph2)) * 0.5 * math.Sin(math.Pi*math.Min(1, t/4.2))
	case tockV:
		x := r.white() * env(t, 0.0005, 0.003)
		s = (v.res[0].next(x) + v.res[1].next(x)*0.4) * 0.9
	case shakeV:
		_, b := v.f.next(r.white())
		s = b * env(t, 0.004, 0.015)
	case dripV:
		s = v.res[0].next(r.white()*env(t, 0.0005, 0.002)) * 0.6
	}
	return s, done
}

func smoothstep(a, b, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}
