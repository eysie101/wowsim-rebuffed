package shaman

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Greater Fire Elemental of the command-line sim (station mode only): its spells, cooldowns, mana costs and
// rotation, so the drivers reproduce the command-line results. Outside station mode none of this runs.
//
// FE_LOG_CADENCE=1: the elemental as the combat log shows it (target dummy runs): Fire Nova cast start and Fire Blast
// each every ~7.0 s, no GCD between the elemental's spells, melee swing 2.1 s held only by the 2 s Fire Nova cast
// (client Spell.dbc: 2000 ms, no cooldowns in the client - the timing is the server's creature AI). Off: the random AI.
// FE_TIMING_FIX=1: an instant cast (Fire Blast) does not restart the swing timer, and the Nova cooldown counts from its
// cast start (7 s start to start). FE_LOG_SCALE=1: damage per hit scaled to the log (melee x0.929, Fire Blast x1.023,
// Fire Nova x1.034, Fire Shield x0.977).

const (
	// 7.5 CPM, the random AI's cast caps
	stationMaxFireBlastCasts = 15
	stationMaxFireNovaCasts  = 15
)

func feGCD() time.Duration {
	if FireElementalLogCadence {
		return 0
	}
	return core.GCDDefault
}

func feSpellCD() time.Duration {
	if FireElementalLogCadence {
		if core.X37FECycleSet { // FE_CYCLE_MS: start-to-start cycle, default 7000
			return core.X37FECycle
		}
		return time.Millisecond * 7000
	}
	return time.Second
}

// feNovaCD: core/cast.go sets a cooldown to cast start + cast time + duration, so with FE_TIMING_FIX the Nova cooldown
// is the cycle minus its 2 s cast.
func feNovaCD() time.Duration {
	if FireElementalLogCadence && FireElementalTimingFix {
		if core.X37FECycleSet {
			return core.X37FECycle - time.Millisecond*2000
		}
		return time.Millisecond * 5000
	}
	return feSpellCD()
}

// stationFireElementalSetup: the parts of NewFireElemental that differ in station mode.
func (fireElemental *FireElemental) stationFireElementalSetup(shaman *Shaman) {
	if shaman.Race == proto.Race_RaceDraenei {
		fireElemental.AddStats(stats.Stats{
			stats.MeleeHit:  -core.MeleeHitRatingPerHitChance,
			stats.SpellHit:  -core.SpellHitRatingPerHitChance,
			stats.Expertise: math.Floor(-core.SpellHitRatingPerHitChance * 0.79),
		})
	}
}

func (fireElemental *FireElemental) stationEnable(sim *core.Simulation) {
	fireElemental.summonedAt = sim.CurrentTime
	fireElemental.FireShieldAura.Activate(sim)
	if core.X45FENovaCycleSet { // FE_NOVA_CYCLE: the first Nova one drawn cycle after the summon
		fireElemental.FireNova.CD.Set(sim.CurrentTime + core.DurationFromSeconds(sim.RollWithLabel(core.X45FENovaMin, core.X45FENovaMax, "FE Nova cycle")))
	}
}

func (fireElemental *FireElemental) stationExecuteCustomRotation(sim *core.Simulation) {
	target := fireElemental.CurrentTarget
	if FireElementalLogCadence {
		// both spells on their own ~7 s timers, Fire Nova first when both are ready (its cast holds the swing), no random
		// idle, no cast caps
		if fireElemental.Hardcast.Expires > sim.CurrentTime {
			fireElemental.WaitUntil(sim, fireElemental.Hardcast.Expires)
			return
		}
		// FE_FIRST_NOVA_DELAY: no Fire Nova / Fire Blast before summon + delay; melee runs from the summon
		if first := fireElemental.summonedAt + core.X38FEFirstNovaDelay; core.X38FEFirstNovaDelaySet && sim.CurrentTime < first {
			fireElemental.WaitUntil(sim, first)
			return
		}
		if core.X45FENovaCycleSet && fireElemental.FireNova.CD.IsReady(sim) { // FE_NOVA_CYCLE: cast start + 2 s + this = one drawn cycle
			fireElemental.FireNova.CD.Duration = core.DurationFromSeconds(sim.RollWithLabel(core.X45FENovaMin, core.X45FENovaMax, "FE Nova cycle")) - time.Millisecond*2000
		}
		if !fireElemental.stationTryCast(sim, target, fireElemental.FireNova, -1) {
			fireElemental.stationTryCast(sim, target, fireElemental.FireBlast, -1)
		}
		next := min(fireElemental.FireNova.CD.ReadyAt(), fireElemental.FireBlast.CD.ReadyAt())
		if fireElemental.Hardcast.Expires > sim.CurrentTime {
			next = fireElemental.Hardcast.Expires
		}
		if next <= sim.CurrentTime {
			next = sim.CurrentTime + time.Millisecond*100
		}
		fireElemental.WaitUntil(sim, next)
		return
	}
	fireBlastCasts := fireElemental.FireBlast.SpellMetrics[0].Casts
	fireNovaCasts := fireElemental.FireNova.SpellMetrics[0].Casts

	if fireBlastCasts == stationMaxFireBlastCasts && fireNovaCasts == stationMaxFireNovaCasts {
		return
	}

	if fireElemental.FireNova.DefaultCast.Cost > fireElemental.CurrentMana() {
		return
	}

	random := sim.RandomFloat("Fire Elemental Pet Spell")

	//Melee the other 30%
	if random >= .65 {
		if !fireElemental.stationTryCast(sim, target, fireElemental.FireNova, stationMaxFireNovaCasts) {
			fireElemental.stationTryCast(sim, target, fireElemental.FireBlast, stationMaxFireBlastCasts)
		}
	} else if random >= .35 {
		if !fireElemental.stationTryCast(sim, target, fireElemental.FireBlast, stationMaxFireBlastCasts) {
			fireElemental.stationTryCast(sim, target, fireElemental.FireNova, stationMaxFireNovaCasts)
		}
	}

	if !fireElemental.GCD.IsReady(sim) {
		return
	}

	fireElemental.WaitUntil(sim, sim.CurrentTime+time.Second)
}

func (fireElemental *FireElemental) stationTryCast(sim *core.Simulation, target *core.Unit, spell *core.Spell, maxCastCount int32) bool {
	if maxCastCount == spell.SpellMetrics[0].Casts {
		return false
	}

	if !spell.Cast(sim, target) {
		return false
	}
	// all spell casts reset the elemental's swing timer; FE_TIMING_FIX=1: an instant cast (Fire Blast) does not
	// (combat log: swings 0.636 s and 1.491 s after a Fire Blast)
	if FireElementalTimingFix && spell.CurCast.CastTime == 0 {
		return true
	}
	fireElemental.AutoAttacks.StopMeleeUntil(sim, sim.CurrentTime+spell.CurCast.CastTime, false)
	return true
}

func (fireElemental *FireElemental) stationRegisterFireBlast() {
	fireElemental.FireBlast = fireElemental.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 13339},
		SpellSchool: core.SpellSchoolFire,
		ProcMask:    core.ProcMaskSpellDamage,

		ManaCost: core.ManaCostOptions{
			FlatCost: 276,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: feGCD(),
			},
			IgnoreHaste: true,
			CD: core.Cooldown{
				Timer:    fireElemental.NewTimer(),
				Duration: feSpellCD(),
			},
		},

		DamageMultiplier: 1,
		CritMultiplier:   fireElemental.DefaultSpellCritMultiplier(),
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			// TODO these are approximation, from base SP
			baseDamage := sim.Roll(714, 844) + 0.429*spell.SpellPower()
			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMagicHitAndCrit)
		},
	})
	if core.FireElementalLogScale {
		fireElemental.FireBlast.DamageMultiplier *= 1.023
	}
}

func (fireElemental *FireElemental) stationRegisterFireNova() {
	fireElemental.FireNova = fireElemental.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 12470},
		SpellSchool: core.SpellSchoolFire,
		ProcMask:    core.ProcMaskSpellDamage,

		ManaCost: core.ManaCostOptions{
			FlatCost: 207,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD:      feGCD(),
				CastTime: time.Second * 2,
			},
			IgnoreHaste: true,
			CD: core.Cooldown{
				Timer:    fireElemental.NewTimer(),
				Duration: feNovaCD(),
			},
		},

		DamageMultiplier: 1,
		CritMultiplier:   fireElemental.DefaultSpellCritMultiplier(),
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			for _, aoeTarget := range sim.Encounter.TargetUnits {
				baseDamage := sim.Roll(955, 1098) + spell.SpellPower()
				baseDamage *= sim.Encounter.AOECapMultiplier()
				spell.CalcAndDealDamage(sim, aoeTarget, baseDamage, spell.OutcomeMagicHitAndCrit)
			}
		},
	})
	if core.FireElementalLogScale {
		fireElemental.FireNova.DamageMultiplier *= 1.034
	}
}

func (fireElemental *FireElemental) stationRegisterFireShieldAura() {
	actionID := core.ActionID{SpellID: 11350}

	//dummy spell
	spell := fireElemental.RegisterSpell(core.SpellConfig{
		ActionID:    actionID,
		SpellSchool: core.SpellSchoolFire,
		ProcMask:    core.ProcMaskEmpty,

		DamageMultiplier: 1,
		CritMultiplier:   fireElemental.DefaultSpellCritMultiplier(),
		ThreatMultiplier: 1,

		Dot: core.DotConfig{
			IsAOE: true,
			Aura: core.Aura{
				Label: "FireShield",
			},
			NumberOfTicks: 40,
			TickLength:    time.Second * 3,

			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				dmgFromSP := 0.032 * dot.Spell.SpellPower()
				for _, aoeTarget := range sim.Encounter.TargetUnits {
					baseDamage := sim.Roll(95, 97) + dmgFromSP
					dot.Spell.CalcAndDealDamage(sim, aoeTarget, baseDamage, dot.Spell.OutcomeMagicCrit)
				}
			},
		},
	})
	if core.FireElementalLogScale {
		spell.DamageMultiplier *= 0.977
	}

	fireElemental.FireShieldAura = fireElemental.RegisterAura(core.Aura{
		Label:    "Fire Shield",
		ActionID: actionID,
		Duration: time.Minute * 2,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			spell.AOEDot().Apply(sim)
		},
	})
}
