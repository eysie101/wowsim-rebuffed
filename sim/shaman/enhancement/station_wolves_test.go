package enhancement

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core/stats"
)

// Station mode: WOLF_BASE_AP sets the Spirit Wolves' base attack power on top of the default wolf model (no second
// subtraction), WOLF_HASTE replaces the factor of the melee-haste raid buff on them.
func TestStationSpiritWolfSwitches(t *testing.T) {
	stationOn(t, nil)
	plain := stationShaman(t).SpiritWolves.SpiritWolf1
	apPlain := plain.GetStats()[stats.AttackPower]
	speedPlain := plain.PseudoStats.MeleeSpeedMultiplier

	stationOn(t, map[string]string{"WOLF_BASE_AP": "400", "WOLF_HASTE": "1.3"})
	wolf := stationShaman(t).SpiritWolves.SpiritWolf1
	if d := wolf.GetStats()[stats.AttackPower] - apPlain; d != 400-311 {
		t.Errorf("WOLF_BASE_AP=400: wolf attack power %v above the default model, want %v", d, 400-311)
	}
	if math.Abs(speedPlain-1.2) > 1e-12 {
		t.Errorf("default melee speed multiplier of the wolf %v, want the raid's 1.2", speedPlain)
	}
	if s := wolf.PseudoStats.MeleeSpeedMultiplier; math.Abs(s-1.3) > 1e-12 {
		t.Errorf("WOLF_HASTE=1.3: wolf melee speed multiplier %v, want 1.3", s)
	}
}
