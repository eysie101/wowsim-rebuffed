package core

// Switches of the command-line drivers (station mode, station.go). Every switch is read once, by LoadStationSwitches,
// and only in station mode; until then every variable below holds the default mechanic. In station mode an unset (or
// empty) switch is the driver's default; a malformed or out-of-range value is collected in X37Errors and the driver
// exits before any sim (silence is not success).

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// X37Errors: every malformed switch value; the driver refuses the run when this is not empty.
var X37Errors []string

// StationTranslations: every switch entry read as another item's (station_variants.go), for the driver to print once.
var StationTranslations []string

func x37Fail(key, v, why string) {
	X37Errors = append(X37Errors, fmt.Sprintf("%s=%q: %s", key, v, why))
}

func x37Env(key string) (string, bool) {
	v := strings.TrimSpace(StationEnv(key))
	return v, v != ""
}

// x37Float: unset -> (def, false); a value outside [lo, hi] or not a number is an error (def returned).
func x37Float(key string, def, lo, hi float64) (float64, bool) {
	v, ok := x37Env(key)
	if !ok {
		return def, false
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsNaN(f) || f < lo || f > hi {
		x37Fail(key, v, fmt.Sprintf("needs a number in [%g, %g]", lo, hi))
		return def, false
	}
	return f, true
}

func x37Seconds(key string, def time.Duration, lo, hi float64) (time.Duration, bool) {
	f, ok := x37Float(key, 0, lo, hi)
	if !ok {
		return def, false
	}
	return time.Duration(f * float64(time.Second)), true
}

// x37Choice: unset -> "", else one of the allowed words (lower case).
func x37Choice(key string, allowed ...string) string {
	v, ok := x37Env(key)
	if !ok {
		return ""
	}
	for _, a := range allowed {
		if strings.ToLower(v) == a {
			return a
		}
	}
	x37Fail(key, v, "allowed: "+strings.Join(allowed, "|"))
	return ""
}

// x37Required: a switch whose off path this build no longer has; anything but 1 is refused.
func x37Required(key string) {
	if v := strings.TrimSpace(StationEnv(key)); v != "1" {
		x37Fail(key, v, key+" must be 1 on this build (its off path was removed)")
	}
}

var x37MaskNames = map[string]ProcMask{
	"empty": ProcMaskEmpty, "meleemhauto": ProcMaskMeleeMHAuto, "meleeohauto": ProcMaskMeleeOHAuto,
	"meleemhspecial": ProcMaskMeleeMHSpecial, "meleeohspecial": ProcMaskMeleeOHSpecial, "rangedauto": ProcMaskRangedAuto,
	"rangedspecial": ProcMaskRangedSpecial, "spelldamage": ProcMaskSpellDamage, "spell": ProcMaskSpellDamage,
	"spellhealing": ProcMaskSpellHealing, "proc": ProcMaskProc, "weaponproc": ProcMaskWeaponProc,
	"notinspellbook": ProcMaskNotInSpellbook, "suppressedproc": ProcMaskSuppressedProc, "melee": ProcMaskMelee,
	"meleemh": ProcMaskMeleeMH, "meleeoh": ProcMaskMeleeOH, "meleewhitehit": ProcMaskMeleeWhiteHit,
	"meleespecial": ProcMaskMeleeSpecial, "ranged": ProcMaskRanged, "meleeorranged": ProcMaskMeleeOrRanged,
}

// x37ParseMask: "WeaponProc|Empty" (ProcMask names without the prefix, case-insensitive; "spell" = SpellDamage)
func x37ParseMask(key, v string) (ProcMask, bool) {
	var m ProcMask
	for _, n := range strings.Split(v, "|") {
		b, ok := x37MaskNames[strings.ToLower(strings.TrimSpace(n))]
		if !ok {
			names := make([]string, 0, len(x37MaskNames))
			for k := range x37MaskNames {
				names = append(names, k)
			}
			sort.Strings(names)
			x37Fail(key, v, "unknown proc mask name "+n+" (known: "+strings.Join(names, ", ")+")")
			return 0, false
		}
		m |= b
	}
	return m, true
}

func x37MaskSwitch(key string) (ProcMask, bool) {
	v, ok := x37Env(key)
	if !ok {
		return 0, false
	}
	return x37ParseMask(key, v)
}

// usage registry for the list switches (an item / spell / pet named in a switch that never matched is an error the
// driver reports after the run - a typo must not read as "no effect")
var x37Mu sync.Mutex
var x37Want = map[string]bool{}
var x37Used = map[string]bool{}

func x37Expect(key string) { x37Want[key] = true }

func X37MarkUsed(key string) {
	x37Mu.Lock()
	x37Used[key] = true
	x37Mu.Unlock()
}

// X37Unused: list-switch entries that never matched anything in the runs so far
func X37Unused() []string {
	x37Mu.Lock()
	defer x37Mu.Unlock()
	var out []string
	for k := range x37Want {
		if !x37Used[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// ---------------------------------------------------------------- the switches (defaults = the default mechanics)

// PROC_OVERRIDE: <itemId>:<field>=<value>[,<field>=<value>][;<itemId>:...]; fields chance (0 < p <= 1), icd (seconds
// > 0), maskadd (ProcMask names joined by |). A ';' part without "<itemId>:" continues the previous item.
type x37ProcOverride struct {
	chance, icdSet, maskSet bool
	chanceV                 float64
	icd                     time.Duration
	mask                    ProcMask
	name                    string // the usage key, with the item id as the switch names it
}

var X37ProcOverrides map[int32]*x37ProcOverride

// MQ_SHARE: the total attack power -> spell power share of Mental Quickness
var X37MQShare float64
var X37MQShareSet bool

// GIFT_OF_ARTHAS_SCHOOLS: physical | all
var X37GiftAllSchools bool

// MW_PPM: the total Maelstrom Weapon PPM
var X37MWPPM float64
var X37MWPPMSet bool

// SR_GCD_HASTED: 0 | 1
var X37SRGCDHasted bool

// SEARING_TICK, SEARING_FIRST: seconds
var X48SearingTick, X48SearingFirst time.Duration
var X48SearingTickSet, X48SearingFirstSet bool

// SPELL_DMG_MULT: <spellId>=<factor>[,...]: multiplies config.DamageMultiplier of the player's spells with that id
var X37SpellDmgMult map[int32]float64

// FE_TOTEM_GCD: <s> = an unhasted GCD of s seconds; <s>h = a hasted GCD
var X37FETotemGCD time.Duration
var X37FETotemGCDHasted, X37FETotemGCDSet bool

// FLURRY_DURATION: <s> | never. The default mechanic is 15 s; in station mode an unset switch means never.
var X37FlurryDuration = time.Second * 15
var X37FlurryDurationSet bool

// UR_PROC: 0 | 1
var X37URProc bool

// ED_MASK: which crits trigger Elemental Devastation (proc mask names)
var X37EDMask ProcMask
var X37EDMaskSet bool

// GLANCE_CHANCE: a player's glance chance against level 83
var X37GlanceChance float64
var X37GlanceChanceSet bool

// BLACKMAGIC_MASK_ADD: proc masks added to Black Magic's trigger
var X37BlackMagicMaskAdd ProcMask

// BERSERKING_PPM: default 1.0
var X37BerserkingPPM = 1.0

// OH_DMG_FACTOR: default 0.5
var X37OHDmgFactor = 0.5

// PET_DMG_MULT: <pet name prefix>=<factor>[,...]: multiplies the pet's DamageDealtMultiplier once, at construction
type x37PetMult struct {
	prefix string
	f      float64
}

var X37PetDmgMult []x37PetMult

// FE_HIT: <melee crit>,<glance>,<spell crit>: final chances of the Greater Fire Elemental against the boss
var X37FEHit [3]float64
var X37FEHitSet bool

// FE_SPELL_MISS: extra miss chance of the Greater Fire Elemental's spells
var X37FESpellMiss float64
var X37FESpellMissSet bool

// FE_CYCLE_MS: with FE_LOG_CADENCE=1, the Fire Elemental's start-to-start spell cycle
var X37FECycle time.Duration
var X37FECycleSet bool

// FE_FIRST_NOVA_DELAY: with FE_LOG_CADENCE=1, seconds from the summon before the elemental starts its spell cycle
var X38FEFirstNovaDelay time.Duration
var X38FEFirstNovaDelaySet bool

// WOLF_BASE_AP: the Spirit Wolves' base attack power
var X37WolfBaseAP float64
var X37WolfBaseAPSet bool

// WOLF_HASTE: the Spirit Wolves' factor of whichever melee-haste raid buff is up
var X37WolfHaste float64
var X37WolfHasteSet bool

// STATIC_SHOCK_CHANCE: chance per eligible event
var X37StaticShockChance float64
var X37StaticShockChanceSet bool

// SS_CD: Stormstrike cooldown in seconds
var X37SSCD time.Duration
var X37SSCDSet bool

// CAST_SWING_RESET: off | nostack
var X37CastSwingReset bool

// FT_PROC_CHANCE: a roll per landed weapon hit, only when set
var X37FTProcChance = 1.0
var X37FTProcChanceSet bool

// WF_ICD (seconds), WF_OH_AP_DOUBLE (0 | 1, default 1)
var X37WFICD time.Duration
var X37WFICDSet bool
var X37WFOHAPDouble = true

// FLAMECAP_PROC: white1 = Flamecap Fire procs on every landed white melee swing and on nothing else
var X40FlameCapWhite1 bool

// ED_SPELL_CRIT: 1 = the Elemental Devastation proc raises spell crit by its melee value as well
var X43EDSpellCrit bool

// SS_DMG_MULT: factor on both Stormstrike weapon strikes
var X43SSDmgMult = 1.0
var X43SSDmgMultSet bool

// LS_DMG_MULT: factor on the Lightning Shield orb
var X43LSDmgMult = 1.0
var X43LSDmgMultSet bool

// FLAMECAP_SS: 1 = a Flamecap Fire hit rolls Static Shock like any other direct hit
var X44FlameCapSS bool

// STATIC_SHOCK_MODE: melee | melee+ft
var X45StaticShockMode string

// FE_NOVA_CYCLE: <min>,<max> seconds, the Fire Nova start-to-start cycle drawn for every Nova (needs FE_LOG_CADENCE=1
// and FE_TIMING_FIX=1)
var X45FENovaMin, X45FENovaMax float64
var X45FENovaCycleSet bool

// MOVE_WINDOWS: <period>,<moving> seconds; the last <moving> seconds of every <period> are movement in melee range
var X49MovePeriod, X49MoveLen time.Duration
var X49MoveSet bool

// LW_CLIENT_MASK: 1 = Lightweave Embroidery rolls only on what its client passive allows (see X50LWAllowed)
var X50LWClientMask bool

// TOW_GLYPH_TALENT: 1 = Glyph of Totem of Wrath gives its spell power only with the Totem of Wrath talent
var X50ToWGlyphTalent bool

// COMBAT_POTION: unset = the default path; none | proc | <seconds>
var X51CombatPotionMode string
var X51CombatPotionAt time.Duration

// FE_EXPIRY_GUARD: 1 = under FE_PROCS_MODE=all the Fire Elemental Totem is not held past the end of the strongest
// active listed spell power buff (sim/shaman/whitemane_waits.go)
var X55FEExpiryGuard bool

// LoadStationSwitches reads every core switch (EnableStationMode calls it).
func LoadStationSwitches() {
	X37ProcOverrides = x37LoadProcOverrides()
	X37MQShare, X37MQShareSet = x37Float("MQ_SHARE", 0, 0, 1)
	X37GiftAllSchools = x37Choice("GIFT_OF_ARTHAS_SCHOOLS", "physical", "all") == "all"
	X37MWPPM, X37MWPPMSet = x37Float("MW_PPM", 0, 0.01, 100)
	X37SRGCDHasted = x37Choice("SR_GCD_HASTED", "0", "1") == "1"
	X48SearingTick, X48SearingTickSet = x37Seconds("SEARING_TICK", 0, 1, 5)
	X48SearingFirst, X48SearingFirstSet = x37Seconds("SEARING_FIRST", 0, 0.1, 10)
	X37SpellDmgMult = x37LoadSpellDmgMult()
	X37FETotemGCD, X37FETotemGCDHasted, X37FETotemGCDSet = x37LoadFETotemGCD()
	X37FlurryDuration, X37FlurryDurationSet = x37LoadFlurryDuration()
	X37URProc = x37Choice("UR_PROC", "0", "1") == "1"
	X37EDMask, X37EDMaskSet = x37MaskSwitch("ED_MASK")
	X37GlanceChance, X37GlanceChanceSet = x37Float("GLANCE_CHANCE", 0, 0, 1)
	X37BlackMagicMaskAdd, _ = x37MaskSwitch("BLACKMAGIC_MASK_ADD")
	X37BerserkingPPM, _ = x37Float("BERSERKING_PPM", 1.0, 0.01, 100)
	X37OHDmgFactor, _ = x37Float("OH_DMG_FACTOR", 0.5, 0.01, 2)
	X37PetDmgMult = x37LoadPetDmgMult()
	X37FEHit, X37FEHitSet = x37LoadFEHit()
	X37FESpellMiss, X37FESpellMissSet = x37Float("FE_SPELL_MISS", 0, 0, 1)
	if X37FEHitSet || X37FESpellMissSet {
		x37Expect("FE switches")
	}
	X37FECycle, X37FECycleSet = x37LoadFECycle()
	X38FEFirstNovaDelay, X38FEFirstNovaDelaySet = x37LoadFEFirstNovaDelay()
	X37WolfBaseAP, X37WolfBaseAPSet = x37Float("WOLF_BASE_AP", 0, 0, 5000)
	X37WolfHaste, X37WolfHasteSet = x37Float("WOLF_HASTE", 0, 0.5, 3)
	X37StaticShockChance, X37StaticShockChanceSet = x37Float("STATIC_SHOCK_CHANCE", 0, 0, 1)
	X37SSCD, X37SSCDSet = x37Seconds("SS_CD", 0, 1, 60)
	X37CastSwingReset = x37Choice("CAST_SWING_RESET", "off", "nostack") == "nostack"
	X37FTProcChance, X37FTProcChanceSet = x37Float("FT_PROC_CHANCE", 1, 0, 1)
	X37WFICD, X37WFICDSet = x37Seconds("WF_ICD", 0, 0.001, 60)
	X37WFOHAPDouble = x37Choice("WF_OH_AP_DOUBLE", "0", "1") != "0"
	X40FlameCapWhite1 = x37Choice("FLAMECAP_PROC", "white1") == "white1"
	X43EDSpellCrit = x37Choice("ED_SPELL_CRIT", "0", "1") == "1"
	X43SSDmgMult, X43SSDmgMultSet = x37Float("SS_DMG_MULT", 1, 0.5, 2)
	X43LSDmgMult, X43LSDmgMultSet = x37Float("LS_DMG_MULT", 1, 0.5, 2)
	X44FlameCapSS = x37Choice("FLAMECAP_SS", "0", "1") == "1"
	X45StaticShockMode = x37Choice("STATIC_SHOCK_MODE", "melee", "melee+ft")
	X45FENovaMin, X45FENovaMax, X45FENovaCycleSet = x37LoadFENovaCycle()
	X49MovePeriod, X49MoveLen, X49MoveSet = x37LoadMoveWindows()
	X50LWClientMask = x37Choice("LW_CLIENT_MASK", "0", "1") == "1"
	X50ToWGlyphTalent = x37Choice("TOW_GLYPH_TALENT", "0", "1") == "1"
	X51CombatPotionMode, X51CombatPotionAt = x37LoadCombatPotion()
	X55FEExpiryGuard = x37Choice("FE_EXPIRY_GUARD", "0", "1") == "1"
	GCDMin, _ = x37Seconds("GCD_MIN", time.Second*1, 0.1, 1.5)
	ReactionDelay = loadReactionDelay()
	GlanceWhitemane = StationEnv("GLANCE_WHITEMANE") == "1"
	FireElementalLogScale = StationEnv("FE_LOG_SCALE") == "1"
	WolfAPCoef = loadWolfAPCoef()
	// switches whose off path was removed: the default mechanics are their on state
	for _, key := range []string{"PET_RESET_FIX", "SS_PHANTOM_FIX", "WOLF_LOG_MODEL", "WOLF_HASTE_BUFFS", "CASTPAUSE"} {
		x37Required(key)
	}
}

func x37LoadProcOverrides() map[int32]*x37ProcOverride {
	const key = "PROC_OVERRIDE"
	v, ok := x37Env(key)
	if !ok {
		return nil
	}
	out := map[int32]*x37ProcOverride{}
	var cur *x37ProcOverride
	var curID int32
	for _, part := range strings.Split(v, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if i := strings.Index(part, ":"); i >= 0 {
			id, err := strconv.Atoi(strings.TrimSpace(part[:i]))
			if err != nil || id <= 0 {
				x37Fail(key, v, "bad item id "+part[:i])
				return nil
			}
			curID = int32(id)
			if out[curID] == nil {
				out[curID] = &x37ProcOverride{name: fmt.Sprintf("PROC_OVERRIDE item %d", curID)}
				x37Expect(out[curID].name)
			}
			cur = out[curID]
			part = part[i+1:]
		}
		if cur == nil {
			x37Fail(key, v, "a field before the first <itemId>:")
			return nil
		}
		for _, fv := range strings.Split(part, ",") {
			kv := strings.SplitN(strings.TrimSpace(fv), "=", 2)
			if len(kv) != 2 {
				x37Fail(key, v, "expected <field>=<value>, got "+fv)
				return nil
			}
			val := strings.TrimSpace(kv[1])
			switch strings.ToLower(strings.TrimSpace(kv[0])) {
			case "chance":
				f, err := strconv.ParseFloat(val, 64)
				if err != nil || !(f > 0 && f <= 1) {
					x37Fail(key, v, "chance needs 0 < p <= 1")
					return nil
				}
				cur.chance, cur.chanceV = true, f
			case "icd":
				f, err := strconv.ParseFloat(val, 64)
				if err != nil || !(f > 0 && f <= 3600) {
					x37Fail(key, v, "icd needs seconds in (0, 3600]")
					return nil
				}
				cur.icdSet, cur.icd = true, time.Duration(f*float64(time.Second))
			case "maskadd":
				m, ok := x37ParseMask(key, val)
				if !ok {
					return nil
				}
				cur.maskSet, cur.mask = true, cur.mask|m
			default:
				x37Fail(key, v, "unknown field "+kv[0]+" (chance, icd, maskadd)")
				return nil
			}
		}
	}
	if len(out) == 0 {
		x37Fail(key, v, "no entry")
	}
	return stationTranslateOverrides(out)
}

func x37ApplyProcOverride(config *ProcTrigger) {
	o := X37ProcOverrides[config.ActionID.ItemID]
	if o == nil || config.ActionID.ItemID == 0 {
		return
	}
	if o.chance {
		config.ProcChance = o.chanceV
	}
	if o.icdSet {
		config.ICD = o.icd
	}
	if o.maskSet {
		if config.ProcMask == ProcMaskUnknown {
			// an unrestricted trigger would turn into a restricted one - not what maskadd means
			panic(fmt.Sprintf("PROC_OVERRIDE: item %d has no proc mask (procs from everything); maskadd refused", config.ActionID.ItemID))
		}
		config.ProcMask |= o.mask
	}
	X37MarkUsed(o.name)
}

func x37LoadSpellDmgMult() map[int32]float64 {
	const key = "SPELL_DMG_MULT"
	v, ok := x37Env(key)
	if !ok {
		return nil
	}
	out := map[int32]float64{}
	for _, part := range strings.Split(v, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			x37Fail(key, v, "expected <spellId>=<factor>")
			return nil
		}
		id, err1 := strconv.Atoi(strings.TrimSpace(kv[0]))
		f, err2 := strconv.ParseFloat(strings.TrimSpace(kv[1]), 64)
		if err1 != nil || err2 != nil || id <= 0 || !(f > 0 && f <= 10) {
			x37Fail(key, v, "expected <spellId>=<factor> with 0 < factor <= 10")
			return nil
		}
		out[int32(id)] = f
		x37Expect(fmt.Sprintf("SPELL_DMG_MULT spell %d", id))
	}
	return out
}

func x37LoadFETotemGCD() (time.Duration, bool, bool) {
	const key = "FE_TOTEM_GCD"
	v, ok := x37Env(key)
	if !ok {
		return 0, false, false
	}
	hasted := strings.HasSuffix(strings.ToLower(v), "h")
	f, err := strconv.ParseFloat(strings.TrimSuffix(strings.ToLower(v), "h"), 64)
	if err != nil || !(f > 0 && f <= 5) {
		x37Fail(key, v, "needs seconds in (0, 5], optional suffix h = hasted")
		return 0, false, false
	}
	return time.Duration(f * float64(time.Second)), hasted, true
}

func x37LoadFlurryDuration() (time.Duration, bool) {
	if v, ok := x37Env("FLURRY_DURATION"); ok && strings.ToLower(v) == "never" {
		return NeverExpires, true
	}
	return x37Seconds("FLURRY_DURATION", NeverExpires, 0.001, 3600)
}

func x37LoadPetDmgMult() []x37PetMult {
	const key = "PET_DMG_MULT"
	v, ok := x37Env(key)
	if !ok {
		return nil
	}
	var out []x37PetMult
	for _, part := range strings.Split(v, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 || strings.TrimSpace(kv[0]) == "" {
			x37Fail(key, v, "expected <pet name prefix>=<factor>")
			return nil
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(kv[1]), 64)
		if err != nil || !(f > 0 && f <= 10) {
			x37Fail(key, v, "factor needs 0 < f <= 10")
			return nil
		}
		out = append(out, x37PetMult{strings.TrimSpace(kv[0]), f})
		x37Expect("PET_DMG_MULT pet " + strings.TrimSpace(kv[0]))
	}
	return out
}

func x37ApplyPetDmgMult(pet *Pet, name string) {
	for _, m := range X37PetDmgMult {
		if strings.HasPrefix(name, m.prefix) {
			pet.PseudoStats.DamageDealtMultiplier *= m.f
			X37MarkUsed("PET_DMG_MULT pet " + m.prefix)
		}
	}
}

func x37LoadFEHit() ([3]float64, bool) {
	const key = "FE_HIT"
	v, ok := x37Env(key)
	if !ok {
		return [3]float64{}, false
	}
	parts := strings.Split(v, ",")
	var out [3]float64
	if len(parts) != 3 {
		x37Fail(key, v, "needs <melee crit>,<glance>,<spell crit> as chances 0..1")
		return out, false
	}
	for i, p := range parts {
		f, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil || f < 0 || f > 1 {
			x37Fail(key, v, "needs <melee crit>,<glance>,<spell crit> as chances 0..1")
			return out, false
		}
		out[i] = f
	}
	return out, true
}

// x37IsFireElemental: the shaman's Greater Fire Elemental (pet label "<owner> - Greater Fire Elemental")
func x37IsFireElemental(u *Unit) bool {
	return u.Type == PetUnit && strings.HasSuffix(u.Label, " - Greater Fire Elemental")
}

func x37LoadFECycle() (time.Duration, bool) {
	const key = "FE_CYCLE_MS"
	v, ok := x37Env(key)
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 2000 || n > 60000 {
		x37Fail(key, v, "needs integer milliseconds in (2000, 60000] (the Fire Nova cast is 2000 ms)")
		return 0, false
	}
	if StationEnv("FE_LOG_CADENCE") != "1" {
		x37Fail(key, v, "acts only with FE_LOG_CADENCE=1 (would be silently inert)")
		return 0, false
	}
	return time.Duration(n) * time.Millisecond, true
}

func x37LoadFEFirstNovaDelay() (time.Duration, bool) {
	const key = "FE_FIRST_NOVA_DELAY"
	d, ok := x37Seconds(key, 0, 0, 120)
	if ok && StationEnv("FE_LOG_CADENCE") != "1" {
		x37Fail(key, StationEnv(key), "acts only with FE_LOG_CADENCE=1 (would be silently inert)")
		return 0, false
	}
	return d, ok
}

func x37LoadFENovaCycle() (float64, float64, bool) {
	const key = "FE_NOVA_CYCLE"
	v, ok := x37Env(key)
	if !ok {
		return 0, 0, false
	}
	parts := strings.Split(v, ",")
	lo, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	hi, err2 := 0.0, error(nil)
	if len(parts) == 2 {
		hi, err2 = strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	}
	if len(parts) != 2 || err1 != nil || err2 != nil || math.IsNaN(lo) || math.IsNaN(hi) || lo <= 2 || hi < lo || hi > 60 {
		x37Fail(key, v, "needs <min>,<max> seconds with 2 < min <= max <= 60 (the Fire Nova cast is 2 s)")
		return 0, 0, false
	}
	if StationEnv("FE_LOG_CADENCE") != "1" || StationEnv("FE_TIMING_FIX") != "1" {
		x37Fail(key, v, "acts only with FE_LOG_CADENCE=1 and FE_TIMING_FIX=1 (would be silently inert)")
		return 0, 0, false
	}
	return lo, hi, true
}

func x37LoadMoveWindows() (time.Duration, time.Duration, bool) {
	const key = "MOVE_WINDOWS"
	v, ok := x37Env(key)
	if !ok {
		return 0, 0, false
	}
	parts := strings.Split(v, ",")
	p, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	m, err2 := 0.0, error(nil)
	if len(parts) == 2 {
		m, err2 = strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	}
	if len(parts) != 2 || err1 != nil || err2 != nil || math.IsNaN(p) || math.IsNaN(m) || p < 1 || p > 600 || m <= 0 || m >= p {
		x37Fail(key, v, "needs <period>,<moving> seconds with 1 <= period <= 600 and 0 < moving < period")
		return 0, 0, false
	}
	return time.Duration(p * float64(time.Second)), time.Duration(m * float64(time.Second)), true
}

// X49MoveBlocks: a cast of castTime started now would run into (or start inside) a movement window. Before the pull
// the player stands; the first window begins at period - moving.
func X49MoveBlocks(now, castTime time.Duration) bool {
	if !X49MoveSet || castTime <= 0 {
		return false
	}
	pos := now
	if now >= 0 {
		pos = now % X49MovePeriod
	}
	stand := X49MovePeriod - X49MoveLen
	return pos >= stand || pos+castTime > stand
}

func x37LoadCombatPotion() (string, time.Duration) {
	v, ok := x37Env("COMBAT_POTION")
	if !ok {
		return "", 0
	}
	switch strings.ToLower(v) {
	case "none", "proc":
		return strings.ToLower(v), 0
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsNaN(f) || f < 0 || f > 600 {
		x37Fail("COMBAT_POTION", v, "needs none | proc | seconds in [0, 600]")
		return "", 0
	}
	return "at", time.Duration(f * float64(time.Second))
}

// X51TrinketProcActive: a proc aura of a worn trinket that the shaman's lists play around is up (names from
// sim/common/wotlk/stat_bonus_procs.go: Name + " Proc").
func X51TrinketProcActive(c *Character) bool {
	for _, label := range []string{"Dying Curse Proc", "Sundial of the Exiled Proc"} {
		if c.HasActiveAura(label) {
			return true
		}
	}
	return false
}

// X50LWAllowed: may a landed result of this spell roll Lightweave under LW_CLIENT_MASK.
func X50LWAllowed(spell *Spell) bool {
	if spell.SpellSchool == SpellSchoolPhysical || spell.ProcMask.Matches(ProcMaskMelee|ProcMaskRanged) {
		return false
	}
	if spell.ActionID.SpellID == 58734 || spell.ActionID.SpellID == 58704 || spell.ActionID.ItemID == 41119 {
		return false
	}
	return true
}
