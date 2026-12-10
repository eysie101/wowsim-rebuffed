// itemeffects (2026-10-14): prints, for each item id read from a file (one per line), whether this sim build has a
// registered item effect for it (core.HasItemEffect) - the same packages as whitemane-enh are linked, so every effect
// the BIS search can use is registered. Usage: itemeffects <ids file>
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	_ "github.com/wowsims/wotlk/sim/common"
	"github.com/wowsims/wotlk/sim/core"
	_ "github.com/wowsims/wotlk/sim/shaman/enhancement"
)

func main() {
	core.EnableStationMode() // the same packages and mode as whitemane-enh
	f, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		s := strings.TrimSpace(sc.Text())
		if s == "" {
			continue
		}
		id, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%d %v\n", id, core.HasItemEffect(int32(id)))
	}
}
