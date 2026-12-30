import {
	Conjured,
	Consumes,
	Explosive,
	Flask,
	Food,
	Glyphs,
	IndividualBuffs,
	PartyBuffs,
	Potions,
	Profession,
	Race,
	RaidBuffs,
	Spec,
	TristateEffect,
	Debuffs,
} from '../core/proto/common.js';
import { SavedTalents } from '../core/proto/ui.js';

import {
	AirTotem,
	EarthTotem,
	FireTotem,
	WaterTotem,
	ShamanTotems,
	ShamanImbue,
	ShamanShield,
	ShamanSyncType,
	ShamanMajorGlyph,
	EnhancementShaman_Options as EnhancementShamanOptions,
} from '../core/proto/shaman.js';

import * as PresetUtils from '../core/preset_utils.js';
import { Player } from '../core/player.js';
import { ENHANCEMENT_REACTION_TIME_MS as reactionTimeMs } from '../core/constants/other.js';
import { FULL_DEBUFFS, FULL_INDIVIDUAL_BUFFS, FULL_PARTY_BUFFS, FULL_RAID_BUFFS } from '../core/constants/full_raid_buffs.js';

// Preset options for this spec.
// Eventually we will import these values for the raid sim too, so its good to
// keep them in a separate file.

import EnhaP1SpellGear from './gear_sets/enha_p1_spell.gear.json';
export const ENHA_P1_SPELL_PRESET = PresetUtils.makePresetGear('EYSIE P1 Spell', EnhaP1SpellGear);
import EnhaP1WfGear from './gear_sets/enha_p1_wf.gear.json';
export const ENHA_P1_WF_PRESET = PresetUtils.makePresetGear('EYSIE P1 WF', EnhaP1WfGear);
import EysieP2SpellGear1 from './gear_sets/eysie_p2_spell_1.gear.json';
import EysieP2SpellGear2 from './gear_sets/eysie_p2_spell_2.gear.json';
import EysieP2SpellGear3 from './gear_sets/eysie_p2_spell_3.gear.json';
import EysieP2SpellGear4 from './gear_sets/eysie_p2_spell_4.gear.json';
import EysieP2SpellGear5 from './gear_sets/eysie_p2_spell_5.gear.json';
import EysieP2SpellGear6 from './gear_sets/eysie_p2_spell_6.gear.json';
import EysieP2SpellGearCT1 from './gear_sets/eysie_p2_spell_ct_1.gear.json';
import EysieP2SpellGearCT2 from './gear_sets/eysie_p2_spell_ct_2.gear.json';
import EysieP2SpellGearCT3 from './gear_sets/eysie_p2_spell_ct_3.gear.json';
import EysieP2SpellGearCT4 from './gear_sets/eysie_p2_spell_ct_4.gear.json';
import EysieP2SpellGearCT5 from './gear_sets/eysie_p2_spell_ct_5.gear.json';
import EysieP2SpellGearCT6 from './gear_sets/eysie_p2_spell_ct_6.gear.json';
export const EYSIE_P2_SPELL_PRESETS = Object.entries({
	DC: [EysieP2SpellGear1, EysieP2SpellGear2, EysieP2SpellGear3, EysieP2SpellGear4, EysieP2SpellGear5, EysieP2SpellGear6],
	CT: [EysieP2SpellGearCT1, EysieP2SpellGearCT2, EysieP2SpellGearCT3, EysieP2SpellGearCT4, EysieP2SpellGearCT5, EysieP2SpellGearCT6],
}).flatMap(([trinket, gears]) => gears.map((gear, i) => PresetUtils.makePresetGear(`EYSIE P2 Spell - Setup ${i + 1} (${trinket})`, gear)));

import EnhaP1SpellApl from './apls/enha_p1_spell.apl.json';
export const ROTATION_ENHA_P1_SPELL = PresetUtils.makePresetAPLRotation('EYSIE P1 Spell', EnhaP1SpellApl);
import EnhaP1WfApl from './apls/enha_p1_wf.apl.json';
export const ROTATION_ENHA_P1_WF = PresetUtils.makePresetAPLRotation('EYSIE P1 WF', EnhaP1WfApl);
import EysieP2SpellApl from './apls/eysie_p2_spell.apl.json';
export const ROTATION_EYSIE_P2_SPELL_DC = PresetUtils.makePresetAPLRotation('EYSIE P2 Spell (DC)', EysieP2SpellApl);
import EysieP2SpellCTApl from './apls/eysie_p2_spell_ct.apl.json';
export const ROTATION_EYSIE_P2_SPELL_CT = PresetUtils.makePresetAPLRotation('EYSIE P2 Spell (CT)', EysieP2SpellCTApl);
import EysieP2Mw3Apl from './apls/eysie_p2_mw3.apl.json';
export const ROTATION_EYSIE_P2_MW3 = PresetUtils.makePresetAPLRotation('EYSIE P2 - No LvB hardcast, LB from MW3', EysieP2Mw3Apl);
import EysieP2Mw3CTApl from './apls/eysie_p2_mw3_ct.apl.json';
export const ROTATION_EYSIE_P2_MW3_CT = PresetUtils.makePresetAPLRotation('EYSIE P2 - No LvB hardcast, LB from MW3 (CT)', EysieP2Mw3CTApl);
import EysieP2SpellAoeApl from './apls/eysie_p2_spell_aoe.apl.json';
export const ROTATION_EYSIE_P2_SPELL_AOE_DC = PresetUtils.makePresetAPLRotation('EYSIE P2 Spell AoE (DC)', EysieP2SpellAoeApl);
import EysieP2SpellAoeCTApl from './apls/eysie_p2_spell_aoe_ct.apl.json';
export const ROTATION_EYSIE_P2_SPELL_AOE_CT = PresetUtils.makePresetAPLRotation('EYSIE P2 Spell AoE (CT)', EysieP2SpellAoeCTApl);

import WowsimsP1SpellApl from './apls/default_ft.apl.json';
export const ROTATION_WOWSIMS_P1_SPELL = PresetUtils.makePresetAPLRotation('wowsims P1 Spell', WowsimsP1SpellApl);
import WowsimsP1WfApl from './apls/default_wf.apl.json';
export const ROTATION_WOWSIMS_P1_WF = PresetUtils.makePresetAPLRotation('wowsims P1 WF', WowsimsP1WfApl);

// Default talents. Uses the wowhead calculator format, make the talents on
// https://wowhead.com/wotlk/talent-calc and copy the numbers in the url.
export const EnhaP1SpellTalents = {
	name: 'EYSIE P1 Spell',
	data: SavedTalents.create({
		talentsString: '053031152-00505033005001333031130231051',
		glyphs: Glyphs.create({
			major1: ShamanMajorGlyph.GlyphOfFlametongueWeapon,
			major2: ShamanMajorGlyph.GlyphOfLava,
			major3: ShamanMajorGlyph.GlyphOfStormstrike,
			//minor glyphs dont affect damage done, all convenience/QoL
		})
	}),
};

export const EnhaP1WfTalents = {
	name: 'EYSIE P1 WF',
	data: SavedTalents.create({
		talentsString: '053030152-00505033105001333031130231051',
		glyphs: Glyphs.create({
			major1: ShamanMajorGlyph.GlyphOfStormstrike,
			major2: ShamanMajorGlyph.GlyphOfFeralSpirit,
			major3: ShamanMajorGlyph.GlyphOfLightningShield,
			//minor glyphs dont affect damage done, all convenience/QoL
		})
	}),
};

export const EysieP2SpellTalents = {
	name: 'EYSIE P2 Spell',
	data: SavedTalents.create({
		talentsString: '053031152-00505033005001333031130231051',
		glyphs: Glyphs.create({
			major1: ShamanMajorGlyph.GlyphOfFlametongueWeapon,
			major2: ShamanMajorGlyph.GlyphOfLava,
			major3: ShamanMajorGlyph.GlyphOfStormstrike,
			//minor glyphs dont affect damage done, all convenience/QoL
		})
	}),
};

export const EysieP2SpellAoeTalents = {
	name: 'EYSIE P2 Spell AoE',
	data: SavedTalents.create({
		talentsString: EysieP2SpellTalents.data.talentsString,
		glyphs: Glyphs.create({
			major1: ShamanMajorGlyph.GlyphOfFlametongueWeapon,
			major2: ShamanMajorGlyph.GlyphOfLava,
			major3: ShamanMajorGlyph.GlyphOfFireNova,
		})
	}),
};

export const DefaultOptions = EnhancementShamanOptions.create({
	reactionTimeMs,
	shield: ShamanShield.LightningShield,
	imbueMh: ShamanImbue.FlametongueWeapon,
	imbueOh: ShamanImbue.FlametongueWeapon,
	syncType: ShamanSyncType.Auto,
	totems: ShamanTotems.create({
		earth: 	EarthTotem.StrengthOfEarthTotem,
		fire: 	FireTotem.MagmaTotem,
		water: 	WaterTotem.ManaSpringTotem,
		air: 	AirTotem.WindfuryTotem,
	})
});

export const DefaultConsumes = Consumes.create({
	defaultPotion: Potions.PotionOfSpeed,
	flask: Flask.FlaskOfTheFrostWyrm,
	food: Food.FoodFishFeast,
});

export const DefaultRaidBuffs = RaidBuffs.create({
	giftOfTheWild: TristateEffect.TristateEffectImproved,
	arcaneBrilliance: true,
	leaderOfThePack: TristateEffect.TristateEffectImproved,
	totemOfWrath: true,
	wrathOfAirTotem: true,
	moonkinAura: TristateEffect.TristateEffectImproved,
	sanctifiedRetribution: true,
	divineSpirit: true,
	battleShout: TristateEffect.TristateEffectImproved,
	demonicPactSp: 500,
});

export const DefaultDebuffs = Debuffs.create({
	bloodFrenzy: true,
	sunderArmor: true,
	curseOfWeakness: TristateEffect.TristateEffectRegular,
	curseOfElements: true,
	faerieFire: TristateEffect.TristateEffectImproved,
	judgementOfWisdom: true,
	misery: true,
	totemOfWrath: true,
	shadowMastery: true,
});

const enhaTotems = ShamanTotems.create({
	earth: EarthTotem.StrengthOfEarthTotem,
	air: AirTotem.WindfuryTotem,
	water: WaterTotem.ManaSpringTotem,
	fire: FireTotem.MagmaTotem,
	useFireElemental: true,
});
const enhaSpellOptions = EnhancementShamanOptions.create({
	reactionTimeMs,
	shield: ShamanShield.LightningShield,
	syncType: ShamanSyncType.Auto,
	imbueMh: ShamanImbue.FlametongueWeapon,
	imbueOh: ShamanImbue.FlametongueWeapon,
	totems: enhaTotems,
});
const enhaWfOptions = EnhancementShamanOptions.create({ ...enhaSpellOptions, imbueMh: ShamanImbue.WindfuryWeapon });
const enhaSpellConsumes = Consumes.create({
	flask: Flask.FlaskOfTheFrostWyrm,
	food: Food.FoodFishFeast,
	defaultPotion: Potions.PotionOfSpeed,
	prepopPotion: Potions.PotionOfWildMagic,
	defaultConjured: Conjured.ConjuredFlameCap,
	thermalSapper: true,
	fillerExplosive: Explosive.ExplosiveSaroniteBomb,
});
const enhaWfConsumes = Consumes.create({ ...enhaSpellConsumes, flask: Flask.FlaskOfEndlessRage });
const enhaRaid = {
	race: Race.RaceOrc,
	professions: [Profession.Engineering, Profession.Tailoring],
	raidBuffs: RaidBuffs.create({ ...FULL_RAID_BUFFS }),
	partyBuffs: PartyBuffs.create({ ...FULL_PARTY_BUFFS }),
	individualBuffs: IndividualBuffs.create({ ...FULL_INDIVIDUAL_BUFFS }),
	debuffs: Debuffs.create({ ...FULL_DEBUFFS }),
	encounter: { duration: 175, durationVariation: 25, numTargets: 1 },
};

export const BUILD_ENHA_P1_SPELL: PresetUtils.PresetBuild<Spec.SpecEnhancementShaman> = {
	name: 'EYSIE P1 Spell', gear: ENHA_P1_SPELL_PRESET, talents: EnhaP1SpellTalents.data, rotation: ROTATION_ENHA_P1_SPELL,
	specOptions: enhaSpellOptions, consumes: enhaSpellConsumes, ...enhaRaid,
};
export const BUILD_ENHA_P1_WF: PresetUtils.PresetBuild<Spec.SpecEnhancementShaman> = {
	name: 'EYSIE P1 WF', gear: ENHA_P1_WF_PRESET, talents: EnhaP1WfTalents.data, rotation: ROTATION_ENHA_P1_WF,
	specOptions: enhaWfOptions, consumes: enhaWfConsumes, ...enhaRaid,
};
export const BUILDS_EYSIE_P2_SPELL: PresetUtils.PresetBuild<Spec.SpecEnhancementShaman>[] = EYSIE_P2_SPELL_PRESETS.map(gear => ({
	name: gear.name, gear, talents: EysieP2SpellTalents.data,
	rotation: gear.name.endsWith('(CT)') ? ROTATION_EYSIE_P2_SPELL_CT : ROTATION_EYSIE_P2_SPELL_DC,
	specOptions: enhaSpellOptions, consumes: enhaSpellConsumes, ...enhaRaid,
}));
import EnhaP1SpellMw3Apl from './apls/enha_p1_spell_mw3.apl.json';
import EnhaP1SpellAoeApl from './apls/enha_p1_spell_aoe.apl.json';
const hasTrinket = (name: string) => (player: Player<any>) => player.getGear().getTrinkets().some(trinket => trinket?.item.name == name);
const spellGlyphs = EysieP2SpellTalents.data.glyphs!;
const aoeGlyphs = EysieP2SpellAoeTalents.data.glyphs!;
export const ROTATION_SETUPS_EYSIE: PresetUtils.PresetRotationSetup[] = [
	{
		name: 'EYSIE Spell', numTargets: 1, variants: [
			{ rotation: ROTATION_ENHA_P1_SPELL, glyphs: spellGlyphs, useWhen: hasTrinket('Sundial of the Exiled') },
			{ rotation: ROTATION_EYSIE_P2_SPELL_DC, glyphs: spellGlyphs, useWhen: hasTrinket('Dying Curse') },
			{ rotation: ROTATION_EYSIE_P2_SPELL_CT, glyphs: spellGlyphs },
		],
	},
	{
		name: 'EYSIE No LvB hardcast, LB from MW3', numTargets: 1, variants: [
			{ rotation: PresetUtils.makePresetAPLRotation('EYSIE P1 - No LvB hardcast, LB from MW3', EnhaP1SpellMw3Apl), glyphs: spellGlyphs, useWhen: hasTrinket('Sundial of the Exiled') },
			{ rotation: ROTATION_EYSIE_P2_MW3, glyphs: spellGlyphs, useWhen: hasTrinket('Dying Curse') },
			{ rotation: ROTATION_EYSIE_P2_MW3_CT, glyphs: spellGlyphs },
		],
	},
	{
		name: 'EYSIE Spell AoE', numTargets: 3, variants: [
			{ rotation: PresetUtils.makePresetAPLRotation('EYSIE P1 Spell AoE', EnhaP1SpellAoeApl), glyphs: Glyphs.create({ ...aoeGlyphs, major2: ShamanMajorGlyph.GlyphOfFireNova, major3: ShamanMajorGlyph.GlyphOfStormstrike }), useWhen: hasTrinket('Sundial of the Exiled') },
			{ rotation: ROTATION_EYSIE_P2_SPELL_AOE_DC, glyphs: aoeGlyphs, useWhen: hasTrinket('Dying Curse') },
			{ rotation: ROTATION_EYSIE_P2_SPELL_AOE_CT, glyphs: aoeGlyphs },
		],
	},
];

import WowsimsP1Gear from './gear_sets/p1.gear.json';
export const WOWSIMS_P1_GEAR = PresetUtils.makePresetGear('wowsims P1', WowsimsP1Gear);
import WowsimsP2SpellGear from './gear_sets/p2_ft.gear.json';
export const WOWSIMS_P2_SPELL_GEAR = PresetUtils.makePresetGear('wowsims P2 Spell', WowsimsP2SpellGear);
import WowsimsP2WfGear from './gear_sets/p2_wf.gear.json';
export const WOWSIMS_P2_WF_GEAR = PresetUtils.makePresetGear('wowsims P2 WF', WowsimsP2WfGear);
export const WowsimsP1Talents = {
	name: 'wowsims P1',
	data: SavedTalents.create({
		talentsString: '053030152-30405003105021333031131031051',
		glyphs: Glyphs.create({
			major1: ShamanMajorGlyph.GlyphOfFireNova,
			major2: ShamanMajorGlyph.GlyphOfFlametongueWeapon,
			major3: ShamanMajorGlyph.GlyphOfFeralSpirit,
		}),
	}),
};
const wowsimsTotems = ShamanTotems.create({
	earth: EarthTotem.StrengthOfEarthTotem,
	fire: FireTotem.MagmaTotem,
	water: WaterTotem.ManaSpringTotem,
	air: AirTotem.WindfuryTotem,
});
const wowsimsConsumes = Consumes.create({
	defaultPotion: Potions.PotionOfSpeed,
	flask: Flask.FlaskOfEndlessRage,
	food: Food.FoodFishFeast,
});

export const BUILD_WOWSIMS_P1_SPELL: PresetUtils.PresetBuild<Spec.SpecEnhancementShaman> = {
	name: 'wowsims P1 Spell', gear: WOWSIMS_P1_GEAR, talents: WowsimsP1Talents.data, rotation: ROTATION_WOWSIMS_P1_SPELL,
	specOptions: EnhancementShamanOptions.create({
		reactionTimeMs,
		shield: ShamanShield.LightningShield,
		syncType: ShamanSyncType.Auto,
		imbueMh: ShamanImbue.FlametongueWeaponDownrank,
		imbueOh: ShamanImbue.FlametongueWeapon,
		totems: ShamanTotems.create({ ...wowsimsTotems, useFireElemental: true }),
	}),
	consumes: wowsimsConsumes,
};
export const BUILD_WOWSIMS_P1_WF: PresetUtils.PresetBuild<Spec.SpecEnhancementShaman> = {
	name: 'wowsims P1 WF', gear: WOWSIMS_P1_GEAR, talents: WowsimsP1Talents.data, rotation: ROTATION_WOWSIMS_P1_WF,
	specOptions: EnhancementShamanOptions.create({
		reactionTimeMs,
		shield: ShamanShield.LightningShield,
		syncType: ShamanSyncType.Auto,
		imbueMh: ShamanImbue.WindfuryWeapon,
		imbueOh: ShamanImbue.FlametongueWeapon,
		totems: wowsimsTotems,
	}),
	consumes: wowsimsConsumes,
};
export const BUILD_WOWSIMS_P2_SPELL: PresetUtils.PresetBuild<Spec.SpecEnhancementShaman> = {
	...BUILD_WOWSIMS_P1_SPELL, name: 'wowsims P2 Spell', gear: WOWSIMS_P2_SPELL_GEAR,
};
export const BUILD_WOWSIMS_P2_WF: PresetUtils.PresetBuild<Spec.SpecEnhancementShaman> = {
	...BUILD_WOWSIMS_P1_WF, name: 'wowsims P2 WF', gear: WOWSIMS_P2_WF_GEAR,
};
