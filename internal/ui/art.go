package ui

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/vanvonvan/inkwell/internal/game"
	"github.com/vanvonvan/inkwell/internal/ink"
	"github.com/vanvonvan/inkwell/internal/render"
)

// Arts are the pictures PaintArt can make.
var Arts = []string{"icon", "banner", "social-preview"}

// artSheet paints a sheet with real ink: a bloom of indigo and crimson
// thrown out by a burst, and a gold koi's swirl through it.
func artSheet(cx, cy float64, seconds float64) *ink.Sim {
	s := ink.New()
	s.Soak(cx, cy, 90, 0.9)
	s.Splat(cx+14, cy-6, 7, ink.Indigo, 2.4, 1)
	s.Splat(cx-18, cy+10, 5, ink.Crimson, 2.0, 1)
	s.Splat(cx+30, cy+16, 4, ink.Violet, 1.6, 1)
	s.Splat(cx-34, cy-14, 4, ink.Viridian, 1.4, 1)
	s.Burst(cx+14, cy-6, 20, 90, 60)
	s.Burst(cx-18, cy+10, 14, 70, -50)
	for i := range int(seconds * 60) {
		t := float64(i) / 60
		a := t * 2.4
		rr := 10 + t*9
		x, y := cx+math.Cos(a)*rr, cy+math.Sin(a)*rr*0.8
		vx, vy := -math.Sin(a)*40, math.Cos(a)*32
		s.Push(x, y, 3, vx*0.5, vy*0.5)
		if i%2 == 0 {
			s.Splat(x, y, 1.8, ink.Gold, 0.4, 0.5)
		}
		s.Step(game.Dt)
	}
	return s
}

// PaintArt paints the icon, the banner or the social preview with the
// real renderer.
func PaintArt(name string, dst *ebiten.Image) {
	b := dst.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	r := render.New()
	r.Time = 2.1
	if name == "icon" {
		paintIcon(dst, r, w)
		return
	}
	s := artSheet(132, 62, 2.6)
	r.Layout(b.Dx(), b.Dy())
	// Fill the picture with the sheet, cropped to its shape.
	sw := math.Max(w, h*float64(ink.W)/float64(ink.H))
	dst.Fill(render.Desk)
	r.DrawSheetAt(dst, s, w-sw, (h-sw*float64(ink.H)/float64(ink.W))/2, sw, render.View{})
	k := h / 520
	r.Icon(dst, -1, w*0.74, h*0.52, 26*k, -0.5)
	r.Icon(dst, game.Blot, w*0.9, h*0.24, 17*k, math.Pi)
	r.Icon(dst, game.Spinner, w*0.56, h*0.8, 15*k, 0)
	r.Icon(dst, game.Quill, w*0.93, h*0.8, 17*k, 2.6)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(w*0.6/256, h/4)
	dst.DrawImage(liftRamp(), op)
	x := w * 0.06
	y := h * 0.3
	drawCaps(dst, "a watercolour roguelite", x+4*k, y, 15*k, left, vermilion)
	drawText(dst, "Inkwell", x-6*k, y+138*k, 150*k, serif, left, sumi)
	seal(dst, x+textWidth("Inkwell", 150*k, serif)+10*k, y+48*k, 48*k, "I")
	drawText(dst, "Paint the creatures out before their ink burns you.", x, y+186*k, 21*k, sans, left, muted)
	if name == "social-preview" {
		drawText(dst, "Every run leaves a painting.", x, y+218*k, 21*k, sans, left, muted)
	}
}

// paintIcon draws the app icon: the gold koi over a bloom of ink on a
// rounded tile of paper. s is the icon's size in pixels.
func paintIcon(dst *ebiten.Image, r *render.Renderer, s float64) {
	u := s / 100
	in, rad := 9.8*u, 18*u
	tile := func(x0, y0, x1, y1 float64) *vector.Path {
		var p vector.Path
		p.MoveTo(float32(x0+rad), float32(y0))
		p.LineTo(float32(x1-rad), float32(y0))
		p.ArcTo(float32(x1), float32(y0), float32(x1), float32(y0+rad), float32(rad))
		p.LineTo(float32(x1), float32(y1-rad))
		p.ArcTo(float32(x1), float32(y1), float32(x1-rad), float32(y1), float32(rad))
		p.LineTo(float32(x0+rad), float32(y1))
		p.ArcTo(float32(x0), float32(y1), float32(x0), float32(y1-rad), float32(rad))
		p.LineTo(float32(x0), float32(y0+rad))
		p.ArcTo(float32(x0), float32(y0), float32(x0+rad), float32(y0), float32(rad))
		p.Close()
		return &p
	}
	fillPath := func(img *ebiten.Image, p *vector.Path, c color.NRGBA, blend ebiten.Blend) {
		op := &vector.DrawPathOptions{AntiAlias: true, Blend: blend}
		op.ColorScale.ScaleWithColor(c)
		vector.FillPath(img, p, &vector.FillOptions{}, op)
	}
	// A soft shadow under the tile.
	for i := 6; i >= 1; i-- {
		g := float64(i) * 0.5 * u
		fillPath(dst, tile(in-g*0.4, in+g*0.8, s-in+g*0.4, s-in+g*1.2), color.NRGBA{0, 0, 0, 14}, ebiten.BlendSourceOver)
	}
	// The painted face, cut to the tile.
	face := ebiten.NewImage(int(s), int(s))
	defer face.Deallocate()
	sh := artSheet(96, 60, 2.2)
	fw := (s - 2*in) * float64(ink.W) / float64(ink.H)
	face.Fill(paper)
	r.DrawSheetAt(face, sh, s/2-fw/2, in, fw, render.View{Reveal: 0.3})
	r.Icon(face, -1, s*0.52, s*0.54, 2.7*u, -0.75)
	mask := ebiten.NewImage(int(s), int(s))
	defer mask.Deallocate()
	fillPath(mask, tile(in, in, s-in, s-in), color.NRGBA{255, 255, 255, 255}, ebiten.BlendSourceOver)
	face.DrawImage(mask, &ebiten.DrawImageOptions{Blend: ebiten.BlendDestinationIn})
	dst.DrawImage(face, nil)
	// A fine inked edge.
	so := &vector.StrokeOptions{Width: float32(0.5 * u)}
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(alpha(sumi, 0.35))
	vector.StrokePath(dst, tile(in, in, s-in, s-in), so, op)
}
