package shaman

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

// stationICD is Flametongue's 1 ms internal cooldown of the command-line sim; nil (no cooldown) outside station mode.
type stationICD struct {
	cd *core.Cooldown
}

// use: true when the proc may go (and starts the cooldown).
func (s stationICD) use(sim *core.Simulation) bool {
	if s.cd == nil {
		return true
	}
	if !s.cd.IsReady(sim) {
		return false
	}
	s.cd.Use(sim)
	return true
}

// stationFlametongueICD: in station mode a 1 ms cooldown shared by both hands, or one per hand with FT_ICD_PER_HAND=1
// (shared, an off-hand hit landing at the same instant as a main-hand hit never procs).
func (shaman *Shaman) stationFlametongueICD() (stationICD, stationICD) {
	if !core.StationMode {
		return stationICD{}, stationICD{}
	}
	mh := &core.Cooldown{Timer: shaman.NewTimer(), Duration: time.Millisecond}
	oh := mh
	if ftICDPerHand {
		oh = &core.Cooldown{Timer: shaman.NewTimer(), Duration: time.Millisecond}
	}
	return stationICD{mh}, stationICD{oh}
}
