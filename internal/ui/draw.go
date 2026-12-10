package ui

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/vanvonvan/inkwell/internal/game"
	"github.com/vanvonvan/inkwell/internal/ink"
	"github.com/vanvonvan/inkwell/internal/render"
	"github.com/vanvonvan/inkwell/internal/store"
)

// The palette: sumi ink on cotton paper, a vermilion seal.
var (
	sumi      = color.NRGBA{34, 30, 28, 255}
	muted     = color.NRGBA{112, 100, 90, 255}
	faint     = color.NRGBA{160, 148, 136, 255}
	paper     = color.NRGBA{246, 239, 223, 255}
	card      = color.NRGBA{250, 245, 233, 255}
	vermilion = color.NRGBA{196, 58, 38, 255}
	matColour = color.NRGBA{233, 226, 211, 255}
	veilCol   = color.NRGBA{28, 22, 18, 255}
	white     = color.NRGBA{255, 255, 255, 255}
)

func alpha(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(math.Max(0, math.Min(1, a)) * float64(c.A))
	return c
}

func fill(dst *ebiten.Image, r rect, c color.NRGBA) {
	vector.FillRect(dst, float32(r.x), float32(r.y), float32(r.w), float32(r.h), c, true)
}

func line(dst *ebiten.Image, x0, y0, x1, y1, w float64, c color.NRGBA) {
	vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), float32(w), c, true)
}

func dot(dst *ebiten.Image, x, y, r float64, c color.NRGBA) {
	vector.FillCircle(dst, float32(x), float32(y), float32(r), c, true)
}

func ring(dst *ebiten.Image, x, y, r, w float64, c color.NRGBA) {
	vector.StrokeCircle(dst, float32(x), float32(y), float32(r), float32(w), c, true)
}

// veil darkens everything beneath a panel.
func veil(dst *ebiten.Image, a float64) {
	b := dst.Bounds()
	vector.FillRect(dst, float32(b.Min.X), float32(b.Min.Y), float32(b.Dx()), float32(b.Dy()), alpha(veilCol, a), false)
}

// paperCard is a sheet of paper lying on the desk: a soft shadow, a
// slightly warm face and a fine border.
func paperCard(dst *ebiten.Image, r rect, k float64) {
	for i := 5; i >= 1; i-- {
		g := float64(i) * 3 * k
		fill(dst, rect{r.x - g*0.5, r.y - g*0.2 + 4*k, r.w + g, r.h + g*0.9}, color.NRGBA{0, 0, 0, 18})
	}
	fill(dst, r, card)
	vector.StrokeRect(dst, float32(r.x+6*k), float32(r.y+6*k), float32(r.w-12*k), float32(r.h-12*k), float32(1*k), alpha(sumi, 0.18), true)
}

// seal is a vermilion stamp with a letter in it, as on a scroll.
func seal(dst *ebiten.Image, x, y, s float64, letter string) {
	vector.FillRect(dst, float32(x), float32(y), float32(s), float32(s), vermilion, true)
	vector.StrokeRect(dst, float32(x+s*0.1), float32(y+s*0.1), float32(s*0.8), float32(s*0.8), float32(s*0.05), paper, true)
	drawText(dst, letter, x+s/2, y+s*0.74, s*0.62, serif, center, paper)
}

// heading is a screen's title in serif, with a small capital kicker above.
func heading(dst *ebiten.Image, kicker, title string, x, y, k float64, a align) {
	if kicker != "" {
		drawCaps(dst, kicker, x, y, 13*k, a, vermilion)
	}
	drawText(dst, title, x, y+50*k, 46*k, serif, a, sumi)
}

// row is a menu row: a gold brush stroke behind it when chosen.
func (a *App) row(dst *ebiten.Image, it item, label, value string, chosen bool, k float64) {
	col := sumi
	if it.off {
		col = faint
	}
	if chosen && !it.off {
		w := math.Min(it.r.w, textWidth(label, 28*k, serif)+70*k)
		a.r.Stroke(dst, it.r.x+w/2-6*k, it.r.y+it.r.h/2+2*k, w, it.r.h*0.82, -0.015, ink.Gold, 1.1, float64(it.id))
		drawText(dst, "›", it.r.x-22*k, it.r.y+it.r.h*0.7, 28*k, serif, left, vermilion)
	}
	drawText(dst, label, it.r.x+10*k, it.r.y+it.r.h*0.7, 28*k, serif, left, col)
	if value != "" {
		vx := it.r.x + it.r.w - 10*k
		if a.f.screen == scTitle {
			vx = it.r.x + 10*k + textWidth(label, 28*k, serif) + 18*k + textWidth(value, 16*k, sans)
		}
		drawText(dst, value, vx, it.r.y+it.r.h*0.68, 16*k, sans, right, muted)
	}
}

// button is a framed choice; a wash of colour when chosen.
func (a *App) button(dst *ebiten.Image, it item, label string, chosen, primary bool, k float64) {
	r := it.r
	col := sumi
	if it.off {
		col = faint
	}
	if chosen && !it.off {
		pig := ink.Gold
		if primary {
			pig = ink.Crimson
		}
		a.r.Stroke(dst, r.x+r.w/2, r.y+r.h/2, r.w*1.02, r.h*0.95, 0, pig, 0.9, float64(it.id)+3)
	} else {
		vector.StrokeRect(dst, float32(r.x), float32(r.y), float32(r.w), float32(r.h), float32(1.2*k), alpha(col, 0.45), true)
	}
	drawText(dst, label, r.x+r.w/2, r.y+r.h*0.66, 21*k, sans, center, col)
}

func (a *App) drawScreens(dst *ebiten.Image) {
	f := a.f
	k := f.k()
	switch f.screen {
	case scTitle:
		a.drawTitle(dst, k)
	case scPlay:
		a.drawHUD(dst, k)
		a.drawReticle(dst, k)
	case scPause:
		a.drawHUD(dst, k)
		veil(dst, 0.55)
		a.drawPause(dst, k)
	case scChoose:
		veil(dst, math.Min(0.5, float64(f.ticks)/40))
		a.drawChoose(dst, k)
	case scReveal:
		a.drawReveal(dst, k)
	case scGallery:
		veil(dst, 0.6)
		a.drawGallery(dst, k)
	case scView:
		veil(dst, 0.8)
		a.drawView(dst, k)
	case scBest:
		veil(dst, 0.55)
		a.drawBest(dst, k)
	case scHelp:
		veil(dst, 0.6)
		a.drawHelp(dst, k)
	case scSeed:
		veil(dst, 0.55)
		a.drawSeed(dst, k)
	case scControls:
		veil(dst, 0.6)
		a.drawControls(dst, k)
	}
}

// labels for the menu rows.
func (a *App) label(id int) (string, string) {
	st := a.f.st
	switch id {
	case idPaint:
		return "Paint", ""
	case idDaily:
		v := "today’s page"
		if r, ok := st.DailyBest(store.Today(a.f.now())); ok {
			v = fmt.Sprintf("best today %d", r.Score)
		}
		return "Daily page", v
	case idSeed:
		return "Paint a seed", ""
	case idGallery:
		return "Gallery", ""
	case idBest:
		return "Best runs", ""
	case idHelp:
		return "How to play", ""
	case idControls:
		return "Controls", ""
	case idQuit:
		return "Quit", ""
	case idResume:
		return "Resume", ""
	case idSound:
		if st.Muted || st.Volume == 0 {
			return "Sound", "off · M"
		}
		return "Sound", fmt.Sprintf("%d%%  ‹ ›", int(st.Volume*100+0.5))
	case idMusic:
		if st.NoMusic {
			return "Music", "off"
		}
		return "Music", "on"
	case idFull:
		if a.f.fullWant {
			return "Full screen", "on · F11"
		}
		return "Full screen", "off · F11"
	case idAbandon:
		return "End the run", "keeps the painting"
	}
	return "", ""
}

func (a *App) drawTitle(dst *ebiten.Image, k float64) {
	f := a.f
	// Lift the paint behind the words so they read over the fight.
	sx, sy := a.r.OffX, a.r.OffY
	sw, sh := a.r.Scale*ink.W, a.r.Scale*ink.H
	w := math.Min(sw, math.Max(560*k, sw*0.45))
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(w/float64(liftRamp().Bounds().Dx()), (sh-6*k)/float64(liftRamp().Bounds().Dy()))
	op.GeoM.Translate(sx, sy+3*k)
	dst.DrawImage(liftRamp(), op)
	x := f.titleX()
	y := sy + sh*0.16
	drawCaps(dst, "a watercolour roguelite", x+4*k, y, 14*k, left, vermilion)
	drawText(dst, "Inkwell", x-4*k, y+128*k, 138*k, serif, left, sumi)
	seal(dst, x+textWidth("Inkwell", 138*k, serif)+12*k, y+40*k, 46*k, "I")
	drawText(dst, "You are a koi of gold ink. Paint the creatures out before their ink burns you.", x+4*k, y+170*k, 18*k, sans, left, muted)
	items := f.items()
	for i, it := range items {
		l, v := a.label(it.id)
		a.row(dst, it, l, v, i == f.sel, k)
	}
	if f.saveErr != "" {
		for i, l := range wrap(f.saveErr, 16*k, sans, sx+w-x-40*k) {
			drawText(dst, l, x, sy+sh-70*k+float64(i)*22*k, 16*k, sans, left, vermilion)
		}
	} else if len(f.st.Best) > 0 {
		b := f.st.Best[0]
		drawCaps(dst, fmt.Sprintf("best %d · page %d · %s", b.Score, b.Page, b.Title), x+4*k, sy+sh-36*k, 12*k, left, muted)
	}
}

var ramp *ebiten.Image

// liftRamp is paper fading from left to right, for lifting the paint
// behind the title.
func liftRamp() *ebiten.Image {
	if ramp == nil {
		const n = 256
		ramp = ebiten.NewImage(n, 4)
		px := make([]byte, n*4*4)
		for y := range 4 {
			for x := range n {
				t := float64(x) / (n - 1)
				a := 0.9 * (1 - math.Pow(t, 2.2))
				i := (y*n + x) * 4
				px[i] = byte(float64(paper.R) * a)
				px[i+1] = byte(float64(paper.G) * a)
				px[i+2] = byte(float64(paper.B) * a)
				px[i+3] = byte(255 * a)
			}
		}
		ramp.WritePixels(px)
	}
	return ramp
}

// halo writes text with a soft lift of paper round it, so it reads over
// wet paint.
func halo(dst *ebiten.Image, s string, x, y, size float64, f font, a align, col color.NRGBA) {
	d := math.Max(1, size*0.09)
	for _, o := range [][2]float64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-0.7, -0.7}, {0.7, -0.7}, {-0.7, 0.7}, {0.7, 0.7}} {
		drawText(dst, s, x+o[0]*d, y+o[1]*d, size, f, a, alpha(paper, 0.55*float64(col.A)/255))
	}
	drawText(dst, s, x, y, size, f, a, col)
}

// haloCaps is drawCaps with the same lift.
func haloCaps(dst *ebiten.Image, s string, x, y, size float64, a align, col color.NRGBA) {
	d := math.Max(1, size*0.1)
	for _, o := range [][2]float64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		drawCaps(dst, s, x+o[0]*d, y+o[1]*d, size, a, alpha(paper, 0.6*float64(col.A)/255))
	}
	drawCaps(dst, s, x, y, size, a, col)
}

// drawReticle is the brush's aim: a small inked ring at the cursor.
func (a *App) drawReticle(dst *ebiten.Image, k float64) {
	x, y := cursor()
	ring(dst, x, y, 9*k, 2*k, alpha(sumi, 0.85))
	ring(dst, x, y, 10.5*k, 1*k, alpha(paper, 0.6))
	dot(dst, x, y, 1.8*k, vermilion)
}

func (a *App) drawHUD(dst *ebiten.Image, k float64) {
	f := a.f
	r := f.run
	p := &r.P
	// Everything sits inside the sheet's edges.
	m := 26 * k
	x0, y0 := a.r.OffX+m, a.r.OffY+m
	x1, y1 := a.r.OffX+a.r.Scale*ink.W-m, a.r.OffY+a.r.Scale*ink.H-m
	// Health: a stroke of the koi's own gold, its length the health left.
	frac := math.Max(0, p.HP/r.Kit.MaxHP)
	bw := 300 * k
	haloCaps(dst, fmt.Sprintf("page %d of %d", r.Page, game.Pages), x0, y0+14*k, 13*k, left, sumi)
	a.r.Stroke(dst, x0+bw/2, y0+42*k, bw, 22*k, 0, ink.Sepia, 0.25, 1)
	if frac > 0 {
		pig := ink.Gold
		if frac < 0.3 {
			pig = ink.Crimson
		}
		a.r.Stroke(dst, x0+bw*frac/2, y0+42*k, bw*frac, 22*k, 0, pig, 1.5, 2)
	}
	halo(dst, fmt.Sprintf("%d", int(math.Ceil(p.HP))), x0+bw+14*k, y0+50*k, 24*k, serif, left, sumi)
	// Score.
	halo(dst, fmt.Sprintf("%d", r.Score), x1, y0+40*k, 44*k, serif, right, sumi)
	haloCaps(dst, fmt.Sprintf("%d painted out", r.Kills), x1, y0+64*k, 12*k, right, muted)
	// The swirl and the dash: rings that fill as they come back.
	cd := func(x float64, name, key string, left, wait float64, pig ink.Pigment) {
		y := y1 - 24*k
		ready := left <= 0
		ring(dst, x, y, 24*k, 2*k, alpha(sumi, 0.25))
		if ready {
			a.r.Blot(dst, x, y, 20*k, pig, 1.6)
		} else {
			t := 1 - left/wait
			arc(dst, x, y, 24*k, -math.Pi/2, -math.Pi/2+2*math.Pi*t, 4*k, alpha(sumi, 0.7))
		}
		haloCaps(dst, name, x+36*k, y-2*k, 12*k, align(0), sumi)
		halo(dst, key, x+36*k, y+18*k, 15*k, sans, align(0), muted)
	}
	cd(x0+24*k, "swirl", f.binds.short(actSwirl), p.SwirlT, r.Kit.SwirlWait, ink.Indigo)
	cd(x0+200*k, "dash", f.binds.short(actDash), p.DashT, r.Kit.DashWait, ink.Gold)
	// The boss.
	if b := r.Boss; b != nil {
		w := math.Min(560*k, f.sheet().w*0.4)
		x := f.w/2 - w/2
		haloCaps(dst, "the kraken", f.w/2, y0+14*k, 14*k, center, sumi)
		a.r.Stroke(dst, f.w/2, y0+38*k, w, 18*k, 0, ink.Sepia, 0.25, 7)
		if hf := math.Max(0, b.HP/b.MaxHP); hf > 0 {
			a.r.Stroke(dst, x+w*hf/2, y0+38*k, w*hf, 18*k, 0, ink.Indigo, 1.6, 8)
		}
		if b.Armoured() {
			halo(dst, fmt.Sprintf("Armoured: cut %d more arms", b.ArmsLeft()-game.ArmCount/2), f.w/2, y0+70*k, 15*k, sans, center, muted)
		}
	}
	// Burning in creature ink, or low on health: the edges flush red.
	burn := math.Min(1, p.Burning*1.5)
	if frac < 0.3 {
		burn = math.Max(burn, (0.3-frac)/0.3*(0.6+0.4*math.Sin(float64(f.tick)*0.15)))
	}
	if burn > 0.02 {
		edges(dst, 90*k, color.NRGBA{170, 20, 30, uint8(110 * burn)})
	}
	// The page's title card, and the first page's reminder of the keys.
	if f.banner < 150 && r.Phase == game.Playing {
		t := float64(f.banner)
		al := math.Min(1, t/20) * math.Min(1, (150-t)/40)
		name := fmt.Sprintf("Page %d", r.Page)
		sub := ""
		switch {
		case r.Page == 5:
			sub = "The Kraken rises"
		case r.Page == game.Pages:
			sub = "The last page: the Kraken returns, angrier"
		case r.Page == 1:
			sub = "Paint them out"
		}
		by := f.sheet().y + f.sheet().h*0.36
		halo(dst, name, f.w/2, by, 72*k, serif, center, alpha(sumi, al))
		if sub != "" {
			haloCaps(dst, sub, f.w/2, by+38*k, 15*k, center, alpha(vermilion, al))
		}
	}
	if r.Page == 1 && r.Phase == game.Playing && f.banner < 60*12 {
		al := math.Min(1, (60*12-float64(f.banner))/60)
		b := f.binds
		tip := fmt.Sprintf("%s %s %s %s to swim  ·  %s paints  ·  %s swirls darts away  ·  %s dashes",
			b.short(actUp), b.short(actLeft), b.short(actDown), b.short(actRight), b.short(actFire), b.short(actSwirl), b.short(actDash))
		halo(dst, tip, f.w/2, y1-30*k, 17*k, sans, center, alpha(sumi, al))
		halo(dst, "Wet creature ink burns. Dry ink is only paint, and gold washes it away.", f.w/2, y1-6*k, 15*k, sans, center, alpha(muted, al))
	}
}

func arc(dst *ebiten.Image, x, y, r, a0, a1, w float64, c color.NRGBA) {
	var p vector.Path
	n := max(2, int((a1-a0)/(math.Pi/24)))
	for i := 0; i <= n; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		px, py := float32(x+math.Cos(a)*r), float32(y+math.Sin(a)*r)
		if i == 0 {
			p.MoveTo(px, py)
		} else {
			p.LineTo(px, py)
		}
	}
	so := &vector.StrokeOptions{Width: float32(w), LineCap: vector.LineCapRound}
	do := &vector.DrawPathOptions{AntiAlias: true}
	do.ColorScale.ScaleWithColor(c)
	vector.StrokePath(dst, &p, so, do)
}

// edges darkens the screen's edges with c, fading inward over size pixels.
func edges(dst *ebiten.Image, size float64, c color.NRGBA) {
	b := dst.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	n := 12
	for i := range n {
		t := float64(i) / float64(n)
		cc := alpha(c, (1-t)*(1-t))
		s := size / float64(n)
		o := t * size
		fill(dst, rect{0, o, w, s}, cc)
		fill(dst, rect{0, h - o - s, w, s}, cc)
		fill(dst, rect{o, 0, s, h}, cc)
		fill(dst, rect{w - o - s, 0, s, h}, cc)
	}
}

func (a *App) drawPause(dst *ebiten.Image, k float64) {
	f := a.f
	p := f.pausePanel()
	paperCard(dst, p, k)
	heading(dst, fmt.Sprintf("page %d · %d painted out", f.run.Page, f.run.Kills), "Paused", p.x+56*k, p.y+50*k, k, left)
	for i, it := range f.items() {
		l, v := a.label(it.id)
		a.row(dst, it, l, v, i == f.sel, k)
	}
	drawText(dst, "Esc or P to go on", p.x+p.w/2, p.y+p.h-26*k, 15*k, sans, center, muted)
}

func (a *App) drawChoose(dst *ebiten.Image, k float64) {
	f := a.f
	r := f.run
	p := f.choosePanel()
	in := math.Min(1, float64(f.ticks)/20)
	p.y += (1 - in) * 30 * k
	paperCard(dst, p, k)
	heading(dst, fmt.Sprintf("page %d is painted", r.Page), "Choose a pigment for the next page", p.x+p.w/2, p.y+52*k, k, center)
	drawText(dst, fmt.Sprintf("Health %d of %d · score %d", int(r.P.HP), int(r.Kit.MaxHP), r.Score), p.x+p.w/2, p.y+136*k, 16*k, sans, center, muted)
	for i, it := range f.items() {
		u := r.Offer[it.id-idCard]
		info := game.Upgrades[u]
		c := it.r
		chosen := i == f.sel
		lift := 0.0
		if chosen {
			lift = 6 * k
		}
		c.y -= lift
		fill(dst, rect{c.x + 3*k, c.y + 5*k + lift, c.w, c.h}, color.NRGBA{0, 0, 0, 22})
		fill(dst, c, paper)
		if chosen {
			vector.StrokeRect(dst, float32(c.x), float32(c.y), float32(c.w), float32(c.h), float32(2*k), vermilion, true)
		} else {
			vector.StrokeRect(dst, float32(c.x), float32(c.y), float32(c.w), float32(c.h), float32(1*k), alpha(sumi, 0.3), true)
		}
		// A swatch of the pigment, painted.
		a.r.Stroke(dst, c.x+c.w/2, c.y+80*k, c.w*0.78, 90*k, -0.05+0.05*float64(i), info.Pigment, 1.5, float64(u)*3.1)
		drawText(dst, fmt.Sprintf("%d", i+1), c.x+18*k, c.y+34*k, 22*k, serif, left, alpha(sumi, 0.5))
		drawText(dst, info.Name, c.x+c.w/2, c.y+175*k, 30*k, serif, center, sumi)
		for j, l := range wrap(info.What, 17*k, sans, c.w-44*k) {
			drawText(dst, l, c.x+c.w/2, c.y+212*k+float64(j)*24*k, 17*k, sans, center, muted)
		}
		if t := r.Taken[u]; t > 0 {
			drawCaps(dst, fmt.Sprintf("taken %d of %d", t, info.Max), c.x+c.w/2, c.y+c.h-22*k, 11*k, center, vermilion)
		}
	}
	if f.ticks >= cardWait {
		drawText(dst, "Click a card, or press 1, 2 or 3", p.x+p.w/2, p.y+p.h-30*k, 15*k, sans, center, muted)
	}
}

// captionOf is the small print under a painting.
func captionOf(r store.Result) string {
	how := fmt.Sprintf("page %d of %d", r.Page, game.Pages)
	if r.Won {
		how = "all ten pages"
	}
	return fmt.Sprintf("watercolour on cotton paper · %s · %d painted out · seed %s", how, r.Kills, SeedCode(r.Seed))
}

func (a *App) revealSim() *ink.Sim {
	r := a.f.run
	n := len(r.Sheets) - 1
	if a.sheet == nil || a.sheetOf != n || a.sheetRun != r {
		a.sheet = SheetSim(Composite(r.Sheets))
		a.sheetOf, a.sheetRun = n, r
	}
	return a.sheet
}

func (a *App) drawReveal(dst *ebiten.Image, k float64) {
	f := a.f
	r := f.run
	t := float64(f.ticks)
	// The sheet dries where it lies, then is lifted into its frame.
	mv := smooth01((t - revealDry) / revealMove)
	if t < revealDry {
		return
	}
	fr := f.revealFrame()
	full := rect{a.r.OffX, a.r.OffY, a.r.Scale * ink.W, a.r.Scale * ink.H}
	cur := rect{lerp(full.x, fr.x, mv), lerp(full.y, fr.y, mv), lerp(full.w, fr.w, mv), lerp(full.h, fr.h, mv)}
	dst.Fill(render.Desk)
	// The frame: dark wood, a mat, the painting.
	fw := 22 * k * mv
	mat := 26 * k * mv
	for i := 6; i >= 1; i-- {
		g := float64(i) * 4 * k * mv
		fill(dst, rect{cur.x - fw - mat - g*0.5, cur.y - fw - mat + g*0.6, cur.w + 2*(fw+mat) + g, cur.h + 2*(fw+mat) + g}, color.NRGBA{0, 0, 0, 20})
	}
	fill(dst, rect{cur.x - fw - mat, cur.y - fw - mat, cur.w + 2*(fw+mat), cur.h + 2*(fw+mat)}, color.NRGBA{58, 40, 28, 255})
	fill(dst, rect{cur.x - fw - mat + 3*k, cur.y - fw - mat + 3*k, cur.w + 2*(fw+mat) - 6*k, 3 * k * mv}, color.NRGBA{96, 70, 50, 255})
	fill(dst, rect{cur.x - mat, cur.y - mat, cur.w + 2*mat, cur.h + 2*mat}, matColour)
	a.r.DrawSheetAt(dst, a.revealSim(), cur.x, cur.y, cur.w, render.View{Reveal: 1})
	if mv < 1 {
		return
	}
	s := 34 * k
	seal(dst, cur.x+cur.w-s-22*k, cur.y+cur.h-s-22*k, s, "I")
	// The card beside it.
	x, by, w := f.revealButtons()
	y := fr.y + 10*k
	kick := "the koi was spent"
	if r.Phase == game.Won {
		kick = "all ten pages painted"
	}
	if f.place == 1 {
		kick += " · your best run"
	} else if f.place > 0 {
		kick += fmt.Sprintf(" · %s best", ordinal(f.place))
	}
	if f.dayBest {
		kick += " · today’s best"
	}
	drawCaps(dst, kick, x, y, 13*k, left, color.NRGBA{232, 128, 100, 255})
	ty := y + 54*k
	for _, l := range wrap("“"+f.title+"”", 42*k, serif, w) {
		drawText(dst, l, x, ty, 42*k, serif, left, paper)
		ty += 48 * k
	}
	ty += 8 * k
	stats := [][2]string{
		{"Score", fmt.Sprintf("%d", f.result.Score)},
		{"Pages", fmt.Sprintf("%d of %d", min(r.Page, game.Pages), game.Pages)},
		{"Painted out", fmt.Sprintf("%d", r.Kills)},
		{"Time", fmt.Sprintf("%d:%02d", int(r.Time)/60, int(r.Time)%60)},
		{"Seed", SeedCode(r.Seed)},
	}
	for _, s := range stats {
		if ty > by-60*k {
			break
		}
		drawText(dst, s[0], x, ty+20*k, 18*k, sans, left, alpha(paper, 0.6))
		drawText(dst, s[1], x+w, ty+20*k, 24*k, serif, right, paper)
		ty += 36 * k
	}
	note := "Saving the painting to your gallery…"
	if f.st.Paintings() == "" {
		note = "This painting can’t be saved: your runs aren’t being saved."
	} else if a.saved != "" && strings.HasSuffix(a.saved, f.result.File) {
		note = "Saved to your gallery."
	}
	drawText(dst, note, x, by-24*k, 15*k, sans, left, alpha(paper, 0.55))
	for i, it := range f.items() {
		label := map[int]string{idAgain: "Paint again", idGallery: "Gallery", idTitle: "Title"}[it.id]
		a.darkButton(dst, it, label, i == f.sel, it.id == idAgain, k)
	}
}

// darkButton is a button on the desk rather than on paper.
func (a *App) darkButton(dst *ebiten.Image, it item, label string, chosen, primary bool, k float64) {
	r := it.r
	col := paper
	if it.off {
		col = alpha(paper, 0.35)
	}
	if chosen && !it.off {
		c := color.NRGBA{214, 160, 60, 255}
		if primary {
			c = vermilion
		}
		fill(dst, r, c)
		col = white
	} else {
		vector.StrokeRect(dst, float32(r.x), float32(r.y), float32(r.w), float32(r.h), float32(1.2*k), alpha(col, 0.5), true)
	}
	drawText(dst, label, r.x+r.w/2, r.y+r.h*0.66, 20*k, sans, center, col)
}

func smooth01(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	return t * t * (3 - 2*t)
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func ordinal(n int) string {
	switch {
	case n%100 >= 11 && n%100 <= 13:
		return fmt.Sprintf("%dth", n)
	case n%10 == 1:
		return fmt.Sprintf("%dst", n)
	case n%10 == 2:
		return fmt.Sprintf("%dnd", n)
	case n%10 == 3:
		return fmt.Sprintf("%drd", n)
	}
	return fmt.Sprintf("%dth", n)
}

func (a *App) drawGallery(dst *ebiten.Image, k float64) {
	f := a.f
	p := f.galleryPanel()
	paperCard(dst, p, k)
	pages := max(1, (len(f.gallery)+galleryN-1)/galleryN)
	heading(dst, fmt.Sprintf("%d paintings · page %d of %d", len(f.gallery), f.galleryPage+1, pages), "Gallery", p.x+44*k, p.y+48*k, k, left)
	items := f.items()
	if len(f.gallery) == 0 {
		msg := "Every run leaves a painting of the sheet you fought on. Yours will hang here."
		if f.st.Paintings() == "" {
			msg = "Your runs aren’t being saved, so there is no gallery this time."
		}
		for i, l := range wrap(msg, 20*k, sans, p.w-120*k) {
			drawText(dst, l, p.x+p.w/2, p.y+p.h/2-20*k+float64(i)*28*k, 20*k, sans, center, muted)
		}
	}
	for i, it := range items {
		if it.id < idThumb || it.id >= idBind {
			label := map[int]string{idPrev: "‹ Newer", idNext: "Older ›", idOpen: "Open folder", idBack: "Back"}[it.id]
			a.button(dst, it, label, i == f.sel, false, k)
			continue
		}
		e := f.gallery[f.galleryPage*galleryN+it.id-idThumb]
		c := it.r
		ph := c.h - 40*k
		if i == f.sel {
			fill(dst, rect{c.x - 6*k, c.y - 6*k, c.w + 12*k, ph + 12*k}, vermilion)
		}
		fill(dst, rect{c.x, c.y, c.w, ph}, matColour)
		if img := a.thumb(e.file); img != nil {
			b := img.Bounds()
			s := math.Min(c.w/float64(b.Dx()), ph/float64(b.Dy()))
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(s, s)
			op.GeoM.Translate(c.x+(c.w-float64(b.Dx())*s)/2, c.y+(ph-float64(b.Dy())*s)/2)
			dst.DrawImage(img, op)
		} else {
			drawText(dst, "…", c.x+c.w/2, c.y+ph/2, 24*k, serif, center, faint)
		}
		t := e.title
		for textWidth(t, 17*k, serif) > c.w && len(t) > 4 {
			t = strings.TrimRight(t[:len(t)-4], " ") + "…"
		}
		drawText(dst, t, c.x, c.y+ph+22*k, 17*k, serif, left, sumi)
		drawCaps(dst, e.date, c.x, c.y+ph+38*k, 10*k, left, muted)
	}
}

func (a *App) drawView(dst *ebiten.Image, k float64) {
	f := a.f
	if len(f.gallery) == 0 {
		return
	}
	e := f.gallery[f.viewing%len(f.gallery)]
	if img := a.thumb(e.file); img != nil {
		b := img.Bounds()
		// The painting fills the paper above the hint and the button.
		sh := f.sheet()
		top, bottom := sh.y+28*k, sh.y+sh.h-136*k
		s := math.Min((sh.w-80*k)/float64(b.Dx()), (bottom-top)/float64(b.Dy()))
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(s, s)
		op.GeoM.Translate((f.w-float64(b.Dx())*s)/2, top+(bottom-top-float64(b.Dy())*s)/2)
		dst.DrawImage(img, op)
	}
	sh := f.sheet()
	drawText(dst, fmt.Sprintf("%d of %d  ·  ‹ › to look through  ·  Esc to go back", f.viewing%len(f.gallery)+1, len(f.gallery)), f.w/2, sh.y+sh.h-104*k, 15*k, sans, center, alpha(paper, 0.7))
	for i, it := range f.items() {
		a.darkButton(dst, it, "Back", i == f.sel, false, k)
	}
}

func (a *App) drawBest(dst *ebiten.Image, k float64) {
	f := a.f
	p := f.bestPanel()
	paperCard(dst, p, k)
	heading(dst, fmt.Sprintf("%d runs painted", f.st.Runs), "Best runs", p.x+48*k, p.y+50*k, k, left)
	y := p.y + 140*k
	if len(f.st.Best) == 0 {
		drawText(dst, "No runs yet. Your best ten will be listed here.", p.x+p.w/2, p.y+p.h/2, 20*k, sans, center, muted)
	}
	for i, b := range f.st.Best {
		col := sumi
		if i == 0 {
			col = vermilion
		}
		drawText(dst, fmt.Sprintf("%d", i+1), p.x+64*k, y, 22*k, serif, right, col)
		t := b.Title
		if t == "" {
			t = "Untitled"
		}
		for textWidth(t, 22*k, serif) > p.w*0.5 && len(t) > 4 {
			t = strings.TrimRight(t[:len(t)-4], " ") + "…"
		}
		drawText(dst, t, p.x+84*k, y, 22*k, serif, left, sumi)
		how := fmt.Sprintf("page %d", b.Page)
		if b.Won {
			how = "won"
		}
		if b.Daily {
			how += " · daily"
		}
		drawText(dst, fmt.Sprintf("%s · %s", how, b.Date), p.x+84*k, y+20*k, 14*k, sans, left, muted)
		drawText(dst, fmt.Sprintf("%d", b.Score), p.x+p.w-56*k, y+4*k, 26*k, serif, right, col)
		y += 50 * k
	}
	for i, it := range f.items() {
		a.button(dst, it, "Back", i == f.sel, false, k)
	}
}

func (a *App) drawSeed(dst *ebiten.Image, k float64) {
	f := a.f
	p := f.seedPanel()
	paperCard(dst, p, k)
	heading(dst, "the same seed paints the same run", "Paint a seed", p.x+48*k, p.y+50*k, k, left)
	box := rect{p.x + 48*k, p.y + 128*k, p.w - 96*k, 60 * k}
	vector.StrokeRect(dst, float32(box.x), float32(box.y), float32(box.w), float32(box.h), float32(1.5*k), sumi, true)
	s := f.seedIn
	if s == "" {
		drawText(dst, "type a code, like K3X9Q", box.x+16*k, box.y+40*k, 22*k, sans, left, faint)
	}
	drawText(dst, s, box.x+16*k, box.y+42*k, 30*k, serif, left, sumi)
	if f.tick/30%2 == 0 {
		cx := box.x + 16*k + textWidth(s, 30*k, serif) + 3*k
		line(dst, cx, box.y+14*k, cx, box.y+box.h-14*k, 2*k, vermilion)
	}
	for i, it := range f.items() {
		label := map[int]string{idStart: "Paint", idBack: "Back"}[it.id]
		a.button(dst, it, label, i == f.sel, it.id == idStart, k)
	}
}

func (a *App) drawControls(dst *ebiten.Image, k float64) {
	f := a.f
	p := f.controlsPanel()
	paperCard(dst, p, k)
	heading(dst, "click a key to change it · Delete clears", "Controls", p.x+48*k, p.y+50*k, k, left)
	items := f.items()
	for a2 := range numActions {
		y := p.y + 140*k + float64(a2)*48*k
		drawText(dst, actionLabels[a2], p.x+48*k, y+27*k, 20*k, sans, left, sumi)
	}
	for i, it := range items {
		if it.id >= idBind {
			b := it.id - idBind
			name := f.binds[b/2][b%2]
			label := bindLabel(name)
			if f.capture == b {
				label = "press a key…"
				if f.refused != "" {
					label = bindLabel(f.refused) + " is taken"
				}
			}
			a.button(dst, it, label, i == f.sel || f.capture == b, false, k)
			continue
		}
		label := map[int]string{idReset: "Reset to defaults", idBack: "Back"}[it.id]
		a.button(dst, it, label, i == f.sel, false, k)
	}
	drawText(dst, "Esc, P, M, F11 and Enter always do the same thing and can’t be given to an action.", p.x+p.w/2, p.y+p.h-110*k, 14*k, sans, center, muted)
}

func (a *App) drawHelp(dst *ebiten.Image, k float64) {
	f := a.f
	p := f.helpPanel()
	paperCard(dst, p, k)
	b := f.binds
	heading(dst, "how to play", "Paint them out", p.x+52*k, p.y+50*k, k, left)
	// The koi and the keys.
	a.r.Icon(dst, -1, p.x+110*k, p.y+180*k, 13*k, -0.4)
	rows := [][2]string{
		{b.short(actUp) + " " + b.short(actLeft) + " " + b.short(actDown) + " " + b.short(actRight), "swim"},
		{"Mouse", "aim the brush"},
		{b.label(actFire), "paint: hold to fire gold ink"},
		{b.label(actSwirl), "swirl: throw darts and creatures back"},
		{b.label(actDash), "dash: quick, and nothing can touch you"},
		{"Esc or P · M · F11", "pause · sound · full screen"},
	}
	y := p.y + 128*k
	for _, r := range rows {
		drawText(dst, r[0], p.x+200*k, y, 17*k, bold, left, sumi)
		drawText(dst, r[1], p.x+460*k, y, 17*k, sans, left, muted)
		y += 30 * k
	}
	// The rules.
	rules := []string{
		"Wet creature ink burns you. Dry ink is only paint.",
		"Your gold ink washes creature ink away where they meet.",
		"Everything rides the water's currents, darts included.",
		"After each page, choose one of three pigments. Pages 5 and 10 bring the Kraken.",
		"When the run ends, the sheet you fought on becomes a painting for your gallery.",
	}
	y = p.y + 330*k
	for _, l := range rules {
		dot(dst, p.x+60*k, y-6*k, 3*k, vermilion)
		drawText(dst, l, p.x+76*k, y, 17*k, sans, left, sumi)
		y += 28 * k
	}
	// The creatures.
	type who struct {
		k    game.Kind
		name string
		does string
	}
	ws := []who{
		{game.Blot, "Blot", "chases in flocks"},
		{game.Quill, "Quill", "keeps away, throws darts"},
		{game.Spinner, "Spinner", "circles, sprays rings"},
		{game.Splitter, "Splitter", "bursts into three"},
		{game.Well, "Well", "leaks ink, sends blots"},
	}
	cw := (p.w - 104*k) / float64(len(ws))
	for i, w := range ws {
		cx := p.x + 52*k + cw*(float64(i)+0.5)
		cy := p.y + p.h - 150*k
		a.r.Icon(dst, w.k, cx, cy, 9*k, 0)
		drawText(dst, w.name, cx, cy+62*k, 20*k, serif, center, sumi)
		drawText(dst, w.does, cx, cy+84*k, 14*k, sans, center, muted)
	}
	drawText(dst, "Press any key to go on", p.x+p.w-52*k, p.y+58*k, 15*k, sans, right, muted)
}
