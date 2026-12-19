package servicedocs

import (
	"slices"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/enums"
	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
)

var HitChance ParamsDoc

func GetHitChanceParamsDoc() ParamsDoc {
	return ParamsDoc{
		GeneralRules: h.GetStrPtr(""),
		Fields: slices.Concat(
			GetCombatFieldDoc(
				combatDocParams{
					ability:  getFieldDocAbilityHitChance,
					user:     getFieldDocUserHitChance,
					target:   getFieldDocTargetHitChance,
					endpoint: "HitChance",
				},
			),
			[]FieldDoc{
				{
					Field:       ts.PfnIgnImmunities,
					Type:        "bool",
					Description: "Normally, the calculator checks, if the given statuses of a unit conflict with its status immunities. If this field is set to true, every unit can bear any status without an error being thrown.",
				},
			},
		),
	}
}

func getFieldDocAbilityHitChance() []FieldDoc {
	return getFieldDocAbility(
		abilityDocParams{
			custom:    getFieldDocAbilityCustomHitChance,
			overrides: getFieldDocAbilityOverridesHitChance,
			endpoint:  "HitChance",
		},
	)
}

func getFieldDocAbilityCustomHitChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnUseWpnProps,
			Type:        "bool",
			Description: "If this value is set to true, the ability uses the range of the user's weapon instead of its own.",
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
			Field:       ts.PfnDarkable,
			Type:        "bool",
			Description: "If this value is set to true, the ability's accuracy is affected by darkness.",
		},
		{
			Field:       ts.PfnReflectable,
			Type:        "bool",
			Description: "If this value is set to true, the ability can be reflected.",
		},
	}
}

func getFieldDocAbilityOverridesHitChance() []FieldDoc {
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
			Field:       ts.PfnDarkable,
			Type:        "bool",
			Description: "Override whether the ability is darkable or not.",
		},
		{
			Field:       ts.PfnReflectable,
			Type:        "bool",
			Description: "Override whether the ability is reflectable or not.",
		},
	}
}

func getFieldDocUserHitChance() []FieldDoc {
	return slices.Concat(
		getFieldDocUserObjectsStatuses(docObjParams{
			monster:   getFieldDocMonsterLookupDynStats,
			char:      getFieldDocUserCharHitChance,
			aeon:      getFieldDocUserAeonHitChance,
			custom:    getFieldDocUserCustomHitChance,
			overrides: getFieldDocUserOverridesHitChance,
			statuses:  getFieldDocUserStatusesHitChance,
			endpoint:  "HitChance",
			monLookup: "monsterLookupDynStats",
		}),
		getFieldDocUserGlobalsHitChance(),
	)
}

func getFieldDocUserGlobalsHitChance() []FieldDoc {
	return []FieldDoc{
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
			Description: "Specify how many stacks of 'luck' were applied to the user. Each stack raises the final hit rate after the initial accuracy calculation by 1%. So if there is an initial 75% chance of hitting the attack, with 5 stacks of 'luck', this chance increases to 80%.",
		},
	}
}

func getFieldDocUserStatusesHitChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnDarkness,
			Type:        "bool",
			Description: "Specify whether the user has the darkness status. If the user suffers from darkness, their accuracy% (the value you get after the initial accuracy calculation) will be divided by 10.",
		},
	}
}

func getFieldDocUserCharHitChance() []FieldDoc {
	return getFieldDocUserChar(getFieldDocUserFieldsHitChance)
}

func getFieldDocUserAeonHitChance() []FieldDoc {
	return getFieldDocUserAeon(getFieldDocUserFieldsHitChance)
}

func getFieldDocUserCustomHitChance() []FieldDoc {
	return slices.Concat([]FieldDoc{
		{
			Field:       ts.PfnWpnRange,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(4),
			Description: "The user's weapon's range. This range is used instead of the ability's range, if the ability uses the user's weapon's properties. If the range is equal or higher than the calculation distance (user vs. target), the ability will connect.",
		},
		{
			Field:       ts.PfnDistance,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(4),
			Description: "The user's base distance. The distance that is being used for calculation is the higher value among the user's distance and the target's. If the calculation distance is higher than the range of the ability being used, the ability won't connect.",
		},
	},
		getFieldDocUserFieldsHitChance(),
	)
}

func getFieldDocUserFieldsHitChance() []FieldDoc {
	return []FieldDoc{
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

func getFieldDocUserOverridesHitChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnWpnRange,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(4),
			Description: "Override the user's weapon's range.",
		},
		{
			Field:       ts.PfnDistance,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(4),
			Description: "Override the user's base distance.",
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
	}
}

func getFieldDocTargetHitChance() []FieldDoc {
	return slices.Concat(
		getFieldDocTargetObjectsStatuses(docObjParams{
			monster:   getFieldDocMonsterLookupDynStats,
			char:      getFieldDocTargetCharHitChance,
			aeon:      getFieldDocTargetAeonHitChance,
			custom:    getFieldDocTargetCustomHitChance,
			overrides: getFieldDocTargetOverridesHitChance,
			statuses:  getFieldDocTargetStatusesHitChance,
			endpoint:  "HitChance",
			monLookup: "monsterLookupDynStats",
		}),
		getFieldDocTargetGlobalsHitChance(),
	)
}

func getFieldDocTargetGlobalsHitChance() []FieldDoc {
	return []FieldDoc{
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
			Description: "Specify how many stacks of 'jinx' were applied to the target. Each stack lowers the final evasion rate after the initial accuracy calculation by 1%. So if there is an initial 75% chance of being hit, with 5 stacks of 'jinx', this chance increases to 80%.",
		},
	}
}

func getFieldDocTargetStatusesHitChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnReflect,
			Type:        "bool",
			Description: "Specify whether the target has the reflect status. If it does, abilities that are reflectable won't hit the target.",
		},
		{
			Field:       ts.PfnSleep,
			Type:        "bool",
			Description: "Specify whether the target has the sleep status. If it does, the ability will always connect with the target.",
		},
	}
}



func getFieldDocTargetCharHitChance() []FieldDoc {
	return getFieldDocTargetChar(getFieldDocTargetFieldsHitChance)
}

func getFieldDocTargetAeonHitChance() []FieldDoc {
	return getFieldDocTargetAeon(getFieldDocTargetFieldsHitChance)
}

func getFieldDocTargetCustomHitChance() []FieldDoc {
	return slices.Concat([]FieldDoc{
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
	},
		getFieldDocTargetFieldsHitChance(),
	)
}

func getFieldDocTargetFieldsHitChance() []FieldDoc {
	return []FieldDoc{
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

func getFieldDocTargetOverridesHitChance() []FieldDoc {
	return []FieldDoc{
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
	}
}
