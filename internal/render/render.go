// Package render paints the sheet: the ink simulation as watercolour on
// paper, on a desk, at the screen's own resolution.
package render

import (
	_ "embed"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/vanvonvan/inkwell/internal/ink"
)

//go:embed paint.kage
var paintSrc []byte

// Renderer holds the textures the sheet is painted from.
type Renderer struct {
	paint *ebiten.Shader
	src   [4]*ebiten.Image
	buf   [4][]byte
	rim   []float32

	// Where the sheet is on the screen.
	Scale      float64 // pixels per cell
	OffX, OffY float64
	screenW    int
	screenH    int
	Time       float64
	white      *ebiten.Image
	brush      *ebiten.Shader
	glaze      *ebiten.Image
	vbuf       []ebiten.Vertex
	ibuf       []uint16
	lvbuf      []ebiten.Vertex
	libuf      []uint16
}

// New makes a renderer.
func New() *Renderer {
	sh, err := ebiten.NewShader(paintSrc)
	if err != nil {
		panic(err)
	}
	r := &Renderer{paint: sh, rim: make([]float32, ink.N)}
	for i := range r.src {
		r.src[i] = ebiten.NewImage(ink.W, ink.H)
		r.buf[i] = make([]byte, ink.N*4)
	}
	r.white = ebiten.NewImage(3, 3)
	r.white.Fill(color.White)
	return r
}

// Layout places the sheet on a screen of w × h pixels: as large as fits,
// with a margin of desk round it.
func (r *Renderer) Layout(w, h int) {
	r.screenW, r.screenH = w, h
	r.OffX, r.OffY, r.Scale = Fit(float64(w), float64(h))
}

// Fit places the sheet on a screen of w × h pixels: its top left corner and
// how many pixels one cell of the sheet takes.
func Fit(w, h float64) (x, y, scale float64) {
	m := math.Min(w, h) * 0.035
	scale = math.Min((w-2*m)/ink.W, (h-2*m)/ink.H)
	return (w - scale*ink.W) / 2, (h - scale*ink.H) / 2, scale
}

// ToScreen turns a sheet position into screen pixels.
func (r *Renderer) ToScreen(x, y float64) (float64, float64) {
	return r.OffX + x*r.Scale, r.OffY + y*r.Scale
}

// ToSheet turns screen pixels into a sheet position.
func (r *Renderer) ToSheet(sx, sy float64) (float64, float64) {
	return (sx - r.OffX) / r.Scale, (sy - r.OffY) / r.Scale
}

func enc(a float32) byte {
	if a <= 0 {
		return 0
	}
	return byte(255*(1-math.Exp(-float64(a))) + 0.5)
}

// upload copies the simulation into the textures.
func (r *Renderer) upload(s *ink.Sim) {
	// The rim: pigment denser than its neighbourhood, where it pools at the
	// edge of a wash.
	tot := func(i int) float32 {
		var t float32
		for p := range s.Dry {
			t += s.Dry[p][i] + s.Wet[p][i]
		}
		return t
	}
	for y := 1; y < ink.H-1; y++ {
		for x := 1; x < ink.W-1; x++ {
			i := y*ink.W + x
			c := tot(i)
			if c < 0.02 {
				r.rim[i] = 0
				continue
			}
			avg := (tot(i-1) + tot(i+1) + tot(i-ink.W) + tot(i+ink.W) +
				tot(i-1-ink.W) + tot(i+1-ink.W) + tot(i-1+ink.W) + tot(i+1+ink.W)) / 8
			r.rim[i] = min(1, max(0, (c-avg)/(c+0.25))*3.0)
		}
	}
	b0, b1, b2, b3 := r.buf[0], r.buf[1], r.buf[2], r.buf[3]
	for i := range ink.N {
		j := i * 4
		b0[j], b0[j+1], b0[j+2], b0[j+3] = enc(s.Wet[0][i]), enc(s.Wet[1][i]), enc(s.Wet[2][i]), enc(s.Wet[3][i])
		b1[j], b1[j+1], b1[j+2], b1[j+3] = enc(s.Wet[4][i]), enc(s.Wet[5][i]), byte(255*min(1, s.Water[i])), 255
		b2[j], b2[j+1], b2[j+2], b2[j+3] = enc(s.Dry[0][i]), enc(s.Dry[1][i]), enc(s.Dry[2][i]), enc(s.Dry[3][i])
		b3[j], b3[j+1], b3[j+2], b3[j+3] = enc(s.Dry[4][i]), enc(s.Dry[5][i]), byte(255*r.rim[i]), 255
	}
	for i := range r.src {
		r.src[i].WritePixels(r.buf[i])
	}
}

// Desk is the colour round the sheet.
var Desk = color.NRGBA{38, 34, 31, 255}

// View is how the sheet should be shown.
type View struct {
	Reveal         float64 // 0 while playing, 1 for the finished painting
	ShakeX, ShakeY float64 // pixels
}

// DrawSheet paints the desk and the sheet.
func (r *Renderer) DrawSheet(dst *ebiten.Image, s *ink.Sim, v View) {
	b := dst.Bounds()
	if b.Dx() != r.screenW || b.Dy() != r.screenH {
		r.Layout(b.Dx(), b.Dy())
	}
	r.upload(s)
	dst.Fill(Desk)
	// A soft shadow under the sheet.
	for i := 6; i >= 1; i-- {
		g := float32(i) * float32(r.Scale) * 0.35
		vector.FillRect(dst, float32(r.OffX)-g*0.6, float32(r.OffY)-g*0.2, float32(r.Scale*ink.W)+g*1.2, float32(r.Scale*ink.H)+g*1.4,
			color.NRGBA{0, 0, 0, 16}, false)
	}
	r.sheetQuad(dst, v)
}

// DrawSheetAt paints a sheet w pixels wide with its corner at x, y, over
// whatever is beneath: a finished painting in its frame.
func (r *Renderer) DrawSheetAt(dst *ebiten.Image, s *ink.Sim, x, y, w float64, v View) {
	r.upload(s)
	sc, ox, oy := r.Scale, r.OffX, r.OffY
	r.Scale, r.OffX, r.OffY = w/ink.W, x, y
	r.sheetQuad(dst, v)
	r.Scale, r.OffX, r.OffY = sc, ox, oy
}

// sheetQuad runs the paint shader over the sheet's place.
func (r *Renderer) sheetQuad(dst *ebiten.Image, v View) {
	x0, y0 := float32(r.OffX+v.ShakeX), float32(r.OffY+v.ShakeY)
	x1, y1 := x0+float32(r.Scale*ink.W), y0+float32(r.Scale*ink.H)
	vs := []ebiten.Vertex{
		{DstX: x0, DstY: y0, SrcX: 0, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x1, DstY: y0, SrcX: ink.W, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x0, DstY: y1, SrcX: 0, SrcY: ink.H, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x1, DstY: y1, SrcX: ink.W, SrcY: ink.H, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
	}
	op := &ebiten.DrawTrianglesShaderOptions{}
	op.Images = r.src
	op.Uniforms = map[string]any{
		"Time":   float32(r.Time),
		"Scale":  float32(r.Scale),
		"Offset": []float32{float32(r.OffX + v.ShakeX), float32(r.OffY + v.ShakeY)},
		"Sheet":  []float32{ink.W, ink.H},
		"Reveal": float32(v.Reveal),
	}
	dst.DrawTrianglesShader(vs, []uint16{0, 1, 2, 1, 3, 2}, r.paint, op)
}
