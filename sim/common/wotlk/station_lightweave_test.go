package wotlk

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
)

// Station mode: Lightweave Embroidery rolls on every landed result unless LW_CLIENT_MASK=1; default: the client's
// trigger set (no melee).
func TestStationLightweaveTrigger(t *testing.T) {
	melee := &core.Spell{ActionID: core.ActionID{SpellID: 17364}, SpellSchool: core.SpellSchoolPhysical, ProcMask: core.ProcMaskMeleeMHSpecial}
	defer core.DisableStationMode()
	if stationLightweaveTrigger(melee) {
		t.Fatal("default: a melee strike rolls Lightweave")
	}
	for _, k := range core.StationSwitchNames { // a switch exported in the shell must not change the test
		t.Setenv(k, "")
	}
	for _, k := range []string{"PET_RESET_FIX", "SS_PHANTOM_FIX", "WOLF_LOG_MODEL", "WOLF_HASTE_BUFFS", "CASTPAUSE"} {
		t.Setenv(k, "1")
	}
	core.EnableStationMode()
	if !stationLightweaveTrigger(melee) {
		t.Fatal("station mode: a melee strike does not roll Lightweave")
	}
	core.DisableStationMode()
	t.Setenv("LW_CLIENT_MASK", "1")
	core.EnableStationMode()
	if stationLightweaveTrigger(melee) {
		t.Fatal("station mode with LW_CLIENT_MASK=1: a melee strike rolls Lightweave")
	}
}
