package enhancement

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Whitemane's item level 232 copies of the T8 relics (145xxx, spells "Upgraded Item - <class> T8 <spec> Relic") and
// the epic copies of WotLK trinkets carry the base item's effect at a larger amount (client Spell.dbc 2026-12-03).
// The sim runs the base item's effect, scaled by the copy's effectScale; these tests hold each code path that reads
// a fixed amount to the client's amounts.

// like whitemaneArchlichSim, with one random stream per label (IsTest), so a twin sim can read a draw in advance
func whitemaneCopySim(t *testing.T, slot proto.ItemSlot, id int32) (*core.Simulation, *EnhancementShaman) {
	t.Helper()
	if _, ok := core.ItemsByID[id]; id != 0 && !ok {
		t.Fatalf("item %d is not in the database", id)
	}
	rsr := whitemaneRequest(1)
	rsr.SimOptions.IsTest = true
	items := rsr.Raid.Parties[0].Players[0].Equipment.Items
	items[proto.ItemSlot_ItemSlotTrinket1].Id = 0
	items[proto.ItemSlot_ItemSlotTrinket2].Id = 0
	items[slot].Id = id
	sim := core.NewSim(rsr)
	sim.Reset()
	enh := sim.Raid.Parties[0].Players[0].(*EnhancementShaman)
	enh.AddStatsDynamic(sim, stats.Stats{
		stats.SpellHit:  20 * core.SpellHitRatingPerHitChance,
		stats.MeleeHit:  20 * core.MeleeHitRatingPerHitChance,
		stats.Expertise: 30 * 4 * core.ExpertisePerQuarterPercentReduction,
	})
	return sim, enh
}

// the base item adds perPoint x amounts[0], the copy perPoint x amounts[1]
func whitemaneCopyCheck(t *testing.T, ids [2]int32, amounts [2]float64, perPoint float64, what string, gain func(id int32) float64) {
	t.Helper()
	if perPoint <= 0 {
		t.Fatalf("the scale is %.6f per point, want more than 0", perPoint)
	}
	for k, id := range ids {
		got, want := gain(id), perPoint*amounts[k]
		if math.Abs(got-want) > 1e-6*math.Max(1, want) {
			t.Errorf("%d: +%.4f %s, want +%.4f (%v x %.6f)", id, got, what, want, amounts[k], perPoint)
		} else {
			t.Logf("%d: +%.4f %s (%v x %.6f)", id, got, what, amounts[k], perPoint)
		}
	}
}

// Totem of the Dancing Flame adds 155 to each Stormstrike hit, Totem of the First Storm 164. 100 points of bonus
// weapon damage, which enter each hit's base damage once, are the scale.
func TestWhitemaneCopyTotemOfTheFirstStorm(t *testing.T) {
	strike := func(ranged int32, bonusDamage float64) float64 {
		sim, enh := whitemaneCopySim(t, proto.ItemSlot_ItemSlotRanged, ranged)
		enh.PseudoStats.BonusDamage += bonusDamage
		target := sim.Encounter.TargetUnits[0]
		enh.Stormstrike.SkipCastAndApplyEffects(sim, target)
		return enh.Stormstrike.SpellMetrics[target.UnitIndex].TotalDamage
	}
	none := strike(0, 0)
	perPoint := (strike(0, 100) - none) / 100
	whitemaneCopyCheck(t, [2]int32{45169, 145169}, [2]float64{155, 164}, perPoint, "Stormstrike damage",
		func(id int32) float64 { return strike(id, 0) - none })
}

// Thunderfall Totem adds 215 to Lava Burst's base damage, Totem of the Eruption 227. The Venture Co. Lightning Rod
// (121, the same code line) is the scale.
func TestWhitemaneCopyTotemOfTheEruption(t *testing.T) {
	lvb := func(ranged int32) float64 {
		sim, enh := whitemaneCopySim(t, proto.ItemSlot_ItemSlotRanged, ranged)
		target := sim.Encounter.TargetUnits[0]
		enh.LavaBurst.SkipCastAndApplyEffects(sim, target)
		return enh.LavaBurst.SpellMetrics[target.UnitIndex].TotalDamage
	}
	none := lvb(0)
	perPoint := (lvb(38361) - none) / 121
	whitemaneCopyCheck(t, [2]int32{45255, 145255}, [2]float64{215, 227}, perPoint, "Lava Burst damage",
		func(id int32) float64 { return lvb(id) - none })
}

// Essence of Gossamer's proc takes 140 off each hit, the epic copy (1206723) 160.
func TestWhitemaneCopyEssenceOfGossamer(t *testing.T) {
	reduction := func(id int32) float64 {
		sim, enh := whitemaneCopySim(t, proto.ItemSlot_ItemSlotTrinket1, id)
		hit := func() float64 {
			result := &core.SpellResult{Target: &enh.Unit, Damage: 10000}
			for _, modifier := range enh.DynamicDamageTakenModifiers {
				modifier(sim, enh.LightningBolt, result)
			}
			return result.Damage
		}
		without := hit()
		enh.GetAura("Essence of Gossamer").Activate(sim)
		return without - hit()
	}
	whitemaneCopyCheck(t, [2]int32{37220, 1206723}, [2]float64{140, 160}, 1, "damage taken off a hit", reduction)
}

// Talisman of Troll Divinity: for 20 sec after its use, every direct heal adds a stack of Touched by a Troll to its
// target, 58 healing taken per stack up to 5 stacks (client spells 60517 / 60518); the epic copy (1207088) 66 per stack
// (9250484 / 9250485), the Ascended versions 1500537 / 1500538 / 1500539 66 / 75 / 90 (9260259 / 9260261 / 9260263).
// Driven through the item's own use spell and proc; six heals on the shaman, the sixth at the cap.
func TestWhitemaneCopyTalismanOfTrollDivinity(t *testing.T) {
	for _, r := range []struct {
		id       int32
		perStack float64
	}{{37734, 58}, {1207088, 66}, {1500537, 66}, {1500538, 75}, {1500539, 90}} {
		sim, enh := whitemaneCopySim(t, proto.ItemSlot_ItemSlotTrinket1, r.id)
		use := enh.GetSpell(core.ActionID{ItemID: 37734})
		if use == nil {
			t.Errorf("%d: no use spell, the talisman's effect is not applied", r.id)
			continue
		}
		use.SkipCastAndApplyEffects(sim, &enh.Unit)
		active := enh.GetAura("Talisman of Troll Divinity")
		if !active.IsActive() {
			t.Fatalf("%d: the use spell did not activate the talisman", r.id)
		}
		before := enh.PseudoStats.BonusHealingTaken
		for heal := 1; heal <= 6; heal++ {
			active.OnHealDealt(active, sim, enh.LightningBolt, &core.SpellResult{Target: &enh.Unit, Outcome: core.OutcomeHit})
			got, want := enh.PseudoStats.BonusHealingTaken-before, r.perStack*float64(min(heal, 5))
			if math.Abs(got-want) > 1e-9 {
				t.Errorf("%d after %d heals: +%v healing taken, want +%v (%v x %d stacks)", r.id, heal, got, want, r.perStack, min(heal, 5))
			} else {
				t.Logf("%d after %d heals: +%v healing taken", r.id, heal, got)
			}
		}
	}
}

// Two healers in one raid, each with a Talisman of Troll Divinity, heal the same target five times each. Different
// talisman items are different client spells (60518, 9250485, 9260260) and stack apart on the target; the same item
// on both healers is one spell without a per-caster flag and shares one 5-stack aura.
func TestWhitemaneTalismanOfTrollDivinityTwoHealers(t *testing.T) {
	for _, r := range []struct {
		first, second int32
		want          float64
	}{{37734, 1207088, 5*58 + 5*66}, {1207088, 1500537, 5*66 + 5*66}, {37734, 37734, 5 * 58}} {
		rsr := whitemaneRequest(1)
		rsr.SimOptions.IsTest = true
		other := whitemaneRequest(1).Raid.Parties[0].Players[0]
		other.Name = "Enha2"
		rsr.Raid.Parties[0].Players = append(rsr.Raid.Parties[0].Players, other)
		for k, id := range []int32{r.first, r.second} {
			items := rsr.Raid.Parties[0].Players[k].Equipment.Items
			items[proto.ItemSlot_ItemSlotTrinket1].Id = id
			items[proto.ItemSlot_ItemSlotTrinket2].Id = 0
		}
		sim := core.NewSim(rsr)
		sim.Reset()
		target := &sim.Raid.Parties[0].Players[0].(*EnhancementShaman).Unit
		before := target.PseudoStats.BonusHealingTaken
		for k := 0; k < 2; k++ {
			healer := sim.Raid.Parties[0].Players[k].(*EnhancementShaman)
			use := healer.GetSpell(core.ActionID{ItemID: 37734})
			if use == nil {
				t.Fatalf("%d / %d: healer %d has no use spell", r.first, r.second, k+1)
			}
			use.SkipCastAndApplyEffects(sim, &healer.Unit)
			active := healer.GetAura("Talisman of Troll Divinity")
			for heal := 0; heal < 5; heal++ {
				active.OnHealDealt(active, sim, healer.LightningBolt, &core.SpellResult{Target: target, Outcome: core.OutcomeHit})
			}
		}
		if got := target.PseudoStats.BonusHealingTaken - before; math.Abs(got-r.want) > 1e-9 {
			t.Errorf("%d and %d: +%v healing taken on the target, want +%v", r.first, r.second, got, r.want)
		} else {
			t.Logf("%d and %d: +%v healing taken on the target", r.first, r.second, got)
		}
	}
}

// Totem of Dueling's Essence of the Storm gives haste rating only (60, the upgrade stages 63 .. 81; the haste amounts are
// checked in whitemane_archlich_test.go). Client spell 60766 also carries 120 attack power (aura 99, not in the tooltip),
// but on the server the buff gives haste only (the user's in-game test, 2026-12-06), so the aura adds no attack power.
func TestWhitemaneTotemOfDuelingHasteOnly(t *testing.T) {
	for _, id := range []int32{40322, 1400750, 1400751, 1400752, 1400753, 1400754} {
		sim, enh := whitemaneArchlichSim(t, proto.ItemSlot_ItemSlotRanged, id)
		if got := whitemaneAuraGain(t, sim, enh, "Essense of the Storm", stats.AttackPower); got != 0 {
			t.Errorf("%d: +%.4f attack power, want none", id, got)
		} else {
			t.Logf("%d: no attack power", id)
		}
	}
}

// Figurine - Sapphire Owl restores 195 mana a second, the epic copy (1208535) 223: the mana its ticks ask for, per tick
func TestWhitemaneCopySapphireOwl(t *testing.T) {
	perTick := func(id int32) float64 {
		sim, enh := whitemaneCopySim(t, proto.ItemSlot_ItemSlotTrinket1, id)
		owl := core.ActionID{SpellID: 56186}
		enh.SpendMana(sim, enh.CurrentMana()/2, enh.NewManaMetrics(core.ActionID{SpellID: 1}))
		enh.GetSpell(owl).SkipCastAndApplyEffects(sim, &enh.Unit)
		for i := 0; i < 1000; i++ {
			for _, r := range enh.Metrics.ToProto().Resources {
				if r.Id.GetSpellId() == owl.SpellID && r.Events >= 3 {
					return r.Gain / float64(r.Events)
				}
			}
			if sim.Step() {
				break
			}
		}
		t.Fatalf("%d: fewer than 3 owl ticks", id)
		return 0
	}
	whitemaneCopyCheck(t, [2]int32{42413, 1208535}, [2]float64{195, 223}, 1, "mana per tick", perTick)
}

// Gnomish Lightning Generator rolls 1530-1870 nature damage, the epic copy (1208411) 1753-2142. A twin sim reads each
// cast's "Damage Roll" draw r first; without crits the copy's damage over the base's is then
// (1753 + 389 r) / (1530 + 340 r) for every r, and two draws fix both ends.
func TestWhitemaneCopyGnomishLightningGenerator(t *testing.T) {
	casts := func(id int32) (damage, draws []float64) {
		sim, enh := whitemaneCopySim(t, proto.ItemSlot_ItemSlotTrinket1, id)
		twin, _ := whitemaneCopySim(t, proto.ItemSlot_ItemSlotTrinket1, id)
		enh.AddStatsDynamic(sim, stats.Stats{stats.SpellCrit: -1000 * core.CritRatingPerCritChance})
		spell := enh.GetSpell(core.ActionID{ItemID: 41121})
		target := sim.Encounter.TargetUnits[0]
		for i := 0; i < 2; i++ {
			before := spell.SpellMetrics[target.UnitIndex].TotalDamage
			spell.SkipCastAndApplyEffects(sim, target)
			damage = append(damage, spell.SpellMetrics[target.UnitIndex].TotalDamage-before)
			draws = append(draws, twin.RandomFloat("Damage Roll"))
		}
		return damage, draws
	}
	base, r := casts(41121)
	copied, r2 := casts(1208411)
	for i := range r {
		if r[i] != r2[i] || base[i] <= 0 {
			t.Fatalf("cast %d: draws %v and %v, base damage %v", i, r[i], r2[i], base[i])
		}
		got, want := copied[i]/base[i], (1753+389*r[i])/(1530+340*r[i])
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("cast %d (r %.4f): the copy deals %.6f times the base, want %.6f (1753-2142 over 1530-1870)", i, r[i], got, want)
		} else {
			t.Logf("cast %d (r %.4f): %.2f over %.2f = %.6f", i, r[i], copied[i], base[i], got)
		}
	}
	if math.Abs(r[0]-r[1]) < 0.05 {
		t.Fatalf("draws %v too close to fix both ends", r)
	}
}
