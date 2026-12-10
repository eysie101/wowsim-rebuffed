package core

// Item files of the command-line drivers: a db.json-style file {"items": [...]} (UIItem records) is added to the sim
// database, or replaces records of it. Stock ids already in the database are never added again, so a run without the
// flag - or with a file holding only known ids - is byte-identical to before. Effects (procs, uses) are not part of
// the file; an item without effect code is simmed with its stats only.

import (
	"fmt"
	"os"

	"github.com/wowsims/wotlk/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
)

// LoadExtraItems returns the ids added and the ids skipped because the database already has them.
func LoadExtraItems(path string) (added []int32, skipped []int32, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	ui := &proto.UIDatabase{}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(data, ui); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	simDB := &proto.SimDatabase{}
	for _, item := range ui.Items {
		if _, ok := ItemsByID[item.Id]; ok {
			skipped = append(skipped, item.Id)
			continue
		}
		simDB.Items = append(simDB.Items, &proto.SimItem{
			Id:               item.Id,
			Name:             item.Name,
			Type:             item.Type,
			ArmorType:        item.ArmorType,
			WeaponType:       item.WeaponType,
			HandType:         item.HandType,
			RangedWeaponType: item.RangedWeaponType,
			Stats:            item.Stats,
			GemSockets:       item.GemSockets,
			SocketBonus:      item.SocketBonus,
			WeaponDamageMin:  item.WeaponDamageMin,
			WeaponDamageMax:  item.WeaponDamageMax,
			WeaponSpeed:      item.WeaponSpeed,
			SetName:          item.SetName,
		})
		added = append(added, item.Id)
	}
	addToDatabase(simDB)
	return added, skipped, nil
}

// LoadItemOverrides replaces items of the database with the records of a db.json-style file (a client-data
// correction: item level, stats, weapon damage, sockets). Only ids already in the database are replaced (an unknown
// id is reported, not added - adding is LoadExtraItems' job). A variant record keeps its effect item, variant id and
// effect scale: the file carries stats, not effects. Returns replaced and unknown ids.
func LoadItemOverrides(path string) (replaced []int32, unknown []int32, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	ui := &proto.UIDatabase{}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(data, ui); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, item := range ui.Items {
		old, ok := ItemsByID[item.Id]
		if !ok {
			unknown = append(unknown, item.Id)
			continue
		}
		setName := item.SetName
		if setName == "" {
			setName = old.SetName
		}
		next := ItemFromProto(&proto.SimItem{
			Id:               item.Id,
			Name:             old.Name,
			Type:             item.Type,
			ArmorType:        item.ArmorType,
			WeaponType:       item.WeaponType,
			HandType:         item.HandType,
			RangedWeaponType: item.RangedWeaponType,
			Stats:            item.Stats,
			GemSockets:       item.GemSockets,
			SocketBonus:      item.SocketBonus,
			WeaponDamageMin:  item.WeaponDamageMin,
			WeaponDamageMax:  item.WeaponDamageMax,
			WeaponSpeed:      item.WeaponSpeed,
			SetName:          setName,
		})
		next.ID, next.VariantID, next.EffectScale = old.ID, old.VariantID, old.EffectScale
		ItemsByID[item.Id] = next
		replaced = append(replaced, item.Id)
	}
	return replaced, unknown, nil
}

// LoadEnchantOverrides replaces enchant stats with the "enchants" records of the same file (client values from
// SpellItemEnchantment.dbc). Matched by effectId; only ids already in the database are replaced (unknown ids
// reported). Enchant effects (procs) are keyed by effectId and stay untouched. A file without "enchants" changes
// nothing.
func LoadEnchantOverrides(path string) (replaced []int32, unknown []int32, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	ui := &proto.UIDatabase{}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(data, ui); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, e := range ui.Enchants {
		if _, ok := EnchantsByEffectID[e.EffectId]; !ok {
			unknown = append(unknown, e.EffectId)
			continue
		}
		EnchantsByEffectID[e.EffectId] = EnchantFromProto(&proto.SimEnchant{EffectId: e.EffectId, Stats: e.Stats})
		replaced = append(replaced, e.EffectId)
	}
	return replaced, unknown, nil
}
