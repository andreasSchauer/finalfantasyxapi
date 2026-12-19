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

func (a AbilityCritChance) GetLookup() *AbilityLookup {
	return a.Lookup
}

func (a AbilityCritChance) GetCustom() *AbilityCustomCritChance {
	return a.Custom
}

func (a AbilityCritChance) GetOverrides() *AbilityOverridesCritChance {
	return a.Overrides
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
	Lookup      	*UserLookupCritChance    `json:"lookup,omitempty"`
	Custom          *UserCustomCritChance    `json:"custom,omitempty"`
	Overrides       *UserOverridesCritChance `json:"overrides,omitempty"`
	UserGlobalsCritChance
}

func (u UserCritChance) GetLookup() *UserLookupCritChance {
	return u.Lookup
}

func (u UserCritChance) GetCustom() *UserCustomCritChance {
	return u.Custom
}

func (u UserCritChance) GetOverrides() *UserOverridesCritChance {
	return u.Overrides
}

func (u UserCritChance) GetStatuses() struct{} {
	return struct{}{}
}

func (u UserCritChance) GetGlobalFields() UserGlobalsCritChance {
	return u.UserGlobalsCritChance
}

type UserLookupCritChance struct {
	Monster         *MonsterLookup		     `json:"monster,omitempty"`
	Char            *UserCharCritChance      `json:"char,omitempty"`
	Aeon            *UserAeonCritChance      `json:"aeon,omitempty"`
}

type UserGlobalsCritChance struct {
	CriticalPlusVal int32	`json:"critical_plus_val"`
	LuckStacks      int32	`json:"luck_stacks"`
}

type UserCharCritChance struct {
	CharLookup
	UserFieldsCritChance
}

func (u UserCharCritChance) GetLookup() CharLookup {
	return u.CharLookup
}

func (u UserCharCritChance) GetFields() UserFieldsCritChance {
	return u.UserFieldsCritChance
}

type UserAeonCritChance struct {
	AeonLookup
	UserFieldsCritChance
}

func (u UserAeonCritChance) GetLookup() AeonLookup {
	return u.AeonLookup
}

func (u UserAeonCritChance) GetFields() UserFieldsCritChance {
	return u.UserFieldsCritChance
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
	Lookup     *TargetLookupCritChance    `json:"lookup,omitempty"`
	Custom     *TargetCustomCritChance    `json:"custom,omitempty"`
	Overrides  *TargetOverridesCritChance `json:"overrides,omitempty"`
	TargetGlobalsCritChance
}

func (t TargetCritChance) GetLookup() *TargetLookupCritChance {
	return t.Lookup
}

func (t TargetCritChance) GetCustom() *TargetCustomCritChance {
	return t.Custom
}

func (t TargetCritChance) GetOverrides() *TargetOverridesCritChance {
	return t.Overrides
}

func (t TargetCritChance) GetStatuses() struct{} {
	return struct{}{}
}

func (t TargetCritChance) GetGlobalFields() TargetGlobalsCritChance {
	return t.TargetGlobalsCritChance
}

type TargetLookupCritChance struct {
	Monster    *MonsterLookup		      `json:"monster,omitempty"`
	Char       *TargetCharCritChance      `json:"char,omitempty"`
	Aeon       *TargetAeonCritChance      `json:"aeon,omitempty"`
}

type TargetGlobalsCritChance struct {
	JinxStacks int32                      `json:"jinx_stacks"`
}

type TargetCharCritChance struct {
	CharLookup
	TargetFieldsCritChance
}

func (t TargetCharCritChance) GetLookup() CharLookup {
	return t.CharLookup
}

func (t TargetCharCritChance) GetFields() TargetFieldsCritChance {
	return t.TargetFieldsCritChance
}

type TargetAeonCritChance struct {
	AeonLookup
	TargetFieldsCritChance
}

func (t TargetAeonCritChance) GetLookup() AeonLookup {
	return t.AeonLookup
}

func (t TargetAeonCritChance) GetFields() TargetFieldsCritChance {
	return t.TargetFieldsCritChance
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