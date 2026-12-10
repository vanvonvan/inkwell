package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vanvonvan/inkwell/internal/game"
	"github.com/vanvonvan/inkwell/internal/ink"
	"github.com/vanvonvan/inkwell/internal/store"
)

var day = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

func testFlow(t *testing.T) *flow {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "inkwell.json"))
	if err != nil {
		t.Fatal(err)
	}
	seed := uint64(100)
	return newFlow(st, func() time.Time { return day }, func() uint64 { seed++; return seed })
}

var focused = Keys{Focused: true}

func press(f *flow, k Keys) {
	k.Focused = true
	f.update(k)
}

func (f *flow) choose(id int) {
	for i, it := range f.items() {
		if it.id == id {
			f.sel = i
			press(f, Keys{Confirm: true})
			return
		}
	}
	panic("no such item on this screen")
}

func TestFirstRunShowsHelpThenPlays(t *testing.T) {
	f := testFlow(t)
	if f.screen != scTitle || f.shown() != f.demo {
		t.Fatal("should open on the title over the demo fight")
	}
	press(f, focused) // the demo fight goes on behind the title
	f.choose(idPaint)
	if f.screen != scHelp || f.run == nil {
		t.Fatalf("the first run should open with the help, got %v", f.screen)
	}
	press(f, Keys{Confirm: true})
	if f.screen != scPlay || !f.st.SeenHelp {
		t.Fatal("after the help, play")
	}
	// Later runs skip it.
	f.go_(scTitle)
	f.choose(idPaint)
	if f.screen != scPlay {
		t.Fatal("help shown again")
	}
}

func playing(t *testing.T) *flow {
	f := testFlow(t)
	f.st.SeenHelp = true
	f.choose(idPaint)
	return f
}

func TestPauseOnEscapeAndOnLosingFocus(t *testing.T) {
	f := playing(t)
	for range 30 {
		press(f, Keys{SX: 96, SY: 0})
	}
	time0 := f.run.Time
	press(f, Keys{Back: true})
	if f.screen != scPause {
		t.Fatal("Escape should pause")
	}
	press(f, focused)
	if f.run.Time != time0 {
		t.Fatal("the page went on while paused")
	}
	press(f, Keys{Back: true})
	if f.screen != scPlay {
		t.Fatal("Escape again should resume")
	}
	f.update(Keys{Focused: false})
	if f.screen != scPause {
		t.Fatal("losing focus should pause")
	}
}

func TestClearedPageOffersCardsThatWaitForAFreshPress(t *testing.T) {
	f := playing(t)
	r := f.run
	r.Creatures = nil
	r.Shots, r.Darts = nil, nil
	forceClear(r)
	press(f, focused)
	if r.Phase != game.Choosing {
		t.Fatalf("page should be clear, phase %v", r.Phase)
	}
	for f.screen == scPlay {
		press(f, focused)
	}
	if f.screen != scChoose || f.wait < clearWait {
		t.Fatalf("the cards should come after the blooms: %v after %d", f.screen, f.wait)
	}
	press(f, Keys{Number: 2})
	if f.screen != scChoose {
		t.Fatal("a card was taken before the cards could be read")
	}
	for f.ticks < cardWait {
		press(f, focused)
	}
	u := r.Offer[1]
	press(f, Keys{Number: 2})
	if f.screen != scPlay || r.Page != 2 || r.Taken[u] != 1 {
		t.Fatalf("pressing 2 should take the second card: %v page %d", f.screen, r.Page)
	}
	// Escape on the cards pauses, and comes back to them.
	forceClear(r)
	for f.screen != scChoose {
		press(f, focused)
	}
	press(f, Keys{Back: true})
	if f.screen != scPause || f.resume != scChoose {
		t.Fatal("Escape on the cards should pause")
	}
	press(f, Keys{Back: true})
	if f.screen != scChoose {
		t.Fatal("and come back to the cards")
	}
}

// forceClear empties the page so its next step clears it.
func forceClear(r *game.Run) {
	r.Creatures = nil
	for !r.Step(game.Input{}) {
		r.Creatures = nil
		if r.Phase != game.Playing {
			break
		}
		r.SkipWave()
	}
}

func TestDeathRevealsAPaintingAndRecordsIt(t *testing.T) {
	f := playing(t)
	r := f.run
	for range 120 {
		press(f, Keys{SX: 96, SY: 0, Fire: true})
	}
	r.P.HP = 0.01
	r.P.Guard = 0
	r.Ink.Splat(r.P.X, r.P.Y, 8, ink.Crimson, 3, 1)
	for f.screen == scPlay {
		press(f, focused)
	}
	if f.screen != scReveal || r.Phase != game.Lost {
		t.Fatalf("death should lead to the reveal: %v %v", f.screen, r.Phase)
	}
	if len(f.st.Best) != 1 || f.st.Runs != 1 || f.place != 1 {
		t.Fatalf("the run should be recorded: %+v", f.st.Best)
	}
	b := f.st.Best[0]
	if b.Title == "" || b.Title != f.title || !strings.HasPrefix(b.File, "inkwell-2026-12-10") || !f.paintingDue {
		t.Fatalf("the painting should be titled and asked for: %+v due %v", b, f.paintingDue)
	}
	if items := f.items(); items != nil {
		t.Fatal("no buttons while the painting moves into its frame")
	}
	press(f, Keys{Click: true}) // hurries it
	press(f, focused)
	if len(f.items()) != 3 {
		t.Fatal("the reveal should offer three choices")
	}
	f.choose(idAgain)
	if f.screen != scPlay || f.run == r {
		t.Fatal("Paint again should start a new run")
	}
}

func TestEndingARunFromPauseKeepsThePainting(t *testing.T) {
	f := playing(t)
	for range 60 {
		press(f, Keys{SX: 96, SY: 0, Fire: true})
	}
	press(f, Keys{Back: true})
	f.choose(idAbandon)
	if f.screen != scReveal || f.run.Phase != game.Lost || len(f.run.Sheets) != 1 || len(f.st.Best) != 1 {
		t.Fatalf("ending the run should reveal its painting: %v sheets %d", f.screen, len(f.run.Sheets))
	}
}

func TestDailyAndSeeds(t *testing.T) {
	f := playing(t)
	f.go_(scTitle)
	f.choose(idDaily)
	a := f.run.Seed
	f.go_(scTitle)
	f.choose(idDaily)
	if f.run.Seed != a || !f.daily || a != store.DailySeed("2026-12-10") {
		t.Fatal("the daily page should be the same all day")
	}
	f.go_(scTitle)
	f.choose(idSeed)
	press(f, Keys{Typed: []rune("k3x9q!")})
	if f.seedIn != "K3X9Q" {
		t.Fatalf("seed typed as %q", f.seedIn)
	}
	press(f, Keys{Erase: true})
	press(f, Keys{Typed: []rune("Q")})
	f.choose(idStart)
	want, _ := ParseSeed("K3X9Q")
	if f.screen != scPlay || f.run.Seed != want || SeedCode(want) != "K3X9Q" {
		t.Fatal("a typed seed should start that run")
	}
	if _, ok := ParseSeed(""); ok {
		t.Fatal("an empty seed is no seed")
	}
	f.go_(scSeed)
	f.seedIn = ""
	if !f.items()[0].off {
		t.Fatal("Paint should be off with no seed typed")
	}
}

func TestSoundMusicAndFullScreenAreSaved(t *testing.T) {
	f := playing(t)
	press(f, Keys{Mute: true})
	if !f.st.Muted || f.volume() != 0 {
		t.Fatal("M should mute")
	}
	press(f, Keys{Back: true})
	f.choose(idSound)
	if f.st.Muted {
		t.Fatal("choosing Sound should unmute")
	}
	for i, it := range f.items() {
		if it.id == idSound {
			f.sel = i
		}
	}
	press(f, Keys{Left: true})
	if f.st.Volume != 0.7 {
		t.Fatalf("left should lower the volume, got %.2f", f.st.Volume)
	}
	f.choose(idMusic)
	if !f.st.NoMusic {
		t.Fatal("music should turn off")
	}
	f.choose(idFull)
	if !f.fullWant || !f.st.Fullscreen {
		t.Fatal("full screen should be wanted and saved")
	}
	st2, _ := store.Open(f.st.File())
	if !st2.NoMusic || !st2.Fullscreen || st2.Volume != 0.7 {
		t.Fatalf("settings should be saved: %+v", st2.Data)
	}
}

func TestRebindingControls(t *testing.T) {
	f := testFlow(t)
	f.choose(idControls)
	if f.screen != scControls {
		t.Fatal("controls should open")
	}
	// Give "swirl" the key F.
	f.sel = int(actSwirl) * 2
	press(f, Keys{Confirm: true})
	if f.capture != int(actSwirl)*2 {
		t.Fatal("should wait for a key")
	}
	press(f, Keys{Pressed: []string{"M"}})
	if f.capture < 0 || f.refused != "M" {
		t.Fatal("M is reserved and should be refused")
	}
	press(f, Keys{Pressed: []string{"F"}})
	if f.binds[actSwirl][0] != "F" || f.capture != -1 {
		t.Fatalf("swirl is %v", f.binds[actSwirl])
	}
	// Taking a key from another action swaps them.
	f.sel = int(actDash) * 2
	press(f, Keys{Confirm: true})
	press(f, Keys{Pressed: []string{"F"}})
	if f.binds[actDash][0] != "F" || f.binds[actSwirl][0] != "Space" {
		t.Fatalf("keys should swap: dash %v swirl %v", f.binds[actDash], f.binds[actSwirl])
	}
	// The left mouse button can be given away too.
	f.sel = int(actDash)*2 + 1
	press(f, Keys{Confirm: true})
	press(f, Keys{Pressed: []string{mouseLeft}})
	if f.binds[actDash][1] != mouseLeft || f.binds[actFire][0] == mouseLeft {
		t.Fatal("left click should move to dash")
	}
	saved := loadBinds(f.st.Controls)
	if saved != f.binds {
		t.Fatal("controls should be saved")
	}
	f.choose(idReset)
	if f.binds != defaultBinds() || f.st.Controls != nil {
		t.Fatal("reset should restore the defaults")
	}
	press(f, Keys{Back: true})
	if f.screen != scTitle {
		t.Fatal("Escape should leave the controls")
	}
}

func TestGalleryListsPaintingsNewestFirst(t *testing.T) {
	f := testFlow(t)
	dir := f.st.Paintings()
	os.MkdirAll(dir, 0o755)
	names := []string{"inkwell-2026-12-08-101010-AB.png", "inkwell-2026-12-10-090000-CD.png", "inkwell-2026-12-09-120000-EF.png"}
	for _, n := range names {
		os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644)
	}
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o644)
	f.st.Best = []store.Result{{Score: 5, Title: "Bloom in Gold and Sepia", File: names[1]}}
	f.choose(idGallery)
	if f.screen != scGallery || len(f.gallery) != 3 {
		t.Fatalf("gallery has %d", len(f.gallery))
	}
	if filepath.Base(f.gallery[0].file) != names[1] || f.gallery[0].title != "Bloom in Gold and Sepia" {
		t.Fatalf("newest first, with its title: %+v", f.gallery[0])
	}
	if f.gallery[2].title != "A page of 8 December" {
		t.Fatalf("an old painting is named from its date: %q", f.gallery[2].title)
	}
	f.choose(idThumb + 1)
	if f.screen != scView || f.viewing != 1 {
		t.Fatal("choosing a painting shows it large")
	}
	press(f, Keys{Right: true})
	if f.viewing != 2 {
		t.Fatal("right shows the next")
	}
	press(f, Keys{Back: true})
	if f.screen != scGallery {
		t.Fatal("Escape goes back to the gallery")
	}
	f.choose(idOpen)
	if f.opened != dir {
		t.Fatal("Open folder should ask for the paintings folder")
	}
	// A store that never saves has no gallery.
	g := newFlow(store.Fresh(""), time.Now, func() uint64 { return 1 })
	g.act(idGallery, focused)
	if len(g.gallery) != 0 {
		t.Fatal("no gallery without a folder")
	}
}

func TestHitPauseFreezesBriefly(t *testing.T) {
	f := playing(t)
	r := f.run
	press(f, focused)
	r.P.Guard = 0
	r.Darts = append(r.Darts, &game.Dart{X: r.P.X, Y: r.P.Y, Life: 1, Dmg: 5, Pig: ink.Indigo})
	press(f, focused)
	if f.freeze == 0 {
		t.Fatal("being hit should freeze the page a moment")
	}
	t0 := r.Time
	press(f, focused)
	if r.Time != t0 {
		t.Fatal("the page moved during the hit pause")
	}
	for range 6 {
		press(f, focused)
	}
	if r.Time == t0 {
		t.Fatal("the hit pause never ended")
	}
}

func TestPaintingTitleAndComposite(t *testing.T) {
	r := game.NewRun(3)
	r.Ink.Splat(50, 50, 10, ink.Indigo, 4, 1)
	r.Ink.Splat(120, 60, 6, ink.Viridian, 2, 1)
	r.Phase = game.Lost
	r.Sheets = append(r.Sheets, sheetOf(r))
	title := PaintingTitle(r)
	if !strings.Contains(title, " in Indigo and Viridian") {
		t.Fatalf("title %q should name the main colours", title)
	}
	if PaintingTitle(r) != title {
		t.Fatal("the same run should get the same title")
	}
	first := sheetOf(r)
	r.Sheets = append(r.Sheets, game.Sheet{Page: 2, Dry: first.Dry})
	c := Composite(r.Sheets)
	var a, b float64
	for i := range c.Dry[ink.Indigo] {
		a += float64(c.Dry[ink.Indigo][i])
		b += float64(first.Dry[ink.Indigo][i])
	}
	if a <= b || a >= 2*b {
		t.Fatalf("earlier pages should lie beneath as faint glazes: %.1f against one page's %.1f", a, b)
	}
	if got := PaintingFile(day, 255); got != "inkwell-2026-12-10-120000-73.png" {
		t.Fatalf("file name %q", got)
	}
	if PaintingTitle(game.NewRun(1)) != "Untitled" {
		t.Fatal("a run without pages is untitled")
	}
}

// The title's words and buttons stay on the paper whatever shape the window is.
func TestTitleStaysOnThePaper(t *testing.T) {
	f := testFlow(t)
	for _, size := range [][2]float64{{1600, 1000}, {1908, 958}, {3000, 1000}, {900, 1200}, {800, 500}} {
		f.w, f.h = size[0], size[1]
		s := f.sheet()
		for _, it := range f.items() {
			r := it.r
			if r.x < s.x || r.y < s.y || r.x+r.w > s.x+s.w || r.y+r.h > s.y+s.h {
				t.Fatalf("at %v the button %d %+v leaves the paper %+v", size, it.id, r, s)
			}
		}
	}
}
