// Command listen renders the sound of a bot playing to a WAV file, and
// reports its loudness, so the mix can be checked without a speaker.
//
//	go run ./tools/listen -page 3 -seconds 30 -out build/fight.wav
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/vanvonvan/inkwell/internal/game"
	"github.com/vanvonvan/inkwell/internal/sound"
	"github.com/vanvonvan/inkwell/internal/ui"
)

func main() {
	page := flag.Int("page", 1, "page to listen to")
	secs := flag.Float64("seconds", 20, "how long")
	out := flag.String("out", "build/fight.wav", "WAV file to write")
	flag.Parse()

	r := game.NewRun(5)
	for r.Page < *page && r.Phase != game.Lost {
		for r.Phase == game.Playing {
			r.Step(game.Bot(r))
		}
		r.Choose(0)
	}
	e := sound.New(1)
	e.SetMaster(0.8)
	per := sound.Rate / 60
	buf := make([]float32, per*2)
	var pcm []int16
	var sum, peak float64
	ticks := int(*secs * 60)
	for i := range ticks {
		if r.Phase == game.Playing {
			r.Step(game.Bot(r))
		} else if r.Phase == game.Choosing {
			r.Choose(0)
		}
		ui.Hear(e, r, i)
		e.SetMood(ui.MoodOf(r, true))
		e.Render(buf)
		for _, v := range buf {
			f := float64(v)
			sum += f * f
			peak = math.Max(peak, math.Abs(f))
			pcm = append(pcm, int16(math.Max(-1, math.Min(1, f))*32767))
		}
	}
	if err := writeWAV(*out, pcm); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("page %d, %.0f s: rms %.3f (%.1f dBFS), peak %.3f, kills %d -> %s\n",
		*page, *secs, math.Sqrt(sum/float64(len(pcm))), 20*math.Log10(math.Sqrt(sum/float64(len(pcm)))), peak, r.Kills, *out)
}

func writeWAV(path string, pcm []int16) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	n := len(pcm) * 2
	hdr := []any{[4]byte{'R', 'I', 'F', 'F'}, uint32(36 + n), [4]byte{'W', 'A', 'V', 'E'},
		[4]byte{'f', 'm', 't', ' '}, uint32(16), uint16(1), uint16(2), uint32(sound.Rate), uint32(sound.Rate * 4), uint16(4), uint16(16),
		[4]byte{'d', 'a', 't', 'a'}, uint32(n)}
	for _, h := range hdr {
		if err := binary.Write(f, binary.LittleEndian, h); err != nil {
			return err
		}
	}
	return binary.Write(f, binary.LittleEndian, pcm)
}
