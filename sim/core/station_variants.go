package core

import "fmt"

// Station switches may name an upgraded copy of an item (a variant record: its own id, the effect of another item).
// The command-line sim registered such a copy's effect under its own ids; here the copy carries the effect item's
// effect, so the switch entries are read as the effect item's.

// StationAuraAlias: the buff spell of an upgraded copy -> the buff spell of its effect item.
var StationAuraAlias = map[int32]int32{
	9250742: 60494, // Dying Curse, upgrade stage 1 (1400485 -> 40255)
}

// StationEffectItem: the effect item of a variant record, else the id itself.
func StationEffectItem(id int32) int32 {
	if item, ok := ItemsByID[id]; ok && item.VariantID == id && item.ID != id {
		return item.ID
	}
	return id
}

func stationTranslateOverrides(in map[int32]*x37ProcOverride) map[int32]*x37ProcOverride {
	if in == nil {
		return nil
	}
	out := make(map[int32]*x37ProcOverride, len(in))
	for id, o := range in {
		to := StationEffectItem(id)
		if to != id {
			StationTranslations = append(StationTranslations, fmt.Sprintf("PROC_OVERRIDE item %d -> %d", id, to))
		}
		if out[to] != nil {
			x37Fail("PROC_OVERRIDE", fmt.Sprint(id), fmt.Sprintf("item %d and its effect item %d both named", id, to))
			continue
		}
		out[to] = o
	}
	return out
}
