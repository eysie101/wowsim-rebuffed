package shaman

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

var doomhammerIDs = map[int32]bool{131004: true, 315008: true}

const lavaSurgeChance = 0.20
const lavaSurgeDuration = 3 * time.Second

func (shaman *Shaman) registerLavaSurge() {
	duration := lavaSurgeDuration
	if core.StationMode {
		// LAVA_SURGE_DUR (station switch): seconds, for any main hand; unset: Doomhammer 131004 at 3 s (the command-line
		// sim knew only that copy)
		dur, on := envSeconds("LAVA_SURGE_DUR")
		if !on && shaman.MainHand().ID == 131004 {
			dur, on = lavaSurgeDuration, true
		}
		if !on || dur <= 0 || shaman.LavaBurst == nil {
			return
		}
		duration = dur
	} else if shaman.LavaBurst == nil || !doomhammerIDs[shaman.MainHand().ID] {
		return
	}
	lavaBurst := shaman.LavaBurst
	shaman.lavaSurgeAura = shaman.RegisterAura(core.Aura{
		Label:    "Lava Surge",
		ActionID: core.ActionID{SpellID: 8251314},
		Duration: duration,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			lavaBurst.CD.Reset()
			lavaBurst.CastTimeMultiplier -= 1
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			lavaBurst.CastTimeMultiplier += 1
		},
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if spell == lavaBurst {
				aura.Deactivate(sim)
			}
		},
	})
}

func (shaman *Shaman) lavaSurgeOnFlameShockTick(sim *core.Simulation) {
	if shaman.lavaSurgeAura != nil && sim.RandomFloat("Lava Surge") < lavaSurgeChance {
		shaman.lavaSurgeAura.Activate(sim)
	}
}
