package shaman

import (
	"strconv"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Shaman switches of station mode (core/station.go). All of them stay off until a driver enables station mode; the
// loader below reads them then.
func init() {
	core.RegisterStationLoader(loadStationSwitches)
}

// WhitemaneStaticShock (WHITEMANE=1): Static Shock procs on landed spell damage and weapon procs (Flametongue) as
// well as melee. Combat log of 18 boss kills (1013 Lightning Shield orb hits): orbs right after Lightning Bolt 5.9 %,
// Flame Shock 6.4 %, Chain Lightning 6.5 %, Earth Shock 8.3 %; the client's Static Shock rank 3 carries proc flags
// for magic-class spells too (0xc11154).
var WhitemaneStaticShock bool

// FireElementalLogCadence (FE_LOG_CADENCE=1) and FireElementalTimingFix (FE_TIMING_FIX=1): the Greater Fire
// Elemental of the command-line sim (fire_elemental_station.go).
var FireElementalLogCadence, FireElementalTimingFix bool

// WhitemaneWolfSnapshot (WOLF_SNAPSHOT=1): the Spirit Wolves keep the stats of the summon instead of following them.
var WhitemaneWolfSnapshot bool

// ftICDPerHand (FT_ICD_PER_HAND=1): Flametongue's 1 ms cooldown per hand instead of shared (weapon_imbues.go).
var ftICDPerHand bool

func loadStationSwitches() {
	WhitemaneStaticShock = core.StationEnv("WHITEMANE") == "1"
	FireElementalLogCadence = core.StationEnv("FE_LOG_CADENCE") == "1"
	FireElementalTimingFix = core.StationEnv("FE_TIMING_FIX") == "1"
	WhitemaneWolfSnapshot = core.StationEnv("WOLF_SNAPSHOT") == "1"
	ftICDPerHand = core.StationEnv("FT_ICD_PER_HAND") == "1"
}

// envSeconds: a station switch in seconds.
func envSeconds(key string) (time.Duration, bool) {
	v, err := strconv.ParseFloat(core.StationEnv(key), 64)
	if err != nil {
		return 0, false
	}
	return time.Duration(v * float64(time.Second)), true
}

// registerX37: the shaman parts of the station switches UR_PROC and CAST_SWING_RESET. Nothing is registered while
// they are off.
func (shaman *Shaman) registerX37() {
	// UR_PROC=1: a 10 s +10 % attack power aura on the shaman, (re)started by its own melee crits. Modelled on the
	// shaman only (pets keep their raid-buff view).
	if shaman.x37URProcOn {
		dep := shaman.NewDynamicMultiplyStat(stats.AttackPower, 1.1)
		urAura := shaman.RegisterAura(core.Aura{
			Label:    "Unleashed Rage Proc (x37)",
			Duration: time.Second * 10,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				shaman.EnableDynamicStatDep(sim, dep)
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				shaman.DisableDynamicStatDep(sim, dep)
			},
		})
		shaman.RegisterAura(core.Aura{
			Label:    "Unleashed Rage Trigger (x37)",
			Duration: core.NeverExpires,
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				aura.Activate(sim)
			},
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if spell.ProcMask.Matches(core.ProcMaskMelee) && result.Outcome.Matches(core.OutcomeCrit) {
					urAura.Activate(sim)
				}
			},
		})
	}
	// CAST_SWING_RESET=nostack: a hardcast that starts without a Maelstrom Weapon stack restarts both swing timers at
	// its end (53817's 'ignore melee reset' exists only while a stack is up). Checked at the cast start: during the
	// cast no melee lands, so the stack state cannot change before the end.
	if core.X37CastSwingReset {
		shaman.X37HardcastStart = func(sim *core.Simulation, spell *core.Spell) {
			if shaman.MaelstromWeaponAura != nil && shaman.MaelstromWeaponAura.IsActive() {
				return
			}
			shaman.AutoAttacks.StopMeleeUntil(sim, shaman.Hardcast.Expires, false)
		}
	}
}
