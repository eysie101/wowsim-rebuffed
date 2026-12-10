package balance

import (
	"math"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Archlich Seal (Whitemane 2026-12-03): Idol of the Shooting Star's upgrade stages add 174, 185, 198, 209 and 223 spell
// power to Starfire instead of 165 (client Spell.dbc 2026-12-03). Starfire's damage over a Starfire without an idol,
// same seed. Without Wrath of Cenarius a point of the idol's spell power is worth a point of plain spell power, the
// scale for every stage and the base idol.
func TestWhitemaneArchlichSealIdolOfTheShootingStar(t *testing.T) {
	trees := strings.Split(StandardTalents, "-")
	trees[0] = trees[0][:21] + "0" + trees[0][22:] // Wrath of Cenarius
	starfire := func(ranged int32, spellPower float64) float64 {
		if _, ok := core.ItemsByID[ranged]; ranged != 0 && !ok {
			t.Fatalf("item %d is not in the database", ranged)
		}
		equipment := core.GetGearSet("../../../ui/balance_druid/gear_sets", "p1").GearSet
		equipment.Items[proto.ItemSlot_ItemSlotRanged].Id = ranged
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid: core.SinglePlayerRaidProto(
				&proto.Player{
					Name:          "Moonkin",
					Race:          proto.Race_RaceTauren,
					Class:         proto.Class_ClassDruid,
					Equipment:     equipment,
					Consumes:      FullConsumes,
					Spec:          PlayerOptionsAdaptive,
					Buffs:         core.FullIndividualBuffs,
					Glyphs:        StandardGlyphs,
					TalentsString: strings.Join(trees, "-"),
					Rotation:      core.GetAplRotation("../../../ui/balance_druid/apls", "basic_p3").Rotation,
				},
				core.FullPartyBuffs,
				core.FullRaidBuffs,
				core.FullDebuffs),
			Encounter:  &proto.Encounter{Duration: 180, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1, IsTest: true},
		})
		sim.Reset()
		moonkin := sim.Raid.Parties[0].Players[0].(*BalanceDruid)
		if moonkin.Talents.WrathOfCenarius != 0 {
			t.Fatalf("setup: Wrath of Cenarius %d, want 0", moonkin.Talents.WrathOfCenarius)
		}
		moonkin.AddStatsDynamic(sim, stats.Stats{stats.SpellPower: spellPower})
		target := sim.Encounter.TargetUnits[0]
		moonkin.Starfire.SkipCastAndApplyEffects(sim, target)
		return moonkin.Starfire.SpellMetrics[target.UnitIndex].TotalDamage
	}
	none := starfire(0, 0)
	perPoint := (starfire(0, 100) - none) / 100
	if perPoint <= 0 {
		t.Fatalf("100 spell power add %.4f Starfire damage per point, want more than 0", perPoint)
	}
	for s, amount := range []float64{165, 174, 185, 198, 209, 223} {
		id := int32(40321)
		if s > 0 {
			id = int32(1400745 + s - 1)
		}
		got, want := starfire(id, 0)-none, perPoint*amount
		if math.Abs(got-want) > 1e-6 {
			t.Errorf("stage %d (%d): +%.4f Starfire damage, want +%.4f (%v spell power)", s, id, got, want, amount)
		} else {
			t.Logf("stage %d (%d): +%.4f Starfire damage (%v spell power)", s, id, got, amount)
		}
	}
}
