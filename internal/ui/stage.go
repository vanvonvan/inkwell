package ui

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/inkwell/internal/game"
	"github.com/vanvonvan/inkwell/internal/render"
	"github.com/vanvonvan/inkwell/internal/store"
)

// Stages are the screens the screenshot tool can set up.
var Stages = []string{"title", "first", "play", "boss", "pause", "choose", "reveal", "gallery", "view", "best", "help", "controls", "seed"}

// botKeys is what the bot would press, as keys, with the cursor where it
// aims.
func (a *App) botKeys(r *game.Run) Keys {
	in := game.Bot(r)
	sx, sy := a.r.ToScreen(in.AimX, in.AimY)
	cursor = func() (float64, float64) { return sx, sy }
	return Keys{Focused: true, MoveX: in.MoveX, MoveY: in.MoveY, SX: in.AimX, SY: in.AimY, MX: sx, MY: sy,
		Fire: in.Fire, Swirl: in.Swirl, Dash: in.Dash}
}

// Stage sets up a screen and draws it into dst. Saved things go in dir.
func Stage(name string, dst *ebiten.Image, dir string) error {
	b := dst.Bounds()
	st, _ := store.Open(filepath.Join(dir, "inkwell.json"))
	st.SeenHelp = true
	clock := time.Date(2026, 12, 10, 21, 30, 0, 0, time.UTC)
	f := newFlow(st, func() time.Time { return clock }, func() uint64 { return 0x2F6B1D })
	f.w, f.h = float64(b.Dx()), float64(b.Dy())
	a := &App{f: f, r: render.New(), paint: render.NewPainter(), ears: silent{},
		thumbs: map[string]*ebiten.Image{}, loading: map[string]bool{},
		loaded: make(chan loadedThumb, 8), savedTo: make(chan string, 8), sheetOf: -1}
	a.r.Layout(b.Dx(), b.Dy())
	idle := Keys{Focused: true}
	tick := func(k Keys) { a.advance(k) }
	play := func(n int) {
		for range n {
			if f.screen == scPlay && f.run.Phase == game.Playing {
				tick(a.botKeys(f.run))
			} else {
				tick(idle)
			}
		}
	}
	// reach plays pages with the bot, taking the first offer, up to page.
	reach := func(page int) {
		f.run.Kit.MaxHP, f.run.P.HP = 400, 400
		for f.run.Page < page && f.run.Phase != game.Lost {
			play(60 * 20)
			if f.screen == scChoose {
				f.ticks = cardWait
				f.act(idCard, idle)
			}
		}
	}
	cursor = func() (float64, float64) { return f.w * 0.62, f.h * 0.55 }
	switch name {
	case "title":
		st.Best = []store.Result{{Score: 48210, Page: 10, Won: true, Title: "Triumph in Indigo and Gold"}}
		for range 90 {
			tick(idle)
		}
		f.sel = 0
	case "first":
		f.start(1, false)
		play(60 * 3)
	case "play":
		f.start(7, false)
		reach(3)
		play(60 * 9)
	case "boss":
		f.start(7, false)
		reach(5)
		play(60 * 7)
	case "pause":
		f.start(7, false)
		reach(2)
		play(60 * 6)
		tick(Keys{Focused: true, Back: true})
		f.sel = 1
	case "choose":
		f.start(7, false)
		reach(3)
		f.run.Kit.MaxHP, f.run.P.HP = 100, 74
		for f.screen != scChoose && f.run.Phase != game.Lost {
			play(60)
		}
		play(40)
		f.sel = 1
	case "reveal", "gallery", "view":
		f.start(7, false)
		reach(4)
		f.run.P.HP = 0.1
		f.run.Kit.MaxHP = 100
		for n := 0; f.screen != scReveal; n++ {
			if f.screen == scChoose {
				f.ticks = cardWait
				f.act(idCard, idle)
				f.run.Kit.MaxHP, f.run.P.HP = 100, 0.1
			}
			if n > 400 {
				return fmt.Errorf("the run never ended")
			}
			play(30)
		}
		play(revealDry + revealMove + 10)
		a.Draw(dst) // saves the painting
		select {
		case s := <-a.savedTo:
			a.saved = s
		case <-time.After(10 * time.Second):
			return fmt.Errorf("the painting wasn't saved")
		}
		if name != "reveal" {
			f.act(idGallery, idle)
			for range 20 {
				tick(idle)
				a.thumb(f.gallery[0].file)
				time.Sleep(20 * time.Millisecond)
			}
		}
		if name == "view" {
			f.act(idThumb, idle)
		}
	case "best":
		st.Runs = 23
		st.Best = []store.Result{
			{Score: 48210, Page: 10, Won: true, Date: "2026-12-10", Title: "Triumph in Indigo and Gold"},
			{Score: 31760, Page: 8, Date: "2026-12-09", Title: "Tempest in Crimson and Violet"},
			{Score: 24020, Page: 6, Daily: true, Date: "2026-12-09", Title: "Beneath the Kraken in Indigo and Sepia"},
			{Score: 12400, Page: 4, Date: "2026-12-08", Title: "Nocturne in Viridian and Gold"},
			{Score: 3150, Page: 2, Date: "2026-12-08", Title: "First Study in Gold and Crimson"},
		}
		f.go_(scBest)
		play(40)
	case "help":
		f.back = scTitle
		f.go_(scHelp)
		play(40)
	case "controls":
		f.back = scTitle
		f.go_(scControls)
		f.sel = 8
		play(10)
	case "seed":
		f.go_(scSeed)
		f.seedIn = "K3X9Q"
		play(10)
	default:
		return fmt.Errorf("no stage %q; stages are %v", name, Stages)
	}
	a.Draw(dst)
	return nil
}
