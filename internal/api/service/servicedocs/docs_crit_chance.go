package servicedocs

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/enums"
	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

var CritChance ParamsDoc

func GetCritChanceParamsDoc() ParamsDoc {
	return ParamsDoc{
		GeneralRules: h.GetStrPtr(""),
		Fields: []FieldDoc{
			{
				Field:       ts.PfnAbility,
				Type:        "obj (abilityCritChance)",
				Required:    true,
				Description: "Define the ability that is being used for the attack.",
				ChildProps:  getFieldDocAbilityCritChance(),
			},
			{
				Field:       ts.PfnUser,
				Type:        "obj (userCritChance)",
				Required:    true,
				Description: "Define the unit that uses the ability.",
				ChildProps:  getFieldDocUserCritChance(),
			},
			{
				Field:       ts.PfnTarget,
				Type:        "obj (targetCritChance)",
				Required:    true,
				Description: "Define the unit that gets hit by the ability.",
				ChildProps:  getFieldDocTargetCritChance(),
			},
		},
	}
}

func getFieldDocAbilityCritChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnLookup,
			Type:        "obj (abilityLookupCritChance)",
			RequiredOr:  []ts.FieldName{ts.PfnCustom},
			Description: "Define the ability via lookup.",
			ChildProps:  getFieldDocAbilityLookupCritChance(),
		},
		{
			Field:       ts.PfnCustom,
			Type:        "obj (abilityCustomCritChance)",
			RequiredOr:  []ts.FieldName{ts.PfnLookup},
			Description: "Define a custom ability.",
			ChildProps:  getFieldDocAbilityCustomCritChance(),
		},
		{
			Field:       ts.PfnOverrides,
			Type:        "obj (abilityOverridesCritChance)",
			RequiresOne: []ts.FieldName{ts.PfnLookup, ts.PfnCustom},
			Description: "Override the ability's calculation-relevant values.",
			ChildProps:  getFieldDocAbilityOverridesCritChance(),
		},
	}
}

func getFieldDocAbilityLookupCritChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnAbilityID,
			Type:        "int (id: ability)",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(int32(len(lookup.L.Abilities))),
			Description: "To define an ability, you can specify an ability ID and look up the corresponding ability. Its calculation-relevant values will be applied automatically. These values can be overridden however, through the use of the 'overrides' field.",
		},
		{
			Field:       ts.PfnInteraction,
			Type:        "int (idx +1: ability battle interactions)",
			RequiresAll: []ts.FieldName{ts.PfnAbilityID},
			Description: "The calculator can only take one battle interaction into account. If an ability has more than one battle interaction, this field lets you specify the battle interaction to perform the calculation on.",
		},
	}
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
	return []FieldDoc{
		{
			Field:       ts.PfnMonster,
			Type:        "obj (userMonsterCritChance)",
			RequiredOr:  []ts.FieldName{ts.PfnChar, ts.PfnAeon, ts.PfnCustom},
			Description: "Define the ability's user via monster-lookup.",
			ChildProps:  getFieldDocUserMonsterCritChance(),
		},
		{
			Field:       ts.PfnChar,
			Type:        "obj (userCharCritChance)",
			RequiredOr:  []ts.FieldName{ts.PfnMonster, ts.PfnAeon, ts.PfnCustom},
			Description: "Define the ability's user via character-lookup.",
			ChildProps:  getFieldDocUserCharCritChance(),
		},
		{
			Field:       ts.PfnAeon,
			Type:        "obj (userAeonCritChance)",
			RequiredOr:  []ts.FieldName{ts.PfnMonster, ts.PfnChar, ts.PfnCustom},
			Description: "Define the ability's user via aeon-lookup.",
			ChildProps:  getFieldDocUserAeonCritChance(),
		},
		{
			Field:       ts.PfnCustom,
			Type:        "obj (userCustomCritChance)",
			RequiredOr:  []ts.FieldName{ts.PfnChar, ts.PfnAeon, ts.PfnMonster},
			Description: "Define a custom ability user.",
			ChildProps:  getFieldDocUserCustomCritChance(),
		},
		{
			Field:       ts.PfnOverrides,
			Type:        "obj (userOverridesCritChance)",
			RequiresOne: []ts.FieldName{ts.PfnMonster, ts.PfnChar, ts.PfnAeon, ts.PfnCustom},
			Description: "Override the user's calculation-relevant values.",
			ChildProps:  getFieldDocUserOverridesCritChance(),
		},
		{
			Field:       ts.PfnCriticalPlusVal,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(100),
			Description: "Override the user's own critical+ value. This value will be used when an ability's crit-chance relies on the user rather than the ability itself ('crit-equip'). The critical+ value will be added to the crit-chance, so a critical+ value of 6 will increase the chance by 6%. For characters, both equipped equipment pieces have a critical+ value. In most cases, this will be 3 for each, so most of the time, a character will have a critical+ value of 6. Some post-game monsters/bosses also drop equipment with +6, celestial weapons also have +6, and Penance drops equipment with +10, so the maximum for a character is +16. Note: I've been unable to find out the innate critical+ values of monsters or aeon's equipment so far, so use this value with caution when calculating crits for monsters and aeons. But in general, there's only a handful of abilities that make use of a monster's critical+ value. Most of the time, enemy abilities rely on the ability's critical+ value.",
		},
		{
			Field:       ts.PfnLuckStacks,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(5),
			Description: "Specify how many stacks of 'luck' were applied to the user. Each stack raises the chance of a crit landing by 1%.",
		},
	}
}

func getFieldDocUserMonsterCritChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnMonsterID,
			Type:        "int (id: monster)",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(int32(len(lookup.L.Monsters))),
			Description: "To define a user, you can specify a monster ID and look up the corresponding monster. Its calculation-relevant values will be applied automatically. These values can be overridden however, through the use of the 'overrides' field.",
		},
	}
}

func getFieldDocUserCharCritChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnCharID,
			Type:        "int (id: character)",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(int32(len(lookup.L.Characters))),
			Description: "To define a user, you can specify a character ID and look up the corresponding character. Its calculation-relevant values will be applied automatically. These values can be overridden however, through the use of the 'overrides' field.",
		},
		{
			Field:       ts.PfnLuck,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The character's luck stat.",
		},
	}
}

func getFieldDocUserAeonCritChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnAeonID,
			Type:        "int (id: aeon)",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(int32(len(lookup.L.Aeons))),
			Description: "To define a user, you can specify an aeon ID and look up the corresponding aeon. Its calculation-relevant values will be applied automatically. These values can be overridden however, through the use of the 'overrides' field.",
		},
		{
			Field:       ts.PfnLuck,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The aeon's luck stat.",
		},
	}
}

func getFieldDocUserCustomCritChance() []FieldDoc {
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
	return []FieldDoc{
		{
			Field:       ts.PfnMonster,
			Type:        "obj (targetMonsterCritChance)",
			RequiredOr:  []ts.FieldName{ts.PfnChar, ts.PfnAeon, ts.PfnCustom},
			Description: "Define the ability's target via monster-lookup.",
			ChildProps:  getFieldDocTargetMonsterCritChance(),
		},
		{
			Field:       ts.PfnChar,
			Type:        "obj (targetCharCritChance)",
			RequiredOr:  []ts.FieldName{ts.PfnMonster, ts.PfnAeon, ts.PfnCustom},
			Description: "Define the ability's target via character-lookup.",
			ChildProps:  getFieldDocTargetCharCritChance(),
		},
		{
			Field:       ts.PfnAeon,
			Type:        "obj (targetAeonCritChance)",
			RequiredOr:  []ts.FieldName{ts.PfnMonster, ts.PfnChar, ts.PfnCustom},
			Description: "Define the ability's target via aeon-lookup.",
			ChildProps:  getFieldDocTargetAeonCritChance(),
		},
		{
			Field:       ts.PfnCustom,
			Type:        "obj (targetrCustomCritChance)",
			RequiredOr:  []ts.FieldName{ts.PfnChar, ts.PfnAeon, ts.PfnMonster},
			Description: "Define a custom target.",
			ChildProps:  getFieldDocTargetCustomCritChance(),
		},
		{
			Field:       ts.PfnOverrides,
			Type:        "obj (targetOverridesCritChance)",
			RequiresOne: []ts.FieldName{ts.PfnMonster, ts.PfnChar, ts.PfnAeon, ts.PfnCustom},
			Description: "Override the target's calculation-relevant values.",
			ChildProps:  getFieldDocTargetOverridesCritChance(),
		},
		{
			Field:       ts.PfnJinxStacks,
			Type:        "int",
			DefaultVal:  int32(0),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(5),
			Description: "Specify how many stacks of 'jinx' were applied to the target. Each stack raises the chance of a crit landing by 1%.",
		},
	}
}

func getFieldDocTargetMonsterCritChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnMonsterID,
			Type:        "int (id: monster)",
			RequiredOr:  []ts.FieldName{ts.PfnLuck},
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(int32(len(lookup.L.Monsters))),
			Description: "To define a target, you can specify a monster ID and look up the corresponding monster. Its calculation-relevant values will be applied automatically. These values can be overridden however, through the use of the 'overrides' field.",
		},
	}
}

func getFieldDocTargetCharCritChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnCharID,
			Type:        "int (id: character)",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(int32(len(lookup.L.Characters))),
			Description: "To define a target, you can specify a character ID and look up the corresponding character. Its calculation-relevant values will be applied automatically. These values can be overridden however, through the use of the 'overrides' field.",
		},
		{
			Field:       ts.PfnLuck,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The character's luck stat.",
		},
	}
}

func getFieldDocTargetAeonCritChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnAeonID,
			Type:        "int (id: aeon)",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(int32(len(lookup.L.Aeons))),
			Description: "To define a target, you can specify an aeon ID and look up the corresponding aeon. Its calculation-relevant values will be applied automatically. These values can be overridden however, through the use of the 'overrides' field.",
		},
		{
			Field:       ts.PfnLuck,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The aeon's luck stat.",
		},
	}
}

func getFieldDocTargetCustomCritChance() []FieldDoc {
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
