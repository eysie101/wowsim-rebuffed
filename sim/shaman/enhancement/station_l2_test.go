package enhancement

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
)

func flametongueProcs(t *testing.T) float64 {
	t.Helper()
	// max-rank Flametongue on both weapons: one imbue registration, so both hands share its cooldown
	rsr := whitemaneRequest(20)
	options := googleProto.Clone(enhShamFTFT).(*proto.EnhancementShaman_Options)
	options.ImbueMh = proto.ShamanImbue_FlametongueWeapon
	rsr.Raid.Parties[0].Players[0].Spec = &proto.Player_EnhancementShaman{EnhancementShaman: &proto.EnhancementShaman{Options: options}}
	result := core.RunRaidSim(rsr)
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	casts := 0.0
	for _, a := range result.RaidMetrics.Parties[0].Players[0].Actions {
		if id := a.Id.GetSpellId(); id == 58790 || id == 58789 {
			for _, tg := range a.Targets {
				casts += float64(tg.Casts)
			}
		}
	}
	return casts
}

// Station mode: Flametongue's 1 ms internal cooldown of the command-line sim, shared by both hands unless
// FT_ICD_PER_HAND=1; shared, an off-hand proc in the same instant as a main-hand proc is lost.
func TestStationFlametongueCooldown(t *testing.T) {
	stationOn(t, nil)
	shared := flametongueProcs(t)
	stationOn(t, map[string]string{"FT_ICD_PER_HAND": "1"})
	perHand := flametongueProcs(t)
	if !(shared < perHand) || shared == 0 {
		t.Fatalf("Flametongue procs: shared cooldown %v, per hand %v; want fewer with the shared one", shared, perHand)
	}
}
