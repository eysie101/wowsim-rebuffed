package enhancement

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

var stationCastLine = regexp.MustCompile(`^\[(-?\d+\.\d+)\] \[Enha \(#1\)\] (?:Casting (\{[^}]*\}) \(Cost = [^,]*, Cast Time = ([^,]*),|Completed cast (\{[^}]*\}))`)

// swingsBeforeCompletion counts hardcast completions that the log shows after a melee swing or a Flametongue proc of
// the same instant.
func swingsBeforeCompletion(t *testing.T, logs string) (count, hardcasts int) {
	pending := map[string]bool{}
	stamp, swung, previous := "", false, 1e9
	for _, line := range strings.Split(logs, "\n") {
		m := stationCastLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		at, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			t.Fatal(err)
		}
		if at < previous-1 {
			pending = map[string]bool{}
		}
		previous = at
		if m[1] != stamp {
			stamp, swung = m[1], false
		}
		if m[2] != "" {
			d, err := time.ParseDuration(m[3])
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case d > 0:
				pending[m[2]] = true
				hardcasts++
			case strings.HasPrefix(m[2], "{OtherID: 3, ") || m[2] == "{SpellID: 58790}" || m[2] == "{SpellID: 58789}":
				swung = true
			}
			continue
		}
		if pending[m[4]] {
			delete(pending, m[4])
			if swung {
				count++
			}
		}
	}
	return count, hardcasts
}

// Station mode: a hardcast that ends in the same instant as a due swing completes after the swing (the command-line
// order); default: the swing completes the cast first.
func TestStationSwingAndCastEnd(t *testing.T) {
	run := func() (int, int) {
		rsr := whitemaneRequest(5)
		rsr.SimOptions.RandomSeed = 31
		rsr.SimOptions.Debug = true
		result := core.RunRaidSim(rsr)
		if result.ErrorResult != "" {
			t.Fatal(result.ErrorResult)
		}
		return swingsBeforeCompletion(t, result.Logs)
	}
	off, nOff := run()
	stationOn(t, nil)
	on, nOn := run()
	t.Logf("hardcasts completed after a swing of their last instant: default %d of %d, station mode %d of %d", off, nOff, on, nOn)
	if nOff < 100 || nOn < 100 || off != 0 || on == 0 {
		t.Fatalf("completions after a swing of the same instant: default %d of %d, station mode %d of %d; want 0 and more than 0", off, nOff, on, nOn)
	}
}
