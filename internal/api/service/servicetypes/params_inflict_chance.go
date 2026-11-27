package servicetypes


type InflictChanceParams struct {
	Ability AbilityInflictChance `json:"ability"`
	User    UserInflictChance    `json:"user"`
	Target  TargetInflictChance  `json:"target"`
}


// ======== ability ========

type AbilityInflictChance struct {
	Lookup    *AbilityLookupInflictChance    `json:"lookup,omitempty"`
	Custom    *AbilityCustomInflictChance    `json:"custom,omitempty"`
	Overrides *AbilityOverridesInflictChance `json:"overrides,omitempty"`
}

type AbilityLookupInflictChance struct {
	AbilityID   int32  `json:"ability_id"`
	Interaction *int32 `json:"interaction,omitempty"`
}

type AbilityCustomInflictChance struct {
	InflictedStatuses	[]InflictedStatus	`json:"inflicted_statuses"`
}

type AbilityOverridesInflictChance struct {
	InflictedStatuses	[]InflictedStatus	`json:"inflicted_statuses,omitempty"`
}

// ======== user ========

type UserInflictChance struct {
	Monster         *UserMonsterInflictChance   `json:"monster,omitempty"`
	Char            *UserCharInflictChance      `json:"char,omitempty"`
	Aeon            *UserAeonInflictChance      `json:"aeon,omitempty"`
	Custom          *UserCustomInflictChance    `json:"custom,omitempty"`
	Overrides       *UserOverridesInflictChance `json:"overrides,omitempty"`
}

type UserMonsterInflictChance struct {
	MonsterID 		int32 				`json:"monster_id"`
	AltState  		*int32              `json:"alt_state,omitempty"`
}

type UserCharInflictChance struct {
	CharID 			int32 				`json:"char_id"`
	AutoAbilities 	[]int32				`json:"auto_abilities"`
}

type UserAeonInflictChance struct {
	AeonID 			int32 				`json:"aeon_id"`
}

type UserCustomInflictChance struct {
	OnHitStatuses	[]InflictedStatus	`json:"on_hit_statuses"`
}

type UserOverridesInflictChance struct {
	OnHitStatuses	[]InflictedStatus	`json:"on_hit_statuses,omitempty"`
}

// ======== target ========

type TargetInflictChance struct {
	Monster    		*TargetMonsterInflictChance   	`json:"monster,omitempty"`
	Char       		*TargetCharInflictChance      	`json:"char,omitempty"`
	Aeon       		*TargetAeonInflictChance      	`json:"aeon,omitempty"`
	Custom     		*TargetCustomInflictChance    	`json:"custom,omitempty"`
	Overrides  		*TargetOverridesInflictChance 	`json:"overrides,omitempty"`
}

type TargetMonsterInflictChance struct {
	MonsterID 		int32 				`json:"monster_id"`
	AltState  		*int32              `json:"alt_state,omitempty"`
}

type TargetCharInflictChance struct {
	CharID 			int32 				`json:"char_id"`
	AutoAbilities 	[]int32				`json:"auto_abilities"`
}

type TargetAeonInflictChance struct {
	AeonID 			int32 				`json:"aeon_id"`
}

type TargetCustomInflictChance struct {
	StatusResists	[]StatusResist		`json:"status_resists"`
}

type TargetOverridesInflictChance struct {
	StatusResists	[]StatusResist		`json:"status_resists,omitempty"`
}
