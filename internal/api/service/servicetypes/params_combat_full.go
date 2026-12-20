package servicetypes

type CombatFullParams struct {
	Ability AbilityCombatFull 	`json:"ability"`
	User	UserCombatFull		`json:"user"`
	Target	TargetCombatFull	`json:"target"`
	RmvDmgCap       bool        `json:"rmv_dmg_cap"`
	IgnRestrictions bool        `json:"ign_restrictions"`
	IgnImmunities   bool        `json:"ign_immunities"`
}

// ======== ability ========

type AbilityCombatFull struct {
	Lookup     *AbilityLookup              `json:"lookup,omitempty"`
	Custom     *AbilityCustomCombatFull    `json:"custom,omitempty"`
	Overrides  *AbilityOverridesCombatFull `json:"overrides,omitempty"`
	ODTimeLeft float64                     `json:"od_time_left"`
}

func (a AbilityCombatFull) GetLookup() *AbilityLookup {
	return a.Lookup
}

func (a AbilityCombatFull) GetCustom() *AbilityCustomCombatFull {
	return a.Custom
}

func (a AbilityCombatFull) GetOverrides() *AbilityOverridesCombatFull {
	return a.Overrides
}

type AbilityCustomCombatFull struct {
	UseWpnProps       bool              `json:"use_wpn_props"`
	Range             int32             `json:"range"`
	AccSource         string            `json:"acc_source"`
	HitRate           int32             `json:"hit_rate"`
	AccModifier       float64           `json:"acc_modifier"`
	AttackType        string            `json:"attack_type"`
	DamageType        string            `json:"damage_type"`
	HPDamage          *ClassDamage      `json:"hp_damage,omitempty"`
	MPDamage          *ClassDamage      `json:"mp_damage,omitempty"`
	CTBDamage         *ClassDamage      `json:"ctb_damage,omitempty"`
	Critical          string            `json:"critical"`
	CriticalPlusVal   int32             `json:"critical_plus_val"`
	IsPiercing        bool              `json:"is_piercing"`
	BreakDmgLimit     *string           `json:"break_dmg_limit"`
	ElementID         *int32            `json:"element_id"`
	Darkable          bool              `json:"darkable"`
	Reflectable       bool              `json:"reflectable"`
	HitAmount         int32             `json:"hit_amount"`
	ODTimeMax         *float64          `json:"od_time_max,omitempty"`
	InflictedStatuses []InflictedStatus `json:"inflicted_statuses"`
}

type AbilityOverridesCombatFull struct {
	UseWpnProps       *bool             `json:"use_wpn_props,omitempty"`
	Range             *int32            `json:"range,omitempty"`
	AccSource         *string           `json:"acc_source,omitempty"`
	HitRate           *int32            `json:"hit_rate,omitempty"`
	AccModifier       *float64          `json:"acc_modifier,omitempty"`
	AttackType        *string           `json:"attack_type,omitempty"`
	DamageType        *string           `json:"damage_type,omitempty"`
	HPDamage          *ClassDamage      `json:"hp_damage,omitempty"`
	MPDamage          *ClassDamage      `json:"mp_damage,omitempty"`
	CTBDamage         *ClassDamage      `json:"ctb_damage,omitempty"`
	Critical          *string           `json:"critical,omitempty"`
	CriticalPlusVal   *int32            `json:"critical_plus_val,omitempty"`
	IsPiercing        *bool             `json:"is_piercing,omitempty"`
	BreakDmgLimit     *string           `json:"break_dmg_limit,omitempty"`
	ElementID         *int32            `json:"element_id"`
	Darkable          *bool             `json:"darkable,omitempty"`
	Reflectable       *bool             `json:"reflectable,omitempty"`
	HitAmount         *int32            `json:"hit_amount,omitempty"`
	ODTimeMax         *float64          `json:"od_time_max,omitempty"`
	InflictedStatuses []InflictedStatus `json:"inflicted_statuses,omitempty"`
}

// ======== user ========

type UserCombatFull struct {
	Lookup    *UserLookupCombatFull    `json:"lookup,omitempty"`
	Custom    *UserCustomCombatFull    `json:"custom,omitempty"`
	Overrides *UserOverridesCombatFull `json:"overrides,omitempty"`
	Statuses  *UserStatusesCombatFull  `json:"statuses,omitempty"`
	UserGlobalsCombatFull
}

func (u UserCombatFull) GetLookup() *UserLookupCombatFull {
	return u.Lookup
}

func (u UserCombatFull) GetCustom() *UserCustomCombatFull {
	return u.Custom
}

func (u UserCombatFull) GetOverrides() *UserOverridesCombatFull {
	return u.Overrides
}

func (u UserCombatFull) GetStatuses() *UserStatusesCombatFull {
	return u.Statuses
}

func (u UserCombatFull) GetGlobalFields() UserGlobalsCombatFull {
	return u.UserGlobalsCombatFull
}

type UserGlobalsCombatFull struct {
	CurrentHP       int32 `json:"current_hp"`
	CurrentMP       int32 `json:"current_mp"`
	CheerStacks     int32 `json:"cheer_stacks"`
	FocusStacks     int32 `json:"focus_stacks"`
	AimStacks       int32 `json:"aim_stacks"`
	LuckStacks      int32 `json:"luck_stacks"`
	CriticalPlusVal int32 `json:"critical_plus_val"`
}

type UserStatusesCombatFull struct {
	Berserk    bool `json:"berserk"`
	PowerBreak bool `json:"power_break"`
	MagicBreak bool `json:"magic_break"`
	Darkness   bool `json:"darkness"`
}

type UserLookupCombatFull struct {
	Monster *MonsterLookupDynFull `json:"monster,omitempty"`
	Char    *UserCharCombatFull   `json:"char,omitempty"`
	Aeon    *UserAeonCombatFull   `json:"aeon,omitempty"`
}

type UserCharCombatFull struct {
	CharLookupAA
	CharUserFieldsCombatFull
}

type CharUserFieldsCombatFull struct {
	UserFieldsCombatFull
	UserFieldsDamageChar
}

func (u UserCharCombatFull) GetLookup() CharLookupAA {
	return u.CharLookupAA
}

func (u UserCharCombatFull) GetFields() CharUserFieldsCombatFull {
	return u.CharUserFieldsCombatFull
}

type UserAeonCombatFull struct {
	AeonLookup
	UserFieldsCombatFull
}

func (u UserAeonCombatFull) GetLookup() AeonLookup {
	return u.AeonLookup
}

func (u UserAeonCombatFull) GetFields() UserFieldsCombatFull {
	return u.UserFieldsCombatFull
}

type UserCustomCombatFull struct {
	UserFieldsCombatFull
	StrengthPlus  int32             `json:"strength_plus"`
	MagicPlus     int32             `json:"magic_plus"`
	BreakDmgLimit bool              `json:"break_dmg_limit"`
	Alchemy       bool              `json:"alchemy"`
	MagicBooster  bool              `json:"magic_booster"`
	QuartetOf9    bool              `json:"quartet_of_9"`
	WpnFormula    string            `json:"wpn_formula"`
	WpnDmgConst   int32             `json:"wpn_dmg_const"`
	WpnRange      int32             `json:"wpn_range"`
	Distance      int32             `json:"distance"`
	OnHitStatuses []InflictedStatus `json:"on_hit_statuses"`
	OnHitElements []int32           `json:"on_hit_elements"`
	Properties    []int32           `json:"properties"`
}

type UserFieldsCombatFull struct {
	MaxHP    int32 `json:"max_hp"`
	MaxMP    int32 `json:"max_mp"`
	Strength int32 `json:"strength"`
	Magic    int32 `json:"defense"`
	Luck     int32 `json:"luck"`
	Accuracy int32 `json:"accuracy"`
}

type UserOverridesCombatFull struct {
	MaxHP         *int32            `json:"max_hp,omitempty"`
	MaxMP         *int32            `json:"max_mp,omitempty"`
	Strength      *int32            `json:"strength,omitempty"`
	Magic         *int32            `json:"defense,omitempty"`
	Luck          *int32            `json:"luck,omitempty"`
	Accuracy      *int32            `json:"accuracy,omitempty"`
	StrengthPlus  *int32            `json:"strength_plus,omitempty"`
	MagicPlus     *int32            `json:"magic_plus,omitempty"`
	Distance      *int32            `json:"distance,omitempty"`
	BreakDmgLimit *bool             `json:"break_dmg_limit,omitempty"`
	Alchemy       *bool             `json:"alchemy,omitempty"`
	MagicBooster  *bool             `json:"magic_booster,omitempty"`
	QuartetOf9    *bool             `json:"quartet_of_9,omitempty"`
	WpnFormula    *string           `json:"wpn_formula,omitempty"`
	WpnDmgConst   *int32            `json:"wpn_dmg_const,omitempty"`
	WpnRange      *int32            `json:"wpn_range,omitempty"`
	OnHitStatuses []InflictedStatus `json:"on_hit_statuses,omitempty"`
	OnHitElements []int32           `json:"on_hit_elements,omitempty"`
	Properties    []int32           `json:"properties,omitempty"`
}

// ======== target ========


type TargetCombatFull struct {
	Lookup    *TargetLookupCombatFull    `json:"lookup,omitempty"`
	Custom    *TargetCustomCombatFull    `json:"custom,omitempty"`
	Overrides *TargetOverridesCombatFull `json:"overrides,omitempty"`
	Statuses  *TargetStatusesCombatFull  `json:"statuses,omitempty"`
	TargetGlobalsCombatFull
}

func (t TargetCombatFull) GetLookup() *TargetLookupCombatFull {
	return t.Lookup
}

func (t TargetCombatFull) GetCustom() *TargetCustomCombatFull {
	return t.Custom
}

func (t TargetCombatFull) GetOverrides() *TargetOverridesCombatFull {
	return t.Overrides
}

func (t TargetCombatFull) GetStatuses() *TargetStatusesCombatFull {
	return t.Statuses
}

func (t TargetCombatFull) GetGlobalFields() TargetGlobalsCombatFull {
	return t.TargetGlobalsCombatFull
}

type TargetGlobalsCombatFull struct {
	CurrentHP   	int32  	`json:"current_hp"`
	CurrentMP   	int32  	`json:"current_mp"`
	CurrentTick 	*int32 	`json:"current_tick"`
	CheerStacks 	int32  	`json:"cheer_stacks"`
	FocusStacks 	int32  	`json:"focus_stacks"`
	ReflexStacks 	int32 	`json:"reflex_stacks"`
	JinxStacks   	int32 	`json:"jinx_stacks"`
}

type TargetStatusesCombatFull struct {
	SlowHaste   *string `json:"slow_haste"`
	AutoHaste	bool	`json:"auto_haste"`
	Sleep   	bool 	`json:"sleep"`
	Threaten    bool    `json:"threaten"`
	Zombie      bool    `json:"zombie"`
	ArmorBreak  bool    `json:"armbor_break"`
	MentalBreak bool    `json:"mental_break"`
	NulBlaze    bool    `json:"nul_blaze"`
	NulShock    bool    `json:"nul_shock"`
	NulTide     bool    `json:"nul_tide"`
	NulFrost    bool    `json:"nul_frost"`
	Protect     bool    `json:"protect"`
	Shell       bool    `json:"shell"`
	Reflect 	bool 	`json:"reflect"`
	Boost       bool    `json:"boost"`
	Defend      bool    `json:"defend"`
	Shield      bool    `json:"shield"`
}

type TargetLookupCombatFull struct {
	Monster *MonsterLookupDynFull 	`json:"monster,omitempty"`
	Char    *TargetCharCombatFull   `json:"char,omitempty"`
	Aeon    *TargetAeonCombatFull   `json:"aeon,omitempty"`
}

type TargetCharCombatFull struct {
	CharLookupAA
	TargetFieldsCombatFull
}

func (t TargetCharCombatFull) GetLookup() CharLookupAA {
	return t.CharLookupAA
}

func (t TargetCharCombatFull) GetFields() TargetFieldsCombatFull {
	return t.TargetFieldsCombatFull
}

type TargetAeonCombatFull struct {
	AeonLookup
	TargetFieldsCombatFull
}

func (t TargetAeonCombatFull) GetLookup() AeonLookup {
	return t.AeonLookup
}

func (t TargetAeonCombatFull) GetFields() TargetFieldsCombatFull {
	return t.TargetFieldsCombatFull
}

type TargetCustomCombatFull struct {
	TargetFieldsCombatFull
	DefensePlus      	int32       	`json:"defense_plus"`
	MagDefPlus       	int32       	`json:"mag_def_plus"`
	Distance        	int32 			`json:"distance"`
	EvadeAndCounter 	bool  			`json:"evade_and_counter"`
	StatusResists 		[]StatusResist 	`json:"status_resists"`
	ElementalResists 	ElemResists 	`json:"elemental_resists"`
	Properties       	[]int32     	`json:"properties"`
}

type TargetFieldsCombatFull struct {
	MaxHP        	int32 	`json:"max_hp"`
	MaxMP        	int32 	`json:"max_mp"`
	Defense      	int32 	`json:"defense"`
	MagicDefense 	int32 	`json:"magic_defense"`
	Agility      	int32 	`json:"agility"`
	Luck   			int32 	`json:"luck"`
	Evasion 		int32 	`json:"evasion"`
}

type TargetOverridesCombatFull struct {
	MaxHP            	*int32         	`json:"max_hp,omitempty"`
	MaxMP            	*int32         	`json:"max_mp,omitempty"`
	Defense          	*int32         	`json:"defense,omitempty"`
	MagicDefense     	*int32         	`json:"magic_defense,omitempty"`
	Agility          	*int32         	`json:"agility,omitempty"`
	Luck            	*int32 			`json:"luck,omitempty"`
	Evasion         	*int32 			`json:"evasion,omitempty"`
	DefensePlus      	*int32         	`json:"defense_plus,omitempty"`
	MagDefPlus       	*int32         	`json:"mag_def_plus,omitempty"`
	Distance        	*int32 			`json:"distance,omitempty"`
	EvadeAndCounter 	*bool  			`json:"evade_and_counter"`
	StatusResists 		[]StatusResist 	`json:"status_resists,omitempty"`
	ElementalResists 	*ElemResistsOV 	`json:"elemental_resists,omitempty"`
	Properties       	[]int32        	`json:"properties,omitempty"`
}