package servicetypes

type CritChanceParams struct {
	Ability 		AbilityCritChance 	`json:"ability"`
	User    		UserCritChance    	`json:"user"`
	Target  		TargetCritChance  	`json:"target"`
	IgnRestrictions bool          		`json:"ign_restrictions"`
}

// ======== ability ========

type AbilityCritChance struct {
	Lookup    *AbilityLookup              `json:"lookup,omitempty"`
	Custom    *AbilityCustomCritChance    `json:"custom,omitempty"`
	Overrides *AbilityOverridesCritChance `json:"overrides,omitempty"`
}

type AbilityCustomCritChance struct {
	Critical        string `json:"critical"`
	CriticalPlusVal int32  `json:"critical_plus_val"`
}

type AbilityOverridesCritChance struct {
	Critical        *string `json:"critical,omitempty"`
	CriticalPlusVal *int32  `json:"critical_plus_val,omitempty"`
}

// ======== user ========

type UserCritChance struct {
	Monster         *MonsterLookup		     `json:"monster,omitempty"`
	Char            *UserCharCritChance      `json:"char,omitempty"`
	Aeon            *UserAeonCritChance      `json:"aeon,omitempty"`
	Custom          *UserCustomCritChance    `json:"custom,omitempty"`
	Overrides       *UserOverridesCritChance `json:"overrides,omitempty"`
	CriticalPlusVal int32                    `json:"critical_plus_val"`
	LuckStacks      int32                    `json:"luck_stacks"`
}

type UserCharCritChance struct {
	CharID int32 `json:"char_id"`
	UserFieldsCritChance
}

type UserAeonCritChance struct {
	AeonID int32 `json:"aeon_id"`
	UserFieldsCritChance
}

type UserCustomCritChance struct {
	UserFieldsCritChance
}

type UserFieldsCritChance struct {
	Luck int32 `json:"luck"`
}

type UserOverridesCritChance struct {
	Luck *int32 `json:"luck,omitempty"`
}

// ======== target ========

type TargetCritChance struct {
	Monster    *MonsterLookup		      `json:"monster,omitempty"`
	Char       *TargetCharCritChance      `json:"char,omitempty"`
	Aeon       *TargetAeonCritChance      `json:"aeon,omitempty"`
	Custom     *TargetCustomCritChance    `json:"custom,omitempty"`
	Overrides  *TargetOverridesCritChance `json:"overrides,omitempty"`
	JinxStacks int32                      `json:"jinx_stacks"`
}

type TargetCharCritChance struct {
	CharID int32 `json:"char_id"`
	TargetFieldsCritChance
}

type TargetAeonCritChance struct {
	AeonID int32 `json:"aeon_id"`
	TargetFieldsCritChance
}

type TargetCustomCritChance struct {
	TargetFieldsCritChance
}

type TargetFieldsCritChance struct {
	Luck int32 `json:"luck"`
}

type TargetOverridesCritChance struct {
	Luck *int32 `json:"luck,omitempty"`
}