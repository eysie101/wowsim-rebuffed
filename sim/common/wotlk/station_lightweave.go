package wotlk

import "github.com/wowsims/wotlk/sim/core"

// stationLightweaveTrigger: in station mode Lightweave Embroidery rolls on every landed result, as the command-line
// sim had it, unless LW_CLIENT_MASK=1 asks for the client's trigger set (lightweaveTrigger).
func stationLightweaveTrigger(spell *core.Spell) bool {
	if core.StationMode && !core.X50LWClientMask {
		return true
	}
	return lightweaveTrigger(spell)
}
