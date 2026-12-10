package dps

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
	"github.com/wowsims/wotlk/sim/deathknight"
)

// Whitemane's Sigil of the Dark Tower (145254, item level 232, spell "Upgraded Item - Death Knight T8 DPS Relic")
// carries Sigil of the Vengeful Heart's effect: Death Coil +403 instead of +380, Frost Strike's modifier unchanged at
// 205 points before its 55% (client Spell.dbc 2026-12-03: spell 64962 205 / 380, spell 9250010 205 / 403).
func whitemaneCopyDk(t *testing.T, ranged int32) (*core.Simulation, *deathknight.Deathknight) {
	t.Helper()
	if _, ok := core.ItemsByID[ranged]; ranged != 0 && !ok {
		t.Fatalf("item %d is not in the database", ranged)
	}
	items := core.GetGearSet("../../../ui/deathknight/gear_sets", "p1_frost").GearSet.Items
	items[proto.ItemSlot_ItemSlotRanged].Id = ranged
	sim := whitemaneSim(&proto.Debuffs{}, whitemaneDk(FrostTalents, items...))
	dk := whitemaneDkOf(sim, 0)
	dk.AddStatsDynamic(sim, stats.Stats{
		stats.SpellHit:  20 * core.SpellHitRatingPerHitChance,
		stats.MeleeHit:  20 * core.MeleeHitRatingPerHitChance,
		stats.Expertise: 30 * 4 * core.ExpertisePerQuarterPercentReduction,
	})
	return sim, dk
}

func whitemaneCopyDkCheck(t *testing.T, amounts map[int32]float64, perPoint float64, what string, gain func(id int32) float64) {
	t.Helper()
	if perPoint <= 0 {
		t.Fatalf("the scale is %.6f per point, want more than 0", perPoint)
	}
	for _, id := range []int32{45254, 145254} {
		got, want := gain(id), perPoint*amounts[id]
		if math.Abs(got-want) > 1e-6*math.Max(1, want) {
			t.Errorf("%d: +%.4f %s, want +%.4f (%v x %.6f)", id, got, what, want, amounts[id], perPoint)
		} else {
			t.Logf("%d: +%.4f %s (%v x %.6f)", id, got, what, amounts[id], perPoint)
		}
	}
}

// Death Coil: Sigil of the Wild Buck (80, the same base damage) is the scale.
func TestWhitemaneCopySigilOfTheDarkTowerDeathCoil(t *testing.T) {
	coil := func(ranged int32) float64 {
		sim, dk := whitemaneCopyDk(t, ranged)
		target := sim.Encounter.TargetUnits[0]
		dk.DeathCoil.SkipCastAndApplyEffects(sim, target)
		return dk.DeathCoil.SpellMetrics[target.UnitIndex].TotalDamage
	}
	none := coil(0)
	perPoint := (coil(40867) - none) / 80
	whitemaneCopyDkCheck(t, map[int32]float64{45254: 380, 145254: 403}, perPoint, "Death Coil damage",
		func(id int32) float64 { return coil(id) - none })
}

// Frost Strike: 100 points of bonus weapon damage, which enter the main-hand hit's base damage once, are the scale.
// The copy's spell keeps the 205-point modifier (only its tooltip number changes, 113 -> 120; which the server applies
// is not measured yet); the sim follows the modifier, so the effect scale must not touch it. This test passes on the
// code before the copies were scaled too; a mutant that scales the 205 makes it fail.
func TestWhitemaneCopySigilOfTheDarkTowerFrostStrike(t *testing.T) {
	strike := func(ranged int32, bonusDamage float64) float64 {
		sim, dk := whitemaneCopyDk(t, ranged)
		dk.PseudoStats.BonusDamage += bonusDamage
		target := sim.Encounter.TargetUnits[0]
		dk.FrostStrikeMhHit.SkipCastAndApplyEffects(sim, target)
		return dk.FrostStrikeMhHit.SpellMetrics[target.UnitIndex].TotalDamage
	}
	none := strike(0, 0)
	perPoint := (strike(0, 100) - none) / 100
	whitemaneCopyDkCheck(t, map[int32]float64{45254: 205, 145254: 205}, perPoint, "Frost Strike damage",
		func(id int32) float64 { return strike(id, 0) - none })
}
