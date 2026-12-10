package enhancement

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// stationOn enables station mode for one test with the switches it requires plus env, and switches it off again at
// the end of the test. Every other station switch is cleared, so one exported in the shell cannot change the test.
func stationOn(t *testing.T, env map[string]string) {
	t.Helper()
	if core.StationMode {
		core.DisableStationMode()
	}
	for _, k := range core.StationSwitchNames {
		t.Setenv(k, "")
	}
	for _, k := range []string{"PET_RESET_FIX", "SS_PHANTOM_FIX", "WOLF_LOG_MODEL", "WOLF_HASTE_BUFFS", "CASTPAUSE"} {
		t.Setenv(k, "1")
	}
	for k, v := range env {
		t.Setenv(k, v)
	}
	core.EnableStationMode()
	t.Cleanup(core.DisableStationMode)
	if len(core.X37Errors) != 0 {
		t.Fatalf("station switches refused: %v", core.X37Errors)
	}
}

func stationShaman(t *testing.T) *EnhancementShaman {
	t.Helper()
	rsr := whitemaneRequest(1)
	env, _, _ := core.NewEnvironment(rsr.Raid, rsr.Encounter, false)
	enh, ok := env.Raid.Parties[0].Players[0].(*EnhancementShaman)
	if !ok {
		t.Fatalf("player is %T, not an Enhancement shaman", env.Raid.Parties[0].Players[0])
	}
	return enh
}

func TestStationFlurryNeverExpires(t *testing.T) {
	stationOn(t, nil)
	if d := stationShaman(t).GetAura("Flurry Proc").Duration; d != core.NeverExpires {
		t.Fatalf("station mode, FLURRY_DURATION unset: Flurry Proc duration %s, want never", d)
	}
	core.DisableStationMode()
	if d := stationShaman(t).GetAura("Flurry Proc").Duration; d != 15*time.Second {
		t.Fatalf("station mode off: Flurry Proc duration %s, want 15s", d)
	}
}

func stationShaman2(t *testing.T, rsr *proto.RaidSimRequest) *EnhancementShaman {
	t.Helper()
	env, _, _ := core.NewEnvironment(rsr.Raid, rsr.Encounter, false)
	return env.Raid.Parties[0].Players[0].(*EnhancementShaman)
}
