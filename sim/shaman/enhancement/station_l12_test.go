package enhancement

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Station mode: Lava Surge only with Doomhammer 131004 (the copy the command-line sim knew); default: 315008 too.
func TestStationLavaSurgeDoomhammer(t *testing.T) {
	for _, station := range []bool{false, true} {
		if station {
			stationOn(t, nil)
		}
		rsr := whitemaneRequest(1)
		player := rsr.Raid.Parties[0].Players[0]
		items := append([]*proto.ItemSpec(nil), player.Equipment.Items...)
		items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: 315008}
		player.Equipment = &proto.EquipmentSpec{Items: items}
		enh := stationShaman2(t, rsr)
		if got := enh.GetAuraByID(core.ActionID{SpellID: 8251314}) != nil; got == station {
			t.Errorf("station mode %v: Lava Surge with Doomhammer 315008 %v, want %v", station, got, !station)
		}
	}
}
