package enhancement

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

// Station mode: the command-line Greater Fire Elemental. With FE_LOG_SCALE=1 each log factor is applied once (the
// default model has them built in; a second application would square them), with FE_LOG_CADENCE=1 the spells have no
// GCD and a 7 s cycle. Off: the default model.
func TestStationFireElementalModel(t *testing.T) {
	stationOn(t, map[string]string{"FE_LOG_SCALE": "1", "FE_LOG_CADENCE": "1", "FE_TIMING_FIX": "1"})
	fe := stationShaman(t).FireElemental
	checks := []struct {
		name      string
		got, want float64
	}{
		{"Fire Blast multiplier", fe.FireBlast.DamageMultiplier, 1.023},
		{"Fire Nova multiplier", fe.FireNova.DamageMultiplier, 1.034},
		{"melee multiplier", fe.AutoAttacks.MHConfig().DamageMultiplier, 0.929},
		{"swing speed", fe.AutoAttacks.MH().SwingSpeed, 2.1},
		{"Fire Blast mana", fe.FireBlast.DefaultCast.Cost, 276},
		{"Fire Nova mana", fe.FireNova.DefaultCast.Cost, 207},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("station: %s %v, want %v", c.name, c.got, c.want)
		}
	}
	if id := fe.FireBlast.ActionID.SpellID; id != 13339 {
		t.Errorf("station: Fire Blast id %d, want 13339", id)
	}
	if gcd, cd := fe.FireBlast.DefaultCast.GCD, fe.FireBlast.CD.Duration; gcd != 0 || cd != 7*time.Second {
		t.Errorf("station: Fire Blast GCD %s, cooldown %s; want 0, 7s", gcd, cd)
	}
	if cd := fe.FireNova.CD.Duration; cd != 5*time.Second {
		t.Errorf("station: Fire Nova cooldown %s, want 5s (7 s start to start minus the 2 s cast)", cd)
	}

	core.DisableStationMode()
	fe = stationShaman(t).FireElemental
	if id, m := fe.FireBlast.ActionID.SpellID, fe.FireBlast.DamageMultiplier; id != 57984 || m != 1.023 {
		t.Errorf("default: Fire Blast id %d multiplier %v, want 57984, 1.023", id, m)
	}
	if m := fe.AutoAttacks.MHConfig().DamageMultiplier; m != 0.929 {
		t.Errorf("default: melee multiplier %v, want 0.929", m)
	}
}
