package ui

import (
	"bytes"
	_ "embed"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

//go:embed fonts/InstrumentSerif-Regular.ttf
var serifTTF []byte

//go:embed fonts/InstrumentSans-Regular.ttf
var sansTTF []byte

//go:embed fonts/InstrumentSans-Bold.ttf
var boldTTF []byte

type font int

const (
	serif font = iota // the title, headings and big numbers
	sans              // everything else
	bold
)

var fontSources = func() (out [3]*text.GoTextFaceSource) {
	for i, raw := range [][]byte{serifTTF, sansTTF, boldTTF} {
		var err error
		if out[i], err = text.NewGoTextFaceSource(bytes.NewReader(raw)); err != nil {
			panic(err) // the fonts are part of the program
		}
	}
	return
}()

type align int

const (
	left align = iota
	center
	right
)

// curly sets apostrophes the way a printer would.
func curly(s string) string { return strings.ReplaceAll(s, "'", "’") }

func face(size float64, f font) *text.GoTextFace {
	return &text.GoTextFace{Source: fontSources[f], Size: size}
}

// drawText draws one line with its baseline at y. Sizes are in pixels.
func drawText(dst *ebiten.Image, s string, x, y, size float64, f font, a align, col color.NRGBA) {
	if col.A == 0 || s == "" {
		return
	}
	fc := face(size, f)
	o := &text.DrawOptions{}
	o.PrimaryAlign = text.Align(a)
	o.GeoM.Translate(math.Round(x), math.Round(y-fc.Metrics().HAscent))
	o.ColorScale.ScaleWithColor(col)
	text.Draw(dst, curly(s), fc, o)
}

// textWidth is the width of s in pixels.
func textWidth(s string, size float64, f font) float64 {
	return text.Advance(curly(s), face(size, f))
}

// tracking is the letter spacing of small capitals, as a share of the size.
const tracking = 0.16

// capsWidth is the width of s set by drawCaps.
func capsWidth(s string, size float64) float64 {
	w := 0.0
	for _, r := range strings.ToUpper(s) {
		w += textWidth(string(r), size, bold) + size*tracking
	}
	return w - size*tracking
}

// drawCaps sets a small, widely spaced label in capitals.
func drawCaps(dst *ebiten.Image, s string, x, y, size float64, a align, col color.NRGBA) {
	switch a {
	case center:
		x -= capsWidth(s, size) / 2
	case right:
		x -= capsWidth(s, size)
	}
	for _, r := range strings.ToUpper(s) {
		drawText(dst, string(r), x, y, size, bold, left, col)
		x += textWidth(string(r), size, bold) + size*tracking
	}
}

// wrap breaks s into lines no wider than width.
func wrap(s string, size float64, f font, width float64) []string {
	var lines []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, w := range strings.Fields(para) {
			try := w
			if line != "" {
				try = line + " " + w
			}
			if line != "" && textWidth(try, size, f) > width {
				lines = append(lines, line)
				line = w
			} else {
				line = try
			}
		}
		lines = append(lines, line)
	}
	return lines
}
