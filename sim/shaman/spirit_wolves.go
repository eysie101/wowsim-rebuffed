package shaman

import (
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

type SpiritWolf struct {
	core.Pet

	shamanOwner *Shaman
}

type SpiritWolves struct {
	SpiritWolf1 *SpiritWolf
	SpiritWolf2 *SpiritWolf
}

func (SpiritWolves *SpiritWolves) EnableWithTimeout(sim *core.Simulation) {
	SpiritWolves.SpiritWolf1.EnableWithTimeout(sim, SpiritWolves.SpiritWolf1, time.Second*45)
	SpiritWolves.SpiritWolf2.EnableWithTimeout(sim, SpiritWolves.SpiritWolf2, time.Second*45)
	if WhitemaneWolfSnapshot { // WOLF_SNAPSHOT=1 (station switch): keep the stats of the summon, still a normal pet
		freezePetStats(&SpiritWolves.SpiritWolf1.Pet)
		freezePetStats(&SpiritWolves.SpiritWolf2.Pet)
	}
}

func (SpiritWolves *SpiritWolves) CancelGCDTimer(sim *core.Simulation) {
	SpiritWolves.SpiritWolf1.CancelGCDTimer(sim)
	SpiritWolves.SpiritWolf2.CancelGCDTimer(sim)
}

var spiritWolfBaseStats = stats.Stats{
	stats.Stamina:   361,
	stats.Spirit:    109,
	stats.Intellect: 65,
	stats.Armor:     9616,

	stats.Agility:     113,
	stats.Strength:    331,
	stats.AttackPower: 311 - 2*331,

	// Add 1.8% because pets aren't affected by that component of crit suppression.
	stats.MeleeCrit: (1.1515 + 1.8) * core.CritRatingPerCritChance,
}

func (shaman *Shaman) NewSpiritWolf(index int) *SpiritWolf {
	base := spiritWolfBaseStats
	if core.X37WolfBaseAPSet { // WOLF_BASE_AP (station switch): base attack power b instead of 311
		base[stats.AttackPower] = -20 - (642 - core.X37WolfBaseAP)
	}
	spiritWolf := &SpiritWolf{
		Pet:         core.NewPet("Spirit Wolf "+strconv.Itoa(index), &shaman.Character, base, shaman.makeStatInheritance(), false, false),
		shamanOwner: shaman,
	}

	spiritWolf.EnableAutoAttacks(spiritWolf, core.AutoAttackOptions{
		MainHand: core.Weapon{
			BaseDamageMin:  246,
			BaseDamageMax:  372,
			SwingSpeed:     1.5,
			CritMultiplier: 2,
		},
		AutoSwingMelee: true,
	})

	spiritWolf.AddStatDependency(stats.Strength, stats.AttackPower, 2)
	spiritWolf.AddStatDependency(stats.Agility, stats.MeleeCrit, core.CritRatingPerCritChance/83.3)
	core.ApplyPetConsumeEffects(&spiritWolf.Character, shaman.Consumes)

	shaman.AddPet(spiritWolf)

	return spiritWolf
}

func (spiritWolf *SpiritWolf) MeleeHasteBuffOnly() {}

// wolfAPShare: the wolves' share of the owner's attack power; in station mode WOLF_AP_COEF (default 0.31, the glyph
// adds 0.30).
func wolfAPShare(glyph bool) float64 {
	if core.StationMode {
		return core.WolfAPShare(glyph)
	}
	return core.TernaryFloat64(glyph, 0.61, 0.31)
}

const PetExpertiseScale = 3.25

func (shaman *Shaman) makeStatInheritance() core.PetStatInheritance {
	return func(ownerStats stats.Stats) stats.Stats {
		ownerHitChance := ownerStats[stats.MeleeHit] / core.MeleeHitRatingPerHitChance
		hitRatingFromOwner := math.Floor(ownerHitChance) * core.MeleeHitRatingPerHitChance

		return stats.Stats{
			stats.Stamina:     ownerStats[stats.Stamina] * 0.3,
			stats.Armor:       ownerStats[stats.Armor] * 0.35,
			stats.AttackPower: ownerStats[stats.AttackPower] * wolfAPShare(shaman.HasMajorGlyph(proto.ShamanMajorGlyph_GlyphOfFeralSpirit)),

			stats.MeleeHit:  hitRatingFromOwner,
			stats.Expertise: math.Floor(math.Floor(ownerHitChance)*PetExpertiseScale) * core.ExpertisePerQuarterPercentReduction,
		}
	}
}

func (spiritWolf *SpiritWolf) Initialize() {
	// Nothing
}

func (spiritWolf *SpiritWolf) ExecuteCustomRotation(_ *core.Simulation) {
}

func (spiritWolf *SpiritWolf) Reset(sim *core.Simulation) {
	spiritWolf.Disable(sim)
	if sim.Log != nil {
		spiritWolf.Log(sim, "Base Stats: %s", spiritWolfBaseStats)
		inheritedStats := spiritWolf.shamanOwner.makeStatInheritance()(spiritWolf.shamanOwner.GetStats())
		spiritWolf.Log(sim, "Inherited Stats: %s", inheritedStats)
		spiritWolf.Log(sim, "Total Stats: %s", spiritWolf.GetStats())
	}
}

func (spiritWolf *SpiritWolf) GetPet() *core.Pet {
	return &spiritWolf.Pet
}

// freezePetStats stops a summoned pet from following its owner's stat changes (it keeps what it inherited at the
// summon) without making it a guardian - guardians get no raid buffs in WoWSims, which a first version of the
// WOLF_SNAPSHOT switch got wrong (about -190 DPS from missing buffs on the wolves).
func freezePetStats(pet *core.Pet) {
	if i := slices.Index(pet.Owner.DynamicStatsPets, pet); i >= 0 {
		pet.Owner.DynamicStatsPets = slices.Delete(pet.Owner.DynamicStatsPets, i, i+1)
	}
}
