package core

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

func TestWhitemaneTrollDruidGnomeHunterBaseStats(t *testing.T) {
	for _, c := range []struct {
		name  string
		race  proto.Race
		class proto.Class
		want  [5]float64
	}{
		{"Troll Druid", proto.Race_RaceTroll, proto.Class_ClassDruid, [5]float64{90, 84, 98, 139, 160}},
		{"Gnome Hunter", proto.Race_RaceGnome, proto.Class_ClassHunter, [5]float64{69, 183, 128, 93, 97}},
	} {
		base, ok := BaseStats[BaseStatsKey{Race: c.race, Class: c.class}]
		if !ok {
			t.Errorf("%s: no base stats", c.name)
			continue
		}
		got := [5]float64{base[stats.Strength], base[stats.Agility], base[stats.Stamina], base[stats.Intellect], base[stats.Spirit]}
		if got != c.want {
			t.Errorf("%s: strength, agility, stamina, intellect, spirit %v, want %v", c.name, got, c.want)
		}
		if health := ClassBaseStats[c.class][stats.Health]; health == 0 || base[stats.Health] != health {
			t.Errorf("%s: base health %.0f, want the class's %.0f", c.name, base[stats.Health], health)
		}
	}
}
