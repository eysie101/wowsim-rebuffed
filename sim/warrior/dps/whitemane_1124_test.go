package dps

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Blood Elf Warriors (Rebuffed client, CharBaseInfo.dbc): Arcane Torrent 81021 restores 15 rage
// (Spell.dbc: effect 2 energize, misc 1 = rage, base points 149 = 15.0 rage), 2 min cooldown like the other ranks.
func TestWhitemaneBloodElfWarriorArcaneTorrent(t *testing.T) {
	for _, race := range []proto.Race{proto.Race_RaceBloodElf, proto.Race_RaceOrc} {
		rsr := armsRequest(1, 1)
		rsr.Raid.Parties[0].Players[0].Race = race
		rsr.SimOptions.Debug = false
		rsr.SimOptions.IsTest = true
		sim := core.NewSim(rsr)
		sim.Reset()
		war := sim.Raid.Parties[0].Players[0].(*DpsWarrior).Warrior
		torrent := war.GetSpell(core.ActionID{SpellID: 81021})
		if race != proto.Race_RaceBloodElf {
			if torrent != nil {
				t.Errorf("%s warrior has Arcane Torrent", race)
			}
			continue
		}
		if torrent == nil {
			t.Fatal("Blood Elf warrior: no Arcane Torrent 81021")
		}
		war.SpendRage(sim, war.CurrentRage(), war.RageRefundMetrics)
		torrent.Cast(sim, war.CurrentTarget)
		if got := war.CurrentRage(); got != 15 {
			t.Errorf("Blood Elf warrior: %.1f rage after Arcane Torrent from 0, want 15", got)
		}
		if cd := torrent.CD.TimeToReady(sim); cd != 2*time.Minute {
			t.Errorf("Blood Elf warrior: Arcane Torrent cooldown %s, want 2m0s", cd)
		}
		found := false
		for _, mcd := range war.GetMajorCooldowns() {
			if mcd.Spell == torrent {
				found = true
			}
		}
		if !found {
			t.Error("Blood Elf warrior: Arcane Torrent is not a major cooldown")
		}
	}
}
