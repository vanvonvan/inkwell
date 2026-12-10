package render

import (
	"math"
	"testing"

	"github.com/vanvonvan/inkwell/internal/ink"
)

// The mouse must land exactly where it points, at every window size.
func TestScreenAndSheetRoundTrip(t *testing.T) {
	r := &Renderer{}
	for _, sz := range [][2]int{{900, 560}, {1440, 900}, {2880, 1800}, {3440, 1440}, {1000, 1400}} {
		r.Layout(sz[0], sz[1])
		if r.OffX < 0 || r.OffY < 0 || r.OffX+r.Scale*ink.W > float64(sz[0])+0.01 || r.OffY+r.Scale*ink.H > float64(sz[1])+0.01 {
			t.Fatalf("%v: the sheet doesn't fit (%+v)", sz, r)
		}
		for _, p := range [][2]float64{{0, 0}, {96, 60}, {191.5, 119.5}, {13.25, 101.75}} {
			sx, sy := r.ToScreen(p[0], p[1])
			x, y := r.ToSheet(sx, sy)
			if math.Abs(x-p[0]) > 1e-9 || math.Abs(y-p[1]) > 1e-9 {
				t.Fatalf("%v: %v came back as %.4f, %.4f", sz, p, x, y)
			}
		}
		cx, cy := r.ToScreen(ink.W/2, ink.H/2)
		if math.Abs(cx-float64(sz[0])/2) > 0.5 || math.Abs(cy-float64(sz[1])/2) > 0.5 {
			t.Fatalf("%v: the sheet isn't centred", sz)
		}
	}
}

func TestEncodingKeepsSmallAmounts(t *testing.T) {
	if enc(0) != 0 || enc(-1) != 0 || enc(100) != 255 {
		t.Fatal("encoding ends are wrong")
	}
	if enc(0.03) == 0 {
		t.Fatal("a faint wash vanished in encoding")
	}
	if enc(1) <= enc(0.5) || enc(2) <= enc(1) {
		t.Fatal("encoding isn't increasing")
	}
}
