package core

import (
	"os"
	"path/filepath"
	"testing"
)

// A station switch entry that names an upgraded copy is read as its effect item's (the copy carries that effect).
func TestStationVariantTranslation(t *testing.T) {
	defer DisableStationMode()
	stationEnv(t)
	t.Setenv("PROC_OVERRIDE", "1400485:maskadd=WeaponProc|Empty")
	EnableStationMode()
	if len(X37Errors) != 0 {
		t.Fatalf("errors: %v", X37Errors)
	}
	if StationEffectItem(1400485) != 40255 {
		t.Fatalf("effect item of 1400485: %d, want 40255", StationEffectItem(1400485))
	}
	o := X37ProcOverrides[40255]
	if o == nil || X37ProcOverrides[1400485] != nil {
		t.Fatalf("PROC_OVERRIDE for 1400485 not read as 40255's: %v", X37ProcOverrides)
	}
	config := ProcTrigger{ActionID: ActionID{ItemID: 40255}, ProcMask: ProcMaskSpellOrProc}
	x37ApplyProcOverride(&config)
	if config.ProcMask != ProcMaskSpellOrProc|ProcMaskWeaponProc|ProcMaskEmpty {
		t.Fatalf("mask %v after the override", config.ProcMask)
	}
	if u := X37Unused(); len(u) != 0 {
		t.Fatalf("the override counts as unused: %v", u)
	}
}

// LoadItemOverrides replaces the stats of an upgraded copy but keeps its effect item, variant id and effect scale.
func TestItemOverridesKeepVariant(t *testing.T) {
	old, ok := ItemsByID[1206830]
	if !ok || old.VariantID != 1206830 {
		t.Fatalf("1206830 is not a variant record in the database: %+v", old)
	}
	defer func() { ItemsByID[1206830] = old }()
	path := filepath.Join(t.TempDir(), "overrides.json")
	if err := os.WriteFile(path, []byte(`{"items":[{"id":1206830,"type":12,"stats":[0,0,0,0,0,0,0,85]}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	replaced, unknown, err := LoadItemOverrides(path)
	if err != nil || len(replaced) != 1 || len(unknown) != 0 {
		t.Fatalf("replaced %v unknown %v err %v", replaced, unknown, err)
	}
	got := ItemsByID[1206830]
	if got.ID != old.ID || got.VariantID != 1206830 || got.EffectScale != old.EffectScale {
		t.Fatalf("after the override: ID %d VariantID %d EffectScale %v; want %d, 1206830, %v", got.ID, got.VariantID, got.EffectScale, old.ID, old.EffectScale)
	}
}
