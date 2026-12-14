package servicedocs

import (
	"slices"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/enums"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

var Damage ParamsDoc

func GetDamageParamsDoc() ParamsDoc {
	return ParamsDoc{
		GeneralRules: h.GetStrPtr(""),
		Fields: slices.Concat(
			GetCombatFieldDoc(
				combatDocParams{
					ability:  getFieldDocAbilityDamage,
					user:     getFieldDocUserDamage,
					target:   getFieldDocTargetDamage,
					endpoint: "Damage",
				},
			),
			[]FieldDoc{
				{
					Field:       ts.PfnRmvDmgCap,
					Type:        "bool",
					Description: "If this field is set to true, all damage caps are removed from all abilities. This way, every ability has the potential to deal more than 99,999 damage.",
				},
				{
					Field:       ts.PfnIgnImmunities,
					Type:        "bool",
					Description: "Normally, the calculator checks, if the given statuses of a unit conflict with its status immunities. If this field is set to true, every unit can bear any status without an error being thrown.",
				},
			},
		),
	}
}

func getFieldDocAbilityDamage() []FieldDoc {
	return slices.Concat(
		getFieldDocAbility(
			abilityDocParams{
				custom:    getFieldDocAbilityCustomDamage,
				overrides: getFieldDocAbilityOverridesDamage,
				endpoint:  "Damage",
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

func getFieldDocAbilityCustomDamage() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnUseWpnProps,
			Type:        "bool",
			Description: "If this value is set to true, the ability uses the damage constant and formula of the user's weapon instead of its own.",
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
			Field:       ts.PfnCanCrit,
			Type:        "bool",
			Description: "Specify whether the ability can land a critical hit. If it can, the potential damage dealt by a critical hit is included in the response.",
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
	}
}

func getFieldDocAbilityOverridesDamage() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnUseWpnProps,
			Type:        "bool",
			Description: "Override whether the ability uses the user's weapon props or not.",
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
			Field:       ts.PfnCanCrit,
			Type:        "bool",
			Description: "Override whether the ability can land a critical hit.",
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
	}
}

func getFieldDocClassDamage() []FieldDoc{
	return []FieldDoc{
		{
			Field:       ts.PfnDamageFormula,
			Type:        "string (enum: damageFormula)",
			Required: 	 true,
			EnumValues:  enums.T.DamageFormula.Strings(),
			Description: "The damage formula that's being used for this damage class.",
		},
		{
			Field:       ts.PfnDamageConstant,
			Type:        "int",
			Required: 	 true,
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The damage constant.",
		},
	}
}

func getFieldDocUserDamage() []FieldDoc {
	return slices.Concat(
		getFieldDocUserObjects(docObjParams{
			monster:   getFieldDocMonsterLookupDynFull,
			char:      getFieldDocUserCharDamage,
			aeon:      getFieldDocUserAeonDamage,
			custom:    getFieldDocUserCustomDamage,
			overrides: getFieldDocUserOverridesDamage,
			endpoint:  "Damage",
			monLookup: "monsterLookupDynFull",
		}),
		getFieldDocUserGlobalsDamage(),
	)
}

func getFieldDocUserGlobalsDamage() []FieldDoc {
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
	}
}

func getFieldDocUserCharDamage() []FieldDoc {
	return slices.Concat(
		getFieldDocUserCharAutoAbilities(getFieldDocUserFieldsDamage),
		getFieldDocUserFieldsDamageChar(),
	)
}

func getFieldDocUserFieldsDamageChar() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnQuartetOf9,
			Type:        "bool",
			Description: "Specify whether the character has 'quartet of 9', where the minimum damage they can deal is 9999.",
		},
		{
			Field:       ts.PfnClstlWpn,
			Type:        "bool",
			Description: "Specify whether the character's weapon is their celestial weapon. In that case, the character's celestial formula will be used for weapon-based attacks, instead of the standard str vs. def formula.",
		},
		{
			Field:       ts.PfnBombWpn,
			Type:        "bool",
			Description: "Specify whether the character's weapon was dropped by a bomb. These weapons have an inherent damage constant of 18 instead of 16 and will thus replace the damage constant of weapon-based attacks with this value.",
		},
	}
}

func getFieldDocUserAeonDamage() []FieldDoc {
	return getFieldDocUserAeon(getFieldDocUserFieldsDamage)
}

func getFieldDocUserCustomDamage() []FieldDoc {
	return slices.Concat(
		getFieldDocUserFieldsDamage(),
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

func getFieldDocUserFieldsDamage() []FieldDoc {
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
	}
}

func getFieldDocUserOverridesDamage() []FieldDoc {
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

func getFieldDocTargetDamage() []FieldDoc {
	return slices.Concat(
		getFieldDocTargetObjects(docObjParams{
			monster:   getFieldDocMonsterLookupDynFull,
			char:      getFieldDocTargetCharDamage,
			aeon:      getFieldDocTargetAeonDamage,
			custom:    getFieldDocTargetCustomDamage,
			overrides: getFieldDocTargetOverridesDamage,
			endpoint:  "Damage",
			monLookup: "monsterLookupDynFull",
		}),
		getFieldDocTargetGlobalsDamage(),
	)
}

func getFieldDocTargetGlobalsDamage() []FieldDoc {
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
			Field:       ts.PfnStatuses,
			Type:        "obj (targetStatusesDamage)",
			Description: "Specify the calculation-relevant statuses the user is bearing.",
			ChildProps:  getFieldDocTargetStatusesDamage(),
		},
	}
}

func getFieldDocTargetCharDamage() []FieldDoc {
	return getFieldDocTargetCharAutoAbilities(getFieldDocTargetFieldsDamage)
}

func getFieldDocTargetAeonDamage() []FieldDoc {
	return getFieldDocTargetAeon(getFieldDocTargetFieldsDamage)
}

func getFieldDocTargetCustomDamage() []FieldDoc {
	return slices.Concat(
		getFieldDocTargetFieldsDamage(),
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


func getFieldDocTargetFieldsDamage() []FieldDoc {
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
	}
}

func getFieldDocTargetOverridesDamage() []FieldDoc {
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

func getFieldDocTargetStatusesDamage() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnSlowHaste,
			Type:        "string (enum: hasteStatus)",
			EnumValues:  enums.T.HasteStatus.Strings(),
			Description: "Specify whether the target is under the 'slow' or 'haste' status. If so, this will affect the calculation of all ctb-based damage and delay.",
		},
		{
			Field:       ts.PfnThreaten,
			Type:        "bool",
			Description: "Specify whether the target is under the 'threaten' status. If so, it will be immune to all kinds of ctb-based damage and delay.",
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
	}
}


func getFieldDocElemResists() []FieldDoc {
	return []FieldDoc{
		{
			Field: ts.PfnFire,
			Type: "string (enum: elementalAffinity)",
			EnumValues: affinityVals(),
			DefaultVal: string(database.ElementalAffinityNeutral),
			Description: "Specify the target's fire resistance.",
		},
		{
			Field: ts.PfnLightning,
			Type: "string (enum: elementalAffinity)",
			EnumValues: affinityVals(),
			DefaultVal: string(database.ElementalAffinityNeutral),
			Description: "Specify the target's lightning resistance.",
		},
		{
			Field: ts.PfnWater,
			Type: "string (enum: elementalAffinity)",
			EnumValues: affinityVals(),
			DefaultVal: string(database.ElementalAffinityNeutral),
			Description: "Specify the target's water resistance.",
		},
		{
			Field: ts.PfnIce,
			Type: "string (enum: elementalAffinity)",
			EnumValues: affinityVals(),
			DefaultVal: string(database.ElementalAffinityNeutral),
			Description: "Specify the target's ice resistance.",
		},
		{
			Field: ts.PfnHoly,
			Type: "string (enum: elementalAffinity)",
			EnumValues: affinityVals(),
			DefaultVal: string(database.ElementalAffinityNeutral),
			Description: "Specify the target's holy resistance.",
		},
	}
}

func getFieldDocElemResistsOV() []FieldDoc {
	return []FieldDoc{
		{
			Field: ts.PfnFire,
			Type: "string (enum: elementalAffinity)",
			EnumValues: affinityVals(),
			Description: "Override the target's fire resistance.",
		},
		{
			Field: ts.PfnLightning,
			Type: "string (enum: elementalAffinity)",
			EnumValues: affinityVals(),
			Description: "Override the target's lightning resistance.",
		},
		{
			Field: ts.PfnWater,
			Type: "string (enum: elementalAffinity)",
			EnumValues: affinityVals(),
			Description: "Override the target's water resistance.",
		},
		{
			Field: ts.PfnIce,
			Type: "string (enum: elementalAffinity)",
			EnumValues: affinityVals(),
			Description: "Override the target's ice resistance.",
		},
		{
			Field: ts.PfnHoly,
			Type: "string (enum: elementalAffinity)",
			EnumValues: affinityVals(),
			Description: "Override the target's holy resistance.",
		},
	}
}

func affinityVals() []string {
	return []string{
		string(database.ElementalAffinityNeutral),
		string(database.ElementalAffinityWeak),
		string(database.ElementalAffinityHalved),
		string(database.ElementalAffinityImmune),
		string(database.ElementalAffinityAbsorb),
	}
}