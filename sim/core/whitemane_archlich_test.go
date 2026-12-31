package core

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core/stats"
)

// Archlich Seal (Whitemane 2026-12-03): each upgrade stage of a Naxxramas, Sartharion or Malygos Heroic trinket
// or relic is its base item at a higher amount. The database links stage n of a base to that base with an effect
// scale, and the sim's scaled base amount must equal the stage's own amount. Amounts: client Spell.dbc 2026-12-03.
func TestWhitemaneArchlichSealEffectAmounts(t *testing.T) {
	rows := []struct {
		name   string
		base   int32
		stage1 int32
		amount float64
		stages [5]float64
	}{
		{"Totem of Misery", 39728, 1400095, -79, [5]float64{-83, -88, -95, -100, -107}},
		{"Idol of Worship", 39757, 1400140, 21, [5]float64{22, 24, 25, 27, 28}},
		{"Libram of Radiance", 40191, 1400300, 105, [5]float64{111, 118, 126, 133, 142}},
		{"Sigil of Awareness", 40207, 1400360, 420, [5]float64{444, 470, 503, 532, 568}},
		{"Dying Curse", 40255, 1400485, 765, [5]float64{808, 857, 916, 970, 1034}},
		{"Grim Toll", 40256, 1400490, 612, [5]float64{646, 685, 733, 776, 827}},
		{"Defender's Code", 40257, 1400495, 455, [5]float64{481, 509, 545, 577, 615}},
		{"Forethought Talisman", 40258, 1400500, 893, [5]float64{943, 1000, 1069, 1132, 1207}},
		{"Totem of Hex", 40267, 1400545, 165, [5]float64{174, 185, 198, 209, 223}},
		{"Libram of Tolerance", 40268, 1400550, 141, [5]float64{149, 158, 169, 179, 191}},
		{"Idol of the Shooting Star", 40321, 1400745, 165, [5]float64{174, 185, 198, 209, 223}},
		{"Totem of Dueling", 40322, 1400750, 60, [5]float64{63, 67, 72, 76, 81}},
		{"Libram of Resurgence", 40337, 1400825, 141, [5]float64{149, 158, 169, 179, 191}},
		{"Idol of Awakening", 40342, 1400850, -106, [5]float64{-112, -119, -127, -134, -143}},
		{"Bandit's Insignia", 40371, 1400945, 2256, [5]float64{2383, 2526, 2701, 2860, 3050}},
		{"Bandit's Insignia", 40371, 1400945, 1504, [5]float64{1589, 1684, 1801, 1906, 2034}},
		{"Rune of Repulsion", 40372, 1400950, 375, [5]float64{396, 420, 449, 475, 507}},
		{"Extract of Necromantic Power", 40373, 1400955, 1312, [5]float64{1386, 1469, 1571, 1663, 1774}},
		{"Extract of Necromantic Power", 40373, 1400955, 788, [5]float64{832, 882, 943, 999, 1065}},
		{"Soul of the Dead", 40382, 1401000, 900, [5]float64{951, 1008, 1077, 1141, 1217}},
		{"Fury of the Five Flights", 40431, 1402000, 16, [5]float64{17, 18, 19, 20, 22}},
		{"Illustration of the Dragon Soul", 40432, 1402005, 20, [5]float64{21, 22, 24, 25, 27}},
		{"Mark of Norgannon", 40531, 1402095, 491, [5]float64{518, 549, 586, 619, 659}},
	}
	for _, r := range rows {
		for s, want := range r.stages {
			id := r.stage1 + int32(s)
			item, ok := ItemsByID[id]
			if !ok {
				t.Errorf("%s stage %d (%d): not in the database", r.name, s+1, id)
				continue
			}
			if item.ID != r.base || item.RealID() != id {
				t.Errorf("%s stage %d (%d): effect of item %d, want the base %d", r.name, s+1, id, item.ID, r.base)
			}
			if got := item.ScaleEffect(r.amount); got != want {
				t.Errorf("%s stage %d (%d): %v scaled by %v = %v, want %v", r.name, s+1, id, r.amount, item.EffectScale, got, want)
			}
		}
	}
	t.Logf("%d base amounts checked at 5 stages each", len(rows))
}

// An upgrade stage has every stat of its base item. Until 2026-12-29 the server sent the stages of Chestguard of
// the Recluse without attack power.
func TestWhitemaneUpgradeStats(t *testing.T) {
	checked := 0
	for id, item := range ItemsByID {
		if id < 1400000 || id >= 1500000 || item.ID == item.RealID() {
			continue
		}
		base, ok := ItemsByID[item.ID]
		if !ok || base.Name != item.Name {
			continue
		}
		checked++
		for stat, v := range base.Stats {
			if v != 0 && item.Stats[stat] == 0 {
				t.Errorf("%s (%d): no stat %d, its base item %d has %v", item.Name, id, stat, item.ID, v)
			}
		}
	}
	if checked < 1700 {
		t.Errorf("only %d upgrade stages checked", checked)
	}
	for i, want := range [5]float64{246, 260, 277, 293, 313} {
		id := int32(1402105 + i)
		if got := ItemsByID[id].Stats[stats.AttackPower]; got != want {
			t.Errorf("Chestguard of the Recluse stage %d (%d): %v attack power, want %v", i+1, id, got, want)
		}
		if got := ItemsByID[id].Stats[stats.RangedAttackPower]; got != want {
			t.Errorf("Chestguard of the Recluse stage %d (%d): %v ranged attack power, want %v", i+1, id, got, want)
		}
	}
	t.Logf("%d upgrade stages checked", checked)
}
