package enhancement

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Savage and Hateful Gladiator's Totem of Indomitability (client data: 42593 -> 60544, 94 attack power for 6 s; 42606
// -> 60547, 106 for 6 s): Lava Lash gives the buff, as with the Deadly totem.
func TestWhitemaneIndomitabilityTotems(t *testing.T) {
	for _, c := range []struct {
		item  int32
		spell int32
		label string
	}{
		{42593, 60544, "Savage Aggression"},
		{42606, 60547, "Hateful Aggression"},
	} {
		rsr := whitemaneRequest(20)
		player := rsr.Raid.Parties[0].Players[0]
		items := append([]*proto.ItemSpec(nil), player.Equipment.Items...)
		items[proto.ItemSlot_ItemSlotRanged] = &proto.ItemSpec{Id: c.item}
		player.Equipment = &proto.EquipmentSpec{Items: items}
		player.Rotation = core.GetAplRotation("../../../ui/enhancement_shaman/apls", "default_ft").Rotation // casts Lava Lash

		env, _, _ := core.NewEnvironment(rsr.Raid, rsr.Encounter, false)
		enh := env.Raid.Parties[0].Players[0].(*EnhancementShaman)
		if enh.Ranged().ID != c.item {
			t.Fatalf("ranged slot holds %d, want %d", enh.Ranged().ID, c.item)
		}
		aura := enh.GetAuraByID(core.ActionID{SpellID: c.spell})
		if aura == nil || aura.Label != c.label || aura.Duration != 6*time.Second {
			t.Fatalf("item %d: aura %d missing or wrong: %+v", c.item, c.spell, aura)
		}

		result := core.RunRaidSim(rsr)
		if result.ErrorResult != "" {
			t.Fatal(result.ErrorResult)
		}
		var procs float64
		for _, a := range result.RaidMetrics.Parties[0].Players[0].Auras {
			if a.Id.GetSpellId() == c.spell {
				procs = a.ProcsAvg
			}
		}
		if procs < 5 {
			t.Errorf("item %d: %v buffs per fight from Lava Lash, want at least 5", c.item, procs)
		}
	}
}
