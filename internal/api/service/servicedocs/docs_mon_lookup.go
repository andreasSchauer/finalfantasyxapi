package servicedocs

import (
	"slices"

	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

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
			MinVal: 	   h.GetInt32Ptr(1),
			ParentIDField: ts.PfnPtr(ts.PfnMonsterID),
			Description:   "If the looked up monster has altered states, an alt state can be applied. Returns an error, if the monster doesn't have as many altered states as given. The maxVal of this field is always the total amount of the monster's altered states.",
		},
	}
}

func getFieldDocMonsterLookupDynStats() []FieldDoc {
	return slices.Concat(getFieldDocMonsterLookup(), []FieldDoc{
		{
			Field:          ts.PfnKimahriStats,
			Type:           "obj (kimahriStats)",
			ParentIDField:  ts.PfnPtr(ts.PfnMonsterID),
			AllowedIDs:     []int32{167, 168},
			RequiredForIDs: []int32{167, 168},
			Description:    "To accurately depict the stats of Biran and Yenke Ronso, you need to state Kimahri's calculation relevant stats.",
			ChildProps:     getFieldDocKimahriStats(),
		},
		{
			Field:          ts.PfnYunaStats,
			Type:           "obj (yunaStats)",
			ParentIDField:  ts.PfnPtr(ts.PfnMonsterID),
			AllowedIDs:     []int32{216, 217, 218, 219, 220, 221, 222, 223, 224, 225},
			RequiredForIDs: []int32{216, 217, 218, 219, 220, 221, 222, 223, 224, 225},
			Description:    "To accurately depict the stats of the possessed aeons, you need to state Yuna's calculation relevant stats.",
			ChildProps:     getFieldDocYunaStats(),
		},
		{
			Field:          ts.PfnBattles,
			Type:           "int",
			DefaultVal: 	int32(0),
			MinVal: 		h.GetInt32Ptr(0),
			MaxVal: 		h.GetInt32Ptr(600),
			ParentIDField:  ts.PfnPtr(ts.PfnMonsterID),
			AllowedIDs:     []int32{216, 217, 218, 219, 220, 221, 222, 223, 224, 225},
			RequiredForIDs: []int32{216, 217, 218, 219, 220, 221, 222, 223, 224, 225},
			Description:    "To accurately depict the stats of the possessed aeons, you need to state the amount of battles you took part in.",
		},
	})
}

func getFieldDocMonsterLookupDynFull() []FieldDoc {
	doc := slices.Concat(getFieldDocMonsterLookupDynStats(), []FieldDoc{
		{
			Field:          ts.PfnOmnisElements,
			Type:           "string",
			ParentIDField:  ts.PfnPtr(ts.PfnMonsterID),
			RequiredForIDs: []int32{211},
			Description:    "To accurately depict Seymour Omnis' elemental resistances, you need to state the positions of his mortiphasms. This works the same as the 'omnis_elements' query parameter from the /monsters endpoint. Use a four-letter code with the letters 'f' (fire), 'l' (lightning), 'w' (water), or 'i' (ice), like 'ffff', or 'flif'." ,
		},
	})

	i := findFieldIdx(doc, ts.PfnAltState)
	doc[i].RequiredForIDs = []int32{86, 284}

	return doc
}

func getFieldDocKimahriStats() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnHP,
			Type:        "int",
			DefaultVal:  int32(644),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(99999),
			Description: "Kimahri's HP stat.",
		},
		{
			Field:       ts.PfnStrength,
			Type:        "int",
			DefaultVal:  int32(16),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Kimahri's strength stat.",
		},
		{
			Field:       ts.PfnMagic,
			Type:        "int",
			DefaultVal:  int32(17),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Kimahri's magic stat.",
		},
		{
			Field:       ts.PfnAgility,
			Type:        "int",
			DefaultVal:  int32(6),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Kimahri's agility stat.",
		},
	}
}

func getFieldDocYunaStats() []FieldDoc {
	return []FieldDoc{
		{
			Field:       ts.PfnHP,
			Type:        "int",
			DefaultVal:  int32(475),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(99999),
			Description: "Yuna's HP stat.",
		},
		{
			Field:       ts.PfnMP,
			Type:        "int",
			DefaultVal:  int32(84),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(9999),
			Description: "Yuna's MP stat.",
		},
		{
			Field:       ts.PfnStrength,
			Type:        "int",
			DefaultVal:  int32(5),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Yuna's strength stat.",
		},
		{
			Field:       ts.PfnDefense,
			Type:        "int",
			DefaultVal:  int32(5),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Yuna's defense stat.",
		},
		{
			Field:       ts.PfnMagic,
			Type:        "int",
			DefaultVal:  int32(20),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Yuna's magic stat.",
		},
		{
			Field:       ts.PfnMagicDefense,
			Type:        "int",
			DefaultVal:  int32(20),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Yuna's magic defense stat.",
		},
		{
			Field:       ts.PfnAgility,
			Type:        "int",
			DefaultVal:  int32(10),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Yuna's agility stat.",
		},
		{
			Field:       ts.PfnLuck,
			Type:        "int",
			DefaultVal:  int32(17),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Yuna's luck stat.",
		},
		{
			Field:       ts.PfnEvasion,
			Type:        "int",
			DefaultVal:  int32(30),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Yuna's evasion stat.",
		},
		{
			Field:       ts.PfnAccuracy,
			Type:        "int",
			DefaultVal:  int32(3),
			MinVal:      h.GetInt32Ptr(0),
			MaxVal:      h.GetInt32Ptr(255),
			Description: "Yuna's accuracy stat.",
		},
	}
}