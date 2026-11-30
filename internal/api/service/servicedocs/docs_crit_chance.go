package servicedocs

import (
	"slices"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/enums"
	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
)

var CritChance ParamsDoc

func GetCritChanceParamsDoc() ParamsDoc {
	return ParamsDoc{
		GeneralRules: h.GetStrPtr(""),
		Fields: GetCombatFieldDoc(
			combatDocParams{
				ability:  getFieldDocAbilityCritChance,
				user:     getFieldDocUserCritChance,
				target:   getFieldDocTargetCritChance,
				endpoint: "CritChance",
			},
		),
	}
}

func getFieldDocAbilityCritChance() []FieldDoc {
	return getFieldDocAbility(
		abilityDocParams{
			custom:    getFieldDocAbilityCustomCritChance,
			overrides: getFieldDocAbilityOverridesCritChance,
			endpoint:  "CritChance",
		},
	)
}

func getFieldDocAbilityCustomCritChance() []FieldDoc {
	return []FieldDoc{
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
			Description: "Specify the ability's own critical+ value. This value will be used when an ability's crit-chance relies on it ('crit-ability'). The critical+ value will be added to the crit-chance, so a critical+ value of 6 will increase the chance by 6%.",
		},
	}
}

func getFieldDocAbilityOverridesCritChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnCritical,
			Type:        "string (enum: criticalType)",
			EnumValues:  enums.T.CriticalType.Strings(),
			Description: "Override the critical-type of the ability.",
		},
		{
			Field:       ts.PfnCriticalPlusVal,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(100),
			Description: "Override the ability's own critical+ value. This value will be used when an ability's crit-chance relies on it ('crit-ability'). The critical+ value will be added to the crit-chance, so a critical+ value of 6 will increase the chance by 6%.",
		},
	}
}

func getFieldDocUserCritChance() []FieldDoc {
	return slices.Concat(
		getFieldDocUserObjects(docObjParams{
			monster:   getFieldDocMonsterLookup,
			char:      getFieldDocUserCharCritChance,
			aeon:      getFieldDocUserAeonCritChance,
			custom:    getFieldDocUserCustomCritChance,
			overrides: getFieldDocUserOverridesCritChance,
			endpoint:  "CritChance",
			monLookup: "monsterLookup",
		}),
		[]FieldDoc{
			{
				Field:       ts.PfnCriticalPlusVal,
				Type:        "int",
				DefaultVal:  int32(0),
				MinVal:      h.GetInt32Ptr(0),
				MaxVal:      h.GetInt32Ptr(100),
				Description: "Specify the user's own critical+ value. This value will be used when an ability's crit-chance relies on the user rather than the ability itself ('crit-equip'). The critical+ value will be added to the crit-chance, so a critical+ value of 6 will increase the chance by 6%. For characters, both used equipment pieces have a critical+ value. In most cases, this will be 3 for each, so most of the time, a character will have a critical+ value of 6. Some post-game monsters/bosses also drop equipment with +6, celestial weapons also have +6, and Penance drops equipment with +10, so the maximum for a character is +16. Note: I've been unable to find out the innate critical+ values of monsters or aeon's equipment so far, so use this value with caution when calculating crits for monsters and aeons. But in general, there's only a handful of abilities that make use of a monster's critical+ value. Most of the time, enemy abilities rely on the ability's critical+ value.",
			},
			{
				Field:       ts.PfnLuckStacks,
				Type:        "int",
				DefaultVal:  int32(0),
				MinVal:      h.GetInt32Ptr(0),
				MaxVal:      h.GetInt32Ptr(5),
				Description: "Specify how many stacks of 'luck' were applied to the user. Each stack raises the chance of a crit landing by 1%.",
			},
		},
	)
}

func getFieldDocUserCharCritChance() []FieldDoc {
	return getFieldDocUserChar(getFieldDocUserFieldsCritChance)
}

func getFieldDocUserAeonCritChance() []FieldDoc {
	return getFieldDocUserAeon(getFieldDocUserFieldsCritChance)
}

func getFieldDocUserCustomCritChance() []FieldDoc {
	return getFieldDocUserFieldsCritChance()
}

func getFieldDocUserFieldsCritChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnLuck,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The user's luck stat.",
		},
	}
}

func getFieldDocUserOverridesCritChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnLuck,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Override the user's luck stat.",
		},
	}
}

func getFieldDocTargetCritChance() []FieldDoc {
	return slices.Concat(
		getFieldDocTargetObjects(docObjParams{
			monster:   getFieldDocMonsterLookup,
			char:      getFieldDocTargetCharCritChance,
			aeon:      getFieldDocTargetAeonCritChance,
			custom:    getFieldDocTargetCustomCritChance,
			overrides: getFieldDocTargetOverridesCritChance,
			endpoint:  "CritChance",
			monLookup: "monsterLookup",
		}),
		[]FieldDoc{
			{
				Field:       ts.PfnJinxStacks,
				Type:        "int",
				DefaultVal:  int32(0),
				MinVal:      h.GetInt32Ptr(0),
				MaxVal:      h.GetInt32Ptr(5),
				Description: "Specify how many stacks of 'jinx' were applied to the target. Each stack raises the chance of a crit landing by 1%.",
			},
		},
	)
}

func getFieldDocTargetCharCritChance() []FieldDoc {
	return slices.Concat([]FieldDoc{
		getFieldDocCharID("target"),
	},
		getFieldDocTargetFieldsCritChance())
}

func getFieldDocTargetAeonCritChance() []FieldDoc {
	return slices.Concat([]FieldDoc{
		getFieldDocAeonID("target"),
	},
		getFieldDocTargetFieldsCritChance(),
	)
}

func getFieldDocTargetCustomCritChance() []FieldDoc {
	return getFieldDocTargetFieldsCritChance()
}

func getFieldDocTargetFieldsCritChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnLuck,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The target's luck stat.",
		},
	}
}

func getFieldDocTargetOverridesCritChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnLuck,
			Type:        "int",
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Override the target's luck stat.",
		},
	}
}
