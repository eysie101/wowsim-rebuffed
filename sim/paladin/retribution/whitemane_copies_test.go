package retribution

import (
	"math"
	"testing"
)

// Whitemane's Libram of the Holy Ascension (145510, item level 232, spell "Upgraded Item - Paladin T8 Retribution
// Relic") carries Libram of Discord's effect: Divine Storm +249 base damage instead of +235 (client Spell.dbc
// 2026-12-03). 100 points of bonus weapon damage, which enter the same base damage once, are the scale.
func TestWhitemaneCopyLibramOfTheHolyAscension(t *testing.T) {
	storm := func(ranged int32, bonusDamage float64) float64 {
		sim, ret := whitemaneArchlichRet(t, ranged)
		if ret.DivineStorm == nil {
			t.Fatalf("setup: no Divine Storm")
		}
		ret.PseudoStats.BonusDamage += bonusDamage
		target := sim.Encounter.TargetUnits[0]
		ret.DivineStorm.SkipCastAndApplyEffects(sim, target)
		return ret.DivineStorm.SpellMetrics[target.UnitIndex].TotalDamage
	}
	none := storm(0, 0)
	perPoint := (storm(0, 100) - none) / 100
	if perPoint <= 0 {
		t.Fatalf("100 points of bonus weapon damage add %.4f per point, want more than 0", perPoint)
	}
	for id, amount := range map[int32]float64{45510: 235, 145510: 249} {
		got, want := storm(id, 0)-none, perPoint*amount
		if math.Abs(got-want) > 1e-6 {
			t.Errorf("%d: +%.4f Divine Storm damage, want +%.4f (%v points)", id, got, want, amount)
		} else {
			t.Logf("%d: +%.4f Divine Storm damage (%v points)", id, got, amount)
		}
	}
}
