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
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/inkwell/internal/ink"
	"github.com/vanvonvan/inkwell/internal/render"
)

type host struct {
	out  string
	w, h int
	perf bool
	only []string
	done bool
	err  error
}

var scenes = []string{"wet", "dried"}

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
			r.DrawSheet(img, s, v)
			sync()
			const n = 30
			start := time.Now()
			for range n {
				r.DrawSheet(img, s, v)
			}
			sync()
			log.Printf("%s at %dx%d: draw %.2f ms", name, h.w, h.h, float64(time.Since(start).Microseconds())/1000/n)
			continue
		}
		r.DrawSheet(img, s, v)
		if os.Getenv("TWICE") != "" {
			px := make([]byte, 4)
			img.SubImage(image.Rect(h.w/2, h.h/2, h.w/2+1, h.h/2+1)).(*ebiten.Image).ReadPixels(px)
			log.Printf("%s first draw: %v", name, px)
			r.DrawSheet(img, s, v)
			img.SubImage(image.Rect(h.w/2, h.h/2, h.w/2+1, h.h/2+1)).(*ebiten.Image).ReadPixels(px)
			log.Printf("%s second draw: %v", name, px)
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
		h.only = scenes
	}
	ebiten.SetWindowVisible(false)
	if err := ebiten.RunGame(h); err != nil {
		log.Fatal(err)
	}
	if h.err != nil {
		log.Fatal(h.err)
	}
}
