package servicetypes


type HitChanceParams struct {
	Ability AbilityHitChance `json:"ability"`
	User    UserHitChance    `json:"user"`
	Target  TargetHitChance  `json:"target"`
}


// ======== ability ========

type AbilityHitChance struct {
	Lookup    *AbilityLookupHitChance    `json:"lookup,omitempty"`
	Custom    *AbilityCustomHitChance    `json:"custom,omitempty"`
	Overrides *AbilityOverridesHitChance `json:"overrides,omitempty"`
}

type AbilityLookupHitChance struct {
	AbilityID   	int32  		`json:"ability_id"`
	Interaction 	*int32 		`json:"interaction,omitempty"`
}

type AbilityCustomHitChance struct {
	BasedOnUserAtk  bool        `json:"based_on_user_atk"`
	UserAtkHC
	Darkable		bool		`json:"darkable"`
	Reflectable		bool		`json:"reflectable"`
}

type AbilityOverridesHitChance struct {
	BasedOnUserAtk  *bool       `json:"based_on_user_atk,omitempty"`
	Range			*int32		`json:"range,omitempty"`
	AccSource		*string		`json:"acc_source,omitempty"`
	HitChance		*int32		`json:"hit_chance,omitempty"`
	AccModifier		*float64	`json:"acc_modifier,omitempty"`
	Darkable		*bool		`json:"darkable,omitempty"`
	Reflectable		*bool		`json:"reflectable,omitempty"`
}

// ======== user ========

type UserHitChance struct {
	Monster         *UserMonsterHitChance   `json:"monster,omitempty"`
	Char            *UserCharHitChance      `json:"char,omitempty"`
	Aeon            *UserAeonHitChance      `json:"aeon,omitempty"`
	Custom          *UserCustomHitChance    `json:"custom,omitempty"`
	Overrides       *UserOverridesHitChance `json:"overrides,omitempty"`
	AimStacks		int32					`json:"aim_stacks"`
	LuckStacks      int32                   `json:"luck_stacks"`
	Darkness		bool					`json:"darkness"`
}

type UserMonsterHitChance struct {
	MonsterID 	int32 	`json:"monster_id"`
	AltState  	*int32	`json:"alt_state,omitempty"`
}

type UserCharHitChance struct {
	CharID 		int32 	`json:"char_id"`
	Luck  		int32 	`json:"luck"`
	Accuracy	int32	`json:"accuracy"`
}

type UserAeonHitChance struct {
	AeonID 		int32 	`json:"aeon_id"`
	Luck   		int32 	`json:"luck"`
	Accuracy	int32	`json:"accuracy"`
}

type UserCustomHitChance struct {
	UserAttack	*UserAtkHC		`json:"user_attack,omitempty"`
	Luck 		int32 			`json:"luck"`
	Accuracy	int32			`json:"accuracy"`
}

type UserOverridesHitChance struct {
	UserAttack	*UserAtkHC		`json:"user_attack,omitempty"`
	Luck 		*int32 			`json:"luck,omitempty"`
	Accuracy	*int32			`json:"accuracy,omitempty"`
}

// give default to hitchance and accmodifier and make accsource required

type UserAtkHC struct {
	Range			int32		`json:"range"`
	AccSource		string		`json:"acc_source"`
	HitChance		int32		`json:"hit_chance"`
	AccModifier		float64		`json:"acc_modifier"`
}

// ======== target ========

type TargetHitChance struct {
	Monster    		*TargetMonsterHitChance   	`json:"monster,omitempty"`
	Char       		*TargetCharHitChance      	`json:"char,omitempty"`
	Aeon       		*TargetAeonHitChance      	`json:"aeon,omitempty"`
	Custom     		*TargetCustomHitChance    	`json:"custom,omitempty"`
	Overrides  		*TargetOverridesHitChance 	`json:"overrides,omitempty"`
	ReflexStacks	int32						`json:"reflex_stacks"`
	JinxStacks 		int32                     	`json:"jinx_stacks"`
	Reflect			bool						`json:"reflect"`
	Sleep			bool						`json:"sleep"`
	EvadeAndCounter	bool						`json:"evade_and_counter"`
}

type TargetMonsterHitChance struct {
	MonsterID 	int32 	`json:"monster_id"`
	AltState	*int32	`json:"alt_state,omitempty"`
}

type TargetCharHitChance struct {
	CharID 		int32 	`json:"char_id"`
	Luck   		int32 	`json:"luck"`
	Evasion		int32	`json:"evasion"`
}

type TargetAeonHitChance struct {
	AeonID 		int32 	`json:"aeon_id"`
	Luck   		int32 	`json:"luck"`
	Evasion		int32	`json:"evasion"`
}

type TargetCustomHitChance struct {
	Distance	int32	`json:"distance"`
	Luck 		int32 	`json:"luck"`
	Evasion		int32	`json:"evasion"`
}

type TargetOverridesHitChance struct {
	Distance	*int32	`json:"distance,omitempty"`
	Luck 		*int32 	`json:"luck,omitempty"`
	Evasion		*int32	`json:"evasion,omitempty"`
}
