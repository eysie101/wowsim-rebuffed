package core

// X57ResetBlockState: the whitemane-enh driver's -blocks mode runs several sims in one process and calls this before
// each block, so the block starts from the state a fresh process has after its start-up. In this package the only
// state a sim writes that outlives it is the usage registry of the list switches (X37MarkUsed), which only the exit
// check X37Unused reads; it is cleared here. Nothing here enters a simulated value.
func X57ResetBlockState() {
	x37Mu.Lock()
	x37Used = map[string]bool{}
	x37Mu.Unlock()
}
