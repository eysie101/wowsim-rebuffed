package shaman

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// (x55) the FE_EXPIRY_GUARD line goes to stdout once per process
var feGuardSaid sync.Once

// Cooldown waits of the command-line sim (station mode only; registered from Initialize in station mode). Each acts
// only when its station switch is set:
//
//	GLOVES_WAIT=s             Hyperspeed Accelerators wait up to s seconds after becoming ready for one of the auras in
//	GLOVES_PROCS=list         GLOVES_PROCS on the shaman (list: berserk, bf, sundial, whetstone, fs, fe), then go anyway.
//	FS_WAIT=s / FS_PROCS=list the same for Feral Spirit
//	FE_WAIT=s / FE_PROCS=list the same for Fire Elemental Totem
//	BF_FOR=fs|fe|fsfe         Blood Fury only when Feral Spirit / Fire Elemental can go (their own wait included);
//	                          Feral Spirit / Fire Elemental then also wait for Blood Fury if it is ready within 10 s.
//
// The waits work through ExtraCastCondition, so they apply to the APL's autocastOtherCooldowns as well.

var waitWarned = map[string]bool{}

func (shaman *Shaman) registerWhitemaneWaits() {
	done := false
	note := ""
	shaman.RegisterResetEffect(func(sim *core.Simulation) {
		if !done {
			done = true
			note = shaman.applyWhitemaneWaits()
		}
		// (x55) FE_EXPIRY_GUARD: the guard and the entry strengths into the event log (SIMLOG), so a log shows the rule
		if note != "" && sim.Log != nil {
			shaman.Log(sim, "%s", note)
		}
		// (2026-10-12) SUNDIAL_ICD_PULL=s: Sundial of the Exiled's 45 s internal cooldown still runs s seconds at the
		// pull (it procced shortly before the pull, as seen in a combat log) - for testing the ICD-aware Fire Elemental wait
		if s, ok := envSeconds("SUNDIAL_ICD_PULL"); ok {
			if a := shaman.GetAuraByID(core.ActionID{SpellID: 60064}); a != nil && a.Icd != nil {
				a.Icd.Set(s)
			}
		}
	})
}

// applyWhitemaneWaits returns (x55) the FE_EXPIRY_GUARD note, "" when the switch is off.
func (shaman *Shaman) applyWhitemaneWaits() string {
	auras := map[string][]*core.Aura{
		"berserk":   {shaman.GetAuraByID(core.ActionID{SpellID: 59620, Tag: 1}), shaman.GetAuraByID(core.ActionID{SpellID: 59620, Tag: 2})},
		"bf":        {shaman.GetAuraByID(core.ActionID{SpellID: 33697})},
		"sundial":   {shaman.GetAuraByID(core.ActionID{SpellID: 60064})},
		"whetstone": {shaman.GetAuraByID(core.ActionID{SpellID: 60302})},
		// (x9, 2026-10-13) Dying Curse's proc (+765 spell power, 10 s, 45 s ICD)
		"dyingcurse": {shaman.GetAuraByID(core.ActionID{SpellID: 60494})},
		"fs":         {shaman.GetAuraByID(core.ActionID{SpellID: 51533})},
		"fe":         {shaman.GetAuraByID(core.ActionID{SpellID: 2894})},
	}
	// (x25, 2026-10-14) "<item>:<buff spell>" entries, e.g. "40684:60065": the buff aura of a worn trinket, so every spell
	// power or attack power trinket can be waited for, not only
	// the named ones above. Looked up by the buff's spell id, else by the item id (on-use effects and procs without an
	// own aura id). A permanent aura (the proc trigger) or no aura at all would turn the wait into "never" or "always" -
	// both are refused loudly instead (silence is not success).
	for _, key := range []string{"FE_PROCS", "FS_PROCS", "GLOVES_PROCS"} {
		for _, name := range strings.Split(core.StationEnv(key), ",") {
			name = strings.TrimSpace(name)
			parts := strings.Split(name, ":")
			if len(parts) != 2 || auras[name] != nil {
				continue
			}
			item, err1 := strconv.Atoi(parts[0])
			spell, err2 := strconv.Atoi(parts[1])
			if err1 != nil || err2 != nil {
				panic("WHITEMANE WAIT: bad entry " + name + " in " + key)
			}
			// an upgraded copy carries its effect item's effect: read the entry as the effect item's
			if to := core.StationEffectItem(int32(item)); to != int32(item) {
				item = int(to)
				if alias, ok := core.StationAuraAlias[int32(spell)]; ok {
					spell = int(alias)
				}
			}
			a := shaman.GetAuraByID(core.ActionID{SpellID: int32(spell)})
			if a == nil || a.Duration == core.NeverExpires {
				a = shaman.GetAuraByID(core.ActionID{ItemID: int32(item)})
			}
			if a == nil || a.Duration == core.NeverExpires {
				// the trinket's effect is not implemented in this sim (or it is not worn): nothing to wait for - said once
				// per run on stdout (sim_config.run collects these lines), never silently
				if !waitWarned[name] {
					waitWarned[name] = true
					fmt.Println("WHITEMANE WAIT WARNING: no temporary aura for " + name + " in " + key + " - not waited for")
				}
				continue
			}
			auras[name] = []*core.Aura{a}
		}
	}
	anyActive := func(list string) bool {
		for _, name := range strings.Split(list, ",") {
			for _, a := range auras[strings.TrimSpace(name)] {
				if a != nil && a.IsActive() {
					return true
				}
			}
		}
		return false
	}
	// (x9) every listed proc up at the same time (a name not on this character counts as missing)
	allActive := func(list string) bool {
		for _, name := range strings.Split(list, ",") {
			up := false
			for _, a := range auras[strings.TrimSpace(name)] {
				if a != nil && a.IsActive() {
					up = true
				}
			}
			if !up {
				return false
			}
		}
		return true
	}
	// (x52, 2026-12-06) an "<item>:<buff>" entry without a temporary aura was reported "not waited for" above
	// but stayed in the list: alone, or beside others under _MODE=all, it held the spell the full maximum wait. Such
	// entries now leave the list, and a list whose every entry left means no wait, as the warning says. Plain names
	// (berserk, sundial, ...) keep their x9 meaning: a name not on this character counts as missing.
	keepResolved := func(list string) string {
		var kept []string
		for _, name := range strings.Split(list, ",") {
			if t := strings.TrimSpace(name); strings.Contains(t, ":") && auras[t] == nil {
				continue
			}
			kept = append(kept, name)
		}
		return strings.Join(kept, ",")
	}
	// (x55, 2026-12-07) FE_EXPIRY_GUARD=1 under FE_PROCS_MODE=all (rule of 2026-12-07):
	// stacking the listed spell power buffs for the Fire Elemental is better, but the STRONGEST active one is never left
	// to expire while waiting for the others. (1) all listed buffs up -> go, as before; (2) otherwise, while a listed buff
	// is up, go as soon as the strongest one up (ties: the later end) has at most feGuard left - weaker ones may run out
	// meanwhile, and the FE_WAIT deadline does not force the cast; (3) none up -> the FE_WAIT deadline, as before.
	// Strength = the buff's spell power plus the Mental Quickness share of its attack power (talents.go 39-45), from the
	// stats its aura gives (core.Aura.TempStatBonus; 0 for an aura that is no NewTemporaryStatsAura). feGuard = the
	// reaction delay (REACTION_MS, core.ReactionDelay) + the longest lock between two rotation decisions: the largest
	// default cast time of Lightning Bolt, Chain Lightning and Lava Burst, at least the GCD core.GCDDefault (Lightning
	// Bolt's 2.5 s without Lightning Mastery; haste and Maelstrom Weapon only shorten casts). A decision that does not
	// summon the elemental is followed by the next one at most that long later, and the totem is instant (its summon is
	// in its ApplyEffects). Unset or 0 = x54.
	mq := 0.0
	if shaman.Talents.MentalQuickness > 0 {
		mq = 0.1 * float64(shaman.Talents.MentalQuickness)
		if core.X37MQShareSet {
			mq = core.X37MQShare
		}
	}
	strength := func(a *core.Aura) float64 {
		return a.TempStatBonus[stats.SpellPower] + mq*a.TempStatBonus[stats.AttackPower]
	}
	strongestActive := func(list string) *core.Aura {
		var best *core.Aura
		for _, name := range strings.Split(list, ",") {
			for _, a := range auras[strings.TrimSpace(name)] {
				if a == nil || !a.IsActive() {
					continue
				}
				if best == nil || strength(a) > strength(best) || (strength(a) == strength(best) && a.ExpiresAt() > best.ExpiresAt()) {
					best = a
				}
			}
		}
		return best
	}
	// (x56, 2026-12-07) the EXACT guard; replaces x55's fixed one (reaction + 2.5 s, Lightning Bolt's 0-stack cast), which
	// the x55 verifier measured about 1 s too long for the T8 list. At each decision the guard is the reaction delay + the
	// longest lock a cast started now would impose (core.Spell.X56LockIfCastNow: its GCD or its current cast time) over the
	// castSpell actions of the APL (the rotation's proto, core.APLRotation.X56Config), counting a spell only when it is off
	// cooldown and the current Maelstrom Weapon stacks meet its action's stack condition (no such condition: any stacks;
	// "and": the largest of its parts, "or": the smallest; several actions of one spell: the smallest); the Fire Elemental
	// Totem itself left out; 50 ms (the APL's poll, apl.go DoNextAction) when no listed spell can be cast. A decision that
	// does not summon the elemental is followed by the next one at most that long later.
	type lockCand struct {
		spell *core.Spell
		minMW int32
	}
	var cands []lockCand
	if core.X55FEExpiryGuard && shaman.Rotation != nil && shaman.Rotation.X56Config() != nil {
		var mwNeed func(v *proto.APLValue) int32
		mwNeed = func(v *proto.APLValue) int32 {
			if v == nil {
				return 0
			}
			if a := v.GetAnd(); a != nil {
				m := int32(0)
				for _, x := range a.GetVals() {
					m = max(m, mwNeed(x))
				}
				return m
			}
			if o := v.GetOr(); o != nil {
				if len(o.GetVals()) == 0 {
					return 0
				}
				m := int32(1 << 30)
				for _, x := range o.GetVals() {
					m = min(m, mwNeed(x))
				}
				return m
			}
			if c := v.GetCmp(); c != nil {
				st, k := c.GetLhs().GetAuraNumStacks(), c.GetRhs().GetConst()
				if st != nil && k != nil && st.GetAuraId().GetSpellId() == 53817 {
					if n, err := strconv.Atoi(strings.TrimSpace(k.GetVal())); err == nil {
						switch c.GetOp() {
						case proto.APLValueCompare_OpGe, proto.APLValueCompare_OpEq:
							return int32(n)
						case proto.APLValueCompare_OpGt:
							return int32(n + 1)
						}
					}
				}
			}
			return 0
		}
		for _, item := range shaman.Rotation.X56Config().GetPriorityList() {
			cs := item.GetAction().GetCastSpell()
			if cs == nil || cs.GetSpellId() == nil {
				continue
			}
			s := shaman.GetSpell(core.ProtoToActionID(cs.GetSpellId()))
			if s == nil || s == shaman.FireElementalTotem {
				continue
			}
			need, found := mwNeed(item.GetAction().GetCondition()), false
			for i := range cands {
				if cands[i].spell == s {
					found, cands[i].minMW = true, min(cands[i].minMW, need)
				}
			}
			if !found {
				cands = append(cands, lockCand{s, need})
			}
		}
	}
	type guardFn func(sim *core.Simulation) (guard, lock time.Duration, from string)
	var feGuard guardFn
	if core.X55FEExpiryGuard {
		feGuard = func(sim *core.Simulation) (time.Duration, time.Duration, string) {
			lock, from := 50*time.Millisecond, "poll"
			stacks := int32(0)
			if shaman.MaelstromWeaponAura != nil && shaman.MaelstromWeaponAura.IsActive() {
				stacks = shaman.MaelstromWeaponAura.GetStacks()
			}
			for _, c := range cands {
				if !c.spell.IsReady(sim) || stacks < c.minMW {
					continue
				}
				if l := c.spell.X56LockIfCastNow(); l > lock {
					lock, from = l, c.spell.ActionID.String()
				}
			}
			return core.ReactionDelay + lock, lock, from
		}
	}
	// own wait of a spell: true when a listed proc is up or the spell has been ready for the maximum wait;
	// (x9) <procKey>_MODE=all: all listed procs must be up together; (x55, x56) guard set: rule (2) above
	ownWait := func(spell *core.Spell, waitKey, procKey string, guard guardFn) func(sim *core.Simulation) bool {
		maxWait, set := envSeconds(waitKey)
		listed := strings.TrimSpace(core.StationEnv(procKey)) != ""
		procs := keepResolved(core.StationEnv(procKey))
		needAll := core.StationEnv(procKey+"_MODE") == "all"
		return func(sim *core.Simulation) bool {
			if !set || spell == nil || (listed && procs == "") {
				return true
			}
			if procs != "" && ((needAll && allActive(procs)) || (!needAll && anyActive(procs))) {
				return true
			}
			if guard != nil && needAll && procs != "" {
				if best := strongestActive(procs); best != nil {
					g, lock, from := guard(sim)
					left := best.RemainingDuration(sim)
					if sim.Log != nil { // (x56) each evaluation into the event log, for the gates
						shaman.Log(sim, "FE guard: strongest %s left %.3fs, lock %.3fs (%s), guard %.3fs, go %v",
							best.ActionID, left.Seconds(), lock.Seconds(), from, g.Seconds(), left <= g)
					}
					return left <= g
				}
			}
			// a never-used spell reports a ready time far in the past; it became ready at the pull (0)
			return sim.CurrentTime-max(spell.ReadyAt(), 0) >= maxWait
		}
	}
	addCondition := func(spell *core.Spell, cond func(sim *core.Simulation) bool) {
		if spell == nil {
			return
		}
		prev := spell.ExtraCastCondition
		spell.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
			if prev != nil && !prev(sim, target) {
				return false
			}
			return cond(sim)
		}
	}

	gloves := shaman.GetSpell(core.ActionID{SpellID: 54758})
	bf := shaman.GetSpell(core.ActionID{SpellID: 33697})
	fs, fe := shaman.FeralSpirit, shaman.FireElementalTotem
	glovesGo := ownWait(gloves, "GLOVES_WAIT", "GLOVES_PROCS", nil)
	fsGo := ownWait(fs, "FS_WAIT", "FS_PROCS", nil)
	feGo := ownWait(fe, "FE_WAIT", "FE_PROCS", feGuard)
	note := ""
	if feGuard != nil {
		var parts []string
		for _, name := range strings.Split(keepResolved(core.StationEnv("FE_PROCS")), ",") {
			name = strings.TrimSpace(name)
			s := -1.0
			for _, a := range auras[name] {
				if a != nil && strength(a) > s {
					s = strength(a)
				}
			}
			if name != "" && s >= 0 {
				parts = append(parts, fmt.Sprintf("%s=%g", name, s))
			}
		}
		var cs []string
		for _, c := range cands {
			cs = append(cs, fmt.Sprintf("%s>=%d", c.spell.ActionID, c.minMW))
		}
		note = fmt.Sprintf("FE_EXPIRY_GUARD: exact guard = reaction %gs + the longest lock of the castable list spells "+
			"(spell >= Maelstrom stacks: %s), mode %s; strengths (spell power + %g x attack power): %s",
			core.ReactionDelay.Seconds(), strings.Join(cs, " "), core.StationEnv("FE_PROCS_MODE"), mq, strings.Join(parts, ", "))
		feGuardSaid.Do(func() { fmt.Println(note) })
	}
	// (2026-10-12) FE_ICD_EXT=e: ICD-aware Fire Elemental wait. When the FE_WAIT deadline passes while Sundial's
	// internal cooldown still blocks a proc, but the cooldown ends within e seconds after the deadline, keep waiting
	// until e seconds after the cooldown's end (a proc is possible again); otherwise go at the deadline as before.
	if icdExt, ok := envSeconds("FE_ICD_EXT"); ok && fe != nil {
		feWait, _ := envSeconds("FE_WAIT")
		sundial := shaman.GetAuraByID(core.ActionID{SpellID: 60064})
		baseGo := feGo
		feGo = func(sim *core.Simulation) bool {
			if sundial != nil && sundial.IsActive() {
				return true
			}
			if !baseGo(sim) {
				return false
			}
			if sundial == nil || sundial.Icd == nil {
				return true
			}
			deadline := max(fe.ReadyAt(), 0) + feWait
			icdEnd := sundial.Icd.ReadyAt()
			if icdEnd > deadline && icdEnd <= deadline+icdExt {
				return sim.CurrentTime >= icdEnd+icdExt
			}
			return true
		}
	}
	bfFor := core.StationEnv("BF_FOR")
	bfActive := func() bool { return anyActive("bf") }
	waitForBF := func(sim *core.Simulation) bool {
		return bf == nil || bfActive() || bf.TimeToReady(sim) > 10*time.Second
	}

	addCondition(gloves, glovesGo)
	addCondition(fs, func(sim *core.Simulation) bool {
		return fsGo(sim) && (!strings.Contains(bfFor, "fs") || waitForBF(sim))
	})
	addCondition(fe, func(sim *core.Simulation) bool {
		return feGo(sim) && (!strings.Contains(bfFor, "fe") || waitForBF(sim))
	})
	if bfFor != "" {
		addCondition(bf, func(sim *core.Simulation) bool {
			fsNow := strings.Contains(bfFor, "fs") && fs != nil && fs.IsReady(sim) && fsGo(sim)
			feNow := strings.Contains(bfFor, "fe") && fe != nil && fe.IsReady(sim) && feGo(sim)
			return fsNow || feNow
		})
	}
	return note
}
