package ui

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/vanvonvan/inkwell/internal/game"
	"github.com/vanvonvan/inkwell/internal/ink"
	"github.com/vanvonvan/inkwell/internal/render"
	"github.com/vanvonvan/inkwell/internal/store"
)

// Keys is one tick of input, already read from the keyboard and mouse, so
// the screens can be tested without a window.
type Keys struct {
	Up, Down, Left, Right bool // menu moves, just pressed
	Confirm, Back         bool // Enter or Space; Escape
	Mute, Full            bool
	Number                int // 1 to 9 just pressed, or 0
	Typed                 []rune
	Erase                 bool
	Pressed               []string // every key and mouse button that went down, by name
	MX, MY                float64  // the mouse, in screen pixels
	SX, SY                float64  // the mouse, on the sheet
	Moved, Click          bool
	Focused               bool

	// Play: what the bound inputs are doing.
	MoveX, MoveY float64
	Fire         bool // held
	Swirl, Dash  bool // just pressed
}

type screen int

const (
	scTitle screen = iota
	scPlay
	scPause
	scChoose
	scReveal
	scGallery
	scView
	scBest
	scHelp
	scSeed
	scControls
)

// What a menu row does.
const (
	idPaint = iota // start a run
	idDaily
	idSeed
	idGallery
	idBest
	idHelp
	idControls
	idQuit
	idResume
	idSound
	idMusic
	idFull
	idAbandon
	idAgain
	idTitle
	idBack
	idStart
	idReset
	idPrev
	idNext
	idOpen
	idCard       // idCard + the offered upgrade's place
	idThumb = 50 // idThumb + a painting's place on the gallery page
	idBind  = 100
)

type rect struct{ x, y, w, h float64 }

func (r rect) has(x, y float64) bool { return x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h }

// item is one choice on a screen and where it is drawn.
type item struct {
	id  int
	r   rect
	off bool // shown but can't be chosen now
}

// Lengths, in ticks.
const (
	clearWait  = 75  // after a page is clear, before the cards
	endWait    = 100 // after the last page or the koi's end, before the reveal
	revealDry  = 80  // the sheet drying
	revealMove = 70  // the painting moving into its frame
	cardWait   = 30  // the cards can't be chosen at once, so a held click doesn't pick one
	galleryN   = 6   // paintings on a gallery page
)

// flow is the game around the pages: which screen shows, the menus, the
// run and what gets saved.
type flow struct {
	st      *store.Store
	now     func() time.Time
	newSeed func() uint64

	screen  screen
	resume  screen // where pause goes back to
	back    screen // where help and controls go back to
	sel     int
	run     *game.Run
	demo    *game.Run // the fight behind the title
	daily   bool
	seedIn  string
	result  store.Result
	place   int  // the result's place among the best, or 0
	dayBest bool // the result is today's best daily run
	wait    int
	ticks   int // on the current screen
	tick    int // since the program started
	freeze  int // ticks of hit pause left

	w, h float64 // screen size in pixels

	quit     bool
	fullWant bool   // whether the window should be full screen
	saveErr  string // shown once on the title
	banner   int    // ticks since a page began, for its title card

	binds   binds
	capture int    // the control slot waiting for a key, or -1
	refused string // a key that can't be given to an action, shown briefly

	in      game.Input
	stepped bool // the run took a step this tick

	// The painting.
	paintingDue bool   // a finished painting is waiting to be saved
	title       string // the painting's title
	gallery     []galleryEntry
	galleryPage int
	viewing     int // the painting shown large
	opened      string
}

// galleryEntry is one saved painting.
type galleryEntry struct {
	file  string // full path
	title string
	date  string
	score int
}

func newFlow(st *store.Store, now func() time.Time, newSeed func() uint64) *flow {
	f := &flow{st: st, now: now, newSeed: newSeed, w: 1440, h: 900, fullWant: st.Fullscreen,
		binds: loadBinds(st.Controls), capture: -1}
	f.demo = newDemo(1)
	return f
}

// newDemo is the fight behind the title: the bot playing a middle page,
// already well under way.
func newDemo(seed uint64) *game.Run {
	r := game.NewRun(0x1A4 + seed)
	r.Begin(3)
	r.Kit.MaxHP, r.P.HP = 1e6, 1e6
	for range 60 * 9 {
		r.Step(game.Bot(r))
	}
	return r
}

// k is the size of one design pixel: the screens are laid out for a 900
// pixel tall window and scaled.
// sheet is where the paper lies on the screen.
func (f *flow) sheet() rect {
	x, y, s := render.Fit(f.w, f.h)
	return rect{x, y, s * ink.W, s * ink.H}
}

// titleX is the left edge of the title's words, inside the paper however
// wide the window is.
func (f *flow) titleX() float64 {
	s := f.sheet()
	return s.x + math.Max(50*f.k(), s.w*0.055)
}

func (f *flow) k() float64 { return math.Max(0.5, math.Min(f.h/900, f.w/1300)) }

func (f *flow) volume() float64 {
	if f.st.Muted {
		return 0
	}
	return f.st.Volume
}

// shown is the run the screen shows behind everything.
func (f *flow) shown() *game.Run {
	switch f.screen {
	case scTitle, scBest, scSeed, scGallery, scView:
		return f.demo
	case scHelp, scControls:
		if f.run == nil || f.back == scTitle {
			return f.demo
		}
	}
	if f.run == nil {
		return f.demo
	}
	return f.run
}

func (f *flow) save() {
	if err := f.st.Save(); err != nil {
		f.saveErr = "Your runs couldn't be saved: " + err.Error()
	}
}

func (f *flow) go_(s screen) {
	f.screen, f.sel, f.ticks = s, 0, 0
}

// SeedCode writes a seed as the short code players can share.
func SeedCode(seed uint64) string { return strings.ToUpper(strconv.FormatUint(seed, 36)) }

// ParseSeed reads a code back.
func ParseSeed(code string) (uint64, bool) {
	code = strings.ToLower(strings.TrimSpace(code))
	if code == "" {
		return 0, false
	}
	if v, err := strconv.ParseUint(code, 36, 64); err == nil {
		return v, true
	}
	return 0, false
}

// start begins a run. The first run ever opens with the help.
func (f *flow) start(seed uint64, daily bool) {
	f.run = game.NewRun(seed)
	f.daily = daily
	f.beginPage()
	if !f.st.SeenHelp {
		f.back = scPlay
		f.go_(scHelp)
	}
}

func (f *flow) beginPage() {
	f.wait, f.banner, f.freeze = 0, 0, 0
	f.go_(scPlay)
}

// update plays one tick.
func (f *flow) update(k Keys) {
	f.ticks++
	f.tick++
	f.stepped = false
	if f.screen == scControls && f.capture >= 0 {
		k.Mute, k.Full = false, false // the key is for the control being set
	}
	if k.Mute {
		f.st.Muted = !f.st.Muted
		f.save()
	}
	if k.Full {
		f.fullWant = !f.fullWant
		f.st.Fullscreen = f.fullWant
		f.save()
	}
	if f.shown() == f.demo {
		f.demo.Step(game.Bot(f.demo))
		f.stepped = true
		if f.demo.Phase != game.Playing || f.demo.PageTime > 90 {
			f.demo = newDemo(uint64(f.tick))
		}
	}
	switch f.screen {
	case scPlay:
		f.play(k)
		return
	case scSeed:
		f.typeSeed(k)
	case scControls:
		f.controls(k)
		return
	case scHelp:
		if k.Confirm || k.Back || k.Click {
			if f.back == scPlay {
				f.st.SeenHelp = true
				f.save()
			}
			s := f.back
			f.go_(s)
			if s == scPause {
				f.sel = 4
			}
		}
		return
	case scChoose:
		f.drift()
		if k.Back || !k.Focused {
			f.pause(scChoose)
			return
		}
		if f.ticks < cardWait {
			return
		}
		if k.Number >= 1 && k.Number <= len(f.run.Offer) {
			f.act(idCard+k.Number-1, k)
			return
		}
	case scReveal:
		f.drift()
		if f.ticks < revealDry+revealMove {
			if k.Confirm || k.Click || k.Back {
				f.ticks = revealDry + revealMove // hurry it
			}
			return
		}
	case scView:
		if k.Left {
			f.viewing = (f.viewing + len(f.gallery) - 1) % max(1, len(f.gallery))
		}
		if k.Right {
			f.viewing = (f.viewing + 1) % max(1, len(f.gallery))
		}
	case scGallery:
		pages := max(1, (len(f.gallery)+galleryN-1)/galleryN)
		if k.Left && f.galleryPage > 0 && !f.onThumb() {
			f.galleryPage--
		}
		if k.Right && f.galleryPage < pages-1 && !f.onThumb() {
			f.galleryPage++
		}
	}
	f.menu(k)
}

// onThumb reports whether the selection is a painting on the gallery page,
// where left and right move between paintings.
func (f *flow) onThumb() bool {
	items := f.items()
	return f.sel < len(items) && items[f.sel].id >= idThumb && items[f.sel].id < idBind
}

// drift lets the sheet go on flowing and drying while a screen is over it.
func (f *flow) drift() {
	if f.run != nil {
		f.run.Ink.Step(game.Dt)
		f.stepped = true
	}
}

// play runs one tick of a page.
func (f *flow) play(k Keys) {
	r := f.run
	f.banner++
	if k.Back || !k.Focused {
		f.pause(scPlay)
		return
	}
	f.in = game.Input{MoveX: k.MoveX, MoveY: k.MoveY, AimX: k.SX, AimY: k.SY, Fire: k.Fire, Swirl: k.Swirl, Dash: k.Dash}
	switch r.Phase {
	case game.Playing:
		if f.freeze > 0 {
			f.freeze--
			return
		}
		r.Step(f.in)
		f.stepped = true
		for _, e := range r.Events {
			switch {
			case e.Kind == game.EvHurt:
				f.freeze = max(f.freeze, 4)
			case e.Kind == game.EvBossSlam, e.Kind == game.EvKill && e.Size >= 3:
				f.freeze = max(f.freeze, 3)
			}
		}
	default:
		// The page is over: let the last blooms spread, then move on.
		f.drift()
		f.wait++
		switch r.Phase {
		case game.Choosing:
			if f.wait >= clearWait {
				f.go_(scChoose)
			}
		case game.Won, game.Lost:
			if f.wait >= endWait {
				f.record()
				f.go_(scReveal)
			}
		}
	}
}

func (f *flow) pause(from screen) {
	f.resume = from
	f.go_(scPause)
}

// record saves a finished run among the best, and asks for its painting.
func (f *flow) record() {
	r := f.run
	f.title = PaintingTitle(r)
	f.result = store.Result{
		Score: r.Score, Page: r.Page, Kills: r.Kills, Seconds: int(r.Time),
		Won: r.Phase == game.Won, Daily: f.daily, Date: store.Today(f.now()), Seed: r.Seed,
		Title: f.title,
	}
	if f.st.Paintings() != "" {
		f.result.File = PaintingFile(f.now(), r.Seed)
		f.paintingDue = true
	}
	before, had := f.st.DailyBest(f.result.Date)
	f.place = f.st.Add(f.result)
	f.dayBest = f.daily && (!had || f.result.Score > before.Score)
	f.save()
}

func (f *flow) typeSeed(k Keys) {
	for _, c := range k.Typed {
		c = []rune(strings.ToUpper(string(c)))[0]
		if len(f.seedIn) < 12 && (c >= '0' && c <= '9' || c >= 'A' && c <= 'Z') {
			f.seedIn += string(c)
		}
	}
	if k.Erase && f.seedIn != "" {
		f.seedIn = f.seedIn[:len(f.seedIn)-1]
	}
}

// menu moves the selection and acts on a choice.
func (f *flow) menu(k Keys) {
	items := f.items()
	if len(items) == 0 {
		if k.Back {
			f.escape()
		}
		return
	}
	f.sel = max(0, min(f.sel, len(items)-1))
	if k.Moved {
		for i, it := range items {
			if it.r.has(k.MX, k.MY) {
				f.sel = i
			}
		}
	}
	horizontal := f.screen == scChoose || f.screen == scReveal || f.screen == scGallery && f.onThumb()
	if k.Up || horizontal && k.Left {
		f.sel = (f.sel + len(items) - 1) % len(items)
	}
	if k.Down || horizontal && k.Right {
		f.sel = (f.sel + 1) % len(items)
	}
	cur := items[f.sel]
	if k.Click {
		hit := false
		for i, it := range items {
			if it.r.has(k.MX, k.MY) {
				f.sel, cur, hit = i, it, true
			}
		}
		if hit && !cur.off {
			f.act(cur.id, k)
		}
		return
	}
	if (k.Left || k.Right) && cur.id == idSound {
		d := 0.1
		if k.Left {
			d = -0.1
		}
		f.st.Volume = math.Round(math.Max(0, math.Min(1, f.st.Volume+d))*10) / 10
		f.st.Muted = false
		f.save()
		return
	}
	if k.Back {
		f.escape()
		return
	}
	if k.Confirm && !cur.off {
		f.act(cur.id, k)
	}
}

// controls runs the screen where actions get their keys.
func (f *flow) controls(k Keys) {
	items := f.items()
	nb := int(numActions) * 2 // the slots come first, then Reset and Back
	if f.capture >= 0 {
		if len(k.Pressed) == 0 {
			return
		}
		name := k.Pressed[0]
		switch {
		case name == "Escape":
		case validBind(name):
			f.binds.set(action(f.capture/2), f.capture%2, name)
			f.st.Controls = f.binds.save()
			f.save()
			f.refused = ""
		default:
			f.refused = name
			return // keep waiting for a key that can be used
		}
		f.capture = -1
		return
	}
	f.sel = max(0, min(f.sel, len(items)-1))
	if k.Moved {
		for i, it := range items {
			if it.r.has(k.MX, k.MY) {
				f.sel = i
			}
		}
	}
	switch {
	case k.Up:
		if f.sel >= nb {
			f.sel = nb - 2 + (f.sel - nb)
		} else if f.sel >= 2 {
			f.sel -= 2
		}
	case k.Down:
		if f.sel < nb-2 {
			f.sel += 2
		} else if f.sel < nb {
			f.sel = nb + f.sel%2
		}
	case k.Left, k.Right:
		f.sel ^= 1
	}
	use := k.Confirm
	if k.Click {
		use = false
		for i, it := range items {
			if it.r.has(k.MX, k.MY) {
				f.sel, use = i, true
			}
		}
	}
	id := items[f.sel].id
	clear := k.Erase
	for _, n := range k.Pressed {
		clear = clear || n == "Delete"
	}
	backSel := map[screen]int{scTitle: 6, scPause: 5}
	switch {
	case clear && id >= idBind:
		b := id - idBind
		if f.binds.clear(action(b/2), b%2) {
			f.st.Controls = f.binds.save()
			f.save()
		}
	case k.Back:
		f.go_(f.back)
		f.sel = backSel[f.back]
	case use && id >= idBind:
		f.capture = id - idBind
		f.refused = ""
	case use && id == idReset:
		f.binds = defaultBinds()
		f.st.Controls = nil
		f.save()
	case use && id == idBack:
		f.go_(f.back)
		f.sel = backSel[f.back]
	}
}

// escape is what the Escape key does on each screen.
func (f *flow) escape() {
	switch f.screen {
	case scPause:
		f.go_(f.resume)
		if f.resume == scChoose {
			f.ticks = cardWait
		}
	case scChoose:
		f.pause(scChoose)
	case scView:
		f.go_(scGallery)
		f.sel = f.viewing % galleryN
	case scBest, scSeed, scReveal, scGallery:
		f.go_(scTitle)
	}
}

func (f *flow) act(id int, k Keys) {
	switch {
	case id == idPaint:
		f.start(f.newSeed(), false)
	case id == idDaily:
		f.start(store.DailySeed(store.Today(f.now())), true)
	case id == idSeed:
		f.seedIn = ""
		f.go_(scSeed)
	case id == idStart:
		if v, ok := ParseSeed(f.seedIn); ok {
			f.start(v, false)
		}
	case id == idGallery:
		f.gallery = loadGallery(f.st)
		f.galleryPage = 0
		f.go_(scGallery)
	case id == idBest:
		f.go_(scBest)
	case id == idHelp:
		f.back = f.screen
		f.go_(scHelp)
	case id == idControls:
		f.back = f.screen
		f.capture = -1
		f.go_(scControls)
	case id == idQuit:
		f.quit = true
	case id == idResume:
		f.escape()
	case id == idSound:
		if f.st.Muted || f.st.Volume == 0 {
			f.st.Muted = false
			if f.st.Volume == 0 {
				f.st.Volume = 0.8
			}
		} else {
			f.st.Muted = true
		}
		f.save()
	case id == idMusic:
		f.st.NoMusic = !f.st.NoMusic
		f.save()
	case id == idFull:
		f.fullWant = !f.fullWant
		f.st.Fullscreen = f.fullWant
		f.save()
	case id == idAbandon:
		if f.run.Phase == game.Playing || f.run.Phase == game.Choosing {
			f.run.Phase = game.Lost
			if len(f.run.Sheets) == 0 || f.run.Sheets[len(f.run.Sheets)-1].Page != f.run.Page {
				f.run.Sheets = append(f.run.Sheets, sheetOf(f.run))
			}
			f.record()
		}
		f.go_(scReveal)
		f.ticks = revealDry + revealMove
	case id == idAgain:
		if f.daily {
			f.start(store.DailySeed(store.Today(f.now())), true)
		} else {
			f.start(f.newSeed(), false)
		}
	case id == idTitle:
		f.go_(scTitle)
	case id == idBack:
		if f.screen == scView {
			f.escape()
			return
		}
		f.go_(scTitle)
	case id >= idCard && id < idThumb:
		if f.run.Choose(id - idCard) {
			f.beginPage()
		}
	case id == idPrev:
		f.galleryPage = max(0, f.galleryPage-1)
	case id == idNext:
		f.galleryPage = min(f.galleryPage+1, max(0, (len(f.gallery)-1)/galleryN))
	case id >= idThumb && id < idBind:
		f.viewing = f.galleryPage*galleryN + id - idThumb
		f.go_(scView)
	case id == idOpen:
		f.opened = f.st.Paintings()
	}
}

// sheetOf keeps the run's sheet as it is, as a painting.
func sheetOf(r *game.Run) game.Sheet {
	sh := game.Sheet{Page: r.Page}
	for p := range ink.NumPigments {
		d := make([]float32, ink.N)
		for i := range d {
			d[i] = r.Ink.Dry[p][i] + r.Ink.Wet[p][i]
		}
		sh.Dry[p] = d
	}
	return sh
}

// items lists the choices on the current screen, laid out for its size.
func (f *flow) items() []item {
	k := f.k()
	switch f.screen {
	case scTitle:
		ids := []int{idPaint, idDaily, idSeed, idGallery, idBest, idHelp, idControls, idQuit}
		s := f.sheet()
		return column(f.titleX(), s.y+s.h*0.42, 360*k, 46*k, ids...)
	case scPause:
		ids := []int{idResume, idSound, idMusic, idFull, idHelp, idControls, idAbandon}
		p := f.pausePanel()
		return column(p.x+56*k, p.y+124*k, p.w-112*k, 46*k, ids...)
	case scChoose:
		if f.ticks < cardWait/2 {
			return nil
		}
		n := len(f.run.Offer)
		p := f.choosePanel()
		cw := (p.w - 2*40*k - float64(n-1)*24*k) / float64(n)
		var out []item
		for i := range n {
			out = append(out, item{id: idCard + i, r: rect{p.x + 40*k + float64(i)*(cw+24*k), p.y + 166*k, cw, 290 * k}})
		}
		return out
	case scReveal:
		if f.ticks < revealDry+revealMove {
			return nil
		}
		x, y, w := f.revealButtons()
		bw := (w - 2*14*k) / 3
		return []item{
			{id: idAgain, r: rect{x, y, bw, 52 * k}},
			{id: idGallery, r: rect{x + bw + 14*k, y, bw, 52 * k}, off: f.st.Paintings() == ""},
			{id: idTitle, r: rect{x + 2*(bw+14*k), y, bw, 52 * k}},
		}
	case scGallery:
		p := f.galleryPanel()
		var out []item
		cols := 3
		tw := (p.w - 2*44*k - float64(cols-1)*22*k) / float64(cols)
		th := tw * float64(ink.H) / float64(ink.W)
		for i := range galleryN {
			n := f.galleryPage*galleryN + i
			if n >= len(f.gallery) {
				break
			}
			c, rw := i%cols, i/cols
			out = append(out, item{id: idThumb + i, r: rect{p.x + 44*k + float64(c)*(tw+22*k), p.y + 120*k + float64(rw)*(th+64*k), tw, th + 40*k}})
		}
		pages := max(1, (len(f.gallery)+galleryN-1)/galleryN)
		y := p.y + p.h - 84*k
		bw := (p.w - 88*k - 3*14*k) / 4
		out = append(out,
			item{id: idPrev, r: rect{p.x + 44*k, y, bw, 50 * k}, off: f.galleryPage == 0},
			item{id: idNext, r: rect{p.x + 44*k + bw + 14*k, y, bw, 50 * k}, off: f.galleryPage >= pages-1},
			item{id: idOpen, r: rect{p.x + 44*k + 2*(bw+14*k), y, bw, 50 * k}, off: f.st.Paintings() == ""},
			item{id: idBack, r: rect{p.x + 44*k + 3*(bw+14*k), y, bw, 50 * k}})
		return out
	case scView:
		s := f.sheet()
		return []item{{id: idBack, r: rect{f.w/2 - 120*k, s.y + s.h - 80*k, 240 * k, 50 * k}}}
	case scBest:
		p := f.bestPanel()
		return []item{{id: idBack, r: rect{p.x + p.w/2 - 120*k, p.y + p.h - 84*k, 240 * k, 50 * k}}}
	case scControls:
		p := f.controlsPanel()
		var out []item
		for a := range numActions {
			y := p.y + 140*k + float64(a)*48*k
			for sl := range 2 {
				x := p.x + p.w - 48*k - float64(2-sl)*170*k + float64(sl)*10*k
				out = append(out, item{id: idBind + int(a)*2 + sl, r: rect{x, y, 160 * k, 40 * k}})
			}
		}
		bw := (p.w - 96*k - 16*k) / 2
		y := p.y + p.h - 88*k
		out = append(out, item{id: idReset, r: rect{p.x + 48*k, y, bw, 52 * k}},
			item{id: idBack, r: rect{p.x + 48*k + bw + 16*k, y, bw, 52 * k}})
		return out
	case scSeed:
		p := f.seedPanel()
		bw := (p.w - 96*k - 16*k) / 2
		_, ok := ParseSeed(f.seedIn)
		y := p.y + p.h - 88*k
		return []item{
			{id: idStart, r: rect{p.x + 48*k, y, bw, 52 * k}, off: !ok},
			{id: idBack, r: rect{p.x + 48*k + bw + 16*k, y, bw, 52 * k}},
		}
	}
	return nil
}

func column(x, y, w, rh float64, ids ...int) []item {
	out := make([]item, len(ids))
	for i, id := range ids {
		out[i] = item{id: id, r: rect{x, y + float64(i)*rh, w, rh}}
	}
	return out
}

// The panels each screen draws in, centred.
func (f *flow) panel(w, h float64) rect {
	k := f.k()
	sh := f.sheet()
	w, h = math.Min(w*k, sh.w-32*k), math.Min(h*k, sh.h-32*k)
	return rect{sh.x + (sh.w-w)/2, sh.y + (sh.h-h)/2, w, h}
}

func (f *flow) pausePanel() rect    { return f.panel(520, 500) }
func (f *flow) choosePanel() rect   { return f.panel(980, 540) }
func (f *flow) controlsPanel() rect { return f.panel(780, 630) }
func (f *flow) bestPanel() rect     { return f.panel(820, 720) }
func (f *flow) seedPanel() rect     { return f.panel(560, 320) }
func (f *flow) helpPanel() rect     { return f.panel(1060, 690) }
func (f *flow) galleryPanel() rect  { return f.panel(1080, 760) }

// The reveal: the painting framed on the left, its card on the right.
func (f *flow) revealFrame() rect {
	k := f.k()
	w := math.Min(f.w*0.6, (f.h-200*k)*float64(ink.W)/float64(ink.H))
	h := w * float64(ink.H) / float64(ink.W)
	return rect{math.Max(48*k, f.w*0.05), (f.h-h)/2 - 20*k, w, h}
}

func (f *flow) revealButtons() (x, y, w float64) {
	k := f.k()
	fr := f.revealFrame()
	x = fr.x + fr.w + 56*k
	w = math.Max(200*k, f.w-x-48*k)
	return x, fr.y + fr.h - 52*k, w
}
