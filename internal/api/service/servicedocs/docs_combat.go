package servicedocs

import (
	"slices"

	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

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
			Field:       ts.PfnInteraction,
			Type:        "int (idx +1: ability battle interactions)",
			RequiresAll: []ts.FieldName{ts.PfnAbilityID},
			Description: "The calculator can only take one battle interaction into account. If an ability has more than one battle interaction, this field lets you specify the battle interaction to perform the calculation on.",
		},
	}
}


func getFieldDocMonsterLookup() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnMonsterID,
			Type:        "int (id: monster)",
			Required:    true,
			MinVal:      h.GetInt32Ptr(1),
			MaxVal:      h.GetInt32Ptr(int32(len(lookup.L.Monsters))),
			Description: "To define a user, you can specify a monster ID and look up the corresponding monster. Its calculation-relevant values will be applied automatically. These values can be overridden however, through the use of the 'overrides' field.",
		},
		{
			Field:         ts.PfnAltState,
			Type:          "int (idx +1: monster altered states)",
			RequiresAll:   []ts.FieldName{ts.PfnMonsterID},
			ParentIDField: ts.PfnPtr(ts.PfnMonsterID),
			Description: "If the looked up monster has altered states, an alt state can be applied. Returns an error, if the monster doesn't have as many altered states as given. The minVal of this field is 1, the maxVal of this field is always the total amount of the monster's altered states.",
		},
	}
}

func getFieldDocMonsterLookupDynStats() []FieldDoc {
	return slices.Concat(getFieldDocMonsterLookup(), []FieldDoc{
		{
			Field:       	ts.PfnKimahriStats,
			Type:        	"obj (kimahriStats)",
			ParentIDField:  ts.PfnPtr(ts.PfnMonsterID),
			AllowedIDs: 	[]int32{167, 168},
			RequiredForIDs: []int32{167, 168},
			Description: 	"",
			ChildProps: 	getFieldDocKimahriStats(),
		},
		{
			Field:       	ts.PfnYunaStats,
			Type:        	"obj (yunaStats)",
			ParentIDField:  ts.PfnPtr(ts.PfnMonsterID),
			AllowedIDs: 	[]int32{216, 217, 218, 219, 220, 221, 222, 223, 224, 225},
			RequiredForIDs: []int32{216, 217, 218, 219, 220, 221, 222, 223, 224, 225},
			Description: 	"",
			ChildProps: 	getFieldDocYunaStats(),
		},
		{
			Field:       	ts.PfnBattles,
			Type:        	"int",
			ParentIDField:  ts.PfnPtr(ts.PfnMonsterID),
			AllowedIDs: 	[]int32{216, 217, 218, 219, 220, 221, 222, 223, 224, 225},
			RequiredForIDs: []int32{216, 217, 218, 219, 220, 221, 222, 223, 224, 225},
			Description: 	"",
		},
	})
}

func getFieldDocMonsterLookupDynFull() []FieldDoc {
	doc := slices.Concat(getFieldDocMonsterLookupDynStats(), []FieldDoc{
		{
			Field:       	ts.PfnOmnisElements,
			Type:        	"string",
			ParentIDField:  ts.PfnPtr(ts.PfnMonsterID),
			RequiredForIDs: []int32{211},
			Description: 	"",
		},
	})

	var i int

	for i = range len(doc) {
		if doc[i].Field == ts.PfnAltState {
			doc[i].RequiredForIDs = []int32{86, 284}
			break
		}
	}

	return doc
}

func getFieldDocKimahriStats() []FieldDoc {
	return []FieldDoc{
		{
			Field:       	ts.PfnHP,
			Type:        	"int",
			MinVal:      	h.GetInt32Ptr(0),
			MaxVal:      	h.GetInt32Ptr(99999),
			Description: 	"",
		},
		{
			Field:       	ts.PfnStrength,
			Type:        	"int",
			MinVal:      	h.GetInt32Ptr(0),
			MaxVal:      	h.GetInt32Ptr(255),
			Description: 	"",
		},
		{
			Field:       	ts.PfnMagic,
			Type:        	"int",
			MinVal:      	h.GetInt32Ptr(0),
			MaxVal:      	h.GetInt32Ptr(255),
			Description: 	"",
		},
		{
			Field:       	ts.PfnAgility,
			Type:        	"int",
			MinVal:      	h.GetInt32Ptr(0),
			MaxVal:      	h.GetInt32Ptr(255),
			Description: 	"",
		},
	}
}

func getFieldDocYunaStats() []FieldDoc {
	return []FieldDoc{
		{
			Field:       	ts.PfnHP,
			Type:        	"int",
			MinVal:      	h.GetInt32Ptr(0),
			MaxVal:      	h.GetInt32Ptr(99999),
			Description: 	"",
		},
		{
			Field:       	ts.PfnStrength,
			Type:        	"int",
			MinVal:      	h.GetInt32Ptr(0),
			MaxVal:      	h.GetInt32Ptr(255),
			Description: 	"",
		},
		{
			Field:       	ts.PfnDefense,
			Type:        	"int",
			MinVal:      	h.GetInt32Ptr(0),
			MaxVal:      	h.GetInt32Ptr(255),
			Description: 	"",
		},
		{
			Field:       	ts.PfnMagic,
			Type:        	"int",
			MinVal:      	h.GetInt32Ptr(0),
			MaxVal:      	h.GetInt32Ptr(255),
			Description: 	"",
		},
		{
			Field:       	ts.PfnMagicDefense,
			Type:        	"int",
			MinVal:      	h.GetInt32Ptr(0),
			MaxVal:      	h.GetInt32Ptr(255),
			Description: 	"",
		},
		{
			Field:       	ts.PfnAgility,
			Type:        	"int",
			MinVal:      	h.GetInt32Ptr(0),
			MaxVal:      	h.GetInt32Ptr(255),
			Description: 	"",
		},
		{
			Field:       	ts.PfnEvasion,
			Type:        	"int",
			MinVal:      	h.GetInt32Ptr(0),
			MaxVal:      	h.GetInt32Ptr(255),
			Description: 	"",
		},
		{
			Field:       	ts.PfnAccuracy,
			Type:        	"int",
			MinVal:      	h.GetInt32Ptr(0),
			MaxVal:      	h.GetInt32Ptr(255),
			Description: 	"",
		},
	}
}