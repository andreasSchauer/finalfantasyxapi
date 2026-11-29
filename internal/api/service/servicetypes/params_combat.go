package servicetypes

/*

- for dynamic lookups to work, I will need to write new functions that make use of the existing apply logic
- maybe I can write the logic in a way that both the way via query param and the way via json param make use of the same helpers

*/

type AbilityLookup struct {
	AbilityID   	int32  			`json:"ability_id"`
	Interaction 	*int32 			`json:"interaction,omitempty"`
}

type MonsterLookup struct {
	MonsterID 		int32  			`json:"monster_id"`
	AltState  		*int32 			`json:"alt_state,omitempty"`		// required for gels
}

type MonsterLookupDynStats struct {
	MonsterLookup
	KimahriStats	*KimahriStats	`json:"kimahri_stats,omitempty"`	// allowed ids: biran/yenke
	YunaStats		*YunaStats		`json:"yuna_stats,omitempty"`		// allowed ids: possessed aeons
	Battles			*int32			`json:"battles,omitempty"`			// allowed ids: possessed aeons
}

type MonsterLookupDynFull struct {
	MonsterLookupDynStats
	OmnisElements	*string			`json:"omnis_elements,omitempty"`	// allowed ids: seymour omnis (required for him)
}

type KimahriStats struct {
	HP				*int32			`json:"hp,omitempty"`
	Strength		*int32			`json:"strength,omitempty"`
	Magic			*int32			`json:"magic,omitempty"`
	Agility			*int32			`json:"agility,omitempty"`
}

type YunaStats struct {
	HP				*int32			`json:"hp,omitempty"`
	Strength		*int32			`json:"strength,omitempty"`
	Defense			*int32			`json:"defense,omitempty"`
	Magic			*int32			`json:"magic,omitempty"`
	MagicDefense	*int32			`json:"magic_defense,omitempty"`
	Agility			*int32			`json:"agility,omitempty"`
	Evasion			*int32			`json:"evasion,omitempty"`
	Accuracy		*int32			`json:"accuracy,omitempty"`
}