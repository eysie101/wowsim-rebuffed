package enhancement

import (
	"testing"
)

// Station mode: FE_WAIT / FE_PROCS hold the Fire Elemental Totem until a listed buff is up or the wait has run out;
// default: no wait (the switches are not read).
func TestStationFireElementalWait(t *testing.T) {
	for _, station := range []bool{false, true} {
		if station {
			stationOn(t, map[string]string{"FE_WAIT": "20", "FE_PROCS": "bf"})
		} else {
			t.Setenv("FE_WAIT", "20") // not read with station mode off
			t.Setenv("FE_PROCS", "bf")
		}
		sim, enh := stationSim(t, whitemaneRequest(1))
		cond := enh.FireElementalTotem.ExtraCastCondition
		ready := cond == nil || cond(sim, enh.CurrentTarget)
		if ready == station {
			t.Errorf("station mode %v: Fire Elemental Totem castable at the start %v, want %v", station, ready, !station)
		}
	}
}
