package core

// stationFlameCapProc is the Flame Cap proc rule of station mode, as the command-line sim had it: FLAMECAP_PROC=white1
// procs on every landed white melee swing and on nothing else; unset, a landed melee or ranged hit procs with 18.5 %.
func stationFlameCapProc(flameCapProc *Spell, sim *Simulation, spell *Spell, result *SpellResult) {
	if X40FlameCapWhite1 {
		if result.Landed() && spell.ProcMask.Matches(ProcMaskMeleeWhiteHit) {
			flameCapProc.Cast(sim, result.Target)
		}
		return
	}
	if !result.Landed() || !spell.ProcMask.Matches(ProcMaskMeleeOrRanged) {
		return
	}
	if sim.RandomFloat("Flame Cap Melee") > 0.185 {
		return
	}
	flameCapProc.Cast(sim, result.Target)
}
