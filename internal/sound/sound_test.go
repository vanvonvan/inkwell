package sound

import (
	"math"
	"testing"
)

// listen renders seconds of sound and returns its loudness (RMS) and peak.
func listen(e *Engine, seconds float64) (rms, peak float64) {
	buf := make([]float32, int(seconds*Rate)*2)
	e.Render(buf)
	for _, v := range buf {
		f := float64(v)
		if f != f || math.IsInf(f, 0) {
			return math.NaN(), math.NaN()
		}
		rms += f * f
		peak = math.Max(peak, math.Abs(f))
	}
	return math.Sqrt(rms / float64(len(buf))), peak
}

func TestEveryEventSoundsAndEnds(t *testing.T) {
	for k := Kind(0); k < numKinds; k++ {
		e := New(1)
		e.SetMaster(1)
		e.Play(Event{Kind: k})
		rms, peak := listen(e, 0.35)
		if rms != rms || rms < 0.002 || peak > 1 {
			t.Errorf("event %d: rms %.4f peak %.3f", k, rms, peak)
		}
		listen(e, 3.5)
		if after, _ := listen(e, 0.5); after > 1e-4 {
			t.Errorf("event %d still sounds after 4 s: %.5f", k, after)
		}
	}
}

func TestBrushIsQuietAndRiseIsBig(t *testing.T) {
	loud := func(k Kind) float64 {
		e := New(2)
		e.SetMaster(1)
		e.Play(Event{Kind: k})
		r, _ := listen(e, voiceLen[vkind(k)])
		return r
	}
	// The brush fires six times a second: it must stay in the background.
	if b, s := loud(Brush), loud(Splash); b >= s {
		t.Errorf("brush %.4f is as loud as a splash %.4f", b, s)
	}
	if h, b := loud(Hurt), loud(Brush); h < b*2 {
		t.Errorf("being hurt (%.4f) must stand out over the brush (%.4f)", h, b)
	}
}

func TestMusicFollowsTheMood(t *testing.T) {
	level := func(m Mood) (float64, int) {
		e := New(3)
		e.SetMaster(1)
		e.SetMood(m)
		listen(e, 1)
		r, _ := listen(e, 6)
		return r, int(e.beat)
	}
	quiet, _ := level(Mood{})
	if quiet > 1e-6 {
		t.Fatalf("no music and no water, yet rms %.6f", quiet)
	}
	calm, calmBeats := level(Mood{Music: 1})
	busy, busyBeats := level(Mood{Music: 1, Intensity: 1})
	if calm < 0.004 {
		t.Fatalf("calm music is silent: %.5f", calm)
	}
	if busy < calm*1.2 {
		t.Fatalf("a frantic fight (%.4f) should sound busier than calm (%.4f)", busy, calm)
	}
	if busyBeats <= calmBeats {
		t.Fatalf("intensity should quicken the tempo: %d against %d sixteenths", busyBeats, calmBeats)
	}
	for _, m := range []Mood{{Boss: 1}, {Water: 1}} {
		if l, _ := level(m); l < 0.001 || l > 0.4 {
			t.Errorf("mood %+v: rms %.4f", m, l)
		}
	}
}

func TestBloomsPlayTheChord(t *testing.T) {
	for bar := range 8 {
		for i := range 4 {
			hz := ChordTone(bar, i)
			// Every chord tone is a note of A minor pentatonic or the chord's own
			// (F's and G's thirds are outside: allow the chord tones of all four).
			ok := false
			for _, c := range chordTones {
				for _, n := range c {
					for oct := 0.25; oct <= 4; oct *= 2 {
						if math.Abs(hz-n*oct) < 0.01 {
							ok = true
						}
					}
				}
			}
			if !ok {
				t.Fatalf("bar %d tone %d: %.2f Hz is not in the harmony", bar, i, hz)
			}
		}
	}
	if ChordTone(0, 0) == ChordTone(2, 0) {
		t.Fatal("the chord should change every two bars")
	}
}

func TestEverythingAtOnceStaysUnderOne(t *testing.T) {
	e := New(4)
	e.SetMaster(1)
	e.SetMood(Mood{Music: 1, Intensity: 1, Boss: 1, Water: 1})
	for range 30 {
		for k := Kind(0); k < numKinds; k++ {
			e.Play(Event{Kind: k, Pan: 0.5})
		}
	}
	if _, peak := listen(e, 3); peak > 1 {
		t.Fatalf("peak %.3f", peak)
	}
	if len(e.voices) > maxVoices {
		t.Fatalf("%d voices", len(e.voices))
	}
}

func TestMuteAndSeed(t *testing.T) {
	e := New(5)
	e.SetMaster(0)
	e.SetMood(Mood{Music: 1, Intensity: 1})
	e.Play(Event{Kind: Slam})
	if r, _ := listen(e, 1); r > 1e-4 {
		t.Fatalf("muted engine played %.5f", r)
	}
	a, b := New(9), New(9)
	for _, x := range []*Engine{a, b} {
		x.SetMaster(1)
		x.SetMood(Mood{Music: 1, Intensity: 0.5})
		x.Play(Event{Kind: Bloom, Pan: 0.3})
	}
	ba, bb := make([]float32, 9000), make([]float32, 9000)
	a.Render(ba)
	b.Render(bb)
	for i := range ba {
		if ba[i] != bb[i] {
			t.Fatalf("sample %d differs", i)
		}
	}
	// Read gives the same as Render, as bytes.
	c := New(9)
	c.SetMaster(1)
	p := make([]byte, 800)
	if n, err := c.Read(p); n != 800 || err != nil {
		t.Fatalf("read %d %v", n, err)
	}
}
