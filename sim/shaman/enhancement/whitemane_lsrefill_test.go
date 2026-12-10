package enhancement

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// A Lightning Shield recast while the shield is up refills it: afterwards it has exactly 3 + 2 x Static Shock
// charges, whatever was left (in-game observation, 2026-12-09).
func TestWhitemaneLightningShieldRecastRefills(t *testing.T) {
	rsr := whitemaneRequest(1)
	rsr.SimOptions = &proto.SimOptions{Iterations: 1, RandomSeed: 1, IsTest: true}
	sim := core.NewSim(rsr)
	sim.Reset()
	enh := sim.Raid.Parties[0].Players[0].(*EnhancementShaman)
	full := 3 + 2*enh.Talents.StaticShock
	if n := enh.LightningShieldAura.GetStacks(); n != full {
		t.Fatalf("%d charges after the reset, want %d", n, full)
	}
	for _, left := range []int32{1, 2, full - 1} {
		enh.LightningShieldAura.SetStacks(sim, left)
		enh.LightningShield.SkipCastAndApplyEffects(sim, enh.CurrentTarget)
		if n := enh.LightningShieldAura.GetStacks(); n != full {
			t.Errorf("recast with %d charges left: %d charges afterwards, want %d", left, n, full)
		}
	}
}
