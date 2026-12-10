package retribution

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

func TestWhitemaneArmataStrigoiProcRate(t *testing.T) {
	sim, ret := whitemaneRetSim(0, 130031)
	trigger := ret.GetAura("Armata Strigoi Trigger")
	souls := ret.GetAura("Armata Strigoi")
	strike := ret.GetSpell(core.ActionID{SpellID: 36735})
	if trigger == nil || souls == nil || strike == nil {
		t.Fatal("Armata Strigoi's trigger, Forgotten Soul stacks or extra attack are not registered")
	}
	speed := ret.AutoAttacks.MH().SwingSpeed
	if speed != 3.6 {
		t.Fatalf("setup: main-hand speed %.2f, want Armata Strigoi's 3.6", speed)
	}
	want := 2.5 * speed / 60

	target := sim.Encounter.TargetUnits[0]
	procs := 0
	hit := func(spell *core.Spell, outcome core.HitOutcome) bool {
		before := souls.GetStacks()
		trigger.OnSpellHitDealt(trigger, sim, spell, &core.SpellResult{Target: target, Outcome: outcome, Damage: 1})
		if souls.GetStacks() == before {
			return false
		}
		procs++
		return true
	}

	mhAuto := ret.AutoAttacks.MHAuto()
	for _, c := range []struct {
		name    string
		spell   *core.Spell
		outcome core.HitOutcome
		hits    int
		want    float64
	}{
		{"main-hand swing hit", mhAuto, core.OutcomeHit, 100_000, want},
		{"main-hand swing crit", mhAuto, core.OutcomeCrit, 100_000, want},
		{"main-hand swing glance", mhAuto, core.OutcomeGlance, 100_000, want},
		{"Crusader Strike hit", ret.CrusaderStrike, core.OutcomeHit, 100_000, want},
		{"Divine Storm hit", ret.DivineStorm, core.OutcomeHit, 100_000, want},
		{"main-hand swing miss", mhAuto, core.OutcomeMiss, 2000, 0},
		{"main-hand swing dodge", mhAuto, core.OutcomeDodge, 2000, 0},
		{"its own extra attack", strike, core.OutcomeHit, 2000, 0},
	} {
		got := 0
		for i := 0; i < c.hits; i++ {
			sim.CurrentTime += time.Second
			if hit(c.spell, c.outcome) {
				got++
			}
		}
		rate := float64(got) / float64(c.hits)
		if (c.want == 0 && got != 0) || (c.want > 0 && math.Abs(rate-c.want) > 0.005) {
			t.Errorf("%s: %d Forgotten Souls from %d, %.4f each, want %.4f (2.5 per minute at %.1f s)", c.name, got, c.hits, rate, c.want, speed)
		} else {
			t.Logf("%s: %d Forgotten Souls from %d, %.4f each", c.name, got, c.hits, rate)
		}
	}

	var at []time.Duration
	for i := 0; i < 30_000; i++ {
		sim.CurrentTime += 100 * time.Millisecond
		if hit(mhAuto, core.OutcomeHit) {
			at = append(at, sim.CurrentTime)
		}
	}
	minGap := time.Hour
	for i := 1; i < len(at); i++ {
		minGap = min(minGap, at[i]-at[i-1])
	}
	t.Logf("%d Forgotten Souls from 30000 hits 0.1 s apart, shortest gap %s", len(at), minGap)
	if len(at) < 100 || minGap != 500*time.Millisecond {
		t.Errorf("%d Forgotten Souls, shortest gap %s; want at least 100 and the 0.5 s internal cooldown", len(at), minGap)
	}

	strikes := int(strike.SpellMetrics[target.UnitIndex].Casts)
	if strikes != procs/4 || int(souls.GetStacks()) != procs%4 {
		t.Errorf("%d Forgotten Souls gave %d extra attacks and left %d stacks, want %d and %d (one attack per 4)", procs, strikes, souls.GetStacks(), procs/4, procs%4)
	} else {
		t.Logf("%d Forgotten Souls gave %d extra attacks and left %d stacks", procs, strikes, souls.GetStacks())
	}
}
