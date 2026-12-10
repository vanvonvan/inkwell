// Package sound makes all of Inkwell's sound, live: wet plips and splashes
// from filtered noise and resonators, and plucked-string music that grows
// with the fight. Each creature painted out plucks a note of the chord that
// is playing, so a good run plays a tune. There are no audio files.
package sound

import (
	"encoding/binary"
	"math"
	"sync"
)

// Kind is a single sound.
type Kind uint8

// Single sounds.
const (
	Brush   Kind = iota // a volley of gold
	Splash              // a shot lands on a creature
	Bloom               // a creature bursts: a plucked note in the chord
	Swirl               // the whirl of water
	Dash                // a quick swish
	Hurt                // the koi is hit
	Dart                // a creature throws a dart or a ring
	Deflect             // a dart thrown back
	Spawn               // a creature bleeds onto the sheet
	Clear               // a page is clear: a rising arpeggio
	Rise                // the Kraken rises
	Slam                // a tentacle comes down
	Death               // the koi is spent
	Heal                // health back
	Click               // a menu choice
	Choose              // an upgrade taken
	numKinds
)

// Event is one single sound: where (pan -1 left to 1 right), how loud, and a
// pitch factor around 1.
type Event struct {
	Kind  Kind
	Pan   float64
	Gain  float64
	Pitch float64
}

// Mood is what the music should do, set every tick.
type Mood struct {
	Music     float64 // the music's level, 0 to 1 (0 when muted or off)
	Intensity float64 // 0 calm to 1 frantic: more notes, a pulse, a shaker
	Boss      float64 // a low drone under everything
	Water     float64 // the wet paper's quiet trickle
}

const maxVoices = 48

// Engine makes the sound. Its setters are safe to call while it plays.
type Engine struct {
	mu    sync.Mutex
	mood  Mood
	vol   float64
	queue []Event

	r       rng
	sm      [4]smooth
	master  smooth
	voices  []voice
	limit   float64
	buf     []float32
	beat    float64 // in sixteenths
	step    int
	bar     int
	droneP  [3]float64
	waterN  pink
	waterF  svf
	dripT   float64
	pending []Event
}

// New makes an engine. The same seed always makes the same sound.
func New(seed uint64) *Engine {
	e := &Engine{r: newRNG(seed), limit: 1, step: -1}
	for i := range e.sm {
		e.sm[i] = newSmooth(0.4)
	}
	e.master = newSmooth(0.08)
	e.waterF.set(1800, 0.8)
	return e
}

// SetMood sets what the music does.
func (e *Engine) SetMood(m Mood) {
	e.mu.Lock()
	e.mood = m
	e.mu.Unlock()
}

// SetMaster sets the overall volume, 0 to 1. Zero is silence.
func (e *Engine) SetMaster(v float64) {
	e.mu.Lock()
	e.vol = v
	e.mu.Unlock()
}

// Play queues a single sound.
func (e *Engine) Play(ev Event) {
	e.mu.Lock()
	if len(e.queue) < 96 {
		e.queue = append(e.queue, ev)
	}
	e.mu.Unlock()
}

// Read gives sound as 32-bit float stereo, so the engine can be the
// speaker's source.
func (e *Engine) Read(p []byte) (int, error) {
	n := len(p) / 8
	if cap(e.buf) < n*2 {
		e.buf = make([]float32, n*2)
	}
	b := e.buf[:n*2]
	e.Render(b)
	for i, v := range b {
		binary.LittleEndian.PutUint32(p[i*4:], math.Float32bits(v))
	}
	return n * 8, nil
}

// The music: A minor pentatonic over four chords, two bars each.
var (
	// chord roots and tones, in Hz (Am, F, C, G).
	chordTones = [4][4]float64{
		{220.00, 261.63, 329.63, 440.00},
		{174.61, 220.00, 261.63, 349.23},
		{261.63, 329.63, 392.00, 523.25},
		{196.00, 246.94, 293.66, 392.00},
	}
	// the scale the melody walks, two octaves.
	scale = []float64{220.00, 261.63, 293.66, 329.63, 392.00, 440.00, 523.25, 587.33, 659.25, 783.99, 880.00}
)

// ChordTone is a note of the chord playing at bar, in the octave above
// middle: a creature's bloom plays one of these.
func ChordTone(bar, i int) float64 {
	c := chordTones[(bar/2)%4]
	return c[i%4] * 2
}

// Render fills out with interleaved stereo samples.
func (e *Engine) Render(out []float32) {
	e.mu.Lock()
	mood := e.mood
	target := e.vol
	e.pending = append(e.pending[:0], e.queue...)
	e.queue = e.queue[:0]
	e.mu.Unlock()
	for _, ev := range e.pending {
		e.start(ev)
	}
	levels := [4]float64{mood.Music, mood.Intensity, mood.Boss, mood.Water}
	for i := 0; i+1 < len(out); i += 2 {
		var lv [4]float64
		for k := range lv {
			lv[k] = e.sm[k].next(levels[k])
		}
		m := e.master.next(target)
		l, r := e.music(lv)
		keep := e.voices[:0]
		for vi := range e.voices {
			v := &e.voices[vi]
			s, done := v.next(&e.r)
			l += s * v.gl
			r += s * v.gr
			if !done {
				keep = append(keep, *v)
			}
		}
		e.voices = keep
		l, r = e.limiter(l*m, r*m)
		out[i], out[i+1] = float32(l), float32(r)
	}
}

// music runs the sequencer one frame and makes the steady sounds.
func (e *Engine) music(lv [4]float64) (float64, float64) {
	var l, r float64
	mus, in, boss, water := lv[0], lv[1], lv[2], lv[3]
	if mus > 0.001 {
		bpm := 96 + 36*in
		e.beat += bpm / 60 * 4 / Rate
		if s := int(e.beat); s != e.step {
			e.step = s
			e.bar = s / 16
			e.sixteenth(s%16, mus, in)
		}
	}
	// The boss's drone: three low detuned tones that beat slowly.
	if boss > 0.001 {
		var s float64
		for k, hz := range [3]float64{55, 55.4, 82.4} {
			e.droneP[k] += hz / Rate
			e.droneP[k] -= math.Floor(e.droneP[k])
			ph := e.droneP[k]
			s += math.Sin(2*math.Pi*ph) + 0.3*math.Sin(4*math.Pi*ph)
		}
		s *= 0.03 * boss
		l += s
		r += s
	}
	// The wet paper: a faint trickle, with drips.
	if water > 0.001 {
		_, b := e.waterF.next(e.waterN.next(e.r.white()))
		s := b * 0.02 * water
		l += s
		r += s * 0.9
		e.dripT--
		if e.dripT <= 0 {
			e.dripT = Rate * (0.15 + e.r.float()*0.9)
			e.addVoice(voice{kind: dripV, pitch: 0.8 + e.r.float()*0.6, gain: 0.05 * water, pan: e.r.white() * 0.8})
		}
	}
	return l, r
}

// sixteenth plays what falls on one sixteenth note.
func (e *Engine) sixteenth(pos int, mus, in float64) {
	chord := chordTones[(e.bar/2)%4]
	// Bass: the root on the downbeat, and on beat three as things heat up.
	if pos == 0 || (pos == 8 && in > 0.25) || (pos == 14 && in > 0.7) {
		e.addVoice(voice{kind: pluckV, pitch: chord[0] / 2, gain: 0.32 * mus, pan: 0, bright: 0.25})
	}
	// A wooden pulse when the fight is on.
	if in > 0.45 && pos%4 == 0 {
		e.addVoice(voice{kind: tockV, pitch: 1, gain: 0.16 * mus * in, pan: 0})
	}
	if in > 0.7 && pos%2 == 1 {
		e.addVoice(voice{kind: shakeV, pitch: 1, gain: 0.05 * mus * in, pan: 0.3})
	}
	// Melody: plucks on a pentatonic walk, denser with intensity. Strong
	// beats favour chord tones.
	p := 0.12 + 0.45*in
	if pos%4 == 0 {
		p += 0.25
	}
	if e.r.float() < p {
		var hz float64
		if pos%4 == 0 || e.r.float() < 0.4 {
			hz = chord[e.r.next()%4] * 2
		} else {
			hz = scale[e.r.next()%uint64(len(scale))]
		}
		e.addVoice(voice{kind: pluckV, pitch: hz, gain: (0.14 + 0.06*e.r.float()) * mus, pan: e.r.white() * 0.6, bright: 0.5 + 0.3*in})
	}
	// A soft pad note at the start of each chord.
	if pos == 0 && e.bar%2 == 0 {
		for k := 1; k < 4; k++ {
			e.addVoice(voice{kind: padV, pitch: chord[k], gain: 0.045 * mus, pan: float64(k-2) * 0.5})
		}
	}
}

// limiter keeps peaks under 1 smoothly.
func (e *Engine) limiter(l, r float64) (float64, float64) {
	peak := math.Max(math.Abs(l), math.Abs(r))
	want := 1.0
	if peak*e.limit > 0.9 {
		want = 0.9 / peak
	}
	if want < e.limit {
		e.limit = want
	} else {
		e.limit += (want - e.limit) * 0.0005
	}
	return math.Tanh(l * e.limit), math.Tanh(r * e.limit)
}

func (e *Engine) addVoice(v voice) {
	if len(e.voices) >= maxVoices {
		// Drop the quietest-so-far: the oldest.
		e.voices = e.voices[1:]
	}
	v.gl, v.gr = pan(v.pan)
	v.gl *= v.gain
	v.gr *= v.gain
	v.init(&e.r)
	e.voices = append(e.voices, v)
}

func (e *Engine) start(ev Event) {
	p := ev.Pitch
	if p == 0 {
		p = 1
	}
	g := ev.Gain
	if g == 0 {
		g = 1
	}
	pn := math.Max(-1, math.Min(1, ev.Pan))
	switch ev.Kind {
	case Bloom:
		// A plucked chord tone, with a wet burst under it.
		hz := ChordTone(e.bar, int(e.r.next()%4))
		if p < 0.8 {
			hz /= 2 // big creatures sing lower
		}
		e.addVoice(voice{kind: pluckV, pitch: hz, gain: 0.3 * g, pan: pn, bright: 0.75})
		e.addVoice(voice{kind: vkind(Bloom), pitch: p, gain: g, pan: pn})
	case Clear:
		// An arpeggio up the chord, a step apart.
		for i := range 6 {
			e.addVoice(voice{kind: pluckV, pitch: ChordTone(e.bar, i) * math.Pow(2, float64(i/4)), gain: 0.28 * g, pan: float64(i-3) * 0.25, bright: 0.8, wait: i * Rate / 11})
		}
	case Death:
		for i := range 4 {
			e.addVoice(voice{kind: pluckV, pitch: scale[8-i*2] / 2, gain: 0.3 * g, pan: 0, bright: 0.4, wait: i * Rate / 5})
		}
		e.addVoice(voice{kind: vkind(Death), pitch: p, gain: g, pan: pn})
	case Choose:
		e.addVoice(voice{kind: pluckV, pitch: ChordTone(e.bar, 0), gain: 0.25 * g, pan: 0, bright: 0.8})
		e.addVoice(voice{kind: pluckV, pitch: ChordTone(e.bar, 2), gain: 0.25 * g, pan: 0, bright: 0.8, wait: Rate / 12})
	default:
		e.addVoice(voice{kind: vkind(ev.Kind), pitch: p, gain: g, pan: pn})
	}
}
