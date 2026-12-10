// Package ui is the window: input, screens, sound, and the game around
// the pages.
package ui

import (
	"bytes"
	"image"
	"image/png"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/vanvonvan/inkwell/internal/game"
	"github.com/vanvonvan/inkwell/internal/ink"
	"github.com/vanvonvan/inkwell/internal/render"
	"github.com/vanvonvan/inkwell/internal/sound"
	"github.com/vanvonvan/inkwell/internal/store"
)

// Player plays the sound: the speaker, or nothing.
type Player interface {
	Play(sound.Event)
	SetMood(sound.Mood)
	SetMaster(float64)
}

type silent struct{}

func (silent) Play(sound.Event)   {}
func (silent) SetMood(sound.Mood) {}
func (silent) SetMaster(float64)  {}

// App is the whole program as Ebitengine sees it.
type App struct {
	f        *flow
	r        *render.Renderer
	paint    *render.Painter
	ears     Player
	scale    float64
	lastMX   int
	lastMY   int
	full     bool
	typed    []rune
	shown    *game.Run // the run the painter followed last
	page     int
	thumbs   map[string]*ebiten.Image // gallery pictures, by file
	loading  map[string]bool
	loaded   chan loadedThumb
	savedTo  chan string
	saved    string // the last painting saved, for the reveal
	sheet    *ink.Sim
	sheetOf  int // which page the reveal's sim holds
	sheetRun *game.Run
}

type loadedThumb struct {
	file string
	img  image.Image
}

// NewApp opens the game. st holds the settings and best runs; p plays the
// sound, or is nil for silence. startErr, if any, is shown on the title.
func NewApp(st *store.Store, p Player, startErr error) *App {
	ebiten.SetWindowTitle("Inkwell")
	w, h := 1440, 900
	if st.Width > 0 && st.Height > 0 {
		w, h = st.Width, st.Height
	}
	ebiten.SetWindowSize(w, h)
	ebiten.SetWindowSizeLimits(900, 560, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	if p == nil {
		p = silent{}
	}
	f := newFlow(st, time.Now, func() uint64 { return rand.Uint64N(2176782336) }) // six seed letters
	if startErr != nil {
		f.saveErr = startErr.Error()
	}
	a := &App{f: f, r: render.New(), paint: render.NewPainter(), ears: p,
		thumbs: map[string]*ebiten.Image{}, loading: map[string]bool{},
		loaded: make(chan loadedThumb, 8), savedTo: make(chan string, 2), sheetOf: -1}
	a.full = st.Fullscreen
	ebiten.SetFullscreen(a.full)
	return a
}

func pressed(keys ...ebiten.Key) bool {
	for _, k := range keys {
		if ebiten.IsKeyPressed(k) {
			return true
		}
	}
	return false
}

func justPressed(keys ...ebiten.Key) bool {
	for _, k := range keys {
		if inpututil.IsKeyJustPressed(k) {
			return true
		}
	}
	return false
}

// cursor is where the mouse is, in screen pixels. Tests replace it.
var cursor = ebiten.CursorPositionF

// keys reads this tick's input.
func (a *App) keys() Keys {
	// With LayoutF giving every device pixel, the cursor is already in those
	// pixels: it must not be scaled again.
	sx, sy := cursor()
	mx, my := int(sx), int(sy)
	wx, wy := a.r.ToSheet(sx, sy)
	typing := a.f.screen == scSeed
	playing := a.f.screen == scPlay
	b := a.f.binds
	k := Keys{
		Up:      justPressed(ebiten.KeyArrowUp) || !typing && justPressed(ebiten.KeyW),
		Down:    justPressed(ebiten.KeyArrowDown) || !typing && justPressed(ebiten.KeyS),
		Left:    justPressed(ebiten.KeyArrowLeft) || !typing && justPressed(ebiten.KeyA),
		Right:   justPressed(ebiten.KeyArrowRight) || !typing && justPressed(ebiten.KeyD),
		Confirm: justPressed(ebiten.KeyEnter, ebiten.KeyNumpadEnter) || !typing && !playing && justPressed(ebiten.KeySpace),
		Back:    justPressed(ebiten.KeyEscape) || !typing && justPressed(ebiten.KeyP),
		Mute:    !typing && justPressed(ebiten.KeyM),
		Pressed: justPressedNames(),
		Full: justPressed(ebiten.KeyF11) ||
			pressed(ebiten.KeyAlt) && justPressed(ebiten.KeyEnter) ||
			pressed(ebiten.KeyMeta) && pressed(ebiten.KeyControl) && justPressed(ebiten.KeyF),
		Erase:   inpututil.IsKeyJustPressed(ebiten.KeyBackspace) || repeat(ebiten.KeyBackspace),
		MX:      sx,
		MY:      sy,
		SX:      wx,
		SY:      wy,
		Moved:   mx != a.lastMX || my != a.lastMY,
		Click:   inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		Focused: ebiten.IsFocused(),
	}
	if k.Full {
		k.Confirm = false
	}
	if !playing {
		for i, key := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5, ebiten.Key6, ebiten.Key7, ebiten.Key8, ebiten.Key9} {
			if justPressed(key) {
				k.Number = i + 1
			}
		}
	}
	a.typed = ebiten.AppendInputChars(a.typed[:0])
	k.Typed = a.typed
	if a.f.screen == scHelp {
		// Any key moves on from the help.
		k.Confirm = k.Confirm || len(inpututil.AppendJustPressedKeys(nil)) > 0
		k.Click = k.Click || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
	}
	a.lastMX, a.lastMY = mx, my
	cmd := pressed(ebiten.KeyMeta) // ⌘Q quits; it mustn't also do something
	if b.held(actRight) {
		k.MoveX++
	}
	if b.held(actLeft) {
		k.MoveX--
	}
	if b.held(actDown) {
		k.MoveY++
	}
	if b.held(actUp) {
		k.MoveY--
	}
	k.Fire = b.held(actFire) && !cmd
	k.Swirl = b.hit(actSwirl) && !cmd
	k.Dash = b.hit(actDash) && !cmd
	return k
}

// repeat is true now and then while a key is held, like typing.
func repeat(key ebiten.Key) bool {
	d := inpututil.KeyPressDuration(key)
	return d > 30 && d%4 == 0
}

// Update reads the keys and mouse and plays one tick.
func (a *App) Update() error {
	if ebiten.IsWindowBeingClosed() || pressed(ebiten.KeyMeta) && justPressed(ebiten.KeyQ) {
		a.close()
		return ebiten.Termination
	}
	// The green window button changes full screen too: follow it.
	if full := ebiten.IsFullscreen(); full != a.full {
		a.full = full
		a.f.fullWant = full
		a.f.st.Fullscreen = full
		a.f.save()
	}
	return a.advance(a.keys())
}

// advance plays one tick with the given input.
func (a *App) advance(k Keys) error {
	f := a.f
	prev := f.screen
	f.update(k)
	if f.quit {
		a.close()
		return ebiten.Termination
	}
	if f.fullWant != a.full {
		a.full = f.fullWant
		ebiten.SetFullscreen(a.full)
	}
	if f.screen == scPlay {
		ebiten.SetCursorMode(ebiten.CursorModeHidden)
	} else {
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
	}
	a.r.Time += game.Dt
	a.hear(prev, k)
	if f.opened != "" {
		openFolder(f.opened)
		f.opened = ""
	}
	select {
	case s := <-a.savedTo:
		a.saved = s
	default:
	}
	return nil
}

// hear follows the run shown with the painter and the sound.
func (a *App) hear(prev screen, k Keys) {
	f := a.f
	run := f.shown()
	if run != a.shown || run.Page != a.page {
		a.paint.Reset()
		a.shown, a.page = run, run.Page
	}
	if f.stepped {
		a.paint.Feed(run, game.Dt)
	} else {
		a.paint.Feed(&game.Run{P: run.P}, 0) // keep the koi still, events once
	}
	a.ears.SetMaster(f.volume())
	mood := MoodOf(run, !f.st.NoMusic)
	if f.screen != scPlay && f.screen != scChoose {
		mood.Intensity = 0.1
		mood.Boss = 0
	}
	a.ears.SetMood(mood)
	if f.stepped && (f.screen == scPlay || run == f.demo && f.tick%3 == 0) {
		if run == f.demo {
			// The title's fight is heard only faintly.
			Hear(quiet{a.ears}, run, f.tick)
		} else {
			Hear(a.ears, run, f.tick)
		}
	}
	if (k.Click || k.Confirm) && f.screen != prev && f.screen != scPlay {
		a.ears.Play(sound.Event{Kind: sound.Click, Gain: 0.6})
	}
	if prev == scChoose && f.screen == scPlay {
		a.ears.Play(sound.Event{Kind: sound.Choose})
	}
}

// quiet plays sounds at a third of their loudness.
type quiet struct{ p Player }

func (q quiet) Play(e sound.Event) {
	if e.Gain == 0 {
		e.Gain = 1
	}
	e.Gain *= 0.3
	q.p.Play(e)
}
func (q quiet) SetMood(m sound.Mood) { q.p.SetMood(m) }
func (q quiet) SetMaster(v float64)  { q.p.SetMaster(v) }

// close remembers the window size before the program ends.
func (a *App) close() {
	if !a.full {
		a.f.st.Width, a.f.st.Height = ebiten.WindowSize()
	}
	a.f.save()
}

// Draw paints the sheet, the creatures and the screen on top of them.
func (a *App) Draw(screen *ebiten.Image) {
	b := screen.Bounds()
	a.f.w, a.f.h = float64(b.Dx()), float64(b.Dy())
	f := a.f
	if f.paintingDue {
		f.paintingDue = false
		a.savePainting()
	}
	run := f.shown()
	v := render.View{ShakeX: a.paint.ShakeX, ShakeY: a.paint.ShakeY}
	if f.screen == scReveal {
		v.Reveal = min(1, float64(f.ticks)/revealDry)
		v.ShakeX, v.ShakeY = 0, 0
	}
	a.r.DrawSheet(screen, run.Ink, v)
	if f.screen != scReveal || f.ticks < revealDry/2 {
		a.r.DrawActors(screen, run, a.paint)
	}
	a.drawScreens(screen)
}

// LayoutF asks for every pixel the display has.
func (a *App) LayoutF(w, h float64) (float64, float64) {
	a.scale = ebiten.Monitor().DeviceScaleFactor()
	return w * a.scale, h * a.scale
}

// Layout is not used: LayoutF is.
func (a *App) Layout(int, int) (int, int) { panic("LayoutF is used instead") }

// painting renders the run's last page as a finished painting, matted,
// with its title, at a size for keeping.
func (a *App) painting() *ebiten.Image {
	r := a.f.run
	// The sheet, then room under it for the title and caption.
	const w, h = 2000, 1500
	img := ebiten.NewImage(w, h)
	img.Fill(matColour)
	sim := SheetSim(Composite(r.Sheets))
	a.r.DrawSheetAt(img, sim, 70, 70, w-140, render.View{Reveal: 1})
	sh := float64(w-140) * float64(ink.H) / float64(ink.W)
	seal(img, float64(w)-70-30-64, 70+sh-30-64, 64, "I")
	drawText(img, a.f.title, w/2, 70+sh+115, 58, serif, center, sumi)
	drawCaps(img, captionOf(a.f.result), w/2, 70+sh+175, 20, center, muted)
	return img
}

// savePainting writes the painting to the gallery folder, off the main
// thread once its pixels are read.
func (a *App) savePainting() {
	dir := a.f.st.Paintings()
	if dir == "" || a.f.result.File == "" {
		return
	}
	img := a.painting()
	b := img.Bounds()
	pix := image.NewRGBA(b)
	img.ReadPixels(pix.Pix)
	img.Deallocate()
	path := filepath.Join(dir, a.f.result.File)
	go func() {
		var buf bytes.Buffer
		if err := png.Encode(&buf, pix); err != nil {
			return
		}
		if os.MkdirAll(dir, 0o755) != nil || os.WriteFile(path, buf.Bytes(), 0o644) != nil {
			return
		}
		a.savedTo <- path
	}()
}

// thumb is a gallery picture, loaded in the background on first ask.
func (a *App) thumb(file string) *ebiten.Image {
	for {
		select {
		case l := <-a.loaded:
			if l.img != nil {
				a.thumbs[l.file] = ebiten.NewImageFromImage(l.img)
			}
			continue
		default:
		}
		break
	}
	if t, ok := a.thumbs[file]; ok {
		return t
	}
	if !a.loading[file] {
		a.loading[file] = true
		go func() {
			fh, err := os.Open(file)
			if err != nil {
				a.loaded <- loadedThumb{file: file}
				return
			}
			defer fh.Close()
			img, err := png.Decode(fh)
			if err != nil {
				img = nil
			}
			a.loaded <- loadedThumb{file: file, img: img}
		}()
	}
	return nil
}

// openFolder shows a folder in the file manager.
func openFolder(dir string) {
	os.MkdirAll(dir, 0o755)
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", dir)
	case "windows":
		cmd = exec.Command("explorer", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	if cmd.Start() == nil {
		go cmd.Wait()
	}
}
