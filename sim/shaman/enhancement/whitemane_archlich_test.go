package enhancement

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Archlich Seal (Whitemane 2026-12-03): the upgrade stages of a Naxxramas, Sartharion or Malygos Heroic trinket or relic
// keep their base item's effect at the stage's amount (client Spell.dbc 2026-12-03). Stage 0 is the base item.

func whitemaneArchlichSim(t *testing.T, slot proto.ItemSlot, id int32) (*core.Simulation, *EnhancementShaman) {
	t.Helper()
	if _, ok := core.ItemsByID[id]; id != 0 && !ok {
		t.Fatalf("item %d is not in the database", id)
	}
	rsr := whitemaneRequest(1)
	items := rsr.Raid.Parties[0].Players[0].Equipment.Items
	items[proto.ItemSlot_ItemSlotTrinket1].Id = 0
	items[proto.ItemSlot_ItemSlotTrinket2].Id = 0
	items[slot].Id = id
	sim := core.NewSim(rsr)
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*EnhancementShaman)
}

// the stat an aura adds at one stack
func whitemaneAuraGain(t *testing.T, sim *core.Simulation, enh *EnhancementShaman, label string, stat stats.Stat) float64 {
	t.Helper()
	aura := enh.GetAura(label)
	if aura == nil {
		t.Fatalf("no aura %q", label)
	}
	before := enh.GetStat(stat)
	aura.Activate(sim)
	if aura.MaxStacks > 0 {
		aura.SetStacks(sim, 1)
	}
	return enh.GetStat(stat) - before
}

type whitemaneArchlichRow struct {
	name    string
	stage1  int32 // stages 2-5 follow
	base    int32
	slot    proto.ItemSlot
	label   string
	stat    stats.Stat
	amounts [6]float64 // base, stages 1-5
}

func (r whitemaneArchlichRow) id(stage int) int32 {
	if stage == 0 {
		return r.base
	}
	return r.stage1 + int32(stage-1)
}

// every stage's gain is its amount times perPoint; perPoint 0: the base's gain per point (a linear stat pipeline)
func whitemaneArchlichCheck(t *testing.T, r whitemaneArchlichRow, perPoint float64, gain func(stage int) float64) {
	t.Helper()
	g0 := gain(0)
	if g0 <= 0 {
		t.Fatalf("%s: the base item adds %v, want more than 0", r.name, g0)
	}
	k := g0 / r.amounts[0]
	if perPoint != 0 && math.Abs(k-perPoint) > 1e-9*math.Max(1, perPoint) {
		t.Errorf("%s: the base item adds %.4f, want %.4f (%v x %v)", r.name, g0, perPoint*r.amounts[0], r.amounts[0], perPoint)
		k = perPoint
	}
	for s := 1; s <= 5; s++ {
		got, want := gain(s), k*r.amounts[s]
		if math.Abs(got-want) > 1e-6 {
			t.Errorf("%s stage %d (%d): %.4f, want %.4f (%v x %.6f)", r.name, s, r.id(s), got, want, r.amounts[s], k)
		} else {
			t.Logf("%s stage %d (%d): %.4f (%v x %.6f)", r.name, s, r.id(s), got, r.amounts[s], k)
		}
	}
}

func TestWhitemaneArchlichSealTrinketAuras(t *testing.T) {
	trinket := proto.ItemSlot_ItemSlotTrinket1
	for _, r := range []whitemaneArchlichRow{
		{"Dying Curse", 1400485, 40255, trinket, "Dying Curse Proc", stats.SpellPower, [6]float64{765, 808, 857, 916, 970, 1034}},
		{"Grim Toll", 1400490, 40256, trinket, "Grim Toll Proc", stats.ArmorPenetration, [6]float64{612, 646, 685, 733, 776, 827}},
		{"Mark of Norgannon", 1402095, 40531, trinket, "ItemActive-40531", stats.MeleeHaste, [6]float64{491, 518, 549, 586, 619, 659}},
		{"Defender's Code", 1400495, 40257, trinket, "ItemActive-40257", stats.Dodge, [6]float64{455, 481, 509, 545, 577, 615}},
		{"Rune of Repulsion", 1400950, 40372, trinket, "ItemActive-40372", stats.Parry, [6]float64{375, 396, 420, 449, 475, 507}},
		{"Fury of the Five Flights", 1402000, 40431, trinket, "Fury of the Five Fights Proc", stats.AttackPower, [6]float64{16, 17, 18, 19, 20, 22}},
		{"Illustration of the Dragon Soul", 1402005, 40432, trinket, "Illustration of the Dragon Soul Proc", stats.SpellPower, [6]float64{20, 21, 22, 24, 25, 27}},
		{"Totem of Dueling", 1400750, 40322, proto.ItemSlot_ItemSlotRanged, "Essense of the Storm", stats.MeleeHaste, [6]float64{60, 63, 67, 72, 76, 81}},
	} {
		perPoint := 1.0 // ratings and spell power as the aura adds them
		if r.stat == stats.AttackPower {
			// the buffed shaman's attack power multipliers, measured on 100 plain attack power
			sim, enh := whitemaneArchlichSim(t, r.slot, 0)
			before := enh.GetStat(stats.AttackPower)
			enh.AddStatsDynamic(sim, stats.Stats{stats.AttackPower: 100})
			perPoint = (enh.GetStat(stats.AttackPower) - before) / 100
		}
		t.Run(r.name, func(t *testing.T) {
			whitemaneArchlichCheck(t, r, perPoint, func(stage int) float64 {
				sim, enh := whitemaneArchlichSim(t, r.slot, r.id(stage))
				return whitemaneAuraGain(t, sim, enh, r.label, r.stat)
			})
		})
	}
}

// Totem of Hex adds spell power to Lightning Bolt only: the bolt's damage over the bolt without a relic, same seed.
// Without Shamanism a point of it is worth a point of plain spell power, the scale for the base totem.
func TestWhitemaneArchlichSealTotemOfHex(t *testing.T) {
	bolt := func(id int32, spellPower float64) float64 {
		sim, enh := whitemaneArchlichSim(t, proto.ItemSlot_ItemSlotRanged, id)
		if enh.Talents.Shamanism != 0 {
			t.Fatalf("setup: Shamanism %d, want 0 (it adds to plain spell power only)", enh.Talents.Shamanism)
		}
		enh.AddStatsDynamic(sim, stats.Stats{stats.SpellPower: spellPower})
		target := sim.Encounter.TargetUnits[0]
		enh.LightningBolt.SkipCastAndApplyEffects(sim, target)
		return enh.LightningBolt.SpellMetrics[target.UnitIndex].TotalDamage
	}
	none := bolt(0, 0)
	perPoint := (bolt(0, 100) - none) / 100
	r := whitemaneArchlichRow{"Totem of Hex", 1400545, 40267, proto.ItemSlot_ItemSlotRanged, "", 0, [6]float64{165, 174, 185, 198, 209, 223}}
	whitemaneArchlichCheck(t, r, perPoint, func(stage int) float64 { return bolt(r.id(stage), 0) - none })
}

// Soul of the Dead restores mana on a spell crit; Forethought Talisman heals over time on a healing crit
func TestWhitemaneArchlichSealTrinketHandlers(t *testing.T) {
	trinket := proto.ItemSlot_ItemSlotTrinket1
	soul := whitemaneArchlichRow{"Soul of the Dead", 1401000, 40382, trinket, "Soul of the Dead", stats.Mana, [6]float64{900, 951, 1008, 1077, 1141, 1217}}
	whitemaneArchlichCheck(t, soul, 1, func(stage int) float64 {
		sim, enh := whitemaneArchlichSim(t, trinket, soul.id(stage))
		enh.SpendMana(sim, enh.CurrentMana()/2, enh.NewManaMetrics(core.ActionID{SpellID: 1}))
		aura := enh.GetAura("Soul of the Dead")
		target := sim.Encounter.TargetUnits[0]
		for i := 0; i < 1000; i++ {
			before := enh.CurrentMana()
			aura.OnSpellHitDealt(aura, sim, enh.LightningBolt, &core.SpellResult{Target: target, Outcome: core.OutcomeCrit})
			if gain := enh.CurrentMana() - before; gain != 0 {
				return gain
			}
		}
		t.Fatalf("%s: no proc in 1000 crits", soul.name)
		return 0
	})

	forethought := whitemaneArchlichRow{"Forethought Talisman", 1400500, 40258, trinket, "Forethought Talisman", 0, [6]float64{893, 943, 1000, 1069, 1132, 1207}}
	whitemaneArchlichCheck(t, forethought, 1, func(stage int) float64 {
		sim, enh := whitemaneArchlichSim(t, trinket, forethought.id(stage))
		aura := enh.GetAura("Forethought Talisman")
		hot := enh.GetSpell(core.ActionID{ItemID: 40258}).Hot(&enh.Unit)
		for i := 0; i < 1000 && !hot.IsActive(); i++ {
			aura.OnHealDealt(aura, sim, enh.LightningBolt, &core.SpellResult{Target: &enh.Unit, Outcome: core.OutcomeCrit})
		}
		if !hot.IsActive() {
			t.Fatalf("%s: no proc in 1000 healing crits", forethought.name)
		}
		return hot.SnapshotBaseDamage
	})
}
