package enhancement

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
)

// Station mode: no spell counts as triggered (the command-line sim had no such flag), so Stormstrike, Windfury Attack
// and Fire Nova roll Judgement of Wisdom like any other hit.
func TestStationJudgementOfWisdomTriggeredSpells(t *testing.T) {
	stationOn(t, nil)
	sim, enh := whitemaneJudgementOfWisdomSim(false)
	sim.Reset()
	for _, c := range []struct {
		name  string
		spell *core.Spell
	}{
		{"Windfury Attack main hand", enh.GetSpell(core.ActionID{SpellID: 58804, Tag: 1})},
		{"Stormstrike", enh.Stormstrike},
		{"Fire Nova", enh.FireNova},
	} {
		if c.spell == nil {
			t.Fatalf("%s not registered", c.name)
		}
		if got := core.JudgementOfWisdomManaEvents(sim, c.spell, 200); got == 0 {
			t.Errorf("station mode: %s gave no Judgement of Wisdom proc in 200 hits", c.name)
		}
	}
}
