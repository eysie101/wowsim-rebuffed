package shaman

import "sync"

// X57ResetBlockState: called by the whitemane-enh driver before each block of -blocks. It re-arms this package's two
// print-once guards (whitemane_waits.go: the FE_EXPIRY_GUARD note, the WHITEMANE WAIT WARNING lines), so every block
// prints the lines a separate process prints. Nothing here enters a simulated value.
func X57ResetBlockState() {
	feGuardSaid = sync.Once{}
	waitWarned = map[string]bool{}
}
