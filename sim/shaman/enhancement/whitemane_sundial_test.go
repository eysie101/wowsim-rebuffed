package enhancement

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Rolls each spell power trinket's trigger on single casts, with its cooldown reset before every cast.
func TestWhitemaneSpellPowerTrinketTriggers(t *testing.T) {
	const casts = 2000
	const (
		all       = "every trinket"
		curseOnly = "Dying Curse only"
		notFlare  = "all but Flare of the Heavens"
		none      = "no trinket"
	)
	for _, trinket := range []struct {
		name string
		item int32
	}{
		{"Dying Curse", 40255},
		{"Dying Curse", 1400485}, // the first upgrade stage shares its base item's effect
		{"Sundial of the Exiled", 40682},
		{"Flare of the Heavens", 45518},
	} {
		for _, filler := range []proto.Explosive{proto.Explosive_ExplosiveSaroniteBomb, proto.Explosive_ExplosiveCobaltFragBomb} {
			rsr := whitemaneRequest(1)
			player := rsr.Raid.Parties[0].Players[0]
			player.Profession1 = proto.Profession_Engineering
			player.Consumes = &proto.Consumes{
				DefaultConjured: proto.Conjured_ConjuredFlameCap,
				ThermalSapper:   true,
				ExplosiveDecoy:  true,
				FillerExplosive: filler,
			}
			player.Equipment.Items[proto.ItemSlot_ItemSlotTrinket1].Id = trinket.item
			player.Equipment.Items[proto.ItemSlot_ItemSlotTrinket2].Id = 37390 // Meteorite Whetstone: no spell power proc beside the one under test
			sim := core.NewSim(rsr)
			sim.Reset()
			enh := sim.Raid.Parties[0].Players[0].(*EnhancementShaman)
			trigger := enh.GetAura(trinket.name)
			if trigger == nil || trigger.Icd == nil {
				t.Fatalf("%s %d: no trigger with a cooldown", trinket.name, trinket.item)
			}
			bomb := core.SaroniteBombActionID
			if filler == proto.Explosive_ExplosiveCobaltFragBomb {
				bomb = core.CobaltFragBombActionID
			}
			for _, c := range []struct {
				name  string
				spell *core.Spell
				procs string
			}{
				{"Lightning Bolt", enh.LightningBolt, all},
				{"Earth Shock", enh.EarthShock, all},
				{"Flametongue Attack", enh.GetSpell(core.ActionID{SpellID: 58790}), all},
				{"Lightning Shield orb", enh.GetSpell(core.ActionID{SpellID: 49279}), all},
				{"harmful spell without a proc type", &core.Spell{ProcMask: core.ProcMaskEmpty}, all},
				{"helpful spell without a proc type", &core.Spell{ProcMask: core.ProcMaskEmpty, Flags: core.SpellFlagHelpful}, notFlare},
				{"Magma Totem", enh.MagmaTotem, curseOnly},
				{"Searing Totem", enh.SearingTotem, curseOnly},
				{"Fire Elemental Totem", enh.FireElementalTotem, curseOnly},
				{"Strength of Earth Totem", enh.StrengthOfEarthTotem, curseOnly},
				{"Windfury Totem", enh.WindfuryTotem, curseOnly},
				{"Wrath of Air Totem", enh.WrathOfAirTotem, curseOnly},
				{"Mana Spring Totem", enh.ManaSpringTotem, curseOnly},
				{"Flamecap Fire", enh.GetSpell(core.ActionID{ItemID: 22788}), none},
				{"Global Thermal Sapper Charge", enh.GetSpell(core.ThermalSapperActionID), none},
				{"Explosive Decoy", enh.GetSpell(core.ExplosiveDecoyActionID), none},
				{filler.String(), enh.GetSpell(bomb), none},
				{"Stormstrike", enh.Stormstrike, none},
			} {
				if c.spell == nil {
					t.Fatalf("%s is not registered", c.name)
				}
				if c.spell.Flags.Matches(core.SpellFlagNoOnCastComplete) {
					t.Fatalf("%s never reaches a cast trigger", c.name)
				}
				procs := 0
				for i := 0; i < casts; i++ {
					trigger.Icd.Reset()
					trigger.OnCastComplete(trigger, sim, c.spell)
					if !trigger.Icd.IsReady(sim) {
						procs++
					}
				}
				want := c.procs == all || c.procs == curseOnly && trinket.name == "Dying Curse" || c.procs == notFlare && trinket.name != "Flare of the Heavens"
				if (procs > 0) != want {
					t.Errorf("%s %d: %d procs from %d casts of %s, which procs %s", trinket.name, trinket.item, procs, casts, c.name, c.procs)
				}
			}
		}
	}
}

func TestWhitemaneDyingCurseTotemChance(t *testing.T) {
	const casts = 40000
	for _, item := range []int32{40255, 1400485} {
		rsr := whitemaneRequest(1)
		items := rsr.Raid.Parties[0].Players[0].Equipment.Items
		items[proto.ItemSlot_ItemSlotTrinket1].Id = item
		items[proto.ItemSlot_ItemSlotTrinket2].Id = 37390
		sim := core.NewSim(rsr)
		sim.Reset()
		enh := sim.Raid.Parties[0].Players[0].(*EnhancementShaman)
		trigger := enh.GetAura("Dying Curse")
		for _, c := range []struct {
			name  string
			spell *core.Spell
			want  float64
		}{
			{"Lightning Bolt", enh.LightningBolt, 0.15},
			{"Magma Totem", enh.MagmaTotem, 0.01},
			{"Fire Elemental Totem", enh.FireElementalTotem, 0.01},
			{"Windfury Totem", enh.WindfuryTotem, 0.01},
		} {
			procs := 0
			for i := 0; i < casts; i++ {
				trigger.Icd.Reset()
				trigger.OnCastComplete(trigger, sim, c.spell)
				if !trigger.Icd.IsReady(sim) {
					procs++
				}
			}
			spread := 5 * math.Sqrt(c.want*(1-c.want)/casts)
			if got := float64(procs) / casts; math.Abs(got-c.want) > spread {
				t.Errorf("%d: %s procs at %.4f, want %.4f +- %.4f", item, c.name, got, c.want, spread)
			}
		}
	}
}

// checkTrinketTriggers names each proc of the trinket in whole fights by the cast completed before it. It wants procs
// from Flametongue Attack and a Lightning Shield orb, none from Flamecap Fire, and totem drops only where they proc.
func checkTrinketTriggers(t *testing.T, item int32, buff string, totemsProc bool) {
	const player = "] [Enha (#1)] "
	const fights = 30 // enough Lightning Shield orbs among the triggers for every seed set
	triggers, completed := map[string]int{}, map[string]int{}
	procs := 0
	for seed := int64(1); seed <= fights; seed++ {
		rsr := whitemaneRequest(1)
		rsr.SimOptions.RandomSeed = seed
		rsr.SimOptions.Debug = true
		items := rsr.Raid.Parties[0].Players[0].Equipment.Items
		items[proto.ItemSlot_ItemSlotTrinket1].Id = item
		items[proto.ItemSlot_ItemSlotTrinket2].Id = 37390 // Meteorite Whetstone: no spell power proc beside the one under test
		result := core.RunRaidSim(rsr)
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
				completed[cast]++
			} else if strings.Contains(line, player+"Aura gained: "+buff) {
				procs++
				triggers[last]++
			}
		}
	}
	casts := make([]string, 0, len(triggers))
	for cast := range triggers {
		casts = append(casts, cast)
	}
	sort.Strings(casts)
	table := make([]string, 0, len(casts))
	for _, cast := range casts {
		table = append(table, fmt.Sprintf("%q %d", cast, triggers[cast]))
	}
	of := func(counts map[string]int, casts ...string) (n int) {
		for _, cast := range casts {
			n += counts[cast]
		}
		return n
	}
	flametongue := []string{"{SpellID: 58790}", "{SpellID: 58789}"}
	totems := []string{"{SpellID: 58734}", "{SpellID: 2894}"}
	const orb, flamecap = "{SpellID: 49279}", "{ItemID: 22788}"
	t.Logf("%d procs in %d fights with %d Flametongue Attacks, %d Flamecap Fires and %d fire totem drops; procs by the cast completed before them: %s", procs, fights, of(completed, flametongue...), completed[flamecap], of(completed, totems...), strings.Join(table, ", "))
	if procs < 2*fights || of(completed, flametongue...) < 100*fights || completed[flamecap] < 10*fights || of(completed, totems...) < 2*fights {
		t.Fatal("parser not calibrated: too few procs, Flametongue Attacks, Flamecap Fires or fire totem drops")
	}
	if of(triggers, flametongue...) == 0 {
		t.Errorf("none of %d procs came from Flametongue Attack", procs)
	}
	if triggers[orb] == 0 {
		t.Errorf("none of %d procs came from a Lightning Shield orb", procs)
	}
	if n := triggers[flamecap]; n != 0 {
		t.Errorf("%d of %d procs came from Flamecap Fire", n, procs)
	}
	if n := of(triggers, totems...); !totemsProc && n != 0 {
		t.Errorf("%d of %d procs came from a fire totem drop", n, procs)
	}
}

func TestWhitemaneSundialTriggers(t *testing.T) {
	checkTrinketTriggers(t, 40682, "{SpellID: 60064}", false)
}

func TestWhitemaneDyingCurseTriggers(t *testing.T) {
	checkTrinketTriggers(t, 40255, "{SpellID: 60494}", true)
}

// the first upgrade stage shares its base item's effect
func TestWhitemaneDyingCurseStage1Triggers(t *testing.T) {
	checkTrinketTriggers(t, 1400485, "{SpellID: 60494}", true)
}

func TestWhitemaneFlareOfTheHeavensTriggers(t *testing.T) {
	checkTrinketTriggers(t, 45518, "{SpellID: 64713}", false)
}
