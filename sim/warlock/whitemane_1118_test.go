package warlock

import (
	"strings"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Whitemane changelog 2026-11-18: "Decimation procs on the hit that takes the target below 35% health."
// In a health-based fight the sim enters its 35 % phase only at the next time step after that hit, so the
// crossing hit itself must arm Decimation.

const decimationTestHealth = 1_000_000.0

func whitemaneDemoSim(useHealth bool) (*core.Simulation, *Warlock) {
	target := core.NewDefaultTarget()
	target.Stats[stats.Health] = decimationTestHealth
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(
			&proto.Player{
				Name:          "Lock",
				Race:          proto.Race_RaceOrc,
				Class:         proto.Class_ClassWarlock,
				Equipment:     core.GetGearSet("../../ui/warlock/gear_sets", "p4_demo").GearSet,
				TalentsString: DemonologyTalents,
				Glyphs:        DemonologyGlyphs,
				Consumes:      FullConsumes,
				Spec:          DefaultDemonologyWarlock,
				Buffs:         core.FullIndividualBuffs,
				Rotation:      core.GetAplRotation("../../ui/warlock/apls", "demo").Rotation,
			},
			core.FullPartyBuffs,
			core.FullRaidBuffs,
			core.FullDebuffs),
		Encounter: &proto.Encounter{
			Duration:             180,
			ExecuteProportion_20: 0.2,
			ExecuteProportion_25: 0.25,
			ExecuteProportion_35: 0.35,
			UseHealth:            useHealth,
			Targets:              []*proto.Target{target},
		},
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1, IsTest: true},
	})
	return sim, sim.Raid.Parties[0].Players[0].(*Warlock)
}

func TestWhitemaneDecimationCrossingHit(t *testing.T) {
	type hit struct {
		spell   string
		damage  float64
		outcome core.HitOutcome
		want    bool // Decimation active right after this hit
	}
	threshold := 0.65 * decimationTestHealth
	cases := []struct {
		name string
		hits []hit
	}{
		{"Shadow Bolt below the line, then the crossing one", []hit{
			{"sb", threshold - 10_000, core.OutcomeHit, false},
			{"sb", 20_000, core.OutcomeHit, true}}},
		{"crossing crit", []hit{{"sb", threshold + 1, core.OutcomeCrit, true}}},
		{"Incinerate crossing", []hit{{"inc", threshold + 1, core.OutcomeHit, true}}},
		{"Soul Fire crossing", []hit{{"sf", threshold + 1, core.OutcomeHit, true}}},
		{"exactly 35 % left counts like the sim's own 35 % phase", []hit{{"sb", threshold, core.OutcomeHit, true}}},
		{"just above 35 % left", []hit{{"sb", threshold - 1, core.OutcomeHit, false}}},
		{"Immolate crosses, Shadow Bolt next", []hit{
			{"imm", threshold + 1, core.OutcomeHit, false},
			{"sb", 1, core.OutcomeHit, true}}},
		{"below the line, the Shadow Bolt misses", []hit{
			{"imm", threshold + 1, core.OutcomeHit, false},
			{"sb", 0, core.OutcomeMiss, false}}},
	}
	for _, c := range cases {
		sim, lock := whitemaneDemoSim(true)
		if lock.DecimationAura == nil {
			t.Fatal("setup: the Demonology talents carry no Decimation")
		}
		sim.Reset()
		if sim.Encounter.EndFightAtHealth != decimationTestHealth || sim.IsExecutePhase35() {
			t.Fatalf("setup: health %.0f, 35 %% phase %v; want %.0f and false", sim.Encounter.EndFightAtHealth, sim.IsExecutePhase35(), decimationTestHealth)
		}
		spells := map[string]*core.Spell{"sb": lock.ShadowBolt, "inc": lock.Incinerate, "sf": lock.SoulFire, "imm": lock.Immolate}
		target := sim.Encounter.TargetUnits[0]
		for i, h := range c.hits {
			result := spells[h.spell].NewResult(target)
			result.Damage = h.damage
			result.Outcome = h.outcome
			spells[h.spell].DealDamage(sim, result)
			if got := lock.DecimationAura.IsActive(); got != h.want {
				t.Errorf("%s, hit %d (%s, %.0f damage, %.0f taken): Decimation active %v, want %v",
					c.name, i+1, h.spell, h.damage, sim.Encounter.DamageTaken, got, h.want)
			}
		}
	}
}

// Without health the 35 % line is a moment (ExecuteProportion_35 of the duration); the first qualifying hit after it
// arms Decimation, as before the change.
func TestWhitemaneDecimationDurationFight(t *testing.T) {
	sim, lock := whitemaneDemoSim(false)
	gain := core.ActionID{SpellID: 63167}
	prefix := lock.LogLabel() + " "
	var gains []time.Duration
	sim.Log = func(message string, vals ...interface{}) {
		if strings.HasPrefix(message, prefix+"Aura gained") && len(vals) > 0 && vals[0] == gain {
			gains = append(gains, sim.CurrentTime)
		}
	}
	sim.Reset()
	sim.PrePull()
	for !sim.Step() {
	}
	sim.Cleanup()

	line := time.Duration(0.65 * float64(sim.Duration))
	if len(gains) == 0 {
		t.Fatalf("Decimation never gained in a %s fight", sim.Duration)
	}
	if gains[0] < line {
		t.Errorf("first Decimation at %s, before the 35 %% line at %s", gains[0], line)
	}
	if gains[0] > line+5*time.Second {
		t.Errorf("first Decimation at %s, more than 5 s after the 35 %% line at %s", gains[0], line)
	}
	t.Logf("%d Decimation gains, first at %s, line at %s", len(gains), gains[0], line)
}
