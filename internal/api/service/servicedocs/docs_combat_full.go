package servicedocs

import (
	"slices"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/enums"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

var CombatFull ParamsDoc

func GetCombatFullParamsDoc() ParamsDoc {
	return ParamsDoc{
		GeneralRules: h.GetStrPtr(""),
		Fields: slices.Concat(
			GetCombatFieldDoc(
				combatDocParams{
					ability:  getFieldDocAbilityCombatFull,
					user:     getFieldDocUserCombatFull,
					target:   getFieldDocTargetCombatFull,
					endpoint: "CombatFull",
				},
			),
			[]FieldDoc{
				{
					Field:       ts.PfnRmvDmgCap,
					Type:        "bool",
					Description: "If this field is set to true, all damage caps are removed. This way, every ability has the potential to deal more than 99,999 damage, even without the user being able to break the damage limit.",
				},
				getFieldDocIgnStatusImmunities(),
			},
		),
	}
}

func getFieldDocIgnStatusImmunities() FieldDoc {
	return FieldDoc{
		Field:       ts.PfnIgnImmunities,
		Type:        "bool",
		Description: "Normally, the calculator checks, if the given statuses (explicitly via params, or implicitly via auto-abilities) of a unit conflict with its status immunities (in case of a monster, or via auto-abilities). If this field is set to true, every unit can bear any status without an error being thrown.",
	}
}

func getFieldDocAbilityCombatFull() []FieldDoc {
	return slices.Concat(
		getFieldDocAbility(
			abilityDocParams{
				custom:    getFieldDocAbilityCustomCombatFull,
				overrides: getFieldDocAbilityOverridesCombatFull,
				endpoint:  "CombatFull",
			},
		),
		[]FieldDoc{
			{
				Field:       ts.PfnODTimeLeft,
				Type:        "float",
				DefaultVal:  int32(0),
				MinVal:      h.GetInt32Ptr(0),
				MaxVal:      h.GetInt32Ptr(100),
				Description: "The amount of seconds that were left once the overdrive quicktime event was passed. For this value to have an effect, the ability needs to have a max overdrive time. This can be found in the custom struct. Looked up overdrive abilities will fill this field in automatically. Returns an error, if the time left is higher than the max time.",
			},
		},
	)

}

func getFieldDocAbilityCustomCombatFull() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnUseWpnProps,
			Type:        "bool",
			Description: "If this value is set to true, the ability uses the damage constant and formula of the user's weapon instead of its own.",
		},
		{
			Field:       ts.PfnRange,
			Type:        "int",
			DefaultVal:  int32(1),
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(4),
			Description: "The ability's range. If the range is equal or higher than the calculation distance (user vs. target), the attack will connect.",
		},
		{
			Field:       ts.PfnAccSource,
			Type:        "string (enum: accSourceType)",
			Required:    true,
			EnumValues:  enums.T.AccSourceType.Strings(),
			Description: "Specify whether the attack's accuracy will be calculated via the user's accuracy (typical for character/aeon attacks/skills), or the ability's hit rate (typical for all monster abilities, and all other abilities).",
		},
		{
			Field:       ts.PfnHitRate,
			Type:        "int",
			DefaultVal:  int32(100),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Specify the ability's hit rate. 0-253 are normal percentage values, 254 means, the ability always connects, but is still regarded as evadable (via evade & counter), 255 means the ability always connects.",
		},
		{
			Field:       ts.PfnAccModifier,
			Type:        "float",
			DefaultVal:  float64(0.4),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(1),
			Description: "Specify the ability's accuracy modifier. This is a multiplier that is used during the initial accuracy calculation of abilities that are calculated via the user's accuracy. In almost all cases it is 0.4.",
		},
		{
			Field:       ts.PfnAttackType,
			Type:        "string (enum: attackType)",
			Required: 	 true,
			EnumValues:  enums.T.AttackType.Strings(),
			Description: "The ability's attack type.",
		},
		{
			Field:       ts.PfnDamageType,
			Type:        "string (enum: damageType)",
			Required: 	 true,
			EnumValues:  enums.T.DamageType.Strings(),
			Description: "The ability's damage type.",
		},
		{
			Field:       ts.PfnHPDamage,
			Type:        "obj (classDamage)",
			Description: "The damage parameters used to calculate the HP damage that is dealt by the ability.",
			ChildProps:  getFieldDocClassDamage(),
		},
		{
			Field:       ts.PfnMPDamage,
			Type:        "obj (classDamage)",
			Description: "The damage parameters used to calculate the MP damage that is dealt by the ability.",
			ChildProps:  getFieldDocClassDamage(),
		},
		{
			Field:       ts.PfnCTBDamage,
			Type:        "obj (classDamage)",
			Description: "The damage parameters used to calculate the CTB damage that is dealt by the ability.",
			ChildProps:  getFieldDocClassDamage(),
		},
		{
			Field:       ts.PfnCritical,
			Type:        "string (enum: criticalType)",
			Required:    true,
			EnumValues:  enums.T.CriticalType.Strings(),
			Description: "Specify the critical-type of the ability.",
		},
		{
			Field:       ts.PfnCriticalPlusVal,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(100),
			Description: "Specify the ability's own critical+ value. This value will be used when an ability's crit-chance relies on it ('crit-ability'). The critical+ value will be added to the crit-chance, so a critical+ value of 10 will increase the chance by 10%.",
		},
		{
			Field:       ts.PfnIsPiercing,
			Type:        "bool",
			Description: "Specify whether the ability is piercing.",
		},
		{
			Field:       ts.PfnBreakDmgLimit,
			Type:        "string (enum: breakDmgLimitType)",
			EnumValues:  enums.T.BreakDmgLimitType.Strings(),
			Description: "Specify whether the ability can break the damage limit on its own, if it needs the user's auto-ability to do so, or whether it can't (by omitting this field).",
		},
		{
			Field:       ts.PfnElementID,
			Type:        "int (id: element)",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(int32(len(lookup.L.Elements))),
			Description: "The element that the ability carries with it.",
		},
		{
			Field:       ts.PfnDarkable,
			Type:        "bool",
			Description: "If this value is set to true, the ability's accuracy is affected by darkness.",
		},
		{
			Field:       ts.PfnReflectable,
			Type:        "bool",
			Description: "If this value is set to true, the ability can be reflected.",
		},
		{
			Field:       ts.PfnHitAmount,
			Type:        "int",
			DefaultVal:  int32(1),
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(100),
			Description: "The amount of times the ability hits the target.",
		},
		{
			Field:       ts.PfnODTimeMax,
			Type:        "float",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(100),
			Description: "The amount of seconds this ability gets, if it was an overdrive. If this field is populated, the ability is regarded as an overdrive and can be used in combination with the 'od_time_left' field in the parent object.",
		},
		{
			Field:       ts.PfnInflictedStatuses,
			Type:        "array[inflictedStatus]",
			Description: "Specify the ability's on inflicted statuses.",
			MaxArrayLen: h.GetIntPtr(len(lookup.L.StatusConditions)),
			ChildProps:  getFieldDocInflictedStatus(),
		},
	}
}

func getFieldDocAbilityOverridesCombatFull() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnUseWpnProps,
			Type:        "bool",
			Description: "Override whether the ability uses the user's weapon props or not.",
		},
		{
			Field:       ts.PfnRange,
			Type:        "int",
			DefaultVal:  int32(1),
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(4),
			Description: "Override the ability's range.",
		},
		{
			Field:       ts.PfnAccSource,
			Type:        "string (enum: accSourceType)",
			EnumValues:  enums.T.AccSourceType.Strings(),
			Description: "Override whether the attack's accuracy will be calculated via the user's accuracy (typical for character/aeon attacks/skills), or the ability's hit rate (typical for all monster abilities, and all other abilities).",
		},
		{
			Field:       ts.PfnHitRate,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Override the ability's hit rate.",
		},
		{
			Field:       ts.PfnAccModifier,
			Type:        "float",
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(1),
			Description: "Override the ability's accuracy modifier.",
		},
		{
			Field:       ts.PfnAttackType,
			Type:        "string (enum: attackType)",
			EnumValues:  enums.T.AttackType.Strings(),
			Description: "Override the ability's attack type.",
		},
		{
			Field:       ts.PfnDamageType,
			Type:        "string (enum: damageType)",
			EnumValues:  enums.T.DamageType.Strings(),
			Description: "Override the ability's damage type.",
		},
		{
			Field:       ts.PfnHPDamage,
			Type:        "obj (classDamage)",
			Description: "Override the damage parameters used to calculate the HP damage that is dealt by the ability.",
			ChildProps:  getFieldDocClassDamage(),
		},
		{
			Field:       ts.PfnMPDamage,
			Type:        "obj (classDamage)",
			Description: "Override the damage parameters used to calculate the MP damage that is dealt by the ability.",
			ChildProps:  getFieldDocClassDamage(),
		},
		{
			Field:       ts.PfnCTBDamage,
			Type:        "obj (classDamage)",
			Description: "Override the damage parameters used to calculate the CTB damage that is dealt by the ability.",
			ChildProps:  getFieldDocClassDamage(),
		},
		{
			Field:       ts.PfnCritical,
			Type:        "string (enum: criticalType)",
			NoneEnum:    true,
			EnumValues:  enums.T.CriticalType.StringsNone(),
			Description: "Override the critical-type of the ability.",
		},
		{
			Field:       ts.PfnCriticalPlusVal,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(100),
			Description: "Override the ability's own critical+ value.",
		},
		{
			Field:       ts.PfnIsPiercing,
			Type:        "bool",
			Description: "Override whether the ability is piercing.",
		},
		{
			Field:       ts.PfnBreakDmgLimit,
			Type:        "string (enum: breakDmgLimitType)",
			NoneEnum:    true,
			EnumValues:  enums.T.BreakDmgLimitType.StringsNone(),
			Description: "Override whether the ability can break the damage limit.",
		},
		{
			Field:       ts.PfnElementID,
			Type:        "int (id: element)",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(int32(len(lookup.L.Elements))),
			Description: "Override the element that the ability carries with it.",
		},
		{
			Field:       ts.PfnDarkable,
			Type:        "bool",
			Description: "Override whether the ability is darkable or not.",
		},
		{
			Field:       ts.PfnReflectable,
			Type:        "bool",
			Description: "Override whether the ability is reflectable or not.",
		},
		{
			Field:       ts.PfnHitAmount,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(100),
			Description: "Override the amount of times the ability hits the target.",
		},
		{
			Field:       ts.PfnODTimeMax,
			Type:        "float",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(100),
			Description: "Override the amount of seconds this ability gets, if it was an overdrive.",
		},
		{
			Field:       ts.PfnInflictedStatuses,
			Type:        "array[inflictedStatus]",
			Description: "Override the ability's inflicted statuses. Works on a per-entry basis. Non-existing status inflicts will be added, existing status inflicts will be replaced. A probability of 0 removes an existing status infliction.",
			MaxArrayLen: h.GetIntPtr(len(lookup.L.StatusConditions)),
			ChildProps:  getFieldDocInflictedStatus(),
		},
	}
}

func getFieldDocUserCombatFull() []FieldDoc {
	return slices.Concat(
		getFieldDocUserObjectsStatuses(docObjParams{
			monster:   getFieldDocMonsterLookupDynFull,
			char:      getFieldDocUserCharCombatFull,
			aeon:      getFieldDocUserAeonCombatFull,
			custom:    getFieldDocUserCustomCombatFull,
			overrides: getFieldDocUserOverridesCombatFull,
			statuses:  getFieldDocUserStatusesCombatFull,
			endpoint:  "CombatFull",
			monLookup: "monsterLookupDynFull",
		}),
		getFieldDocUserGlobalsCombatFull(),
	)
}

func getFieldDocUserGlobalsCombatFull() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnCurrentHP,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(1000000000),
			Description: "Specify the user's current HP. If this field is left out, or the given value is 0, it is assumed that the user has full HP. If the current HP are <= 50% of the user's max HP, the user enters 'HP critical' status and the statuses granted by SOS auto-abilities will be triggered.",
		},
		{
			Field:       ts.PfnCurrentMP,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(1000000000),
			Description: "Specify the user's current MP. If this field is left out, or the given value is 0, it is assumed that the target has user MP.",
		},
		{
			Field:       ts.PfnCheerStacks,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(5),
			Description: "Specify how many stacks of 'cheer' were applied to the user. Each stack raises the user's strength stat by 1. This increase can even go beyond the cap of 255.",
		},
		{
			Field:       ts.PfnFocusStacks,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(5),
			Description: "Specify how many stacks of 'focus' were applied to the user. Each stack raises the user's magic stat by 1. This increase can even go beyond the cap of 255.",
		},
		{
			Field:       ts.PfnAimStacks,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(5),
			Description: "Specify how many stacks of 'aim' were applied to the user. Each stack increases the final hit rate after the initial accuracy calculation by 10%. So if there is an initial 55% chance of hitting the attack, with 2 stacks of 'aim', this chance increases to 75%.",
		},
		{
			Field:       ts.PfnLuckStacks,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(5),
			Description: "Specify how many stacks of 'luck' were applied to the user. Each stack raises the final hit rate after the initial accuracy calculation by 1%. So if there is an initial 75% chance of hitting the attack, with 5 stacks of 'luck', this chance increases to 80%. Each stack also raises the chance of a crit landing by 1%.",
		},
		{
			Field:       ts.PfnCriticalPlusVal,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(100),
			Description: "Specify the user's own critical+ value. This value will be used when an ability's crit-chance relies on the user rather than the ability itself ('crit-equip'). The critical+ value will be added to the crit-chance, so a critical+ value of 6 will increase the chance by 6%. For characters, both used equipment pieces have a critical+ value. In most cases, this will be 3 for each, so most of the time, a character will have a critical+ value of 6. Some post-game monsters/bosses also drop equipment with +6, celestial weapons also have +6, and Penance drops equipment with +10, so the maximum for a character is +16. Note: I've been unable to find out the innate critical+ values of monsters or aeon's equipment so far, so use this value with caution when calculating crits for monsters and aeons. But in general, there's only a handful of abilities that make use of a monster's critical+ value. Most of the time, enemy abilities rely on the ability's critical+ value.",
		},
	}
}
func getFieldDocUserStatusesCombatFull() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnBerserk,
			Type:        "bool",
			Description: "Specify whether the user is under the 'berserk' status. If that is the case, all damage is multiplied by 1.5. This calculator ignores the fact that a user can only used their forced attack when under this status.",
		},
		{
			Field:       ts.PfnPowerBreak,
			Type:        "bool",
			Description: "Specify whether the user is under the 'power break' status. If that is the case, all physical damage dealt by the user is halved.",
		},
		{
			Field:       ts.PfnMagicBreak,
			Type:        "bool",
			Description: "Specify whether the user is under the 'magic break' status. If that is the case, all magical damage dealt by the user is halved.",
		},
		{
			Field:       ts.PfnDarkness,
			Type:        "bool",
			Description: "Specify whether the user has the darkness status. If the user suffers from darkness, their accuracy% (the value you get after the initial accuracy calculation) will be divided by 10.",
		},
	}
}

func getFieldDocUserCharCombatFull() []FieldDoc {
	return slices.Concat(
		getFieldDocUserCharAutoAbilities(getFieldDocUserFieldsCombatFull),
		getFieldDocUserFieldsDamageChar(),
	)
}

func getFieldDocUserAeonCombatFull() []FieldDoc {
	return getFieldDocUserAeon(getFieldDocUserFieldsCombatFull)
}

func getFieldDocUserCustomCombatFull() []FieldDoc {
	return slices.Concat(
		getFieldDocUserFieldsCombatFull(),
		[]FieldDoc{
			{
				Field:       ts.PfnStrengthPlus,
				Type:        "int",
				DefaultVal:  int32(0),
				MinVal:      h.GetInt32Ptr(0),
				MaxVal:      h.GetInt32Ptr(38),
				Description: "The the user's strength+ bonus. If the damage is physical, it gets multiplied by (1 + strPlus/100 - defPlus/100).",
			},
			{
				Field:       ts.PfnMagicPlus,
				Type:        "int",
				DefaultVal:  int32(0),
				MinVal:      h.GetInt32Ptr(0),
				MaxVal:      h.GetInt32Ptr(38),
				Description: "The user's magic+ bonus. If the damage is magical, it gets multiplied by (1 + magPlus/100 - magDefPlus/100)",
			},
			{
				Field:       ts.PfnBreakDmgLimit,
				Type:        "bool",
				Description: "Specify whether the user bears the 'break damage limit' auto-ability, making it able to deeal more than 9999 with abilities that require this auto-ability to be active.",
			},
			{
				Field:       ts.PfnAlchemy,
				Type:        "bool",
				Description: "Specify whether the user bears the 'alchemy' auto-ability, which doubles the potency of all healing items.",
			},
			{
				Field:       ts.PfnMagicBooster,
				Type:        "bool",
				Description: "Specify whether the user bears the 'magic booster' auto-ability, which multiplies all magical damage dealt by 1.5.",
			},
			{
				Field:       ts.PfnQuartetOf9,
				Type:        "bool",
				Description: "Specify whether the user has 'quartet of 9', where the minimum damage they can deal is 9999.",
			},
			{
				Field:       ts.PfnWpnFormula,
				Type:        "string (enum: damageFormula)",
				DefaultVal:  string(database.DamageFormulaStrVsDef),
				EnumValues:  enums.T.DamageFormula.Strings(),
				Description: "Specify the user's weapon's damage formula.",
			},
			{
				Field:       ts.PfnWpnDmgConst,
				Type:        "int",
				DefaultVal:  int32(16),
				MinVal:      h.GetInt32Ptr(0),
				MaxVal:      h.GetInt32Ptr(255),
				Description: "Specify the user's weapon's damage constant.",
			},
			{
				Field:       ts.PfnWpnRange,
				Type:        "int",
				DefaultVal:  int32(1),
				MinVal:      h.GetInt32Ptr(1),
				MaxVal:      h.GetInt32Ptr(4),
				Description: "The user's weapon's range. This range is used instead of the ability's range, if the ability uses the user's weapon's properties. If the range is equal or higher than the calculation distance (user vs. target), the ability will connect.",
			},
			{
				Field:       ts.PfnDistance,
				Type:        "int",
				DefaultVal:  int32(1),
				MinVal:      h.GetInt32Ptr(1),
				MaxVal:      h.GetInt32Ptr(4),
				Description: "The user's base distance. The distance that is being used for calculation is the higher value among the user's distance and the target's. If the calculation distance is higher than the range of the ability being used, the ability won't connect.",
			},
			{
				Field:       ts.PfnOnHitStatuses,
				Type:        "array[inflictedStatus]",
				Description: "Specify the user's on hit statuses, which are the statuses that it can inflict via its attack or skills.",
				MaxArrayLen: h.GetIntPtr(len(lookup.L.StatusConditions)),
				ChildProps:  getFieldDocInflictedStatus(),
			},
			{
				Field:       ts.PfnOnHitElements,
				Type:        "array[int (id: element)]",
				ChildMinVal: h.GetInt32Ptr(1),
				ChildMaxVal: h.GetInt32Ptr(int32(len(lookup.L.Elements))),
				MaxArrayLen: h.GetIntPtr(len(lookup.L.Elements)),
				Description: "Specify the user's on hit elements. These are applied to the damage when the ability uses the weapon's props.",
			},
			{
				Field:       ts.PfnProperties,
				Type:        "array[int (id: property)]",
				ChildMinVal: h.GetInt32Ptr(1),
				ChildMaxVal: h.GetInt32Ptr(int32(len(lookup.L.Properties))),
				MaxArrayLen: h.GetIntPtr(len(lookup.L.Properties)),
				Description: "Specify the user's properties.",
			},
		},
	)
}

func getFieldDocUserFieldsCombatFull() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnMaxHP,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(1000000000),
			Description: "The user's max HP.",
		},
		{
			Field:       ts.PfnMaxMP,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(1000000000),
			Description: "The user's max MP.",
		},
		{
			Field:       ts.PfnStrength,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The user's magic stat.",
		},
		{
			Field:       ts.PfnMagic,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The user's magic stat.",
		},
		{
			Field:       ts.PfnLuck,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The user's luck stat.",
		},
		{
			Field:       ts.PfnAccuracy,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The user's accuracy stat.",
		},
	}
}

func getFieldDocUserOverridesCombatFull() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnMaxHP,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(1000000000),
			Description: "Override the user's max HP.",
		},
		{
			Field:       ts.PfnMaxMP,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(1000000000),
			Description: "Override the user's max MP.",
		},
		{
			Field:       ts.PfnStrength,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Override the user's magic stat.",
		},
		{
			Field:       ts.PfnMagic,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Override the user's magic stat.",
		},
		{
			Field:       ts.PfnLuck,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Override the user's luck stat.",
		},
		{
			Field:       ts.PfnAccuracy,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Override the user's accuracy stat.",
		},
		{
			Field:       ts.PfnStrengthPlus,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(38),
			Description: "Override the user's strength+ bonus.",
		},
		{
			Field:       ts.PfnMagicPlus,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(38),
			Description: "Override the user's magic+ bonus.",
		},
		{
			Field:       ts.PfnDistance,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(4),
			Description: "Override the user's base distance.",
		},
		{
			Field:       ts.PfnBreakDmgLimit,
			Type:        "bool",
			Description: "Override the user's bearing of 'break damage limit'.",
		},
		{
			Field:       ts.PfnAlchemy,
			Type:        "bool",
			Description: "Override the user's bearing of 'alchemy'.",
		},
		{
			Field:       ts.PfnMagicBooster,
			Type:        "bool",
			Description: "Override the user's bearing of 'magic booster'.",
		},
		{
			Field:       ts.PfnQuartetOf9,
			Type:        "bool",
			Description: "Override the user's bearing of 'quartet of 9'.",
		},
		{
			Field:       ts.PfnWpnFormula,
			Type:        "string (enum: damageFormula)",
			EnumValues:  enums.T.DamageFormula.Strings(),
			Description: "Override the user's weapon's damage formula.",
		},
		{
			Field:       ts.PfnWpnDmgConst,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Override the user's weapon's damage constant.",
		},
		{
			Field:       ts.PfnWpnRange,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(4),
			Description: "Override the user's weapon's range.",
		},
		{
			Field:       ts.PfnOnHitStatuses,
			Type:        "array[inflictedStatus]",
			Description: "Override the user's on hit statuses. Works on a per-entry basis. Non-existing status inflicts will be added, existing status inflicts will be replaced. A probability of 0 removes an existing status infliction.",
			MaxArrayLen: h.GetIntPtr(len(lookup.L.StatusConditions)),
			ChildProps:  getFieldDocInflictedStatus(),
		},
		{
			Field:       ts.PfnOnHitElements,
			Type:        "array[int (id: element)]",
			ChildMinVal: h.GetInt32Ptr(1),
			ChildMaxVal: h.GetInt32Ptr(int32(len(lookup.L.Elements))),
			MaxArrayLen: h.GetIntPtr(len(lookup.L.Elements)),
			Description: "Override the user's on hit elements. If you do, the whole array gets replaced with the given one.",
		},
		{
			Field:       ts.PfnProperties,
			Type:        "array[int (id: property)]",
			ChildMinVal: h.GetInt32Ptr(1),
			ChildMaxVal: h.GetInt32Ptr(int32(len(lookup.L.Properties))),
			MaxArrayLen: h.GetIntPtr(len(lookup.L.Properties)),
			Description: "Override the user's properties. If you do, the whole array gets replaced with the given one.",
		},
	}
}

func getFieldDocTargetCombatFull() []FieldDoc {
	return slices.Concat(
		getFieldDocTargetObjectsStatuses(docObjParams{
			monster:   getFieldDocMonsterLookupDynFull,
			char:      getFieldDocTargetCharCombatFull,
			aeon:      getFieldDocTargetAeonCombatFull,
			custom:    getFieldDocTargetCustomCombatFull,
			overrides: getFieldDocTargetOverridesCombatFull,
			statuses:  getFieldDocTargetStatusesCombatFull,
			endpoint:  "CombatFull",
			monLookup: "monsterLookupDynFull",
		}),
		getFieldDocTargetGlobalsCombatFull(),
	)
}

func getFieldDocTargetGlobalsCombatFull() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnCurrentHP,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(1000000000),
			Description: "Specify the target's current HP. If this field is left out, or the given value is 0, it is assumed that the target has full HP. If the current HP are <= 50% of the target's max HP, the target enters 'HP critical' status and the statuses granted by SOS auto-abilities will be triggered.",
		},
		{
			Field:       ts.PfnCurrentMP,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(1000000000),
			Description: "Specify the target's current MP. If this field is left out, or the given value is 0, it is assumed that the target has full MP.",
		},
		{
			Field:       ts.PfnCurrentTick,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Specify the amount of ticks until the target's next turn. If this field is populated and the given ability deals ctb damage, the calculator will determine the severity of the delay in ticks.",
		},
		{
			Field:       ts.PfnCheerStacks,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(5),
			Description: "Specify how many stacks of 'cheer' were applied to the target. Each stack reduces physical damage that doesn't ignore the target's defense by 1/15.",
		},
		{
			Field:       ts.PfnFocusStacks,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(5),
			Description: "Specify how many stacks of 'focus' were applied to the target. Each stack reduces magical damage that doesn't ignore the target's defense by 1/15.",
		},
		{
			Field:       ts.PfnReflexStacks,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(5),
			Description: "Specify how many stacks of 'reflex' were applied to the target. Each stack increases the final evasion rate after the initial accuracy calculation by 10%. So if there is an initial 75% chance of being hit, with 2 stacks of 'reflex', this chance drops down to 55%.",
		},
		{
			Field:       ts.PfnJinxStacks,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(5),
			Description: "Specify how many stacks of 'jinx' were applied to the target. Each stack lowers the final evasion rate after the initial accuracy calculation by 1%. So if there is an initial 75% chance of being hit, with 5 stacks of 'jinx', this chance increases to 80%. Each stack also raises the chance of a crit landing by 1%.",
		},
	}
}

func getFieldDocTargetCharCombatFull() []FieldDoc {
	return getFieldDocTargetCharAutoAbilities(getFieldDocTargetFieldsCombatFull)
}

func getFieldDocTargetAeonCombatFull() []FieldDoc {
	return getFieldDocTargetAeon(getFieldDocTargetFieldsCombatFull)
}

func getFieldDocTargetCustomCombatFull() []FieldDoc {
	return slices.Concat(
		getFieldDocTargetFieldsCombatFull(),
		[]FieldDoc{
			{
				Field:       ts.PfnDefensePlus,
				Type:        "int",
				DefaultVal:  int32(0),
				MinVal:      h.GetInt32Ptr(0),
				MaxVal:      h.GetInt32Ptr(38),
				Description: "The target's defense+ bonus. If the damage is physical, it gets multiplied by (1 + strPlus/100 - defPlus/100)",
			},
			{
				Field:       ts.PfnMagDefPlus,
				Type:        "int",
				DefaultVal:  int32(0),
				MinVal:      h.GetInt32Ptr(0),
				MaxVal:      h.GetInt32Ptr(38),
				Description: "The target's magDef+ bonus. If the damage is magical, it gets multiplied by (1 + magPlus/100 - magDefPlus/100)",
			},
			{
				Field:       ts.PfnDistance,
				Type:        "int",
				DefaultVal:  int32(1),
				MinVal:      h.GetInt32Ptr(1),
				MaxVal:      h.GetInt32Ptr(4),
				Description: "The target's base distance. The distance that is being used for calculation is the higher value among the user's distance and the target's. If the calculation distance is higher than the range of the ability being used, the ability won't connect.",
			},
			{
				Field:       ts.PfnEvadeAndCounter,
				Type:        "bool",
				Description: "Specify whether the target has 'evade & counter'. If it does, it will evade any evadable physical attack.",
			},
			{
				Field:       ts.PfnStatusResists,
				Type:        "array[statusResist]",
				Description: "Specify the target's status resists.",
				MaxArrayLen: h.GetIntPtr(len(lookup.L.StatusConditions)),
				ChildProps:  getFieldDocStatusResist(),
			},
			{
				Field:       ts.PfnElementalResists,
				Type:        "array[elementalResist]",
				Description: "Specify the target's elemental resists.",
				ChildProps:  getFieldDocElemResists(),
			},
			{
				Field:       ts.PfnProperties,
				Type:        "array[int (id: property)]",
				ChildMinVal: h.GetInt32Ptr(1),
				ChildMaxVal: h.GetInt32Ptr(int32(len(lookup.L.Properties))),
				MaxArrayLen: h.GetIntPtr(len(lookup.L.Properties)),
				Description: "Specify the target's properties.",
			},
		},
	)
}


func getFieldDocTargetFieldsCombatFull() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnMaxHP,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(1000000000),
			Description: "The target's max HP.",
		},
		{
			Field:       ts.PfnMaxMP,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(1000000000),
			Description: "The target's max MP.",
		},
		{
			Field:       ts.PfnDefense,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The target's defense stat.",
		},
		{
			Field:       ts.PfnMagicDefense,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The target's magic defense stat.",
		},
		{
			Field:       ts.PfnAgility,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The target's agility stat.",
		},
		{
			Field:       ts.PfnLuck,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The target's luck stat.",
		},
		{
			Field:       ts.PfnEvasion,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The target's evasion stat.",
		},
	}
}

func getFieldDocTargetOverridesCombatFull() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnMaxHP,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(1000000000),
			Description: "Override the target's max HP.",
		},
		{
			Field:       ts.PfnMaxMP,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(1000000000),
			Description: "Override the target's max MP.",
		},
		{
			Field:       ts.PfnDefense,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Override the target's defense stat.",
		},
		{
			Field:       ts.PfnMagicDefense,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Override the target's magic defense stat.",
		},
		{
			Field:       ts.PfnAgility,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Override the target's agility stat.",
		},
		{
			Field:       ts.PfnLuck,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Override the target's luck stat.",
		},
		{
			Field:       ts.PfnEvasion,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Override the target's evasion stat.",
		},
		{
			Field:       ts.PfnDefensePlus,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(38),
			Description: "Override the target's defense+ bonus.",
		},
		{
			Field:       ts.PfnMagDefPlus,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(38),
			Description: "Override the target's magDef+ bonus.",
		},
		{
			Field:       ts.PfnDistance,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(4),
			Description: "Override the target's base distance.",
		},
		{
			Field:       ts.PfnEvadeAndCounter,
			Type:        "bool",
			Description: "Override whether the target has 'evade & counter'.",
		},
		{
			Field:       ts.PfnStatusResists,
			Type:        "array[statusResist]",
			Description: "Override the target's status resists. Works on a per-entry basis. Non-existing status resists will be added, existing status resists will be replaced. A resistance of 0 removes an existing status resistance.",
			MaxArrayLen: h.GetIntPtr(len(lookup.L.StatusConditions)),
			ChildProps:  getFieldDocStatusResist(),
		},
		{
			Field:       ts.PfnElementalResists,
			Type:        "array[elementalResist]",
			Description: "Override the target's elemental resists.",
			MaxArrayLen: h.GetIntPtr(len(lookup.L.Elements)),
			ChildProps:  getFieldDocElemResistsOV(),
		},
		{
			Field:       ts.PfnProperties,
			Type:        "array[int (id: property)]",
			ChildMinVal: h.GetInt32Ptr(1),
			ChildMaxVal: h.GetInt32Ptr(int32(len(lookup.L.Properties))),
			MaxArrayLen: h.GetIntPtr(len(lookup.L.Properties)),
			Description: "Override the target's properties. If you do, the whole array gets replaced with the given one.",
		},
	}
}

func getFieldDocTargetStatusesCombatFull() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnSlowHaste,
			Type:        "string (enum: hasteStatus)",
			EnumValues:  enums.T.HasteStatus.Strings(),
			Description: "Specify whether the target is under the 'slow' or 'haste' status. If so, this will affect the calculation of all ctb-based damage and delay.",
		},
		{
			Field:       ts.PfnAutoHaste,
			Type:        "bool",
			Description: "Specify, whether the target has auto-haste (or sos-haste active). If that is the case, it is impossible to inflict the target with slow.",
		},
		{
			Field:       ts.PfnSleep,
			Type:        "bool",
			Description: "Specify whether the target has the sleep status. If it does, the ability will always connect with the target.",
		},
		{
			Field:       ts.PfnThreaten,
			Type:        "bool",
			Description: "Specify, whether the target is threatening or threatened. During that timeframe (until the user's next turn), it is impossible to inflict haste, slow, or another threaten on either unit. They also both become delayproof.",
		},
		{
			Field:       ts.PfnZombie,
			Type:        "bool",
			Description: "Specify whether the target is under the 'zombie' status. If so, healing actions will deal damage to the target and inflicting 'life' on it will ko it.",
		},
		{
			Field:       ts.PfnArmorBreak,
			Type:        "bool",
			Description: "Specify whether the target is under the 'armor break' status. If so, the target's defense will be reduced to 1 and its armored property will be nullified.",
		},
		{
			Field:       ts.PfnMentalBreak,
			Type:        "bool",
			Description: "Specify whether the target is under the 'mental break' status. If so, the target's magic defense will be reduced to 1.",
		},
		{
			Field:       ts.PfnNulBlaze,
			Type:        "bool",
			Description: "Specify whether the target is under the 'nulblaze' status. If so, it becomes immune to fire-elemental actions.",
		},
		{
			Field:       ts.PfnNulShock,
			Type:        "bool",
			Description: "Specify whether the target is under the 'nulshock' status. If so, it becomes immune to lightning-elemental actions.",
		},
		{
			Field:       ts.PfnNulTide,
			Type:        "bool",
			Description: "Specify whether the target is under the 'nultide' status. If so, it becomes immune to water-elemental actions.",
		},
		{
			Field:       ts.PfnNulFrost,
			Type:        "bool",
			Description: "Specify whether the target is under the 'nulfrost' status. If so, it becomes immune to ice-elemental actions.",
		},
		{
			Field:       ts.PfnProtect,
			Type:        "bool",
			Description: "Specify whether the target is under the 'protect' status. If so, all physical damage/healing dealt to the target will be halved.",
		},
		{
			Field:       ts.PfnShell,
			Type:        "bool",
			Description: "Specify whether the target is under the 'shell' status. If so, all magical damage/healing dealt to the target will be halved.",
		},
		{
			Field:       ts.PfnBoost,
			Type:        "bool",
			Description: "Specify whether the target is under the 'boost' status. If so, all damage dealt to the target will be multiplied by 1.5.",
		},
		{
			Field:       ts.PfnDefend,
			Type:        "bool",
			Description: "Specify whether the target is under the 'defend' status. If so, all physical damage/healing dealt to the target will be halved.",
		},
		{
			Field:       ts.PfnShield,
			Type:        "bool",
			Description: "Specify whether the target is under the 'shield' status. If so, all damage dealt to the target will be divided by 4.",
		},
		{
			Field:       ts.PfnReflect,
			Type:        "bool",
			Description: "Specify whether the target has the reflect status. If it does, abilities that are reflectable won't hit the target.",
		},
	}
}