package core

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

var stationRequired = []string{"PET_RESET_FIX", "SS_PHANTOM_FIX", "WOLF_LOG_MODEL", "WOLF_HASTE_BUFFS", "CASTPAUSE"}

// stationEnv clears every station switch (one exported in the shell must not change a test) and sets the five the
// loader requires.
func stationEnv(t *testing.T) {
	t.Helper()
	for _, k := range StationSwitchNames {
		t.Setenv(k, "")
	}
	for _, k := range stationRequired {
		t.Setenv(k, "1")
	}
}

// StationSwitchNames lists every switch name the station code reads (string literals in the files that read them).
func TestStationSwitchNamesComplete(t *testing.T) {
	listed := map[string]bool{}
	for _, k := range StationSwitchNames {
		listed[k] = true
	}
	name := regexp.MustCompile(`"([A-Z][A-Z0-9]*(?:_[A-Z0-9]+)+)"`)
	found := 0
	for _, f := range []string{"x37_switches.go", "reaction.go", "whitemane_pets.go",
		"../shaman/x37_switches.go", "../shaman/whitemane_waits.go", "../shaman/whitemane_lavasurge.go"} {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range name.FindAllStringSubmatch(string(src), -1) {
			found++
			if !listed[m[1]] {
				t.Errorf("%s reads %s, which StationSwitchNames does not list", f, m[1])
			}
		}
	}
	if found < 40 {
		t.Fatalf("only %d switch names found in the source; the scan is broken", found)
	}
}

// stationDefaults: the switch values the default mechanics need.
func stationDefaults() []any {
	return []any{ReactionDelay, GCDMin, X37OHDmgFactor, X37BerserkingPPM, X37FlurryDuration, X37FlurryDurationSet,
		X37WFOHAPDouble, X37FTProcChance, X37FTProcChanceSet, X43SSDmgMult, X43LSDmgMult, WolfAPCoef, GlanceWhitemane,
		FireElementalLogScale, X40FlameCapWhite1, X37ProcOverrides == nil, X37SpellDmgMult == nil, X37PetDmgMult == nil,
		X45StaticShockMode, X51CombatPotionMode, X49MoveSet, X55FEExpiryGuard, len(X37Errors)}
}

func TestSwitchesIgnoredWithoutStationMode(t *testing.T) {
	if StationMode {
		t.Fatal("station mode is on in a test")
	}
	before := stationDefaults()
	t.Setenv("REACTION_MS", "250")
	t.Setenv("CASTPAUSE", "1")
	t.Setenv("OH_DMG_FACTOR", "0.7")
	t.Setenv("FLURRY_DURATION", "5")
	if v := StationEnv("REACTION_MS"); v != "" {
		t.Fatalf("StationEnv read %q with station mode off", v)
	}
	DisableStationMode() // a loader run with the mode off reads nothing
	after := stationDefaults()
	for i := range before {
		if before[i] != after[i] {
			t.Errorf("value %d: %v before, %v after a loader run with station mode off", i, before[i], after[i])
		}
	}
	if ReactionDelay != 0 || X37OHDmgFactor != 0.5 || X37FlurryDuration != 15*time.Second || GCDMin != time.Second {
		t.Fatalf("defaults: reaction %s, off-hand factor %v, Flurry %s, GCD floor %s", ReactionDelay, X37OHDmgFactor, X37FlurryDuration, GCDMin)
	}
}

func TestStationModeReadsSwitches(t *testing.T) {
	defer DisableStationMode()
	stationEnv(t)
	t.Setenv("REACTION_MS", "250")
	t.Setenv("OH_DMG_FACTOR", "0.7")
	EnableStationMode()
	if len(X37Errors) != 0 {
		t.Fatalf("errors: %v", X37Errors)
	}
	if ReactionDelay != 250*time.Millisecond || X37OHDmgFactor != 0.7 {
		t.Fatalf("reaction %s, off-hand factor %v; want 250ms, 0.7", ReactionDelay, X37OHDmgFactor)
	}
	if X37FlurryDuration != NeverExpires {
		t.Fatalf("Flurry %s with FLURRY_DURATION unset in station mode, want never", X37FlurryDuration)
	}
}

func TestLoaderRefusesRemovedOffPaths(t *testing.T) {
	defer DisableStationMode()
	stationEnv(t)
	t.Setenv("PET_RESET_FIX", "0")
	t.Setenv("CASTPAUSE", "")
	EnableStationMode()
	got := strings.Join(X37Errors, "\n")
	for _, k := range []string{"PET_RESET_FIX", "CASTPAUSE"} {
		if !strings.Contains(got, k+" must be 1") {
			t.Errorf("no refusal for %s; errors:\n%s", k, got)
		}
	}
	if len(X37Errors) != 2 {
		t.Errorf("%d errors, want 2:\n%s", len(X37Errors), got)
	}
}
