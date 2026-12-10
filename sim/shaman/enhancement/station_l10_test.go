package enhancement

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Station mode: Glyph of Totem of Wrath gives its spell power without the Totem of Wrath talent unless
// TOW_GLYPH_TALENT=1; default: only with the talent.
func TestStationTotemOfWrathGlyph(t *testing.T) {
	spellPower := func() float64 {
		rsr := whitemaneRequest(1)
		rsr.Raid.Parties[0].Players[0].Glyphs = &proto.Glyphs{Major1: int32(proto.ShamanMajorGlyph_GlyphOfTotemOfWrath)}
		enh := stationShaman2(t, rsr)
		if enh.Talents.TotemOfWrath {
			t.Fatal("setup: the test talents have Totem of Wrath")
		}
		return enh.GetStats()[stats.SpellPower]
	}
	off := spellPower()
	stationOn(t, nil)
	station := spellPower()
	stationOn(t, map[string]string{"TOW_GLYPH_TALENT": "1"})
	talent := spellPower()
	if station-off != 84 || talent != off {
		t.Fatalf("spell power: default %v, station %v, station with TOW_GLYPH_TALENT=1 %v; want +84 only in station mode without the switch", off, station, talent)
	}
}
