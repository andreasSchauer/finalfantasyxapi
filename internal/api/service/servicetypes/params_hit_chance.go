package servicetypes

type HitChanceParams struct {
	Ability 		AbilityHitChance 	`json:"ability"`
	User    		UserHitChance    	`json:"user"`
	Target  		TargetHitChance  	`json:"target"`
	IgnRestrictions bool          		`json:"ign_restrictions"`
	IgnImmunities   bool          		`json:"ign_immunities"`
}

// ======== ability ========

type AbilityHitChance struct {
	Lookup    *AbilityLookup             `json:"lookup,omitempty"`
	Custom    *AbilityCustomHitChance    `json:"custom,omitempty"`
	Overrides *AbilityOverridesHitChance `json:"overrides,omitempty"`
}

func (a AbilityHitChance) GetLookup() *AbilityLookup {
	return a.Lookup
}

func (a AbilityHitChance) GetCustom() *AbilityCustomHitChance {
	return a.Custom
}

func (a AbilityHitChance) GetOverrides() *AbilityOverridesHitChance {
	return a.Overrides
}

type AbilityCustomHitChance struct {
	UseWpnProps bool    `json:"use_wpn_props"`
	Range       int32   `json:"range"`
	AccSource   string  `json:"acc_source"`
	HitRate     int32   `json:"hit_rate"`
	AccModifier float64 `json:"acc_modifier"`
	Darkable    bool    `json:"darkable"`
	Reflectable bool    `json:"reflectable"`
}

type AbilityOverridesHitChance struct {
	UseWpnProps *bool    `json:"use_wpn_props,omitempty"`
	Range       *int32   `json:"range,omitempty"`
	AccSource   *string  `json:"acc_source,omitempty"`
	HitRate     *int32   `json:"hit_rate,omitempty"`
	AccModifier *float64 `json:"acc_modifier,omitempty"`
	Darkable    *bool    `json:"darkable,omitempty"`
	Reflectable *bool    `json:"reflectable,omitempty"`
}

// ======== user ========

type UserHitChance struct {
	Lookup     *UserLookupHitChance    `json:"lookup,omitempty"`
	Custom     *UserCustomHitChance    `json:"custom,omitempty"`
	Overrides  *UserOverridesHitChance `json:"overrides,omitempty"`
	Statuses   *UserStatusesHitChance  `json:"statuses"`
	UserGlobalsHitChance
}

func (u UserHitChance) GetLookup() *UserLookupHitChance {
	return u.Lookup
}

func (u UserHitChance) GetCustom() *UserCustomHitChance {
	return u.Custom
}

func (u UserHitChance) GetOverrides() *UserOverridesHitChance {
	return u.Overrides
}

func (u UserHitChance) GetStatuses() *UserStatusesHitChance {
	return u.Statuses
}

func (u UserHitChance) GetGlobalFields() UserGlobalsHitChance {
	return u.UserGlobalsHitChance
}

type UserLookupHitChance struct {
	Monster    *MonsterLookupDynStats  `json:"monster,omitempty"`
	Char       *UserCharHitChance      `json:"char,omitempty"`
	Aeon       *UserAeonHitChance      `json:"aeon,omitempty"`
}

type UserGlobalsHitChance struct {
	AimStacks  int32                   `json:"aim_stacks"`
	LuckStacks int32                   `json:"luck_stacks"`
}

type UserStatusesHitChance struct {
	Darkness   bool                    `json:"darkness"`
}

type UserCharHitChance struct {
	CharLookup
	UserFieldsHitChance
}

func (u UserCharHitChance) GetLookup() CharLookup {
	return u.CharLookup
}

func (u UserCharHitChance) GetFields() UserFieldsHitChance {
	return u.UserFieldsHitChance
}

type UserAeonHitChance struct {
	AeonLookup
	UserFieldsHitChance
}

func (u UserAeonHitChance) GetLookup() AeonLookup {
	return u.AeonLookup
}

func (u UserAeonHitChance) GetFields() UserFieldsHitChance {
	return u.UserFieldsHitChance
}

type UserCustomHitChance struct {
	WpnRange int32 `json:"wpn_range"`
	Distance int32 `json:"distance"`
	UserFieldsHitChance
}

type UserFieldsHitChance struct {
	Luck     int32 `json:"luck"`
	Accuracy int32 `json:"accuracy"`
}

type UserOverridesHitChance struct {
	WpnRange *int32 `json:"wpn_range,omitempty"`
	Distance *int32 `json:"distance,omitempty"`
	Luck     *int32 `json:"luck,omitempty"`
	Accuracy *int32 `json:"accuracy,omitempty"`
}

// ======== target ========

type TargetHitChance struct {
	Lookup     		*TargetLookupHitChance    `json:"lookup,omitempty"`
	Custom          *TargetCustomHitChance    `json:"custom,omitempty"`
	Overrides       *TargetOverridesHitChance `json:"overrides,omitempty"`
	Statuses		*TargetStatusesHitChance  `json:"statuses"`
	TargetGlobalsHitChance
}

func (t TargetHitChance) GetLookup() *TargetLookupHitChance {
	return t.Lookup
}

func (t TargetHitChance) GetCustom() *TargetCustomHitChance {
	return t.Custom
}

func (t TargetHitChance) GetOverrides() *TargetOverridesHitChance {
	return t.Overrides
}

func (t TargetHitChance) GetStatuses() *TargetStatusesHitChance {
	return t.Statuses
}

func (t TargetHitChance) GetGlobalFields() TargetGlobalsHitChance {
	return t.TargetGlobalsHitChance
}

type TargetLookupHitChance struct {
	Monster         *MonsterLookupDynStats    `json:"monster,omitempty"`
	Char            *TargetCharHitChance      `json:"char,omitempty"`
	Aeon            *TargetAeonHitChance      `json:"aeon,omitempty"`
}

type TargetGlobalsHitChance struct {
	ReflexStacks    int32                     `json:"reflex_stacks"`
	JinxStacks      int32                     `json:"jinx_stacks"`
}

type TargetStatusesHitChance struct {
	Reflect         bool                      `json:"reflect"`
	Sleep           bool                      `json:"sleep"`
}

type TargetCharHitChance struct {
	CharLookup
	TargetFieldsHitChance
}

func (t TargetCharHitChance) GetLookup() CharLookup {
	return t.CharLookup
}

func (t TargetCharHitChance) GetFields() TargetFieldsHitChance {
	return t.TargetFieldsHitChance
}

type TargetAeonHitChance struct {
	AeonLookup
	TargetFieldsHitChance
}

func (t TargetAeonHitChance) GetLookup() AeonLookup {
	return t.AeonLookup
}

func (t TargetAeonHitChance) GetFields() TargetFieldsHitChance {
	return t.TargetFieldsHitChance
}

type TargetCustomHitChance struct {
	Distance 		int32 	`json:"distance"`
	EvadeAndCounter bool	`json:"evade_and_counter"`
	TargetFieldsHitChance
}

type TargetFieldsHitChance struct {
	Luck    int32 `json:"luck"`
	Evasion int32 `json:"evasion"`
}

type TargetOverridesHitChance struct {
	Distance 		*int32 	`json:"distance,omitempty"`
	EvadeAndCounter *bool	`json:"evade_and_counter"`
	Luck     		*int32 	`json:"luck,omitempty"`
	Evasion  		*int32 	`json:"evasion,omitempty"`
}
