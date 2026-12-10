// Command whitemane-enh compares Enhancement Shaman rotation variants (APL files) on one gear set with the same
// random seed, so differences come from the variant, not luck. Variant files: <dir>/*.apl.json; a file whose name
// contains "_ssglyph" swaps Glyph of Feral Spirit for Glyph of Stormstrike.
//
// Usage (run from the repository root):
//
//	go run -tags with_db ./cmd/whitemane-enh -dir ../inputs/enh -gear p1 -dur 300 -iter 5000
//
// The driver runs the sim in station mode (sim/core/station.go): its switches are read from the environment, and
// a few mechanics follow the command-line sim's rules instead of the defaults. The site, wowsimcli and the tests
// never enable station mode.
package main

// (x15, 2026-10-14) -breakdown: per-ability JSON for cross-checks with other simulators.
// (x57, 2026-12-08) -blocks: several (seed, fight length) blocks in one process; each block runs exactly what a separate
// process with -seed <seed> -dur <dur> runs.
// Without -blocks the run is x56's. The x56 code after the start-up moved unchanged into runVariants.

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	_ "github.com/wowsims/wotlk/sim/common"
	"github.com/wowsims/wotlk/sim/common/wotlk"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
	"github.com/wowsims/wotlk/sim/shaman"
	"github.com/wowsims/wotlk/sim/shaman/enhancement"
	"google.golang.org/protobuf/encoding/protojson"
	googleproto "google.golang.org/protobuf/proto"
)

func main() {
	core.EnableStationMode() // every switch below is read in station mode only (sim/core/station.go)
	dir := flag.String("dir", "../inputs/enh", "folder with *.apl.json variants")
	gear := flag.String("gear", "p1", "gear set name in ui/enhancement_shaman/gear_sets")
	dur := flag.Float64("dur", 300, "fight length in seconds")
	iter := flag.Int("iter", 5000, "iterations per variant")
	seed := flag.Int64("seed", 4242, "random seed (same for every variant)")
	exportPath := flag.String("export", "", "WowSimsExporter JSON (gear, talents, glyphs) instead of -gear")
	bonusSP := flag.Float64("sp", 0, "extra spell power on top of the gear (planned spell power gear)")
	bonusAP := flag.Float64("ap", 0, "(x10) extra attack power on top of the gear (e.g. a flat weapon enchant)")
	bonusStats := flag.String("bonus-stats", "", "(x21) extra stats on top of the gear, proto Stat names: "+
		"StatSpellHit=26,StatMeleeHit=26 (negative values allowed)")
	potion := flag.String("potion", "speed", "(x10) combat (and -prepot) potion: speed | wildmagic")
	prepotion := flag.String("prepotion", "", "(x11) prepull potion if different from -potion: speed | wildmagic (implies -prepot)")
	flaskName := flag.String("flask", "endlessrage", "(x12) flask: endlessrage (+180 AP, the default so far) | frostwyrm (+125 spell power) | none")
	targets := flag.Int("targets", 1, "(x13) number of identical default targets (level 83 boss dummies) for cleave / AoE lists")
	breakdownPath := flag.String("breakdown", "", "(x15) write <path>_<variant>.json per variant: player, buffs, debuffs, "+
		"encounter and per-ability damage per second / casts / hits / crits of the player and its pets, averaged over all iterations")
	weights := flag.Bool("weights", false, "stat weights (EP, spell power = 1) for the FIRST variant instead of DPS runs")
	manaMode := flag.String("mana", "full", "mana supply: full (WoWSims' full raid buffs incl. Mana Spring, Mana Tide), "+
		"raid (as in raid logs of 2026-10-11: Replenishment, Judgement and Blessing of Wisdom, no Mana Spring, no "+
		"Mana Tide in the party, own water totem Healing Stream), solo (no mana from others at all)")
	support := flag.String("support", "full", "raid support: full (WoWSims' full buffs/debuffs) or melee10 (no caster "+
		"support: no Totem of Wrath/Demonic Pact, Moonkin, Elemental Oath, Wrath of Air from others, Misery, Improved "+
		"Faerie Fire, Curse of the Elements/Earth and Moon/Ebon Plaguebringer, spell crit debuffs)")
	prepot := flag.Bool("prepot", false, "(2026-10-12) also a prepull Potion of Speed (WoWSims drinks it at -1 s)")
	// (x34, 2026-10-18) Sapper Charges and Saronite Bombs only with Engineering, Engineering = Goblin Engineering;
	// WoWSims' own registerExplosivesCD drops both without Engineering
	explosives := flag.Bool("explosives", false, "(x35) Global Thermal Sapper Charge + Saronite Bomb on cooldown (needs Engineering)")
	// (x39, 2026-10-19) WoWSims' own Conjured Flame Cap (consumes.go: +80 fire spell power
	// 60 s, 3 min cd, melee proc 40 fire = client 28714 / 28715)
	flameCap := flag.Bool("flamecap", false, "(x39) Flame Cap as the conjured consumable")
	buffsFile := flag.String("buffs", "", "(2026-10-12) JSON file with raidBuffs, partyBuffs, individualBuffs, debuffs "+
		"(WoWSims protojson field names) that REPLACE the -support / -mana buff presets - for a real raid's buffs")
	extraItems := flag.String("extra-items", "", "(x18) db.json-style {\"items\": [...]} file with Whitemane custom items "+
		"(stats only; known ids are never replaced)")
	itemOverrides := flag.String("item-overrides", "", "(x26) db.json-style file whose records REPLACE items of the database "+
		"(client-data correction); applied after -extra-items")
	blockList := flag.String("blocks", "", "(x57) <seed>:<dur>,<seed>:<dur>,...: run every (seed, fight length) block in "+
		"this process, in list order, exactly as a separate process with -seed <seed> -dur <dur> would run it (fresh "+
		"request and sim per block). Block k (from 0) prints the line \"block <k> seed <s> dur <d> iter <n>\", then the "+
		"lines a separate process prints after its start-up, its result line(s) unchanged; -breakdown writes "+
		"<path>_b<k>_<variant>.json. Replaces -seed and -dur; not with -weights")
	flag.Parse()
	// (x37, 2026-10-18) the sensitivity-sweep switches (sim/core/x37_switches.go): a malformed value stops the run
	// before any sim (mechanics register, RANGES-v2.md "Proposed switches")
	if len(core.X37Errors) > 0 {
		for _, e := range core.X37Errors {
			fmt.Println("x37 switch refused:", e)
		}
		os.Exit(2)
	}
	// (x57) the block list is checked before any sim; a set -blocks (even an empty one) means block mode
	var blocks []simBlock
	blocksSet, clash := false, ""
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "blocks":
			blocksSet = true
		case "seed", "dur":
			clash += " -" + f.Name
		}
	})
	if blocksSet {
		var err error
		if blocks, err = parseBlocks(*blockList); err != nil {
			fmt.Println("-blocks:", err)
			os.Exit(2)
		}
		if *weights {
			clash += " -weights"
		}
		if clash != "" {
			fmt.Println("-blocks cannot be combined with" + clash)
			os.Exit(2)
		}
	}
	enhancement.RegisterEnhancementShaman()
	wotlk.RegisterStationItemEffects() // Memento of Tyrande, Darkmoon Card: Illusion (the database brings the upgraded copies)
	if *extraItems != "" {
		added, skipped, err := core.LoadExtraItems(*extraItems)
		if err != nil {
			fmt.Println("extra items:", err)
			os.Exit(1)
		}
		fmt.Printf("extra items %s: %d added, %d already in the database (kept): %v\n", *extraItems, len(added), len(skipped), skipped)
	}
	// (x26, 2026-10-14) client-data correction: after the extra items, so custom items are corrected too
	if *itemOverrides != "" {
		replaced, unknown, err := core.LoadItemOverrides(*itemOverrides)
		if err != nil {
			fmt.Println("item overrides:", err)
			os.Exit(1)
		}
		fmt.Printf("item overrides %s: %d replaced, %d unknown ids (not added)\n", *itemOverrides, len(replaced), len(unknown))
		// (x29) the same file may carry "enchants": client enchant stats
		erep, eunk, err := core.LoadEnchantOverrides(*itemOverrides)
		if err != nil {
			fmt.Println("enchant overrides:", err)
			os.Exit(1)
		}
		fmt.Printf("enchant overrides %s: %d replaced %v, %d unknown %v\n", *itemOverrides, len(erep), erep, len(eunk), eunk)
	}
	// switch entries that name an upgraded copy are read as its effect item's (sim/core/station_variants.go)
	for _, t := range core.StationTranslations {
		fmt.Println("station translation:", t)
	}

	// (x57) everything from here on is the run of one process; runVariants builds a fresh request each time
	o := &runFlags{dir: dir, gear: gear, iter: iter, exportPath: exportPath, bonusSP: bonusSP, bonusAP: bonusAP,
		bonusStats: bonusStats, potion: potion, prepotion: prepotion, flaskName: flaskName, targets: targets,
		breakdownPath: breakdownPath, weights: weights, manaMode: manaMode, support: support, prepot: prepot,
		explosives: explosives, flameCap: flameCap, buffsFile: buffsFile}
	if !blocksSet {
		runVariants(o, *seed, *dur, nil) // x56: one run, its exit checks inside
		return
	}
	failedBlocks := 0
	for k := range blocks {
		b := &blocks[k]
		// the only process state a sim changes (an inventory of the package-level state): the x37 usage
		// registry and the shaman package's print-once guards, back to a fresh process's state
		core.X57ResetBlockState()
		shaman.X57ResetBlockState()
		fmt.Printf("block %d seed %d dur %s iter %d\n", b.index, b.seed, strconv.FormatFloat(b.dur, 'g', -1, 64), *iter)
		failed, variants := runVariants(o, b.seed, b.dur, b)
		// the end of a separate process: the same checks and lines (an unmatched x37 entry first, as x56's defers run)
		if unused := core.X37Unused(); len(unused) > 0 {
			fmt.Println("ERROR: x37 switch entries that matched nothing:", unused)
			failedBlocks++
		} else if failed > 0 {
			fmt.Printf("ERROR: %d of %d variants refused or failed\n", failed, variants)
			failedBlocks++
		}
	}
	if failedBlocks > 0 {
		fmt.Printf("ERROR: %d of %d blocks ended with an error\n", failedBlocks, len(blocks))
		os.Exit(2)
	}
}

// runFlags (x57): the flags the run of one process reads, so runVariants can read them under their x56 names.
type runFlags struct {
	dir, gear, exportPath, bonusStats, potion, prepotion, flaskName, breakdownPath, manaMode, support, buffsFile *string
	iter, targets                                                                                                *int
	bonusSP, bonusAP                                                                                             *float64
	weights, prepot, explosives, flameCap                                                                        *bool
}

// simBlock (x57): one block of -blocks.
type simBlock struct {
	index int
	seed  int64
	dur   float64
}

// parseBlocks (x57): "<seed>:<dur>,<seed>:<dur>,...". A seed is read as the flag package reads -seed (strconv.ParseInt
// base 0), a length as it reads -dur (strconv.ParseFloat), so a block runs exactly what -seed <seed> -dur <dur> runs.
func parseBlocks(list string) ([]simBlock, error) {
	var out []simBlock
	for k, part := range strings.Split(list, ",") {
		sd := strings.Split(part, ":")
		if len(sd) != 2 {
			return nil, fmt.Errorf("block %d %q: expected <seed>:<dur>", k, part)
		}
		seed, err := strconv.ParseInt(sd[0], 0, 64)
		if err != nil {
			return nil, fmt.Errorf("block %d %q: seed: %v", k, part, err)
		}
		dur, err := strconv.ParseFloat(sd[1], 64)
		if err != nil {
			return nil, fmt.Errorf("block %d %q: dur: %v", k, part, err)
		}
		out = append(out, simBlock{index: k, seed: seed, dur: dur})
	}
	return out, nil
}

// runVariants (x57) is x56's main from the buff presets on, unchanged except the lines marked x57: every *.apl.json
// variant of -dir on the gear, with seed and fight length as given. blk is nil for a run without -blocks; then x56's
// exit checks run when it returns. Returns the refused or failed variants and the variant count.
func runVariants(o *runFlags, seedV int64, durV float64, blk *simBlock) (failed, variants int) {
	dir, gear, iter, exportPath, bonusSP, bonusAP, bonusStats := o.dir, o.gear, o.iter, o.exportPath, o.bonusSP, o.bonusAP, o.bonusStats
	potion, prepotion, flaskName, targets, breakdownPath, weights := o.potion, o.prepotion, o.flaskName, o.targets, o.breakdownPath, o.weights
	manaMode, support, prepot, explosives, flameCap, buffsFile := o.manaMode, o.support, o.prepot, o.explosives, o.flameCap, o.buffsFile
	seed, dur := &seedV, &durV

	raidBuffs := googleproto.Clone(core.FullRaidBuffs).(*proto.RaidBuffs)
	partyBuffs := googleproto.Clone(core.FullPartyBuffs).(*proto.PartyBuffs)
	indBuffs := googleproto.Clone(core.FullIndividualBuffs).(*proto.IndividualBuffs)
	debuffs := googleproto.Clone(core.FullDebuffs).(*proto.Debuffs)
	water := proto.WaterTotem_ManaSpringTotem
	switch *manaMode {
	case "full":
	case "raid", "solo":
		raidBuffs.ManaSpringTotem = proto.TristateEffect_TristateEffectMissing
		partyBuffs.ManaTideTotems = 0
		indBuffs.JudgementsOfTheWise = false // one Replenishment source (Vampiric Touch) is enough, they do not stack
		water = proto.WaterTotem_HealingStreamTotem
		if *manaMode == "solo" {
			indBuffs.VampiricTouch = false
			indBuffs.BlessingOfWisdom = proto.TristateEffect_TristateEffectMissing
			debuffs.JudgementOfWisdom = false
		}
	default:
		fmt.Println("unknown -mana", *manaMode)
		os.Exit(1)
	}
	switch *support {
	case "full":
	case "melee10":
		// a 10-man without caster support: no spell power aura, spell crit aura, other shaman's Wrath of Air,
		// spell crit / spell damage / spell hit debuffs
		raidBuffs.TotemOfWrath = false
		raidBuffs.DemonicPactSp = 0
		raidBuffs.MoonkinAura = proto.TristateEffect_TristateEffectMissing
		raidBuffs.ElementalOath = false
		raidBuffs.WrathOfAirTotem = false
		debuffs.Misery = false
		debuffs.FaerieFire = proto.TristateEffect_TristateEffectRegular
		debuffs.CurseOfElements = false
		debuffs.EarthAndMoon = false
		debuffs.EbonPlaguebringer = false
		debuffs.ImprovedScorch = false
		debuffs.ShadowMastery = false
		debuffs.TotemOfWrath = false
	case "nomeleecrit":
		// full support except the 5% melee crit aura (Leader of the Pack / Rampage)
		raidBuffs.LeaderOfThePack = proto.TristateEffect_TristateEffectMissing
		raidBuffs.Rampage = false
	default:
		fmt.Println("unknown -support", *support)
		os.Exit(1)
	}
	// (x20, 2026-10-14) HEROIC_PRESENCE=1: a Draenei in the party (+1 % melee and spell hit). The presets above have the
	// 3 % spell hit debuff but no Draenei.
	if os.Getenv("HEROIC_PRESENCE") == "1" {
		partyBuffs.HeroicPresence = true
	}
	// (x31, 2026-10-14) RAID_SOE=regular: the raid's Strength of Earth Totem WITHOUT Enhancing Totems (one enhancer
	// with the talent improves it for the whole raid; unimproved it equals Horn of Winter, they do not stack).
	// For the talent question Enhancing Totems 3/3 vs Ancestral Knowledge 5/5. Unset = the preset (improved).
	if os.Getenv("RAID_SOE") == "regular" {
		raidBuffs.StrengthOfEarthTotem = proto.TristateEffect_TristateEffectRegular
	}
	// (x33, 2026-10-16) PROF1 / PROF2: the character's professions as proto Profession names (Engineering, Skinning,
	// Alchemy, Jewelcrafting, ...) for the profession BIS profiles. Unset = x32: Profession1 Engineering, no Profession2.
	// An unknown name stops the run - never a silent run without the profession.
	profession := func(key string, def proto.Profession) proto.Profession {
		v := strings.TrimSpace(os.Getenv(key))
		if v == "" {
			return def
		}
		p, ok := proto.Profession_value[v]
		if !ok {
			fmt.Println(key+": unknown profession", v)
			os.Exit(2)
		}
		return proto.Profession(p)
	}
	prof1 := profession("PROF1", proto.Profession_Engineering)
	prof2 := profession("PROF2", proto.Profession_ProfessionUnknown)
	// (x34, 2026-10-16) NO_MELEE_HASTE=1: a raid without any melee haste aura (Patchwerk 25 example: Call of the
	// Elements dropped Nature Resistance in the air slot, no Windfury Totem, no Icy Talons). The raid's Windfury Totem
	// and Icy Talons are removed and the shaman's own air totem is none. Unset = x33.
	airTotem := proto.AirTotem_WindfuryTotem
	if os.Getenv("NO_MELEE_HASTE") == "1" {
		raidBuffs.WindfuryTotem = proto.TristateEffect_TristateEffectMissing
		raidBuffs.IcyTalons = false
		airTotem = proto.AirTotem_NoAirTotem
	}
	// (x37, 2026-10-18) AIR_TOTEM=none|windfury|wrathofair: the shaman's own air totem only (the raid's auras stay;
	// NO_MELEE_HASTE still removes those). Unset = as above (mechanics register E02e)
	switch os.Getenv("AIR_TOTEM") {
	case "":
	case "none":
		airTotem = proto.AirTotem_NoAirTotem
	case "windfury":
		airTotem = proto.AirTotem_WindfuryTotem
	case "wrathofair":
		airTotem = proto.AirTotem_WrathOfAirTotem
	default:
		fmt.Println("unknown AIR_TOTEM:", os.Getenv("AIR_TOTEM"))
		os.Exit(2)
	}
	// (x36, 2026-10-18) FIRE_TOTEM=none|magma|searing|flametongue: the fire totem Call of the Elements drops (for a
	// fire totem comparison). Unset = magma = x35. An unknown value is refused.
	fireTotem := proto.FireTotem_MagmaTotem
	switch os.Getenv("FIRE_TOTEM") {
	case "", "magma":
	case "none":
		fireTotem = proto.FireTotem_NoFireTotem
	case "searing":
		fireTotem = proto.FireTotem_SearingTotem
	case "flametongue":
		fireTotem = proto.FireTotem_FlametongueTotem
	default:
		fmt.Println("unknown FIRE_TOTEM:", os.Getenv("FIRE_TOTEM"))
		os.Exit(2)
	}
	// (x54, 2026-12-07) RACE=orc|troll: the character's race. Unset or orc
	// = x53 exactly: the player literal below keeps its Orc line (the default race). Troll: Berserking 26297 instead of Blood Fury 33697, no Command, no Axe Specialization, the Troll base stat
	// offsets (sim/core/racials.go, base_stats.go). Any other value stops the run - never a silent run as an Orc.
	race := proto.Race_RaceOrc
	switch os.Getenv("RACE") {
	case "", "orc":
	case "troll":
		race = proto.Race_RaceTroll
	default:
		fmt.Println("unknown RACE:", os.Getenv("RACE"), "(orc | troll)")
		os.Exit(2)
	}
	if os.Getenv("RACE") != "" {
		fmt.Printf("race %s (RACE=%s)\n", race, os.Getenv("RACE"))
	}
	if *buffsFile != "" {
		data, err := os.ReadFile(*buffsFile)
		if err != nil {
			fmt.Println("buffs file:", err)
			os.Exit(1)
		}
		var parts map[string]json.RawMessage
		if err := json.Unmarshal(data, &parts); err != nil {
			fmt.Println("buffs file:", err)
			os.Exit(1)
		}
		targets := map[string]googleproto.Message{"raidBuffs": raidBuffs, "partyBuffs": partyBuffs,
			"individualBuffs": indBuffs, "debuffs": debuffs}
		for key := range parts {
			if _, ok := targets[key]; !ok {
				fmt.Println("buffs file: unknown section", key)
				os.Exit(1)
			}
		}
		for key, msg := range targets {
			raw, ok := parts[key]
			if !ok {
				fmt.Println("buffs file: missing section", key)
				os.Exit(1)
			}
			// protojson.Unmarshal resets the message first: the file replaces the preset completely, and an unknown
			// field name is an error (no silently ignored typo)
			if err := protojson.Unmarshal(raw, msg); err != nil {
				fmt.Println("buffs file:", key, err)
				os.Exit(1)
			}
		}
		fmt.Println("buffs from", *buffsFile)
	}

	talents := "053030152-30405003105021333031131031051"
	exportGlyph3 := int32(-1)
	var exportGear *proto.EquipmentSpec
	if *exportPath != "" {
		var e struct {
			Talents string `json:"talents"`
			Glyphs  struct {
				Major []string `json:"major"`
			} `json:"glyphs"`
			Gear struct {
				Items []*struct {
					ID      int32   `json:"id"`
					Enchant int32   `json:"enchant"`
					Gems    []int32 `json:"gems"`
				} `json:"items"`
			} `json:"gear"`
		}
		data, err := os.ReadFile(*exportPath)
		if err != nil {
			panic(err)
		}
		if err := json.Unmarshal(data, &e); err != nil {
			panic(err)
		}
		exportGear = &proto.EquipmentSpec{}
		var skipped []int32
		for _, it := range e.Gear.Items {
			spec := &proto.ItemSpec{}
			if it != nil {
				if _, ok := core.ItemsByID[it.ID]; ok {
					spec = &proto.ItemSpec{Id: it.ID, Enchant: it.Enchant, Gems: it.Gems}
				} else if it.ID != 0 {
					skipped = append(skipped, it.ID) // Whitemane custom item, not in the WoWSims database
				}
			}
			exportGear.Items = append(exportGear.Items, spec)
		}
		talents = e.Talents
		for _, g := range e.Glyphs.Major {
			if g == "Glyph of Stormstrike" {
				exportGlyph3 = int32(proto.ShamanMajorGlyph_GlyphOfStormstrike)
			}
		}
		fmt.Printf("export %s: %d items, not in the WoWSims database (empty slots): %v, glyphs %v\n",
			*exportPath, len(e.Gear.Items), skipped, e.Glyphs.Major)
	}

	files, err := filepath.Glob(filepath.Join(*dir, "*.apl.json"))
	if err != nil || len(files) == 0 {
		fmt.Println("no variant files in", *dir)
		os.Exit(1)
	}
	sort.Strings(files)
	gs := core.GetGearSet("ui/enhancement_shaman/gear_sets", *gear).GearSet
	if exportGear != nil {
		gs = exportGear
	}
	var base float64
	haveBase, failed := false, 0
	variants = len(files) // (x57)
	// (x57) with -blocks the caller runs these two checks after each block
	if blk == nil {
		// (audit r3) refused or failed variants make the whole run exit 2, after the others have been printed
		defer func() {
			if failed > 0 {
				fmt.Printf("ERROR: %d of %d variants refused or failed\n", failed, len(files))
				os.Exit(2)
			}
		}()
		// (x37, 2026-10-18) an item / spell / pet named in PROC_OVERRIDE, SPELL_DMG_MULT, PET_DMG_MULT, or FE_HIT /
		// FE_SPELL_MISS without a Fire Elemental, that never matched: the switch did nothing - refused, not silent
		defer func() {
			if unused := core.X37Unused(); len(unused) > 0 {
				fmt.Println("ERROR: x37 switch entries that matched nothing:", unused)
				os.Exit(2)
			}
		}()
	}
	for i, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			panic(err)
		}
		rot := &proto.APLRotation{}
		if err := protojson.Unmarshal(data, rot); err != nil {
			fmt.Println(f, "APL parse error:", err)
			os.Exit(1)
		}
		name := strings.TrimSuffix(filepath.Base(f), ".apl.json")
		// "_ftmax": max-rank Flametongue on BOTH weapons instead of WoWSims' down-ranked main hand
		imbueMh := proto.ShamanImbue_FlametongueWeaponDownrank
		if strings.Contains(name, "_ftmax") {
			imbueMh = proto.ShamanImbue_FlametongueWeapon
		}
		// "wf_" prefix: Windfury main hand / Flametongue off hand (the classic melee build)
		if strings.HasPrefix(name, "wf_") || strings.Contains(name, "_wf_") {
			imbueMh = proto.ShamanImbue_WindfuryWeapon
		}
		// (x37, 2026-10-18) "_wfoh": Windfury in the off hand too - the only setup where WF_OH_AP_DOUBLE acts
		// (mechanics register M04c; the gate test_x37.py uses it)
		imbueOh := proto.ShamanImbue_FlametongueWeapon
		if strings.Contains(name, "_wfoh") {
			imbueOh = proto.ShamanImbue_WindfuryWeapon
		}
		glyph3 := int32(proto.ShamanMajorGlyph_GlyphOfFeralSpirit)
		if strings.Contains(name, "_ssglyph") {
			glyph3 = int32(proto.ShamanMajorGlyph_GlyphOfStormstrike)
		}
		// an export brings its own third glyph; "_fsglyph" tries Feral Spirit instead
		if exportGlyph3 >= 0 && !strings.Contains(name, "_fsglyph") {
			glyph3 = exportGlyph3
		}
		majors := [3]int32{int32(proto.ShamanMajorGlyph_GlyphOfFireNova), int32(proto.ShamanMajorGlyph_GlyphOfFlametongueWeapon), glyph3}
		// (x8) GLYPHS=FireNova,FlametongueWeapon,LightningBolt: the three major glyphs by name (proto GlyphOf<name>);
		// an unknown name, a duplicate or not exactly three names refuse the run (exit 2)
		if g := os.Getenv("GLYPHS"); g != "" {
			parts := strings.Split(g, ",")
			if len(parts) != 3 {
				fmt.Println("GLYPHS needs exactly 3 names:", g)
				os.Exit(2)
			}
			seen := map[int32]bool{}
			for k, p := range parts {
				v, ok := proto.ShamanMajorGlyph_value["ShamanMajorGlyph_GlyphOf"+strings.TrimSpace(p)]
				if !ok {
					v, ok = proto.ShamanMajorGlyph_value["GlyphOf"+strings.TrimSpace(p)]
				}
				if !ok || seen[v] {
					fmt.Println("unknown or duplicate glyph:", p)
					os.Exit(2)
				}
				seen[v] = true
				majors[k] = v
			}
		}
		player := &proto.Player{
			Name:          "Enh",
			Race:          proto.Race_RaceOrc,
			Class:         proto.Class_ClassShaman,
			Equipment:     gs,
			TalentsString: talents,
			Glyphs: &proto.Glyphs{
				Major1: majors[0],
				Major2: majors[1],
				Major3: majors[2],
			},
			Consumes: &proto.Consumes{
				Flask:         proto.Flask_FlaskOfEndlessRage,
				Food:          proto.Food_FoodFishFeast,
				DefaultPotion: proto.Potions_PotionOfSpeed,
			},
			Profession1: prof1,
			Profession2: prof2,
			Spec: &proto.Player_EnhancementShaman{EnhancementShaman: &proto.EnhancementShaman{
				Options: &proto.EnhancementShaman_Options{
					Shield:   proto.ShamanShield_LightningShield,
					SyncType: proto.ShamanSyncType_Auto,
					ImbueMh:  imbueMh,
					ImbueOh:  imbueOh,
					Totems: &proto.ShamanTotems{
						Earth:            proto.EarthTotem_StrengthOfEarthTotem,
						Air:              airTotem,
						Water:            water,
						Fire:             fireTotem,
						UseFireElemental: true,
					},
				},
			}},
			Buffs:    indBuffs,
			Rotation: rot,
		}
		player.Race = race // (x54) RACE; the literal's Orc is the unset default
		pot := proto.Potions_PotionOfSpeed
		switch *potion {
		case "speed":
		case "wildmagic":
			pot = proto.Potions_PotionOfWildMagic
		default:
			fmt.Println("unknown -potion:", *potion)
			os.Exit(2)
		}
		player.Consumes.DefaultPotion = pot
		switch *flaskName {
		case "endlessrage":
		case "frostwyrm":
			player.Consumes.Flask = proto.Flask_FlaskOfTheFrostWyrm
		case "none":
			player.Consumes.Flask = proto.Flask_FlaskUnknown
		default:
			fmt.Println("unknown -flask:", *flaskName)
			os.Exit(2)
		}
		if *prepot {
			player.Consumes.PrepopPotion = pot
		}
		if *explosives {
			player.Consumes.ThermalSapper = true
			player.Consumes.FillerExplosive = proto.Explosive_ExplosiveSaroniteBomb
		}
		if *flameCap {
			player.Consumes.DefaultConjured = proto.Conjured_ConjuredFlameCap
		}
		switch *prepotion {
		case "":
		case "speed":
			player.Consumes.PrepopPotion = proto.Potions_PotionOfSpeed
		case "wildmagic":
			player.Consumes.PrepopPotion = proto.Potions_PotionOfWildMagic
		default:
			fmt.Println("unknown -prepotion:", *prepotion)
			os.Exit(2)
		}
		if *bonusSP != 0 || *bonusAP != 0 || *bonusStats != "" {
			var bs stats.Stats
			bs[stats.SpellPower] = *bonusSP
			bs[stats.AttackPower] = *bonusAP
			// (x21) -bonus-stats StatSpellHit=26,StatMeleeHit=26 (proto Stat names, negative allowed): exact stat steps
			// for hit/expertise sweeps and stat weights on a fixed set
			for _, part := range strings.Split(*bonusStats, ",") {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				kv := strings.SplitN(part, "=", 2)
				idx, ok := proto.Stat_value[strings.TrimSpace(kv[0])]
				if len(kv) != 2 || !ok {
					fmt.Println("-bonus-stats: unknown stat or missing value:", part)
					os.Exit(2)
				}
				v, err := strconv.ParseFloat(strings.TrimSpace(kv[1]), 64)
				if err != nil {
					fmt.Println("-bonus-stats:", part, err)
					os.Exit(2)
				}
				bs[idx] += v
			}
			player.BonusStats = &proto.UnitStats{Stats: bs[:]}
		}
		if *targets < 1 {
			fmt.Println("-targets must be at least 1")
			os.Exit(2)
		}
		encounter := &proto.Encounter{Duration: *dur, DurationVariation: 5}
		for t := 0; t < *targets; t++ {
			encounter.Targets = append(encounter.Targets, core.NewDefaultTarget())
		}
		// (2026-10-12, audit r2) APL validation warnings - e.g. an aura that does not exist in this run - make WoWSims
		// treat the condition as nil = TRUE (an "if Lava Surge is up" cast became an unconditional Lava Burst). They
		// were silent; now every warning is printed and the variant is refused unless APL_WARN_OK=1.
		// (audit r3) checked before BOTH modes (DPS and -weights); a refused variant makes the run exit 2.
		cs := core.ComputeStats(&proto.ComputeStatsRequest{
			Raid: core.SinglePlayerRaidProto(player, partyBuffs, raidBuffs, debuffs), Encounter: encounter})
		var aplWarn []string
		if ps := cs.GetRaidStats().GetParties(); len(ps) > 0 && len(ps[0].GetPlayers()) > 0 {
			rs := ps[0].GetPlayers()[0].GetRotationStats()
			for j, a := range rs.GetPrepullActions() {
				for _, w := range a.GetWarnings() {
					aplWarn = append(aplWarn, fmt.Sprintf("prepull %d: %s", j+1, w))
				}
			}
			for j, a := range rs.GetPriorityList() {
				for _, w := range a.GetWarnings() {
					aplWarn = append(aplWarn, fmt.Sprintf("priority %d: %s", j+1, w))
				}
			}
		}
		for _, w := range aplWarn {
			fmt.Println(name, "APL WARNING:", w)
		}
		if len(aplWarn) > 0 && os.Getenv("APL_WARN_OK") != "1" {
			fmt.Println(name, "ERROR: APL validation warnings (set APL_WARN_OK=1 to run anyway)")
			failed++
			continue
		}
		if *weights {
			weigh := []proto.Stat{proto.Stat_StatSpellPower, proto.Stat_StatAttackPower, proto.Stat_StatIntellect,
				proto.Stat_StatAgility, proto.Stat_StatStrength, proto.Stat_StatMeleeHit, proto.Stat_StatSpellHit,
				proto.Stat_StatMeleeCrit, proto.Stat_StatSpellCrit, proto.Stat_StatMeleeHaste, proto.Stat_StatSpellHaste,
				proto.Stat_StatExpertise, proto.Stat_StatArmorPenetration, proto.Stat_StatMP5}
			wres := core.StatWeights(&proto.StatWeightsRequest{
				Player:          player,
				RaidBuffs:       raidBuffs,
				PartyBuffs:      partyBuffs,
				Debuffs:         debuffs,
				Encounter:       encounter,
				SimOptions:      &proto.SimOptions{Iterations: int32(*iter), RandomSeed: *seed},
				StatsToWeigh:    weigh,
				EpReferenceStat: proto.Stat_StatSpellPower,
			})
			w, sd := wres.Dps.Weights.Stats, wres.Dps.WeightsStdev.Stats
			ep := wres.Dps.EpValues.Stats
			fmt.Printf("stat weights for %s (DPS per point, +- stdev, EP with spell power = 1):\n", name)
			for _, s := range weigh {
				fmt.Printf("  %-22s %8.4f +- %6.4f   EP %6.3f\n", s.String(), w[s], sd[s], ep[s])
			}
			return
		}
		req := &proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, partyBuffs, raidBuffs, debuffs),
			Encounter:  encounter,
			SimOptions: &proto.SimOptions{Iterations: int32(*iter), RandomSeed: *seed, Debug: os.Getenv("SIMLOG") != ""},
		}
		res := core.RunRaidSim(req)
		if res.ErrorResult != "" {
			fmt.Println(name, "ERROR:", res.ErrorResult)
			failed++
			continue
		}
		if f := os.Getenv("SIMLOG"); f != "" { // (2026-10-12) full event log of the run into this file (use -iter 1)
			logPath := f + "_" + name + ".log"
			if blk != nil { // (x57) one log per block
				logPath = fmt.Sprintf("%s_b%d_%s.log", f, blk.index, name)
			}
			_ = os.WriteFile(logPath, []byte(res.Logs), 0o644)
		}
		if *breakdownPath != "" {
			bdPath := *breakdownPath + "_" + name + ".json"
			if blk != nil { // (x57) one breakdown per block
				bdPath = fmt.Sprintf("%s_b%d_%s.json", *breakdownPath, blk.index, name)
			}
			writeBreakdown(bdPath, player, raidBuffs, partyBuffs, debuffs, encounter, res, *iter, cs)
		}
		dps := res.RaidMetrics.Dps
		if i == 0 {
			base, haveBase = dps.Avg, true
		}
		// (audit r3) no difference without a valid base (the first variant refused or failed)
		delta := "    n/a"
		if haveBase {
			delta = fmt.Sprintf("%+7.1f", dps.Avg-base)
		}
		fmt.Printf("%-34s %8.1f DPS (+-%4.1f)  vs %s %s |", name, dps.Avg, dps.Stdev/math.Sqrt(float64(*iter)),
			strings.TrimSuffix(filepath.Base(files[0]), ".apl.json"), delta)
		// casts per minute of the key spells
		key := map[int32]string{17364: "SS", 60103: "LL", 49233: "FS", 49231: "ES", 49238: "LB", 61657: "FN", 49281: "LS"}
		p := res.RaidMetrics.Parties[0].Players[0]
		casts := map[string]float64{}
		var orbHits, orbDmg, allDmg float64
		for _, a := range p.Actions {
			for _, t := range a.Targets {
				allDmg += t.Damage
				if n, ok := key[a.Id.GetSpellId()]; ok {
					casts[n] += float64(t.Casts)
				}
				if a.Id.GetSpellId() == 49279 {
					orbHits += float64(t.Hits) + float64(t.Crits)
					orbDmg += t.Damage
				}
			}
		}
		mins := float64(*iter) * (*dur / 60)
		for _, n := range []string{"LB", "SS", "FS", "ES", "FN", "LS", "LL"} {
			fmt.Printf(" %s %.1f", n, casts[n]/mins)
		}
		// (2026-10-12) cooldown uses per fight, to check the WAIT/BF_FOR experiments (whitemane_waits.go)
		cds := map[int32]string{54758: "gloves", 33697: "BF", 51533: "wolves", 2894: "FE", 30823: "SR"}
		cdN := map[string]float64{}
		for _, a := range p.Actions {
			if n, ok := cds[a.Id.GetSpellId()]; ok {
				for _, t := range a.Targets {
					cdN[n] += float64(t.Casts)
				}
			}
		}
		fmt.Printf(" | per fight:")
		for _, n := range []string{"gloves", "BF", "wolves", "FE", "SR"} {
			fmt.Printf(" %s %.2f", n, cdN[n]/float64(*iter))
		}
		fmt.Printf(" | LS orbs %.1f/min, %.1f%% of damage | OOM %.1f s\n", orbHits/mins, 100*orbDmg/allDmg, p.SecondsOomAvg)
	}
	return // (x57)
}

// writeBreakdown (x15): the exact inputs and the per-ability results of one variant as JSON. Damage and counts in the
// metrics are sums over all iterations; per second = sum / (iterations x average iteration length).
func writeBreakdown(path string, player *proto.Player, rb *proto.RaidBuffs, pb *proto.PartyBuffs, db *proto.Debuffs,
	enc *proto.Encounter, res *proto.RaidSimResult, iters int, cs *proto.ComputeStatsResult) {
	// (x43, 2026-10-25) final_stats: the buffed character sheet (ratings, not percentages) for log calibration
	final := map[string]float64{}
	if ps := cs.GetRaidStats().GetParties(); len(ps) > 0 && len(ps[0].GetPlayers()) > 0 {
		fs := stats.FromFloatArray(ps[0].GetPlayers()[0].GetFinalStats().GetStats())
		for i := 0; i < int(stats.Len); i++ {
			final[stats.Stat(i).StatName()] = fs[i]
		}
	}
	raw := func(msg googleproto.Message) json.RawMessage {
		b, err := protojson.Marshal(msg)
		if err != nil {
			return json.RawMessage(`null`)
		}
		return b
	}
	secs := float64(iters) * res.AvgIterationDuration
	type row struct {
		Unit        string          `json:"unit"`
		ID          json.RawMessage `json:"id"`
		DPS         float64         `json:"dps"`
		CastsPerMin float64         `json:"casts_per_min"`
		Casts       int64           `json:"casts"`
		Hits        int64           `json:"hits"`
		Crits       int64           `json:"crits"`
		Misses      int64           `json:"misses"`
		Dodges      int64           `json:"dodges"`
		Parries     int64           `json:"parries"`
		Glances     int64           `json:"glances"`
		Damage      float64         `json:"damage_total"`
	}
	var rows []row
	sum := 0.0
	add := func(unit string, acts []*proto.ActionMetrics) {
		for _, a := range acts {
			r := row{Unit: unit, ID: raw(a.Id)}
			for _, t := range a.Targets {
				r.Casts += int64(t.Casts)
				r.Hits += int64(t.Hits)
				r.Crits += int64(t.Crits)
				r.Misses += int64(t.Misses)
				r.Dodges += int64(t.Dodges)
				r.Parries += int64(t.Parries)
				r.Glances += int64(t.Glances)
				r.Damage += t.Damage
			}
			r.DPS = r.Damage / secs
			r.CastsPerMin = float64(r.Casts) / secs * 60
			sum += r.DPS
			rows = append(rows, r)
		}
	}
	p := res.RaidMetrics.Parties[0].Players[0]
	add(p.Name, p.Actions)
	for _, pet := range p.Pets {
		add(pet.Name, pet.Actions)
	}
	auras := []json.RawMessage{}
	for _, a := range p.Auras {
		auras = append(auras, raw(a))
	}
	out := map[string]interface{}{
		"iterations": iters, "avg_iteration_seconds": res.AvgIterationDuration, "dps_total": p.Dps.Avg,
		"dps_sum_of_rows": sum, "player": raw(player), "raid_buffs": raw(rb), "party_buffs": raw(pb),
		"debuffs": raw(db), "encounter": raw(enc), "abilities": rows, "auras": auras, "final_stats": final,
		"env": map[string]string{"WHITEMANE": os.Getenv("WHITEMANE"), "FT_ICD_PER_HAND": os.Getenv("FT_ICD_PER_HAND"),
			"REACTION_MS": os.Getenv("REACTION_MS"), "CASTPAUSE": os.Getenv("CASTPAUSE"), "FE_WAIT": os.Getenv("FE_WAIT"),
			"FE_PROCS": os.Getenv("FE_PROCS"), "ED_SPELL_CRIT": os.Getenv("ED_SPELL_CRIT"),
			"SS_DMG_MULT": os.Getenv("SS_DMG_MULT"), "LS_DMG_MULT": os.Getenv("LS_DMG_MULT"),
			"LW_CLIENT_MASK": os.Getenv("LW_CLIENT_MASK"), "TOW_GLYPH_TALENT": os.Getenv("TOW_GLYPH_TALENT")},
	}
	b, err := json.MarshalIndent(out, "", " ")
	if err != nil {
		fmt.Println("breakdown:", err)
		os.Exit(2)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		fmt.Println("breakdown:", err)
		os.Exit(2)
	}
}
