package shaman

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

const (
	fireElementalNovaCycleMin = 8.0
	fireElementalNovaCycleMax = 10.0
)

type FireElemental struct {
	core.Pet

	FireBlast *core.Spell
	FireNova  *core.Spell

	FireShieldAura *core.Aura

	shamanOwner *Shaman

	nextNovaAt   time.Duration
	blastPending bool

	summonedAt time.Duration // station mode: FE_FIRST_NOVA_DELAY counts from here (fire_elemental_station.go)
}

func (shaman *Shaman) NewFireElemental(bonusSpellPower float64) *FireElemental {
	fireElemental := &FireElemental{
		Pet:         core.NewPet("Greater Fire Elemental", &shaman.Character, fireElementalPetBaseStats, shaman.fireElementalStatInheritance(), false, true),
		shamanOwner: shaman,
	}
	fireElemental.EnableManaBar()
	fireElemental.EnableAutoAttacks(fireElemental, core.AutoAttackOptions{
		MainHand: core.Weapon{
			BaseDamageMin:  1,  // Estimated from base AP
			BaseDamageMax:  23, // Estimated from base AP
			SwingSpeed:     core.TernaryFloat64(core.StationMode && !FireElementalLogCadence, 2, 2.1),
			CritMultiplier: 2, // Pretty sure this is right.
			SpellSchool:    core.SpellSchoolFire,
		},
		AutoSwingMelee: true,
	})
	fireElemental.AddStatDependency(stats.Intellect, stats.SpellCrit, core.CritRatingPerCritChance/212)
	if !core.StationMode || core.FireElementalLogScale {
		fireElemental.AutoAttacks.MHConfig().DamageMultiplier *= 0.929
	}

	if bonusSpellPower > 0 {
		fireElemental.AddStat(stats.SpellPower, float64(bonusSpellPower)*0.5218)
		fireElemental.AddStat(stats.AttackPower, float64(bonusSpellPower)*4.45)
	}
	if core.StationMode {
		fireElemental.stationFireElementalSetup(shaman)
	}

	fireElemental.OnPetEnable = fireElemental.enable
	fireElemental.OnPetDisable = fireElemental.disable

	shaman.AddPet(fireElemental)

	return fireElemental
}

func (fireElemental *FireElemental) enable(sim *core.Simulation) {
	if core.StationMode {
		fireElemental.stationEnable(sim)
		return
	}
	fireElemental.FireShieldAura.Activate(sim)
	fireElemental.nextNovaAt = sim.CurrentTime + fireElemental.novaCycle(sim)
	fireElemental.blastPending = false
}

func (fireElemental *FireElemental) novaCycle(sim *core.Simulation) time.Duration {
	return core.DurationFromSeconds(sim.RollWithLabel(fireElementalNovaCycleMin, fireElementalNovaCycleMax, "Fire Nova Cycle"))
}

func (fireElemental *FireElemental) disable(sim *core.Simulation) {
	fireElemental.FireShieldAura.Deactivate(sim)
}

func (fireElemental *FireElemental) GetPet() *core.Pet {
	return &fireElemental.Pet
}

func (fireElemental *FireElemental) Initialize() {
	if core.StationMode {
		fireElemental.stationRegisterFireBlast()
		fireElemental.stationRegisterFireNova()
		fireElemental.stationRegisterFireShieldAura()
		return
	}

	fireElemental.registerFireBlast()
	fireElemental.registerFireNova()
	fireElemental.registerFireShieldAura()
}

func (fireElemental *FireElemental) Reset(_ *core.Simulation) {
	fireElemental.nextNovaAt = 0
	fireElemental.blastPending = false
}

func (fireElemental *FireElemental) ExecuteCustomRotation(sim *core.Simulation) {
	if core.StationMode {
		fireElemental.stationExecuteCustomRotation(sim)
		return
	}
	target := fireElemental.CurrentTarget

	if fireElemental.blastPending && fireElemental.TryCast(sim, target, fireElemental.FireBlast) {
		fireElemental.blastPending = false
		return
	}

	if sim.CurrentTime >= fireElemental.nextNovaAt {
		if fireElemental.TryCast(sim, target, fireElemental.FireNova) {
			fireElemental.nextNovaAt += fireElemental.novaCycle(sim)
			fireElemental.blastPending = true
			return
		}
		fireElemental.WaitUntil(sim, sim.CurrentTime+time.Millisecond*100)
		return
	}

	if fireElemental.GCD.IsReady(sim) {
		fireElemental.WaitUntil(sim, fireElemental.nextNovaAt)
	}
}

func (fireElemental *FireElemental) TryCast(sim *core.Simulation, target *core.Unit, spell *core.Spell) bool {
	if !spell.Cast(sim, target) {
		return false
	}
	if spell.CurCast.CastTime == 0 {
		return true
	}
	fireElemental.AutoAttacks.StopMeleeUntil(sim, sim.CurrentTime+spell.CurCast.CastTime, false)
	return true
}

var fireElementalPetBaseStats = stats.Stats{
	stats.Mana:        1789,
	stats.Health:      994,
	stats.Intellect:   147,
	stats.Stamina:     327,
	stats.SpellPower:  0,    //Estimated
	stats.AttackPower: 1303, //Estimated

	// TODO : Log digging and my own samples this seems to be around the 5% mark.
	stats.MeleeCrit: (5 + 1.8) * core.CritRatingPerCritChance,
	stats.SpellCrit: 2.61 * core.CritRatingPerCritChance,
}

func (shaman *Shaman) fireElementalStatInheritance() core.PetStatInheritance {
	return func(ownerStats stats.Stats) stats.Stats {
		ownerSpellHitChance := math.Floor(ownerStats[stats.SpellHit] / core.SpellHitRatingPerHitChance)
		spellHitRatingFromOwner := ownerSpellHitChance * core.SpellHitRatingPerHitChance

		ownerHitChance := ownerStats[stats.MeleeHit] / core.MeleeHitRatingPerHitChance
		hitRatingFromOwner := math.Floor(ownerHitChance) * core.MeleeHitRatingPerHitChance
		return stats.Stats{
			stats.Stamina:     ownerStats[stats.Stamina] * 0.75,
			stats.Intellect:   ownerStats[stats.Intellect] * 0.30,
			stats.SpellPower:  ownerStats[stats.SpellPower] * 0.4970,
			stats.AttackPower: ownerStats[stats.SpellPower] * 4.2381,

			// TODO tested useing pre-patch lvl 70 stats need to confirm in WOTLK at 80.
			stats.MeleeHit: hitRatingFromOwner,
			stats.SpellHit: spellHitRatingFromOwner,

			/*
				TODO working on figuring this out, getting close need more trials. will need to remove specific buffs,
				ie does not gain the benefit from draenei buff.
			*/
			stats.Expertise: math.Floor(spellHitRatingFromOwner * 0.79),
		}
	}
}
