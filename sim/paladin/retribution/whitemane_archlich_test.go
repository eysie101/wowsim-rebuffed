package retribution

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

func whitemaneArchlichRet(t *testing.T, ranged int32) (*core.Simulation, *RetributionPaladin) {
	t.Helper()
	if _, ok := core.ItemsByID[ranged]; ranged != 0 && !ok {
		t.Fatalf("item %d is not in the database", ranged)
	}
	equipment := core.GetGearSet("../../../ui/retribution_paladin/gear_sets", "p1").GearSet
	equipment.Items[proto.ItemSlot_ItemSlotRanged].Id = ranged
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(
			&proto.Player{
				Name:          "Ret",
				Race:          proto.Race_RaceBloodElf,
				Class:         proto.Class_ClassPaladin,
				Equipment:     equipment,
				TalentsString: StandardTalents,
				Glyphs:        StandardGlyphs,
				Consumes:      FullConsumes,
				Spec:          DefaultOptions,
				Buffs:         core.FullIndividualBuffs,
				Rotation:      core.GetAplRotation("../../../ui/retribution_paladin/apls", "default").Rotation,
			},
			core.FullPartyBuffs,
			core.FullRaidBuffs,
			core.FullDebuffs),
		Encounter:  &proto.Encounter{Duration: 300, Targets: []*proto.Target{core.NewDefaultTarget()}},
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1, IsTest: true},
	})
	sim.Reset()
	ret := sim.Raid.Parties[0].Players[0].(*RetributionPaladin)
	ret.AddStatsDynamic(sim, stats.Stats{
		stats.MeleeHit:  20 * core.MeleeHitRatingPerHitChance,
		stats.Expertise: 30 * 4 * core.ExpertisePerQuarterPercentReduction,
	})
	return sim, ret
}

// Archlich Seal (Whitemane 2026-12-03): Libram of Radiance adds 105 points to Crusader Strike's base damage before its
// 75% (78.75, the tooltip's number), its upgrade stages 111, 118, 126, 133 and 142 (client Spell.dbc 2026-12-03). The
// strike's damage over a strike without a libram, same seed; 100 points of bonus weapon damage, which enter the same
// base damage once, are the scale.
func TestWhitemaneArchlichSealLibramOfRadiance(t *testing.T) {
	strike := func(ranged int32, bonusDamage float64) float64 {
		sim, ret := whitemaneArchlichRet(t, ranged)
		ret.PseudoStats.BonusDamage += bonusDamage
		target := sim.Encounter.TargetUnits[0]
		ret.CrusaderStrike.SkipCastAndApplyEffects(sim, target)
		return ret.CrusaderStrike.SpellMetrics[target.UnitIndex].TotalDamage
	}
	none := strike(0, 0)
	perPoint := (strike(0, 100) - none) / 100
	if perPoint <= 0 {
		t.Fatalf("100 points of bonus weapon damage add %.4f per point, want more than 0", perPoint)
	}
	for s, amount := range []float64{105, 111, 118, 126, 133, 142} {
		id := int32(40191)
		if s > 0 {
			id = int32(1400300 + s - 1)
		}
		got, want := strike(id, 0)-none, perPoint*amount
		if math.Abs(got-want) > 1e-6 {
			t.Errorf("stage %d (%d): +%.4f Crusader Strike damage, want +%.4f (%v points)", s, id, got, want, amount)
		} else {
			t.Logf("stage %d (%d): +%.4f Crusader Strike damage (%v points)", s, id, got, amount)
		}
	}
}

// Libram of Resurgence adds 141 spell power to Consecration, its upgrade stages 149, 158, 169, 179 and 191: the tick's
// base damage rises by 0.04 per spell power.
func TestWhitemaneArchlichSealLibramOfResurgence(t *testing.T) {
	tick := func(ranged int32) float64 {
		sim, ret := whitemaneArchlichRet(t, ranged)
		ret.Consecration.SkipCastAndApplyEffects(sim, sim.Encounter.TargetUnits[0])
		return ret.Consecration.AOEDot().SnapshotBaseDamage
	}
	none := tick(0)
	for s, amount := range []float64{141, 149, 158, 169, 179, 191} {
		id := int32(40337)
		if s > 0 {
			id = int32(1400825 + s - 1)
		}
		got, want := tick(id)-none, 0.04*amount
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("stage %d (%d): +%.4f per Consecration tick, want +%.4f (%v spell power)", s, id, got, want, amount)
		} else {
			t.Logf("stage %d (%d): +%.4f per Consecration tick", s, id, got)
		}
	}
}
