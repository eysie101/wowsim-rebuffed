package wotlk

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// RegisterStationItemEffects registers two item effects that only the command-line drivers use (the site and the
// tests never call it): Memento of Tyrande and Darkmoon Card: Illusion, values from the client data. An id that
// already has an effect keeps it. Returns the ids registered.
func RegisterStationItemEffects() []int32 {
	var done []int32
	addToTest := core.AddEffectsToTest
	core.AddEffectsToTest = false
	defer func() { core.AddEffectsToTest = addToTest }()

	// Memento of Tyrande 32496: equip spell 37655 "Bonus Mana Regen", proc chance 10 % per spell cast, buff 37656
	// "Wisdom" 95 mana per 5 s for 15 s. No internal cooldown in the client data.
	if _, ok := core.ItemsByID[32496]; ok && !core.HasItemEffect(32496) {
		newProcStatBonusEffect(ProcStatBonusEffect{
			Name: "Memento of Tyrande", ID: 32496, AuraID: 37656, Bonus: stats.Stats{stats.MP5: 95},
			Duration: time.Second * 15, Callback: core.CallbackOnCastComplete, ProcMask: core.ProcMaskSpellDamage, ProcChance: 0.10,
		})
		done = append(done, 32496)
	}
	// Darkmoon Card: Illusion 42988: on use 57350 (absorb 1500 for 6 s; item cooldown 300 s); when the shield is removed
	// the wearer regains 60242 = 1500 mana. Nothing hits the shaman in the sim, so the shield expires after its 6 s and
	// the mana comes then.
	if _, ok := core.ItemsByID[42988]; ok && !core.HasItemEffect(42988) {
		core.NewItemEffect(42988, func(agent core.Agent) {
			character := agent.GetCharacter()
			actionID := core.ActionID{ItemID: 42988}
			manaMetrics := character.NewManaMetrics(core.ActionID{SpellID: 60242})
			spell := character.RegisterSpell(core.SpellConfig{
				ActionID: actionID,
				Flags:    core.SpellFlagNoOnCastComplete,
				Cast: core.CastConfig{
					CD: core.Cooldown{Timer: character.NewTimer(), Duration: time.Minute * 5},
				},
				ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
					core.StartPeriodicAction(sim, core.PeriodicActionOptions{
						NumTicks: 1,
						Period:   time.Second * 6,
						OnAction: func(sim *core.Simulation) {
							character.AddMana(sim, 1500, manaMetrics)
						},
					})
				},
			})
			character.AddMajorCooldown(core.MajorCooldown{Type: core.CooldownTypeMana, Spell: spell})
		})
		done = append(done, 42988)
	}
	return done
}
