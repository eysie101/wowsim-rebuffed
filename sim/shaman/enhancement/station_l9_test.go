package enhancement

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/shaman"
)

// Station mode: the totem expirations carry over into the next iteration (the command-line sim's behaviour);
// default: each iteration starts with none.
func TestStationTotemExpirationsCarryOver(t *testing.T) {
	for _, station := range []bool{false, true} {
		if station {
			stationOn(t, nil)
		}
		sim, enh := stationSim(t, whitemaneRequest(1))
		enh.TotemExpirations[shaman.FireTotem] = 123 * time.Second
		enh.Reset(sim)
		kept := enh.TotemExpirations[shaman.FireTotem] == 123*time.Second
		if kept != station {
			t.Errorf("station mode %v: fire totem expiration kept over the shaman's reset %v, want %v", station, kept, station)
		}
	}
}
