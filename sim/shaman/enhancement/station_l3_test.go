package enhancement

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
)

func flameCapProcs(t *testing.T) float64 {
	t.Helper()
	rsr := whitemaneRequest(20)
	player := rsr.Raid.Parties[0].Players[0]
	player.Consumes = googleProto.Clone(player.Consumes).(*proto.Consumes)
	player.Consumes.DefaultConjured = proto.Conjured_ConjuredFlameCap
	result := core.RunRaidSim(rsr)
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	hits := 0.0
	for _, a := range result.RaidMetrics.Parties[0].Players[0].Actions {
		if a.Id.GetItemId() == 22788 {
			for _, tg := range a.Targets {
				hits += float64(tg.Hits + tg.Crits + tg.Misses)
			}
		}
	}
	return hits
}

// Station mode: the command-line Flame Cap proc rule. FLAMECAP_PROC unset: an 18.5 % roll per landed melee or ranged
// hit; white1: every landed white swing.
func TestStationFlameCapProc(t *testing.T) {
	stationOn(t, nil)
	roll := flameCapProcs(t)
	stationOn(t, map[string]string{"FLAMECAP_PROC": "white1"})
	white := flameCapProcs(t)
	if roll == 0 || white < 2*roll {
		t.Fatalf("Flamecap Fire procs: unset %v, white1 %v; want the 18.5 %% roll far below every white swing", roll, white)
	}
}
