package servicedocs

import (
	"slices"

	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

var InflictChance ParamsDoc

func GetInflictChanceParamsDoc() ParamsDoc {
	return ParamsDoc{
		GeneralRules: h.GetStrPtr(""),
		Fields: GetCombatFieldDoc(
			combatDocParams{
				ability:  getFieldDocAbilityInflictChance,
				user:     getFieldDocUserInflictChance,
				target:   getFieldDocTargetInflictChance,
				endpoint: "InflictChance",
			},
		),
	}
}

func getFieldDocAbilityInflictChance() []FieldDoc {
	return getFieldDocAbility(
		abilityDocParams{
			custom:    getFieldDocAbilityCustomInflictChance,
			overrides: getFieldDocAbilityOverridesInflictChance,
			endpoint:  "InflictChance",
		},
	)
}

func getFieldDocAbilityCustomInflictChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnUseWpnProps,
			Type:        "bool",
			Description: "Specify, whether the ability is a user's attack or skill. In that case, the user's on hit statuses get inflicted in addition to the statuses the ability inflicts on its own.",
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

func getFieldDocAbilityOverridesInflictChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnUseWpnProps,
			Type:        "bool",
			Description: "Override, whether the ability is a user's attack or skill.",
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

func getFieldDocUserInflictChance() []FieldDoc {
	return getFieldDocUserObjects(docObjParams{
		monster:   getFieldDocMonsterLookup,
		char:      getFieldDocUserCharInflictChance,
		aeon:      getFieldDocUserAeonInflictChance,
		custom:    getFieldDocUserCustomInflictChance,
		overrides: getFieldDocUserOverridesInflictChance,
		endpoint:  "InflictChance",
		monLookup: "monsterLookup",
	})
}

func getFieldDocUserCharInflictChance() []FieldDoc {
	return slices.Concat(
		getFieldDocUserChar(nil),
		[]FieldDoc{
			{
				Field:       ts.PfnAutoAbilities,
				Type:        "array[int (id: autoAbility)]",
				ChildMinVal: h.GetInt32Ptr(1),
				ChildMaxVal: h.GetInt32Ptr(int32(len(lookup.L.AutoAbilities))),
				MaxArrayLen: h.GetIntPtr(8),
				Description: "Specify the character's active auto-abilities.",
			},
		},
	)
}

func getFieldDocUserAeonInflictChance() []FieldDoc {
	return getFieldDocUserAeon(nil)
}

func getFieldDocUserCustomInflictChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnOnHitStatuses,
			Type:        "array[inflictedStatus]",
			Description: "Specify the user's on hit statuses, which are the statuses that it can inflict via its attack or skills.",
			MaxArrayLen: h.GetIntPtr(len(lookup.L.StatusConditions)),
			ChildProps:  getFieldDocInflictedStatus(),
		},
	}
}

func getFieldDocUserOverridesInflictChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnOnHitStatuses,
			Type:        "array[inflictedStatus]",
			Description: "Override the user's on hit statuses. Works on a per-entry basis. Non-existing status inflicts will be added, existing status inflicts will be replaced. A probability of 0 removes an existing status infliction.",
			MaxArrayLen: h.GetIntPtr(len(lookup.L.StatusConditions)),
			ChildProps:  getFieldDocInflictedStatus(),
		},
	}
}

func getFieldDocTargetInflictChance() []FieldDoc {
	return slices.Concat(
		getFieldDocTargetObjects(docObjParams{
			monster:   getFieldDocMonsterLookup,
			char:      getFieldDocTargetCharInflictChance,
			aeon:      getFieldDocTargetAeonInflictChance,
			custom:    getFieldDocTargetCustomInflictChance,
			overrides: getFieldDocTargetOverridesInflictChance,
			endpoint:  "InflictChance",
			monLookup: "monsterLookup",
		}),
		[]FieldDoc{
			{
				Field:       ts.PfnThreaten,
				Type:        "bool",
				Description: "Specify, whether the target is threatening or threatened. During that timeframe (until the user's next turn), it is impossible to inflict haste, slow, or another threaten on either unit. They also both become delayproof.",
			},
		},
	)
}

func getFieldDocTargetCharInflictChance() []FieldDoc {
	return slices.Concat(
		getFieldDocTargetChar(nil),
		[]FieldDoc{
			{
				Field:       ts.PfnAutoAbilities,
				Type:        "array[int (id: autoAbility)]",
				ChildMinVal: h.GetInt32Ptr(1),
				ChildMaxVal: h.GetInt32Ptr(int32(len(lookup.L.AutoAbilities))),
				MaxArrayLen: h.GetIntPtr(8),
				Description: "Specify the character's active auto-abilities.",
			},
		},
	)
}

func getFieldDocTargetAeonInflictChance() []FieldDoc {
	return getFieldDocTargetAeon(nil)
}

func getFieldDocTargetCustomInflictChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnStatusResists,
			Type:        "array[statusResist]",
			Description: "Specify the target's status resists.",
			MaxArrayLen: h.GetIntPtr(len(lookup.L.StatusConditions)),
			ChildProps:  getFieldDocStatusResist(),
		},
	}
}

func getFieldDocTargetOverridesInflictChance() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnStatusResists,
			Type:        "array[statusResist]",
			Description: "Override the target's status resists. Works on a per-entry basis. Non-existing status resists will be added, existing status resists will be replaced. A resistance of 0 removes an existing status resistance.",
			MaxArrayLen: h.GetIntPtr(len(lookup.L.StatusConditions)),
			ChildProps:  getFieldDocStatusResist(),
		},
	}
}

func getFieldDocInflictedStatus() []FieldDoc {
	return []FieldDoc{
		{
			Field:         ts.PfnStatusConditionID,
			Type:          "int (id: statusCondition)",
			Required:      true,
			ParentIDField: ts.PfnPtr(ts.PfnStatusConditionID),
			ForbiddenIDs:  []int32{8, 32, 39},
			MinVal:        h.GetInt32Ptr(1),
			MaxVal:        h.GetInt32Ptr(int32(len(lookup.L.StatusConditions))),
			Description:   "The inflicted status condition.",
		},
		{
			Field:       ts.PfnProbability,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The chance of inflicting the given status condition. 1 to 253 are regular percentage values, 254 is equivalent to infinite%, which always inflicts the status, unless the target is immune, and 255 means, the status is always inflicted, ignoring the immunity.",
		},
	}
}

func getFieldDocStatusResist() []FieldDoc {
	return []FieldDoc{
		{
			Field:         ts.PfnStatusConditionID,
			Type:          "int (id: statusCondition)",
			Required:      true,
			ParentIDField: ts.PfnPtr(ts.PfnStatusConditionID),
			ForbiddenIDs:  []int32{8, 39},
			MinVal:        h.GetInt32Ptr(1),
			MaxVal:        h.GetInt32Ptr(int32(len(lookup.L.StatusConditions))),
			Description:   "The resisted status condition.",
		},
		{
			Field:       ts.PfnResistance,
			Type:        "int",
			Required:    true,
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "The chance of resisting the given status condition. 1 to 253 are regular percentage values, 254 is equivalent to infinite%, which means, the target has immunity, and 255 means, it is impossible to inflict the status, even with an 'always' infliction chance.",
		},
	}
}
