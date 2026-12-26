package shadow

import (
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Flare of the Heavens and Dying Curse share one trigger set (in game), so Mind Flay's ticks proc both.
func TestWhitemaneSpellPowerTrinketsProcFromMindFlay(t *testing.T) {
	const player = "] [Shadow (#1)] "
	const fights = 20
	for _, c := range []struct {
		name string
		item int32
		buff string
	}{
		{"Dying Curse", 40255, "{SpellID: 60494}"},
		{"Flare of the Heavens", 45518, "{SpellID: 64713}"},
	} {
		t.Run(c.name, func(t *testing.T) {
			procs, ticks, fromTicks := 0, 0, 0
			for seed := int64(1); seed <= fights; seed++ {
				equipment := core.GetGearSet("../../../ui/shadow_priest/gear_sets", "p1").GearSet
				equipment.Items[proto.ItemSlot_ItemSlotTrinket1].Id = c.item
				equipment.Items[proto.ItemSlot_ItemSlotTrinket2].Id = 37390 // Meteorite Whetstone: no spell power proc beside the one under test
				result := core.RunRaidSim(&proto.RaidSimRequest{
					Raid: core.SinglePlayerRaidProto(
						&proto.Player{
							Name:          "Shadow",
							Race:          proto.Race_RaceUndead,
							Class:         proto.Class_ClassPriest,
							Equipment:     equipment,
							TalentsString: DefaultTalents,
							Glyphs:        DefaultGlyphs,
							Consumes:      FullConsumes,
							Spec:          PlayerOptionsBasic,
							Buffs:         core.FullIndividualBuffs,
							Rotation:      core.GetAplRotation("../../../ui/shadow_priest/apls", "default").Rotation,
						},
						core.FullPartyBuffs,
						core.FullRaidBuffs,
						core.FullDebuffs),
					Encounter:  &proto.Encounter{Duration: 240, Targets: []*proto.Target{core.NewDefaultTarget()}},
					SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: seed, Debug: true},
				})
				if result.ErrorResult != "" {
					t.Fatal(result.ErrorResult)
				}
				stamp, last := "", ""
				for _, line := range strings.Split(result.Logs, "\n") {
					if !strings.Contains(line, player) {
						continue
					}
					if at := strings.SplitN(line, " ", 2)[0]; at != stamp {
						stamp, last = at, ""
					}
					if _, cast, found := strings.Cut(line, player+"Completed cast "); found {
						last = cast
						if strings.HasPrefix(cast, "{SpellID: 58381") {
							ticks++
						}
					} else if strings.Contains(line, player+"Aura gained: "+c.buff) {
						procs++
						if strings.HasPrefix(last, "{SpellID: 58381") {
							fromTicks++
						}
					}
				}
			}
			t.Logf("%d procs in %d fights, %d of them from one of %d Mind Flay ticks", procs, fights, fromTicks, ticks)
			if procs < 2*fights || ticks < 50*fights {
				t.Fatalf("parser not calibrated: %d procs and %d Mind Flay ticks in %d fights", procs, ticks, fights)
			}
			if fromTicks == 0 {
				t.Errorf("none of %d procs came from one of %d Mind Flay ticks", procs, ticks)
			}
		})
	}
}
