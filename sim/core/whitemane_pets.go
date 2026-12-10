package core

import (
	"strconv"

	"github.com/wowsims/wotlk/sim/core/proto"
)

// Pet switches of station mode (x37_switches.go loads them).
//
// FE_LOG_SCALE=1: the Greater Fire Elemental's damage per hit scaled to the combat log at equal owner spell power
// (shaman package, station Fire Elemental).
var FireElementalLogScale bool

// WOLF_AP_COEF=<x>: the Spirit Wolves' base share of the owner's attack power (default 0.31). Glyph of Feral Spirit
// adds 0.30 on top.
var WolfAPCoef = 0.31

func loadWolfAPCoef() float64 {
	if v, err := strconv.ParseFloat(StationEnv("WOLF_AP_COEF"), 64); err == nil {
		return v
	}
	return 0.31
}

func WolfAPShare(glyph bool) float64 {
	if glyph {
		return WolfAPCoef + 0.30
	}
	return WolfAPCoef
}

// stationWolfHaste: WOLF_HASTE replaces the factor of whichever melee-haste raid buff is up on the Spirit Wolves.
func stationWolfHaste(pet *Pet, raidBuffs *proto.RaidBuffs) bool {
	if !StationMode || !X37WolfHasteSet {
		return false
	}
	if raidBuffs.IcyTalons || raidBuffs.WindfuryTotem > 0 {
		pet.PseudoStats.MeleeSpeedMultiplier *= X37WolfHaste
	}
	return true
}
