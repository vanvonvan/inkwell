package ui

import (
	"math"

	"github.com/vanvonvan/inkwell/internal/game"
	"github.com/vanvonvan/inkwell/internal/ink"
	"github.com/vanvonvan/inkwell/internal/sound"
)

// Hear turns one tick's game events into sounds, panned to where they
// happened. Shots are thinned so the brush never drowns the music.
func Hear(e interface{ Play(sound.Event) }, r *game.Run, tick int) {
	panOf := func(x float64) float64 { return (x/ink.W*2 - 1) * 0.8 }
	for _, ev := range r.Events {
		s := sound.Event{Pan: panOf(ev.X)}
		switch ev.Kind {
		case game.EvShot:
			if tick%2 != 0 {
				continue
			}
			s.Kind, s.Gain, s.Pitch = sound.Brush, 0.8, 0.9+0.2*math.Sin(float64(tick)*1.7)
		case game.EvHit:
			s.Kind, s.Gain = sound.Splash, 0.6+math.Min(0.4, ev.Size/40)
		case game.EvKill:
			s.Kind, s.Pitch = sound.Bloom, 1.6/math.Max(1, ev.Size)
		case game.EvHurt:
			s.Kind = sound.Hurt
		case game.EvSwirl:
			s.Kind = sound.Swirl
		case game.EvDash:
			s.Kind = sound.Dash
		case game.EvDart:
			s.Kind, s.Gain = sound.Dart, 0.7
		case game.EvDeflect:
			s.Kind, s.Gain = sound.Deflect, 0.6
		case game.EvSpawn:
			s.Kind, s.Gain, s.Pitch = sound.Spawn, 0.7, 2/math.Max(1, ev.Size)
		case game.EvPageClear:
			s.Kind, s.Pan = sound.Clear, 0
		case game.EvBossRise, game.EvBossPhase:
			s.Kind, s.Pan = sound.Rise, 0
		case game.EvBossSlam:
			s.Kind = sound.Slam
		case game.EvDeath:
			s.Kind, s.Pan = sound.Death, 0
		case game.EvHeal:
			s.Kind, s.Gain = sound.Heal, 0.5
		default:
			continue
		}
		e.Play(s)
	}
}

// MoodOf is what the music should do for the run as it stands.
func MoodOf(r *game.Run, music bool) sound.Mood {
	m := sound.Mood{Water: 0.6}
	if music {
		m.Music = 1
	}
	if r.Phase != game.Playing {
		m.Intensity = 0
		return m
	}
	// Busier with more creatures and darts about, and when hurt.
	threat := float64(len(r.Creatures))/10 + float64(len(r.Darts))/25
	m.Intensity = math.Min(1, 0.2+threat*0.6+0.3*(1-r.P.HP/r.Kit.MaxHP))
	if r.Boss != nil {
		m.Boss = 1
		m.Intensity = math.Max(m.Intensity, 0.8)
	}
	return m
}
