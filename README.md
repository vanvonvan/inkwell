<p align="center">
  <img src="assets/banner.png" alt="Inkwell" width="100%">
</p>

<p align="center">
  <b>A gold koi fights ink creatures across a sheet of wet watercolour paper.</b><br>
  Everything you paint and everything they spill runs, bleeds and dries in a real fluid simulation.
  Their ink burns, your gold heals, and every run ends as a framed painting with its own title.
</p>

<p align="center">
  <img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-e8b04a">
  <img alt="Ebitengine 2.10" src="https://img.shields.io/badge/Ebitengine-2.10-3d5aa8">
  <img alt="macOS and Linux" src="https://img.shields.io/badge/macOS%20%7C%20Linux-ready%20to%20run-3f8f5a">
  <img alt="No art or audio files" src="https://img.shields.io/badge/Art%20%26%20audio%20files-none-f3ead6">
  <img alt="License GPL-2.0-or-later" src="https://img.shields.io/badge/License-GPL--2.0--or--later-blue">
</p>

---

## The sheet

<p align="center">
  <img src="assets/boss.png" alt="Page five: the koi circles the Kraken, an indigo octopus whose arms sweep through spreading blooms of ink, while blots, spinners and sepia wells crowd the sheet" width="100%">
</p>

<p align="center">
  <img src="assets/play.png" alt="A page in the middle of a fight: gold shots streak across the paper, crimson and indigo blooms run into each other where creatures were painted out" width="49%">
  <img src="assets/reveal.png" alt="The end of a run: the pages layered into one abstract painting, framed, with its title and the run's numbers beside it" width="49%">
  <img src="assets/choose.png" alt="Between pages: three pigment cards to choose an upgrade from" width="49%">
  <img src="assets/title.png" alt="The title over a fight that goes on by itself" width="49%">
</p>

<p align="center">
  <sub>Taken by <code>tools/shot</code>, which runs the real game without a window.</sub>
</p>

## Features

- 💧 **The water is real.** The sheet is a 192 × 120 fluid simulation running sixty times a second.
  Your shots push the water, so their gold streaks curve with the current. A creature painted out
  bursts into a bloom that runs across the paper. Ink drifts, mixes and slowly dries in place.
- 🔥 **Ink is the danger.** Wet creature ink burns the koi while it swims through it. Your own gold
  ink washes theirs away. Where to swim matters as much as where to aim, and the safe water changes
  every second.
- 🌀 **Swirl the water.** Right-click to spin a whirlpool that drags creatures and their ink around
  and flings their darts back. Dash through a crowd and leave a trail of gold.
- 🐙 **Six creatures and a boss.** Blots that chase, quills that throw darts, spinners that spray
  rings, splitters that break in two, mites that swarm, sepia wells that keep breeding, and on pages
  five and ten the Kraken: eight arms that slam, reach and grab, each one cut off separately, and on
  the last page a whirlpool that pulls you in.
- 🎨 **Fifteen pigments.** After each page choose one of three upgrades, from Split brush and Heavy
  ink to Undertow, which turns returned darts to gold. Ten pages make a run, a few minutes each.
- 🖼️ **Every run leaves a painting.** When it ends the sheet dries, your pages are layered into one
  picture, and it is framed and named from its colours and how the run went, like *Beneath the
  Kraken in Indigo and Sepia*. It is saved as a PNG in your gallery, with its caption.
- 📅 **Today's page** is the same for everyone each day. Seed codes to share a run, and your best runs kept.
- 🔊 **Music played by the fight.** A plucked-string band plays under every page, faster as it gets
  harder. Every creature painted out plays a note in the current chord, so a good fight sounds like music.
- 🖥️ **Sharp at any size**, from a small window to full screen on a Retina display.

## Download

Get the file for your computer from the [latest release](https://github.com/vanvonvan/inkwell/releases/latest).
There is nothing else to install.

| Computer | File |
|---|---|
| Mac, Apple Silicon or Intel, macOS 13 or newer | `Inkwell-…-macos.zip` |
| Linux, most PCs | `Inkwell-…-linux-x86_64.tar.gz` |
| Linux on ARM | `Inkwell-…-linux-arm64.tar.gz` |

**On a Mac**

1. Double-click the zip, and drag **Inkwell** to your Applications folder.
2. Open it. The first time, macOS says it can't check the app, because it isn't registered with Apple.
   Click **Done**.
3. Open **System Settings → Privacy & Security**, scroll down, and click **Open Anyway** next to Inkwell.
   You only do this once.

**On Linux**

```sh
tar xzf Inkwell-*-linux-*.tar.gz
cd Inkwell-*-linux-*/
./inkwell
```

Inkwell needs a desktop with OpenGL, which nearly all have. Without working sound it plays silently.

<sub>Tested on an Apple Silicon Mac, with the Intel version run through Rosetta, and on Debian 13 in a virtual machine: the ARM version natively and the x86-64 version under emulation, each played, paused and closed with its settings and painting saved.</sub>

## Build it yourself

You need [Go](https://go.dev/dl) 1.27 or newer and `make`. On a Mac, `brew install go` and
`xcode-select --install` provide them.

```sh
git clone https://github.com/vanvonvan/inkwell.git
cd inkwell

make run                              # play without installing
make install                          # put Inkwell.app in /Applications (macOS)
make install APPDIR=~/Applications    # or somewhere else
```

To update, run `git pull` and `make install` again. Your settings, best runs and paintings are kept.

## How to play

Swim with the keys and aim with the mouse. Hold the left button to paint. Each page sends creatures
in waves; paint out every one to clear the page. Their ink burns while it is wet, so keep to clean
paper or your own gold. A dimmed blot in the corner means the swirl or the dash is still recovering.

| Key or mouse | |
|---|---|
| W A S D or the arrows | Swim |
| Mouse | Aim |
| Left button or J (hold) | Paint |
| Right button or Shift | Swirl the water |
| Space or K | Dash |
| Esc or P | Pause, with sound, music and full screen settings |
| M | Mute |
| F11, or Ctrl ⌘ F | Full screen |
| 1, 2, 3 | Choose a pigment between pages |

Every action can be given other keys or mouse buttons, two each, under **Controls** on the title or in
the pause menu. Your choices are saved, and the help and the screen show your keys.

Each creature painted out scores points, the Kraken's arms 150 each and the Kraken 2000. A cleared
page adds 500 for each page number, and 300 more for each page number if you weren't hurt. Finishing
all ten adds 20 for each point of health left.

## Uninstall

On a Mac, drag Inkwell from Applications to the Trash, or run `make uninstall`. On Linux, delete the folder.

Your settings, best runs and paintings stay in `~/Library/Application Support/Inkwell` on a Mac and
`~/.config/Inkwell` on Linux. **Gallery → Open folder** shows the paintings. Delete that folder to
forget them all.

## How it works

**The ink** (`internal/ink`) is a stable-fluids solver on the sheet: velocity is advected, diffused
and made divergence-free each step, and six pigments ride on it. Wet ink spreads toward dry paper
and leaves darker edges, the way watercolour does, and slowly dries into a separate layer that no
longer moves. A step takes about 1.3 ms.

**The game** (`internal/game`) runs at sixty steps a second without a window. Creatures, darts,
shots and the koi read and write the same fluid: shots push it, deaths burst it, the koi is burned
by what it swims in. The Kraken's arms are verlet chains. Waves come from a budget that grows with
each page. The tests play whole runs with two bots, one perfect and one that reacts like a person,
and the difficulty is tuned so the human one wins about half its runs.

**The picture** (`internal/render`) is made in Kage shaders. The paper shader turns the pigment
fields into colour by absorbance, the way paint mixes, with granulation, paper grain, wet sheen and
dark drying edges. Creatures and the koi are painted by a brush shader in one batch, blended with a
min-glaze so overlapping strokes read as one wash. A frame on a Retina screen takes about 7 ms.

**The sound** (`internal/sound`) is a small synthesiser: Karplus-Strong plucked strings play a
four-chord sequence, and splashes, swirls and blooms are voices made from noise, filters and
resonators, panned to where they happen.

Inkwell doesn't use the network. Its settings and best runs are one JSON file, and a damaged one is
set aside, not deleted.

## Development

```sh
make test         # ink, rules, creatures, the Kraken, balance, sound, saving and every screen
make e2e          # start the finished game, play it with real input, look at it and listen to it
make check        # formatting, vet, and the tests with the race detector
make dist         # make the downloads for a release (on macOS)
make screenshot   # take the README's pictures again
make art          # paint the icon, banner and social preview
```

`go run ./tools/shot -perf kraken` times a frame. `go run ./tools/listen` records a bot's fight as a
WAV. `INKWELL_BALANCE=human go test -run Balance -v ./internal/game` plays twenty runs to check the
difficulty. The tests use temporary folders and never touch your runs. Set `INKWELL_DATA` to a folder
to make the game keep its files there.

## Project layout

```
main.go              starts the game
internal/ink         the fluid simulation and the pigments
internal/game        the koi, creatures, the Kraken, waves, upgrades, the run and the bots
internal/render      the shaders, the brush and the painter
internal/sound       the synthesiser
internal/speaker     sends the sound to the speakers, and stays quiet without them
internal/store       settings, best runs and the paintings folder
internal/ui          the screens, menus, input, paintings, and the icon and banner
tools/               screenshots and art, sound recording, end-to-end test
packaging/           scripts that make the Mac app and the downloads
assets/              README art and the app icon
```

## License

GPL-2.0-or-later. See [LICENSE](LICENSE). The fonts, Instrument Serif and Instrument Sans, are under the
SIL Open Font License, included in `internal/ui/fonts`.
