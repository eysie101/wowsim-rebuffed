package shaman

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

func (shaman *Shaman) registerLightningShieldSpell() {
	if shaman.SelfBuffs.Shield != proto.ShamanShield_LightningShield {
		return
	}

	actionID := core.ActionID{SpellID: 49281}
	procChance := 0.02*float64(shaman.Talents.StaticShock) + core.TernaryFloat64(shaman.HasSetBonus(ItemSetThrallsBattlegear, 2), 0.03, 0)
	if core.X37StaticShockChanceSet { // STATIC_SHOCK_CHANCE (station switch): chance per eligible event
		procChance = core.X37StaticShockChance
	}
	// WHITEMANE=1 (station switch): Static Shock also procs from spell damage and Flametongue Attack (x37_switches.go)
	staticShockMask := core.ProcMaskMelee
	if WhitemaneStaticShock {
		staticShockMask |= core.ProcMaskSpellDamage | core.ProcMaskWeaponProc
	}
	switch core.X45StaticShockMode { // STATIC_SHOCK_MODE (station switch): server changelog 2026-10-29
	case "melee":
		staticShockMask = core.ProcMaskMelee
	case "melee+ft":
		staticShockMask = core.ProcMaskMelee | core.ProcMaskWeaponProc
	}

	procSpell := shaman.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 49279},
		SpellSchool: core.SpellSchoolNature,
		ProcMask:    core.ProcMaskEmpty,

		// LS_DMG_MULT (station switch) on top, 1 by default
		DamageMultiplier: core.X43LSDmgMult * (1 +
			0.05*float64(shaman.Talents.ImprovedShields) +
			core.TernaryFloat64(shaman.HasSetBonus(ItemSetEarthshatterBattlegear, 2), 0.1, 0) +
			core.TernaryFloat64(shaman.HasMajorGlyph(proto.ShamanMajorGlyph_GlyphOfLightningShield), 0.2, 0)),
		ThreatMultiplier: 1, //fix when spirit weapons is fixed

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			baseDamage := 380 + 0.267*spell.SpellPower()
			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMagicHit)
		},
	})

	icd := core.Cooldown{
		Timer:    shaman.NewTimer(),
		Duration: time.Millisecond * 3500,
	}

	shaman.LightningShieldAura = shaman.RegisterAura(core.Aura{
		Label:     "Lightning Shield",
		ActionID:  actionID,
		Duration:  time.Minute * 10,
		MaxStacks: 9,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			aura.SetStacks(sim, 3+(2*shaman.Talents.StaticShock))
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// FLAMECAP_SS (station switch): the Flame Cap proc (item 22788, no proc mask) counts as a trigger too
			flameCap := core.X44FlameCapSS && spell.ActionID.ItemID == 22788
			if (!spell.ProcMask.Matches(staticShockMask) && !flameCap) || !result.Landed() {
				return
			}
			if sim.RandomFloat("Static Shock") > procChance {
				return
			}
			aura.RemoveStack(sim)
			procSpell.Cast(sim, result.Target)
		},
		OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !spell.ProcMask.Matches(core.ProcMaskMelee) || !result.Landed() {
				return
			}
			if !icd.IsReady(sim) {
				return
			}
			icd.Use(sim)

			aura.RemoveStack(sim)
			procSpell.Cast(sim, spell.Unit)
		},
	})

	shaman.LightningShield = shaman.RegisterSpell(core.SpellConfig{
		ActionID: actionID,
		Flags:    core.SpellFlagAPL,
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
		},
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			shaman.LightningShieldAura.Activate(sim)
			// a recast while the shield is still up refills it to 3 + 2 x Static Shock charges, as in game (Activate
			// alone does not run OnGain again, so an early refresh would keep the old charge count)
			shaman.LightningShieldAura.SetStacks(sim, 3+(2*shaman.Talents.StaticShock))
		},
	})
}
