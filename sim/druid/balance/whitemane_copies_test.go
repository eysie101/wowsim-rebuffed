package balance

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Whitemane's Idol of the Dark Swarm (145270, item level 232, spell "Upgraded Item - Druid T8 Balance Relic") carries
// Idol of the Crying Wind's effect: Insect Swarm +396 spell power instead of +374 (client Spell.dbc 2026-12-03). The
// tick's base damage rises by its spell power coefficient per point; 100 plain spell power are the scale.
func TestWhitemaneCopyIdolOfTheDarkSwarm(t *testing.T) {
	tick := func(ranged int32, spellPower float64) float64 {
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
					TalentsString: StandardTalents,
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
		if moonkin.InsectSwarm == nil {
			t.Fatalf("setup: no Insect Swarm")
		}
		moonkin.AddStatsDynamic(sim, stats.Stats{stats.SpellPower: spellPower})
		target := sim.Encounter.TargetUnits[0]
		moonkin.InsectSwarm.SkipCastAndApplyEffects(sim, target)
		return moonkin.InsectSwarm.Dot(target).SnapshotBaseDamage
	}
	none := tick(0, 0)
	perPoint := (tick(0, 100) - none) / 100
	if perPoint <= 0 {
		t.Fatalf("100 spell power add %.4f per point, want more than 0", perPoint)
	}
	for id, amount := range map[int32]float64{45270: 374, 145270: 396} {
		got, want := tick(id, 0)-none, perPoint*amount
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: +%.4f per Insect Swarm tick, want +%.4f (%v spell power)", id, got, want, amount)
		} else {
			t.Logf("%d: +%.4f per Insect Swarm tick (%v spell power)", id, got, amount)
		}
	}
}
