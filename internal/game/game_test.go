package game

import (
	"math"
	"testing"

	"github.com/vanvonvan/inkwell/internal/ink"
)

// quiet is a run with no creatures coming (one is due in a thousand
// years, to hold the page open), for testing one thing.
func quiet(seed uint64) *Run {
	r := NewRun(seed)
	r.wave.due = []spawnAt{{t: 3e10, kind: Blot}}
	r.wave.boss = false
	r.Creatures = nil
	r.P.Guard = 0
	return r
}

func steps(r *Run, n int, in Input) {
	for range n {
		r.Step(in)
	}
}

func TestSomethingComesAtOnce(t *testing.T) {
	r := NewRun(1)
	for i := 0; i < 120 && len(r.Creatures) == 0; i++ {
		r.Step(Input{AimX: 96, AimY: 0})
	}
	if len(r.Creatures) == 0 {
		t.Fatal("nothing came onto the sheet in the first two seconds")
	}
}

func TestTheKoiIsQuickToRespond(t *testing.T) {
	r := quiet(1)
	steps(r, 9, Input{MoveX: 1, AimX: 200, AimY: 60}) // 0.15 s
	if r.P.VX < r.Kit.Speed*0.85 {
		t.Fatalf("after 0.15 s the koi swims at %.1f of %.1f", r.P.VX, r.Kit.Speed)
	}
	steps(r, 9, Input{AimX: 200, AimY: 60})
	if math.Abs(r.P.VX) > r.Kit.Speed*0.15 {
		t.Fatalf("0.15 s after letting go it still swims at %.1f", r.P.VX)
	}
	// It can't leave the sheet.
	steps(r, 600, Input{MoveX: -1, MoveY: -1})
	if r.P.X < PlayerRadius-1e-9 || r.P.Y < PlayerRadius-1e-9 {
		t.Fatalf("the koi left the sheet: %.2f, %.2f", r.P.X, r.P.Y)
	}
}

func TestShotsPaintOutABlot(t *testing.T) {
	r := quiet(2)
	c := r.addCreature(Blot, r.P.X+20, r.P.Y)
	c.Enter = -100 // keep it from moving in to touch
	before := r.Ink.Total(ink.Crimson)
	for i := 0; i < 240 && c.HP > 0; i++ {
		c.X, c.Y, c.VX, c.VY = r.P.X+20, r.P.Y, 0, 0
		r.Step(Input{AimX: c.X, AimY: c.Y, Fire: true})
	}
	steps(r, 2, Input{})
	if len(r.Creatures) != 0 || r.Kills != 1 || r.Score < Kinds[Blot].Score {
		t.Fatalf("creatures %d kills %d score %d", len(r.Creatures), r.Kills, r.Score)
	}
	if r.Ink.Total(ink.Crimson) < before+5 {
		t.Fatal("the blot didn't burst into ink")
	}
}

func TestDashIsFastGuardedAndWaits(t *testing.T) {
	r := quiet(3)
	x := r.P.X
	r.Step(Input{MoveX: 1, Dash: true, AimX: 0, AimY: 0})
	if r.P.Guard <= 0 {
		t.Fatal("not guarded while dashing")
	}
	steps(r, 10, Input{MoveX: 1})
	if r.P.X-x < 12 {
		t.Fatalf("a dash moved only %.1f cells", r.P.X-x)
	}
	x = r.P.X
	r.Step(Input{MoveX: -1, Dash: true})
	steps(r, 10, Input{})
	if x-r.P.X > 6 {
		t.Fatal("dashed again before the dash was ready")
	}
}

func TestSwirlThrowsDartsBack(t *testing.T) {
	r := quiet(4)
	r.Kit.Undertow = true
	d := &Dart{X: r.P.X + 8, Y: r.P.Y, VX: -40, Life: 2, Dmg: 10, Pig: ink.Indigo}
	r.Darts = append(r.Darts, d)
	q := r.addCreature(Quill, r.P.X+30, r.P.Y)
	q.Enter = -100
	r.Step(Input{Swirl: true, AimX: 0, AimY: 0})
	if d.VX <= 0 || !d.Gold {
		t.Fatalf("the dart wasn't thrown back as gold: vx %.1f gold %v", d.VX, d.Gold)
	}
	hp := q.HP
	for i := 0; i < 90 && len(r.Darts) > 0; i++ {
		q.X, q.Y, q.VX, q.VY = r.P.X+30, r.P.Y, 0, 0
		r.Step(Input{})
	}
	if q.HP >= hp {
		t.Fatal("a gold dart should hurt the creature it hits")
	}
	r.Step(Input{Swirl: true})
	if r.P.SwirlT < r.Kit.SwirlWait-2*Dt {
		// The first swirl's wait is still running: no second swirl.
	} else {
		t.Fatal("swirled twice in a row")
	}
}

func TestDartsRideTheCurrent(t *testing.T) {
	still, stirred := quiet(5), quiet(5)
	for _, r := range []*Run{still, stirred} {
		r.P.X, r.P.Y = 20, 20 // out of the way
		r.Darts = append(r.Darts, &Dart{X: 60, Y: 60, VX: 40, Life: 2, Dmg: 10, Pig: ink.Indigo})
	}
	stirred.Ink.Soak(80, 60, 30, 1)
	for range 30 {
		stirred.Ink.Push(80, 60, 10, 0, 40)
		stirred.Step(Input{AimX: 0, AimY: 0})
		still.Step(Input{AimX: 0, AimY: 0})
	}
	a, b := still.Darts[0], stirred.Darts[0]
	if b.Y-a.Y < 3 {
		t.Fatalf("a current pushing down moved the dart %.2f cells", b.Y-a.Y)
	}
}

func TestCreatureInkBurnsAndGoldWashesIt(t *testing.T) {
	burnt := quiet(6)
	burnt.Ink.Splat(burnt.P.X, burnt.P.Y, 6, ink.Crimson, 1.5, 1)
	washed := quiet(6)
	washed.Ink.Splat(washed.P.X, washed.P.Y, 6, ink.Crimson, 1.5, 1)
	washed.Ink.Splat(washed.P.X, washed.P.Y, 6, ink.Gold, 2, 1)
	steps(burnt, 60, Input{})
	steps(washed, 60, Input{})
	if burnt.P.HP > 85 {
		t.Fatalf("a second in thick crimson cost only %.1f health", 100-burnt.P.HP)
	}
	if washed.P.HP < burnt.P.HP+5 {
		t.Fatalf("gold should wash the ink: %.1f against %.1f", washed.P.HP, burnt.P.HP)
	}
	// Dry ink is only paint.
	dry := quiet(6)
	dry.Ink.Splat(dry.P.X, dry.P.Y, 6, ink.Crimson, 1.5, 1)
	for range 60 * 30 {
		dry.Ink.Step(Dt)
	}
	hp := dry.P.HP
	steps(dry, 60, Input{})
	if dry.P.HP < hp-0.5 {
		t.Fatalf("dry ink burned for %.1f", hp-dry.P.HP)
	}
}

func TestSplittersAndWells(t *testing.T) {
	r := quiet(7)
	s := r.addCreature(Splitter, 40, 40)
	s.HP = 0
	r.Step(Input{})
	mites := 0
	for _, c := range r.Creatures {
		if c.Kind == Mite {
			mites++
		}
	}
	if mites != 3 {
		t.Fatalf("a splitter made %d mites", mites)
	}
	r = quiet(7)
	w := r.addCreature(Well, 150, 90)
	w.Enter = 3
	w.fire = 0
	r.Step(Input{})
	blots := 0
	for _, c := range r.Creatures {
		if c.Kind == Blot {
			blots++
		}
	}
	if blots != 1 {
		t.Fatalf("a well sent out %d blots", blots)
	}
	if r.Ink.Total(ink.Sepia) <= 0 {
		t.Fatal("a well should leak ink")
	}
}

func TestTouchHurtsThenGuards(t *testing.T) {
	r := quiet(8)
	c := r.addCreature(Blot, r.P.X+1, r.P.Y)
	c.Enter = 1
	r.Step(Input{})
	hp := r.P.HP
	if hp >= 100 {
		t.Fatal("touching a blot didn't hurt")
	}
	c.X, c.Y = r.P.X+1, r.P.Y
	r.Step(Input{})
	if r.P.HP < hp-1 {
		t.Fatal("hurt again straight away: the guard didn't work")
	}
}

func TestPagesUpgradesAndThePainting(t *testing.T) {
	r := quiet(9)
	r.wave.due = nil
	r.Ink.Splat(50, 50, 6, ink.Crimson, 1, 1)
	if !r.Step(Input{}) || r.Phase != Choosing || len(r.Offer) != 3 {
		t.Fatalf("an empty page should end: phase %v offer %v", r.Phase, r.Offer)
	}
	if len(r.Sheets) != 1 || r.Score < 500 {
		t.Fatalf("sheets %d score %d", len(r.Sheets), r.Score)
	}
	var kept float64
	for _, v := range r.Sheets[0].Dry[ink.Crimson] {
		kept += float64(v)
	}
	if kept < 5 {
		t.Fatal("the page's painting wasn't kept")
	}
	seen := map[Upgrade]bool{}
	for _, u := range r.Offer {
		if seen[u] {
			t.Fatal("the same upgrade offered twice")
		}
		seen[u] = true
	}
	r.P.HP = 50
	u := r.Offer[0]
	if !r.Choose(0) || r.Page != 2 || r.Phase != Playing || r.Taken[u] != 1 {
		t.Fatalf("choose: page %d phase %v", r.Page, r.Phase)
	}
	if r.P.HP <= 50 {
		t.Fatal("no healing between pages")
	}
	if r.Ink.Total(ink.Crimson) != 0 {
		t.Fatal("the new page should be a clean sheet")
	}
	if r.Choose(0) {
		t.Fatal("chose while playing")
	}
}

func TestEveryUpgradeChangesSomething(t *testing.T) {
	for u := range NumUpgrades {
		k, p := BaseKit(), Player{HP: 50}
		before := k
		Upgrades[u].apply(&k, &p)
		if k == before && p.HP == 50 {
			t.Errorf("%s changes nothing", Upgrades[u].Name)
		}
		if Upgrades[u].Max < 1 || Upgrades[u].Name == "" || Upgrades[u].What == "" {
			t.Errorf("upgrade %d is incomplete", u)
		}
	}
	// Maxed-out upgrades aren't offered.
	r := quiet(10)
	for u := range NumUpgrades {
		r.Taken[u] = Upgrades[u].Max
	}
	r.Taken[FleetFin] = 0
	if o := r.offer(3); len(o) != 1 || o[0] != FleetFin {
		t.Fatalf("offer %v", o)
	}
}

func TestDeathEndsTheRun(t *testing.T) {
	r := quiet(11)
	r.P.HP = 5
	r.hurt(10, r.P.X, r.P.Y)
	if !r.Step(Input{}) || r.Phase != Lost || len(r.Sheets) != 1 {
		t.Fatalf("phase %v sheets %d", r.Phase, len(r.Sheets))
	}
	if r.Step(Input{}) {
		t.Fatal("a lost run went on")
	}
}

func TestRunsRepeatFromTheirSeed(t *testing.T) {
	a, b := NewRun(42), NewRun(42)
	for range 600 {
		a.Step(Bot(a))
		b.Step(Bot(b))
	}
	if a.P.X != b.P.X || a.Kills != b.Kills || len(a.Creatures) != len(b.Creatures) {
		t.Fatal("the same seed played differently")
	}
}

// An idle koi is overrun on the first page; one played attentively clears
// the early pages, and something dies every few seconds.
func TestIdleLosesAndAttentivePlayWins(t *testing.T) {
	idle := NewRun(12)
	for i := 0; i < 60*90 && idle.Phase == Playing; i++ {
		idle.Step(Input{AimX: 96, AimY: 0})
	}
	if idle.Phase != Lost {
		t.Fatalf("doing nothing survived page 1 (phase %v, hp %.0f)", idle.Phase, idle.P.HP)
	}
	for seed := uint64(1); seed <= 3; seed++ {
		r := NewRun(seed)
		for r.Page <= 3 && r.Phase != Lost {
			for i := 0; i < 60*240 && r.Phase == Playing; i++ {
				r.Step(Bot(r))
			}
			if r.Phase == Choosing {
				r.Choose(0)
			}
		}
		if r.Page <= 3 {
			t.Errorf("seed %d: the bot fell on page %d", seed, r.Page)
			continue
		}
		perKill := r.Time / float64(r.Kills)
		t.Logf("seed %d: pages 1-3 in %.0f s, %d kills (one every %.1f s), health %.0f", seed, r.Time, r.Kills, perKill, r.P.HP)
		if perKill > 3 {
			t.Errorf("seed %d: a kill only every %.1f s: too slow", seed, perKill)
		}
	}
}

func TestTheKrakenRisesSlamsAndLosesItsArms(t *testing.T) {
	r := NewRun(13)
	r.startPage(5)
	r.wave.due = nil
	for i := 0; i < 200 && r.Boss == nil; i++ {
		r.Step(Input{AimX: 96, AimY: 0})
	}
	b := r.Boss
	if b == nil || len(b.Arms) != ArmCount || !b.Armoured() {
		t.Fatal("no armoured kraken on page 5")
	}
	// The arms stay joined and rooted.
	for range 120 {
		r.P.HP, r.P.Guard = 100, 1
		r.Step(Input{AimX: 96, AimY: 0})
	}
	for _, a := range b.Arms {
		for j := 1; j < ArmSegs; j++ {
			if d := hypot(a.P[j][0]-a.P[j-1][0], a.P[j][1]-a.P[j-1][1]); d > ArmSeg*1.6 || math.IsNaN(d) {
				t.Fatalf("an arm came apart: joint %d is %.2f apart", j, d)
			}
		}
	}
	// A slam warns, then lands where the koi was.
	r.P.Guard = 0
	r.P.HP = 100
	r.krakenSlam(b)
	hp := r.P.HP
	landed := false
	for range 90 {
		r.Step(Input{AimX: 96, AimY: 0})
		for _, e := range r.Events {
			if e.Kind == EvBossSlam {
				landed = true
			}
		}
		if landed {
			break
		}
	}
	if !landed || r.P.HP >= hp {
		t.Fatalf("a slam on a still koi: landed %v, hp %.0f -> %.0f", landed, hp, r.P.HP)
	}
	// Armour softens body hits; cutting arms takes it off.
	h := b.HP
	r.damage(b, 100, b.X, b.Y)
	if h-b.HP > 30 {
		t.Fatal("armour didn't soften the hit")
	}
	for i := range b.Arms {
		q := b.Arms[i].P[ArmSegs-2]
		for !b.Arms[i].Cut {
			r.hitArm(b, q[0], q[1], 50)
		}
	}
	if b.ArmsLeft() != 0 || b.Armoured() {
		t.Fatal("arms didn't come off")
	}
	b.HP = 1
	r.damage(b, 5, b.X, b.Y)
	r.Creatures = []*Creature{b}
	r.Step(Input{})
	if r.Boss != nil || r.Phase != Choosing {
		t.Fatalf("the kraken's death should clear the page: phase %v", r.Phase)
	}
}
