// Command shot runs the real renderer without a visible window and saves
// pictures.
//
//	go run ./tools/shot -out build/shots              every scene
//	go run ./tools/shot -out build/shots wet          just these
//	go run ./tools/shot -perf wet                     time a frame
//	go run ./tools/shot -w 2880 -h 1800 wet           at Retina size
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/vanvonvan/inkwell/internal/game"
	"github.com/vanvonvan/inkwell/internal/ink"
	"github.com/vanvonvan/inkwell/internal/render"
	"github.com/vanvonvan/inkwell/internal/ui"
)

type host struct {
	out   string
	w, h  int
	perf  bool
	only  []string
	done  bool
	err   error
	run   *game.Run // the fight being pictured
	paint *render.Painter
}

var scenes = []string{"wet", "dried", "fight", "kraken"}

// paintScene drops every pigment, then a swimmer stirs it, trailing gold,
// and creatures burst here and there.
func paintScene(seconds float64) *ink.Sim {
	s := ink.New()
	r := rand(7)
	s.Soak(96, 60, 120, 0.6)
	for p := ink.Crimson; p < ink.NumPigments; p++ {
		for range 3 {
			x, y := 20+r()*152, 15+r()*90
			s.Splat(x, y, 3+r()*5, p, 1+r()*0.8, 1)
		}
	}
	for i := range int(seconds * 60) {
		t := float64(i) / 60
		x, y := 96+60*math.Sin(t*0.9), 60+30*math.Sin(t*1.8)
		vx, vy := 54*math.Cos(t*0.9), 54*math.Cos(t*1.8)
		s.Push(x, y, 3, vx*0.6, vy*0.6)
		if i%3 == 0 {
			s.Splat(x, y, 1.6, ink.Gold, 0.35, 0.5)
		}
		if i%40 == 0 {
			bx, by := 20+r()*152, 15+r()*90
			p := ink.Pigment(1 + int(r()*5))
			s.Splat(bx, by, 4, p, 1.6, 1)
			s.Burst(bx, by, 12, 70, 50*(r()-0.5)*2)
		}
		s.Step(1.0 / 60)
	}
	return s
}

// fight lets the bot play a page for a while.
func fight(page int, seconds float64) (*game.Run, *render.Painter) {
	r := game.NewRun(11)
	p := render.NewPainter()
	for r.Page < page {
		for r.Phase == game.Playing {
			r.Step(game.Bot(r))
		}
		if r.Phase != game.Choosing {
			break
		}
		r.Choose(0)
	}
	for i := 0; i < int(seconds*60) && r.Phase == game.Playing; i++ {
		r.Step(game.Bot(r))
		p.Feed(r, game.Dt)
	}
	return r, p
}

// markers stands in for the creatures' pictures: plain discs and lines.
func markers(img *ebiten.Image, rd *render.Renderer, r *game.Run) {
	disc := func(x, y, rad float64, c color.Color) {
		sx, sy := rd.ToScreen(x, y)
		vector.FillCircle(img, float32(sx), float32(sy), float32(rad*rd.Scale), c, true)
	}
	for _, c := range r.Creatures {
		for _, a := range c.Arms {
			if a.Cut {
				continue
			}
			for j := 1; j < len(a.P); j++ {
				x0, y0 := rd.ToScreen(a.P[j-1][0], a.P[j-1][1])
				x1, y1 := rd.ToScreen(a.P[j][0], a.P[j][1])
				vector.StrokeLine(img, float32(x0), float32(y0), float32(x1), float32(y1), float32(rd.Scale*1.6*(1-float64(j)/14)), color.RGBA{40, 30, 90, 255}, true)
			}
		}
		disc(c.X, c.Y, c.R, color.RGBA{60, 40, 70, 200})
	}
	for _, d := range r.Darts {
		disc(d.X, d.Y, 0.6, color.RGBA{30, 30, 80, 255})
	}
	for _, s := range r.Shots {
		disc(s.X, s.Y, 0.5, color.RGBA{200, 140, 0, 255})
	}
	disc(r.P.X, r.P.Y, game.PlayerRadius, color.RGBA{230, 110, 20, 255})
	log.Printf("page %d, %.0f s, %d creatures, %d darts, hp %.0f, kills %d", r.Page, r.PageTime, len(r.Creatures), len(r.Darts), r.P.HP, r.Kills)
}

func rand(seed uint64) func() float64 {
	x := seed
	return func() float64 {
		x += 0x9E3779B97F4A7C15
		z := x
		z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
		z = (z ^ (z >> 27)) * 0x94D049BB133111EB
		return float64((z^(z>>31))>>11) / (1 << 53)
	}
}

func (h *host) scene(name string) (*ink.Sim, render.View) {
	switch name {
	case "wet":
		return paintScene(6), render.View{}
	case "dried":
		return paintScene(40), render.View{Reveal: 1}
	case "fight":
		h.run, h.paint = fight(3, 9)
		return h.run.Ink, render.View{}
	case "kraken":
		h.run, h.paint = fight(5, 20)
		return h.run.Ink, render.View{}
	}
	return nil, render.View{}
}

func (h *host) Update() error {
	if h.done {
		return ebiten.Termination
	}
	h.done = true
	r := render.New()
	for _, name := range h.only {
		if slices.Contains(ui.Arts, name) {
			w, hh := 1024, 1024
			switch name {
			case "banner":
				w, hh = 1600, 520
			case "social-preview":
				w, hh = 1280, 640
			}
			img := ebiten.NewImage(w, hh)
			ui.PaintArt(name, img)
			h.save(img, name)
			continue
		}
		if slices.Contains(ui.Stages, name) {
			img := ebiten.NewImage(h.w, h.h)
			dir, _ := os.MkdirTemp("", "inkwell-shot")
			if err := ui.Stage(name, img, dir); err != nil {
				h.err = err
				return ebiten.Termination
			}
			os.RemoveAll(dir)
			h.save(img, name)
			continue
		}
		if !slices.Contains(scenes, name) {
			h.err = fmt.Errorf("no scene %q; scenes are %v", name, scenes)
			return ebiten.Termination
		}
		s, v := h.scene(name)
		r.Time = 3.7
		img := ebiten.NewImage(h.w, h.h)
		if h.perf {
			px := make([]byte, 4)
			sync := func() { img.SubImage(image.Rect(0, 0, 1, 1)).(*ebiten.Image).ReadPixels(px) }
			draw := func() {
				r.DrawSheet(img, s, v)
				if h.run != nil {
					r.DrawActors(img, h.run, h.paint)
				}
			}
			draw()
			sync()
			const n = 30
			start := time.Now()
			for range n {
				draw()
			}
			sync()
			log.Printf("%s at %dx%d: draw %.2f ms", name, h.w, h.h, float64(time.Since(start).Microseconds())/1000/n)
			h.run = nil
			continue
		}
		r.DrawSheet(img, s, v)
		if h.run != nil {
			r.DrawActors(img, h.run, h.paint)
			if os.Getenv("MARKERS") != "" {
				markers(img, r, h.run)
			}
			h.run = nil
		}
		h.save(img, name)
	}
	return ebiten.Termination
}

func (h *host) save(img *ebiten.Image, name string) {
	b := img.Bounds()
	pix := image.NewRGBA(b)
	img.ReadPixels(pix.Pix)
	path := filepath.Join(h.out, name+".png")
	os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.Create(path)
	if err != nil {
		h.err = err
		return
	}
	defer f.Close()
	if err := png.Encode(f, pix); err != nil {
		h.err = err
	}
}

func (h *host) Draw(*ebiten.Image)          {}
func (h *host) Layout(w, h2 int) (int, int) { return w, h2 }

func main() {
	h := &host{}
	flag.StringVar(&h.out, "out", "build/shots", "folder for the pictures")
	flag.IntVar(&h.w, "w", 1600, "width in pixels")
	flag.IntVar(&h.h, "h", 1000, "height in pixels")
	flag.BoolVar(&h.perf, "perf", false, "time drawing instead of saving pictures")
	flag.Parse()
	h.only = flag.Args()
	if len(h.only) == 0 {
		h.only = append(append([]string{}, ui.Stages...), scenes...)
	}
	ebiten.SetWindowVisible(false)
	if err := ebiten.RunGame(h); err != nil {
		log.Fatal(err)
	}
	if h.err != nil {
		log.Fatal(h.err)
	}
}
