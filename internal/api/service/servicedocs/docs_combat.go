package servicedocs

import (
	"fmt"
	"slices"

	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

type combatDocParams struct {
	ability  func() []FieldDoc
	user     func() []FieldDoc
	target   func() []FieldDoc
	endpoint string
}

func GetCombatFieldDoc(p combatDocParams) []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnAbility,
			Type:        fmt.Sprintf("obj (ability%s)", p.endpoint),
			Required:    true,
			Description: "Define the ability that is being used for the attack.",
			ChildProps:  p.ability(),
		},
		{
			Field:       ts.PfnUser,
			Type:        fmt.Sprintf("obj (user%s)", p.endpoint),
			Required:    true,
			Description: "Define the unit that uses the ability.",
			ChildProps:  p.user(),
		},
		{
			Field:       ts.PfnTarget,
			Type:        fmt.Sprintf("obj (target%s)", p.endpoint),
			Required:    true,
			Description: "Define the unit that gets hit by the ability.",
			ChildProps:  p.target(),
		},
		{
			Field:       ts.PfnIgnRestrictions,
			Type:        "bool",
			Description: "Normally, the calculator enforces every looked up unit to only use abilities they can use in the game plus custom abilities. If this field is set to true, every unit can use any ability without an error being thrown.",
		},
	}
}

type abilityDocParams struct {
	custom    func() []FieldDoc
	overrides func() []FieldDoc
	endpoint  string
}

func getFieldDocAbility(p abilityDocParams) []FieldDoc {
	return []FieldDoc{
		{
			Field:       	ts.PfnLookup,
			Type:        	fmt.Sprintf("obj (abilityLookup%s)", p.endpoint),
			RequiredOr:  	[]ts.FieldName{ts.PfnCustom},
			ConflictsWith:  []ts.FieldName{ts.PfnCustom},
			Description: 	"Define the ability via lookup.",
			ChildProps:  	getFieldDocAbilityLookup(),
		},
		{
			Field:       	ts.PfnCustom,
			Type:        	fmt.Sprintf("obj (abilityCustom%s)", p.endpoint),
			RequiredOr:  	[]ts.FieldName{ts.PfnLookup},
			ConflictsWith:  []ts.FieldName{ts.PfnLookup},
			Description: 	"Define a custom ability.",
			ChildProps:  	p.custom(),
		},
		{
			Field:       	ts.PfnOverrides,
			Type:        	fmt.Sprintf("obj (abilityOverrides%s)", p.endpoint),
			RequiresOne: 	[]ts.FieldName{ts.PfnLookup, ts.PfnCustom},
			Description: 	"Override the ability's calculation-relevant values.",
			ChildProps:  	p.overrides(),
		},
	}
}

func getFieldDocAbilityLookup() []FieldDoc {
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
			Field:         ts.PfnInteraction,
			Type:          "int (idx +1: ability battle interactions)",
			RequiresAll:   []ts.FieldName{ts.PfnAbilityID},
			MinVal:        h.GetInt32Ptr(1),
			ParentIDField: ts.PfnPtr(ts.PfnAbilityID),
			Description:   "The calculator can only take one battle interaction into account. If an ability has more than one battle interaction, this field lets you specify the battle interaction to perform the calculation on, though it also works on abilities with only one interaction. ",
		},
	}
}

func getFieldDocUserChar(fieldsFn func() []FieldDoc) []FieldDoc {
	docs := []FieldDoc{getFieldDocCharLookup("user")}
	if fieldsFn != nil {
		docs = slices.Concat(docs, fieldsFn())
	}

	return docs
}

func getFieldDocTargetChar(fieldsFn func() []FieldDoc) []FieldDoc {
	docs := []FieldDoc{getFieldDocCharLookup("target")}
	if fieldsFn != nil {
		docs = slices.Concat(docs, fieldsFn())
	}
	
	return docs
}

func getFieldDocUserCharAutoAbilities(fieldsFn func() []FieldDoc) []FieldDoc {
	return slices.Concat(
		getFieldDocUserChar(fieldsFn),
		[]FieldDoc{
			getFieldDocCharAutoAbilities(),
		},
	)
}

func getFieldDocTargetCharAutoAbilities(fieldsFn func() []FieldDoc) []FieldDoc {
	return slices.Concat(
		getFieldDocTargetChar(fieldsFn),
		[]FieldDoc{
			getFieldDocCharAutoAbilities(),
		},
	)
}

func getFieldDocCharLookup(participantType string) FieldDoc {
	return FieldDoc{
		Field:       ts.PfnCharID,
		Type:        "int (id: character)",
		Required:    true,
		MinVal:      h.GetInt32Ptr(1),
		MaxVal:      h.GetInt32Ptr(int32(len(lookup.L.Characters))),
		Description: fmt.Sprintf("To define a %s, you can specify a character ID and look up the corresponding character. Its calculation-relevant values will be applied automatically. These values can be overridden however, through the use of the 'overrides' field.", participantType),
	}
}

// separate between weapon and armor auto-abilities?

func getFieldDocCharAutoAbilities() FieldDoc {
	return FieldDoc{
		Field:       ts.PfnAutoAbilities,
		Type:        "array[int (id: autoAbility)]",
		ChildMinVal: h.GetInt32Ptr(1),
		ChildMaxVal: h.GetInt32Ptr(int32(len(lookup.L.AutoAbilities))),
		MaxArrayLen: h.GetIntPtr(8),
		Description: "Specify the character's active auto-abilities. The calculation relevant attributes will be applied automatically. 'HP+%' and 'MP+%' auto-abilities will be ignored, since the character's HP and MP are given manually, if needed.",
	}
}

func getFieldDocUserAeon(fieldsFn func() []FieldDoc) []FieldDoc {
	docs := []FieldDoc{getFieldDocAeonLookup("user")}
	if fieldsFn != nil {
		docs = slices.Concat(docs, fieldsFn())
	}

	return docs
}

func getFieldDocTargetAeon(fieldsFn func() []FieldDoc) []FieldDoc {
	docs := []FieldDoc{getFieldDocAeonLookup("target")}
	if fieldsFn != nil {
		docs = slices.Concat(docs, fieldsFn())
	}

	return docs
}

func getFieldDocAeonLookup(participantType string) FieldDoc {
	return FieldDoc{
		Field:       ts.PfnAeonID,
		Type:        "int (id: aeon)",
		Required:    true,
		MinVal:      h.GetInt32Ptr(1),
		MaxVal:      h.GetInt32Ptr(int32(len(lookup.L.Aeons))),
		Description: fmt.Sprintf("To define a %s, you can specify an aeon ID and look up the corresponding aeon. Its calculation-relevant values and auto-abilities will be applied automatically. These values can be overridden however, through the use of the 'overrides' field.", participantType),
	}
}

type docObjParams struct {
	monster   func() []FieldDoc
	char      func() []FieldDoc
	aeon      func() []FieldDoc
	custom    func() []FieldDoc
	overrides func() []FieldDoc
	statuses  func() []FieldDoc
	endpoint  string
	monLookup string
}

func getFieldDocUserObjects(p docObjParams) []FieldDoc {
	return getFieldDocCombatObjects(p, "user")
}

func getFieldDocUserObjectsStatuses(p docObjParams) []FieldDoc {
	return getFieldDocCombatObjectsStatuses(p, "user")
}

func getFieldDocTargetObjects(p docObjParams) []FieldDoc {
	return getFieldDocCombatObjects(p, "target")
}

func getFieldDocTargetObjectsStatuses(p docObjParams) []FieldDoc {
	return getFieldDocCombatObjectsStatuses(p, "target")
}

func getFieldDocCombatObjects(p docObjParams, participantType string) []FieldDoc {
	return []FieldDoc{
		{
			Field:       	ts.PfnLookup,
			Type:        	fmt.Sprintf("obj (%sLookup%s)", participantType, p.endpoint),
			RequiredOr:  	[]ts.FieldName{ts.PfnCustom},
			ConflictsWith: 	[]ts.FieldName{ts.PfnCustom},
			Description: 	fmt.Sprintf("Define the %s via lookup.", participantType),
			ChildProps:  	getFieldDocLookupObjects(p, participantType),
		},
		{
			Field:       	ts.PfnCustom,
			Type:        	fmt.Sprintf("obj (%sCustom%s)", participantType, p.endpoint),
			RequiredOr:  	[]ts.FieldName{ts.PfnLookup},
			ConflictsWith: 	[]ts.FieldName{ts.PfnLookup},
			Description: 	fmt.Sprintf("Define a custom %s.", participantType),
			ChildProps:  	p.custom(),
		},
		{
			Field:       ts.PfnOverrides,
			Type:        fmt.Sprintf("obj (%sOverrides%s)", participantType, p.endpoint),
			RequiresOne: []ts.FieldName{ts.PfnLookup, ts.PfnCustom},
			Description: fmt.Sprintf("Override the %s's calculation-relevant values.", participantType),
			ChildProps:  p.overrides(),
		},
	}
}

func getFieldDocCombatObjectsStatuses(p docObjParams, participantType string) []FieldDoc {
	return slices.Concat(
		getFieldDocCombatObjects(p, participantType),
		[]FieldDoc{
			{
				Field:       ts.PfnStatuses,
				Type:        fmt.Sprintf("obj (%sStatuses%s)", participantType, p.endpoint),
				RequiresOne: []ts.FieldName{ts.PfnLookup, ts.PfnCustom},
				Description: fmt.Sprintf("Specify the calculation-relevant statuses the %s is bearing.", participantType),
				ChildProps:  p.statuses(),
			},
		},
	)
}

func getFieldDocLookupObjects(p docObjParams, participantType string) []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnMonster,
			Type:        fmt.Sprintf("obj (%s)", p.monLookup),
			RequiredOr:  []ts.FieldName{ts.PfnChar, ts.PfnAeon, ts.PfnCustom},
			ConflictsWith: []ts.FieldName{ts.PfnChar, ts.PfnAeon, ts.PfnCustom},
			Description: fmt.Sprintf("Define the ability's %s via monster-lookup.", participantType),
			ChildProps:  p.monster(),
		},
		{
			Field:       ts.PfnChar,
			Type:        fmt.Sprintf("obj (%sChar%s)", participantType, p.endpoint),
			RequiredOr:  []ts.FieldName{ts.PfnMonster, ts.PfnAeon, ts.PfnCustom},
			ConflictsWith: []ts.FieldName{ts.PfnMonster, ts.PfnAeon, ts.PfnCustom},
			Description: fmt.Sprintf("Define the ability's %s via character-lookup.", participantType),
			ChildProps:  p.char(),
		},
		{
			Field:       ts.PfnAeon,
			Type:        fmt.Sprintf("obj (%sAeon%s)", participantType, p.endpoint),
			RequiredOr:  []ts.FieldName{ts.PfnMonster, ts.PfnChar, ts.PfnCustom},
			ConflictsWith: []ts.FieldName{ts.PfnMonster, ts.PfnChar, ts.PfnCustom},
			Description: fmt.Sprintf("Define the ability's %s via aeon-lookup.", participantType),
			ChildProps:  p.aeon(),
		},
	}
}