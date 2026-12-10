package game

import "github.com/vanvonvan/inkwell/internal/ink"

// Kit is everything upgrades change about the koi.
type Kit struct {
	Speed       float64 // cells per second
	MaxHP       float64
	FireRate    float64 // volleys per second
	Shots       int     // shots in a volley
	Spread      float64 // the fan's half-width, radians
	ShotSpeed   float64
	ShotDamage  float64
	Splash      float64 // radius of a shot's splash, cells
	Pierce      int     // creatures a shot passes through
	SwirlWait   float64 // seconds between swirls
	SwirlRadius float64
	SwirlHurt   float64 // damage to creatures caught in a swirl
	DashWait    float64
	DashGold    bool    // the dash leaves a wash of gold
	InkHurt     float64 // multiplies the harm of creature ink
	Drying      float64 // multiplies how fast the sheet dries
	GoldHeal    float64 // health a second while in your own wet gold
	KillHeal    float64 // health for each creature painted out
	GoldTrail   bool    // shots wash creature ink along their path
	Undertow    bool    // darts thrown back by a swirl turn to gold
}

// BaseKit is the koi before any upgrade.
func BaseKit() Kit {
	return Kit{
		Speed: 34, MaxHP: 100, FireRate: 6.5, Shots: 1, Spread: 0.16,
		ShotSpeed: 78, ShotDamage: 10, Splash: 2.4,
		SwirlWait: 3.2, SwirlRadius: 16, DashWait: 1.3,
		InkHurt: 1, Drying: 1,
	}
}

// Upgrade is one choice between pages.
type Upgrade int

// The upgrades.
const (
	SplitBrush Upgrade = iota
	HeavyInk
	QuickHand
	LongStroke
	Whirlpool
	Riptide
	DashOfGold
	QuickDry
	Oilskin
	ThirstyPaper
	DeepWell
	SecondWind
	GoldLeaf
	Undertow
	FleetFin
	NumUpgrades
)

// UpgradeInfo describes an upgrade for the choice screen.
type UpgradeInfo struct {
	Name, What string
	Max        int         // how many times it can be taken
	Pigment    ink.Pigment // the colour of its card
	apply      func(k *Kit, p *Player)
}

// Upgrades lists every upgrade.
var Upgrades = [NumUpgrades]UpgradeInfo{
	SplitBrush: {"Split brush", "Two more shots in a fan", 3, ink.Gold, func(k *Kit, _ *Player) { k.Shots += 2; k.Spread += 0.05 }},
	HeavyInk:   {"Heavy ink", "Shots hit 40% harder and splash wider", 3, ink.Crimson, func(k *Kit, _ *Player) { k.ShotDamage *= 1.4; k.Splash *= 1.25 }},
	QuickHand:  {"Quick hand", "Paint 30% faster", 3, ink.Gold, func(k *Kit, _ *Player) { k.FireRate *= 1.3 }},
	LongStroke: {"Long stroke", "Faster shots that pass through a creature", 2, ink.Violet, func(k *Kit, _ *Player) { k.ShotSpeed *= 1.35; k.Pierce++ }},
	Whirlpool:  {"Whirlpool", "A wider swirl, ready sooner", 3, ink.Indigo, func(k *Kit, _ *Player) { k.SwirlRadius *= 1.3; k.SwirlWait *= 0.8 }},
	Riptide:    {"Riptide", "Your swirl tears at the creatures it catches", 2, ink.Violet, func(k *Kit, _ *Player) { k.SwirlHurt += 18 }},
	DashOfGold: {"Dash of gold", "Dashes leave gold that washes ink away, and come back sooner", 2, ink.Gold, func(k *Kit, _ *Player) { k.DashGold = true; k.DashWait *= 0.75 }},
	QuickDry:   {"Quick dry", "The paper dries 40% faster", 2, ink.Sepia, func(k *Kit, _ *Player) { k.Drying *= 1.4 }},
	Oilskin:    {"Oilskin", "Creature ink burns you a third less", 2, ink.Viridian, func(k *Kit, _ *Player) { k.InkHurt *= 0.65 }},
	ThirstyPaper: {"Thirsty paper", "Heal while you swim in your own wet gold", 2, ink.Gold, func(k *Kit, _ *Player) {
		k.GoldHeal += 5
	}},
	DeepWell: {"Deep well", "30 more health, and heal 30 now", 3, ink.Viridian, func(k *Kit, p *Player) {
		k.MaxHP += 30
		p.HP = min(k.MaxHP, p.HP+30)
	}},
	SecondWind: {"Second wind", "Each creature painted out heals you a little", 2, ink.Crimson, func(k *Kit, _ *Player) { k.KillHeal += 1.5 }},
	GoldLeaf:   {"Gold leaf", "Shots wash creature ink along their path", 1, ink.Gold, func(k *Kit, _ *Player) { k.GoldTrail = true }},
	Undertow:   {"Undertow", "Darts your swirl throws back turn to gold and hurt their makers", 1, ink.Indigo, func(k *Kit, _ *Player) { k.Undertow = true }},
	FleetFin:   {"Fleet fin", "Swim 15% faster", 2, ink.Viridian, func(k *Kit, _ *Player) { k.Speed *= 1.15 }},
}
