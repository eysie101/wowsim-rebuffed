package enhancement

import (
	"testing"

	"github.com/wowsims/wotlk/sim/shaman"
)

// Station mode: Fire Nova needs no fire totem (the command-line sim had no such condition); default: it does.
func TestStationFireNovaWithoutTotem(t *testing.T) {
	for _, station := range []bool{false, true} {
		if station {
			stationOn(t, nil)
		}
		sim, enh := stationSim(t, whitemaneRequest(1))
		enh.TotemExpirations[shaman.FireTotem] = 0
		if got := enh.FireNova.ExtraCastCondition(sim, enh.CurrentTarget); got != station {
			t.Errorf("station mode %v: Fire Nova castable without a fire totem %v, want %v", station, got, station)
		}
	}
}
