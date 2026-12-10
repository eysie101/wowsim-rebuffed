package restoration

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Whitemane's Totem of the Clashing Waves (145114, item level 232, spell "Upgraded Item - Shaman T8 Restoration
// Relic") carries Steamcaller's Totem's effect: Chain Heal +257 base heal instead of +243 (client Spell.dbc
// 2026-12-03). Totem of the Bay (102, the same code line) is the scale.
func TestWhitemaneCopyTotemOfTheClashingWaves(t *testing.T) {
	heal := func(ranged int32) float64 {
		if _, ok := core.ItemsByID[ranged]; ranged != 0 && !ok {
			t.Fatalf("item %d is not in the database", ranged)
		}
		equipment := core.GetGearSet("../../../ui/restoration_shaman/gear_sets", "p1").GearSet
		equipment.Items[proto.ItemSlot_ItemSlotRanged].Id = ranged
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid: core.SinglePlayerRaidProto(
				&proto.Player{
					Name:          "Resto",
					Race:          proto.Race_RaceTroll,
					Class:         proto.Class_ClassShaman,
					Equipment:     equipment,
					Consumes:      FullConsumes,
					Spec:          PlayerOptionsStandard,
					Buffs:         core.FullIndividualBuffs,
					TalentsString: StandardTalents,
					Glyphs:        StandardGlyphs,
					Rotation:      DefaultRotation,
				},
				core.FullPartyBuffs,
				core.FullRaidBuffs,
				core.FullDebuffs),
			Encounter:  &proto.Encounter{Duration: 180, Targets: []*proto.Target{core.NewDefaultTarget()}},
			SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1, IsTest: true},
		})
		sim.Reset()
		resto := sim.Raid.Parties[0].Players[0].(*RestorationShaman)
		if resto.ChainHeal == nil {
			t.Fatalf("setup: no Chain Heal")
		}
		resto.ChainHeal.SkipCastAndApplyEffects(sim, &resto.Unit)
		total := 0.0
		for _, m := range resto.ChainHeal.SpellMetrics {
			total += m.TotalHealing
		}
		return total
	}
	none := heal(0)
	perPoint := (heal(38368) - none) / 102
	if perPoint <= 0 {
		t.Fatalf("Totem of the Bay adds %.4f per point, want more than 0", perPoint)
	}
	for id, amount := range map[int32]float64{45114: 243, 145114: 257} {
		got, want := heal(id)-none, perPoint*amount
		if math.Abs(got-want) > 1e-6*math.Max(1, want) {
			t.Errorf("%d: +%.4f Chain Heal, want +%.4f (%v points)", id, got, want, amount)
		} else {
			t.Logf("%d: +%.4f Chain Heal (%v points)", id, got, amount)
		}
	}
}
