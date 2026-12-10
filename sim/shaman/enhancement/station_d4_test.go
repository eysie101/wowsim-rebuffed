package enhancement

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
)

func stationSim(t *testing.T, rsr *proto.RaidSimRequest) (*core.Simulation, *EnhancementShaman) {
	t.Helper()
	rsr.SimOptions.IsTest = true
	sim := core.NewSim(rsr)
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*EnhancementShaman)
}

// Station mode: every raid debuff on every target (the command-line sim's rule); default: the first target only.
func TestStationDebuffsOnAllTargets(t *testing.T) {
	rsr := whitemaneRequest(1)
	rsr.Encounter.Targets = []*proto.Target{core.NewDefaultTarget(), core.NewDefaultTarget(), core.NewDefaultTarget()}
	for _, station := range []bool{false, true} {
		if station {
			stationOn(t, nil)
		}
		sim, _ := stationSim(t, googleProto.Clone(rsr).(*proto.RaidSimRequest))
		third := sim.Encounter.TargetUnits[2]
		if got := third.GetAura("Misery") != nil; got != station {
			t.Errorf("station mode %v: Misery on the third target %v, want %v", station, got, station)
		}
	}
}

// Station mode: Glyph of Shocking makes the shocks' GCD 1 s; default: 1.5 s (the glyph has no default effect).
func TestStationGlyphOfShocking(t *testing.T) {
	rsr := whitemaneRequest(1)
	rsr.Raid.Parties[0].Players[0].Glyphs = &proto.Glyphs{Major1: int32(proto.ShamanMajorGlyph_GlyphOfShocking)}
	for _, station := range []bool{false, true} {
		if station {
			stationOn(t, nil)
		}
		_, enh := stationSim(t, googleProto.Clone(rsr).(*proto.RaidSimRequest))
		want := core.GCDDefault
		if station {
			want = time.Second
		}
		if got := enh.EarthShock.DefaultCast.GCD; got != want {
			t.Errorf("station mode %v: Earth Shock GCD %s, want %s", station, got, want)
		}
	}
}
