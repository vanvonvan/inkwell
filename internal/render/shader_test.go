package render

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// The shaders must compile; this catches a Kage mistake without a window.
func TestShadersCompile(t *testing.T) {
	for name, src := range map[string][]byte{"paint": paintSrc, "brush": brushSrc} {
		if _, err := ebiten.NewShader(src); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
