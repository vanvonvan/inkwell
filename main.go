// Inkwell is a fast twin-stick roguelite painted in living watercolour.
package main

import (
	"fmt"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/inkwell/internal/sound"
	"github.com/vanvonvan/inkwell/internal/speaker"
	"github.com/vanvonvan/inkwell/internal/store"
	"github.com/vanvonvan/inkwell/internal/ui"
)

// Version is set by the build.
var Version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("Inkwell", Version)
		return
	}
	var st *store.Store
	var startErr error
	if path, err := store.Path(); err != nil {
		st = store.Fresh("")
		startErr = fmt.Errorf("Inkwell can't find a place to save your runs, so nothing will be saved this time.")
	} else {
		st, startErr = store.Open(path)
	}
	eng := sound.New(1)
	var p ui.Player = eng
	if err := speaker.Start(eng, sound.Rate, "Inkwell"); err != nil {
		p = nil // no sound device: play silently
	}
	app := ui.NewApp(st, p, startErr)
	op := &ebiten.RunGameOptions{}
	if err := ebiten.RunGameWithOptions(app, op); err != nil {
		fmt.Fprintln(os.Stderr, "Inkwell stopped:", err)
		os.Exit(1)
	}
}
