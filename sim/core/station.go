package core

import (
	"os"
	"time"
)

// StationMode is the run mode of the command-line drivers in cmd/whitemane-enh and cmd/itemeffects. It is off in every
// other binary, in every test and in the web site: then no switch is read from the environment and every mechanic is
// the default one. A driver switches it on with EnableStationMode as its first statement.
var StationMode bool

var stationLoaders []func()

// RegisterStationLoader adds a function that EnableStationMode runs after the core switches are loaded (class packages
// read their own switches this way).
func RegisterStationLoader(f func()) {
	stationLoaders = append(stationLoaders, f)
}

// EnableStationMode switches station mode on and reads every switch once. A malformed value, or a removed off path, is
// collected in X37Errors; the driver prints them and exits before any sim.
func EnableStationMode() {
	if StationMode {
		return
	}
	StationMode = true
	LoadStationSwitches()
	for _, f := range stationLoaders {
		f()
	}
}

// DisableStationMode switches station mode off and puts every switch back to its default mechanic (tests that enable
// station mode call it when they end).
func DisableStationMode() {
	StationMode = false
	LoadStationSwitches()
	for _, f := range stationLoaders {
		f()
	}
	// with the mode off every read is empty; the loader's station defaults that differ from the default mechanics:
	X37FlurryDuration, X37FlurryDurationSet = time.Second*15, false
	X37Errors, StationTranslations = nil, nil
	x37Mu.Lock()
	x37Want, x37Used = map[string]bool{}, map[string]bool{}
	x37Mu.Unlock()
}

// StationSwitchNames: every environment variable that station mode reads (the core and class loaders, the shaman's
// wait lists). Tests clear them all before they enable station mode, so a switch exported in the shell cannot change
// a test; station_test.go checks the list against the source.
var StationSwitchNames = []string{
	"BERSERKING_PPM", "BF_FOR", "BLACKMAGIC_MASK_ADD", "CASTPAUSE", "CAST_SWING_RESET", "COMBAT_POTION", "ED_MASK",
	"ED_SPELL_CRIT", "FE_CYCLE_MS", "FE_EXPIRY_GUARD", "FE_FIRST_NOVA_DELAY", "FE_HIT", "FE_ICD_EXT", "FE_LOG_CADENCE",
	"FE_LOG_SCALE", "FE_NOVA_CYCLE", "FE_PROCS", "FE_PROCS_MODE", "FE_SPELL_MISS", "FE_TIMING_FIX", "FE_TOTEM_GCD",
	"FE_WAIT", "FLAMECAP_PROC", "FLAMECAP_SS", "FLURRY_DURATION", "FS_PROCS", "FS_PROCS_MODE", "FS_WAIT",
	"FT_ICD_PER_HAND", "FT_PROC_CHANCE", "GCD_MIN", "GIFT_OF_ARTHAS_SCHOOLS", "GLANCE_CHANCE", "GLANCE_WHITEMANE",
	"GLOVES_PROCS", "GLOVES_PROCS_MODE", "GLOVES_WAIT", "LAVA_SURGE_DUR", "LS_DMG_MULT", "LW_CLIENT_MASK", "MOVE_WINDOWS",
	"MQ_SHARE", "MW_PPM", "OH_DMG_FACTOR", "PET_DMG_MULT", "PET_RESET_FIX", "PROC_OVERRIDE", "REACTION_MS",
	"SEARING_FIRST", "SEARING_TICK", "SPELL_DMG_MULT", "SR_GCD_HASTED", "SS_CD", "SS_DMG_MULT", "SS_PHANTOM_FIX",
	"STATIC_SHOCK_CHANCE", "STATIC_SHOCK_MODE", "SUNDIAL_ICD_PULL", "TOW_GLYPH_TALENT", "UR_PROC", "WF_ICD",
	"WF_OH_AP_DOUBLE", "WHITEMANE", "WOLF_AP_COEF", "WOLF_BASE_AP", "WOLF_HASTE", "WOLF_HASTE_BUFFS", "WOLF_LOG_MODEL",
	"WOLF_SNAPSHOT",
}

// StationEnv returns the environment variable key in station mode and "" otherwise.
func StationEnv(key string) string {
	if !StationMode {
		return ""
	}
	return os.Getenv(key)
}
