package servicetypes

type CritChanceParams struct {
	Ability AbilityCritChance `json:"ability"`
	User    UserCritChance    `json:"user"`
	Target  TargetCritChance  `json:"target"`
}

// ======== ability ========

type AbilityCritChance struct {
	Lookup    *AbilityLookupCritChance    `json:"lookup,omitempty"`
	Custom    *AbilityCustomCritChance    `json:"custom,omitempty"`
	Overrides *AbilityOverridesCritChance `json:"overrides,omitempty"`
}

type AbilityLookupCritChance struct {
	AbilityID   int32  `json:"ability_id"`
	Interaction *int32 `json:"interaction,omitempty"`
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
	Monster         *UserMonsterCritChance   `json:"monster,omitempty"`
	Char            *UserCharCritChance      `json:"char,omitempty"`
	Aeon            *UserAeonCritChance      `json:"aeon,omitempty"`
	Custom          *UserCustomCritChance    `json:"custom,omitempty"`
	Overrides       *UserOverridesCritChance `json:"overrides,omitempty"`
	CriticalPlusVal int32                    `json:"critical_plus_val"`
	LuckStacks      int32                    `json:"luck_stacks"`
}

type UserMonsterCritChance struct {
	MonsterID int32 	`json:"monster_id"`
	AltState  *int32	`json:"alt_state,omitempty"`
}

type UserCharCritChance struct {
	CharID int32 `json:"char_id"`
	Luck   int32 `json:"luck"`
}

type UserAeonCritChance struct {
	AeonID int32 `json:"aeon_id"`
	Luck   int32 `json:"luck"`
}

type UserCustomCritChance struct {
	Luck int32 `json:"luck"`
}

type UserOverridesCritChance struct {
	Luck *int32 `json:"luck,omitempty"`
}

// ======== target ========

type TargetCritChance struct {
	Monster    *TargetMonsterCritChance   `json:"monster,omitempty"`
	Char       *TargetCharCritChance      `json:"char,omitempty"`
	Aeon       *TargetAeonCritChance      `json:"aeon,omitempty"`
	Custom     *TargetCustomCritChance    `json:"custom,omitempty"`
	Overrides  *TargetOverridesCritChance `json:"overrides,omitempty"`
	JinxStacks int32                      `json:"jinx_stacks"`
}

type TargetMonsterCritChance struct {
	MonsterID 	int32 	`json:"monster_id"`
	AltState	*int32	`json:"alt_state,omitempty"`
}

type TargetCharCritChance struct {
	CharID int32 `json:"char_id"`
	Luck   int32 `json:"luck"`
}

type TargetAeonCritChance struct {
	AeonID int32 `json:"aeon_id"`
	Luck   int32 `json:"luck"`
}

type TargetCustomCritChance struct {
	Luck int32 `json:"luck"`
}

type TargetOverridesCritChance struct {
	Luck *int32 `json:"luck,omitempty"`
}
