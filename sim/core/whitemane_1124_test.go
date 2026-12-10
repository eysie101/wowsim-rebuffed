package core

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Race and class pairs the Rebuffed client offers (CharBaseInfo.dbc, client intake 2026-11-24) that the sim lacked.
func TestWhitemaneClientRaceClassPairs(t *testing.T) {
	for _, c := range []struct {
		name  string
		race  proto.Race
		class proto.Class
	}{
		{"Dwarf Shaman", proto.Race_RaceDwarf, proto.Class_ClassShaman},
		{"Blood Elf Warrior", proto.Race_RaceBloodElf, proto.Class_ClassWarrior},
		{"Gnome Priest", proto.Race_RaceGnome, proto.Class_ClassPriest},
		{"Undead Paladin", proto.Race_RaceUndead, proto.Class_ClassPaladin},
	} {
		base, ok := BaseStats[BaseStatsKey{Race: c.race, Class: c.class}]
		if !ok {
			t.Errorf("%s: no base stats", c.name)
			continue
		}
		want := ClassBaseStats[c.class].Add(RaceOffsets[c.race]).Add(ExtraClassBaseStats[c.class])
		if base != want {
			t.Errorf("%s: base stats %v, want the class's plus the race's offsets %v", c.name, base, want)
		}
		if base[stats.Strength] == 0 || base[stats.Health] == 0 {
			t.Errorf("%s: strength %.0f, health %.0f; want both above 0", c.name, base[stats.Strength], base[stats.Health])
		}
	}
}
