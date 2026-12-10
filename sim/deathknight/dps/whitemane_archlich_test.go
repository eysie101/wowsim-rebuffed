package dps

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Archlich Seal (Whitemane 2026-12-03): Sigil of Awareness adds 420 points to the base damage of Scourge Strike,
// Obliterate and Death Strike, its upgrade stages 444, 470, 503, 532 and 568 (client Spell.dbc 2026-12-03). Obliterate's
// main-hand damage over one without a sigil, same seed; 100 points of bonus weapon damage, which enter the same base
// damage once, are the scale.
func TestWhitemaneArchlichSealSigilOfAwareness(t *testing.T) {
	obliterate := func(ranged int32, bonusDamage float64) float64 {
		if _, ok := core.ItemsByID[ranged]; ranged != 0 && !ok {
			t.Fatalf("item %d is not in the database", ranged)
		}
		items := core.GetGearSet("../../../ui/deathknight/gear_sets", "p1_frost").GearSet.Items
		items[proto.ItemSlot_ItemSlotRanged].Id = ranged
		sim := whitemaneSim(&proto.Debuffs{}, whitemaneDk(FrostTalents, items...))
		dk := whitemaneDkOf(sim, 0)
		dk.AddStatsDynamic(sim, stats.Stats{
			stats.MeleeHit:  20 * core.MeleeHitRatingPerHitChance,
			stats.Expertise: 30 * 4 * core.ExpertisePerQuarterPercentReduction,
		})
		dk.PseudoStats.BonusDamage += bonusDamage
		target := sim.Encounter.TargetUnits[0]
		dk.ObliterateMhHit.SkipCastAndApplyEffects(sim, target)
		return dk.ObliterateMhHit.SpellMetrics[target.UnitIndex].TotalDamage
	}
	none := obliterate(0, 0)
	perPoint := (obliterate(0, 100) - none) / 100
	if perPoint <= 0 {
		t.Fatalf("100 points of bonus weapon damage add %.4f per point, want more than 0", perPoint)
	}
	for s, amount := range []float64{420, 444, 470, 503, 532, 568} {
		id := int32(40207)
		if s > 0 {
			id = int32(1400360 + s - 1)
		}
		got, want := obliterate(id, 0)-none, perPoint*amount
		if math.Abs(got-want) > 1e-6 {
			t.Errorf("stage %d (%d): +%.4f Obliterate damage, want +%.4f (%v points)", s, id, got, want, amount)
		} else {
			t.Logf("stage %d (%d): +%.4f Obliterate damage (%v points)", s, id, got, amount)
		}
	}
}
