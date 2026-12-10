package feral

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Archlich Seal (Whitemane 2026-12-03): Idol of Worship's upgrade stages add 22, 24, 25, 27 and 28 Rip damage per combo
// point and tick instead of 21 (client Spell.dbc 2026-12-03). A 5-point Rip's tick base over a Rip without an idol.
func TestWhitemaneArchlichSealIdolOfWorship(t *testing.T) {
	rip := func(ranged int32) float64 {
		if _, ok := core.ItemsByID[ranged]; ranged != 0 && !ok {
			t.Fatalf("item %d is not in the database", ranged)
		}
		rsr := whitemaneFeralRequest(1, false, false)
		rsr.Raid.Parties[0].Players[0].Equipment.Items[proto.ItemSlot_ItemSlotRanged].Id = ranged
		sim := core.NewSim(rsr)
		sim.Reset()
		cat := sim.Raid.Parties[0].Players[0].(*FeralDruid)
		cat.AddStatsDynamic(sim, stats.Stats{
			stats.MeleeHit:  20 * core.MeleeHitRatingPerHitChance,
			stats.Expertise: 30 * 4 * core.ExpertisePerQuarterPercentReduction,
		})
		cat.AddComboPoints(sim, 5, cat.Rip.ComboPointMetrics())
		cat.Rip.SkipCastAndApplyEffects(sim, cat.CurrentTarget)
		dot := cat.Rip.Dot(cat.CurrentTarget)
		if !dot.IsActive() {
			t.Fatalf("ranged %d: Rip did not land", ranged)
		}
		return dot.SnapshotBaseDamage
	}
	none := rip(0)
	for s, amount := range []float64{21, 22, 24, 25, 27, 28} {
		id := int32(39757)
		if s > 0 {
			id = int32(1400140 + s - 1)
		}
		if got, want := rip(id)-none, 5*amount; math.Abs(got-want) > 1e-9 {
			t.Errorf("stage %d (%d): +%.4f per tick at 5 combo points, want +%.0f (%v per point)", s, id, got, want, amount)
		} else {
			t.Logf("stage %d (%d): +%.0f per tick at 5 combo points", s, id, got)
		}
	}
}
