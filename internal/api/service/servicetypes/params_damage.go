package servicetypes

type DamageParams struct {
	RmvDmgCap			bool			`json:"rmv_dmg_cap"`
	IgnRestrictions		bool			`json:"ign_restrictions"`
	IgnImmunities		bool			`json:"ign_immunities"`
	Ability 			AbilityDamage 	`json:"ability"`
	User    			UserDamage    	`json:"user"`
	Target  			TargetDamage  	`json:"target"`
}

// ======== ability ========

type AbilityDamage struct {
	Lookup    *AbilityLookup          `json:"lookup,omitempty"`
	Custom    *AbilityCustomDamage    `json:"custom,omitempty"`
	Overrides *AbilityOverridesDamage `json:"overrides,omitempty"`
}

type AbilityCustomDamage struct {
	BasedOnUserAtk    bool         `json:"based_on_user_atk"`
	AttackType        string       `json:"attack_type"`
	DamageType        string       `json:"damage_type"`
	HPDamage          *ClassDamage `json:"hp_damage,omitempty"`
	MPDamage          *ClassDamage `json:"mp_damage,omitempty"`
	CTBDamage         *ClassDamage `json:"ctb_damage,omitempty"`
	CanCrit           bool         `json:"can_crit"`
	IsPiercing        bool         `json:"is_piercing"`
	BreakDmgLimit     bool         `json:"break_dmg_limit"`
	Element           *int32       `json:"element"`
	HitAmount         int32        `json:"hit_amount"`
	ODTimeMax  		  *float64     `json:"od_time_max,omitempty"`
	ODTimeLeft 		  *float64     `json:"od_time_left,omitempty"` // requires od_time_max (maybe move to AbilityDamage)
}

type ClassDamage struct {
	DamageFormula  string `json:"damage_formula"`
	DamageConstant int32  `json:"damage_constant"`
}

type AbilityOverridesDamage struct {
	BasedOnUserAtk    *bool        `json:"based_on_user_atk,omitempty"`
	AttackType        *string      `json:"attack_type,omitempty"`
	DamageType        *string      `json:"damage_type,omitempty"`
	HPDamage          *ClassDamage `json:"hp_damage,omitempty"`
	MPDamage          *ClassDamage `json:"mp_damage,omitempty"`
	CTBDamage         *ClassDamage `json:"ctb_damage,omitempty"`
	CanCrit           *bool        `json:"can_crit,omitempty"`
	IsPiercing        *bool        `json:"is_piercing,omitempty"`
	BreakDmgLimit     *bool        `json:"break_dmg_limit,omitempty"`
	Element           *int32       `json:"element,omitempty"`
	HitAmount         *int32       `json:"hit_amount,omitempty"`
	ODTimeMax  		  *float64     `json:"od_time_max,omitempty"`
	ODTimeLeft 		  *float64     `json:"od_time_left,omitempty"` // requires od_time_max
}

// ======== user ========

type UserDamage struct {
	Monster     *MonsterLookupDynStats  `json:"monster,omitempty"`
	Char        *UserCharDamage      	`json:"char,omitempty"`
	Aeon        *UserAeonDamage      	`json:"aeon,omitempty"`
	Custom      *UserCustomDamage    	`json:"custom,omitempty"`
	Overrides   *UserOverridesDamage 	`json:"overrides,omitempty"`
	CurrentHP   int32                	`json:"current_hp"`
	CurrentMP   int32                	`json:"current_mp"`
	CheerStacks int32                	`json:"cheer_stacks"`
	FocusStacks int32                	`json:"focus_stacks"`
	Statuses    []int32              	`json:"statuses"`
}

type UserCharDamage struct {
	CharID 		  int32   `json:"char_id"`
	UserFieldsDamage
	QuartetOf9    bool    `json:"quartet_of_9"`
	ClstlWpn      bool    `json:"clstl_wpn"`
	BombWpn       bool    `json:"bomb_wpn"`
	AutoAbilities []int32 `json:"auto_abilities"`
}

type UserAeonDamage struct {
	AeonID int32 `json:"aeon_id"`
	UserFieldsDamage
}

type UserCustomDamage struct {
	UserFieldsDamage
	StrengthPlus  int32       `json:"strength_plus"`
	MagicPlus     int32       `json:"magic_plus"`
	BreakDmgLimit bool        `json:"break_dmg_limit"`
	Alchemy       bool        `json:"alchemy"`
	MagicBooster  bool        `json:"magic_booster"`
	QuartetOf9    bool        `json:"quartet_of_9"`
	UserAtk       *UserAtkDmg `json:"user_atk,omitempty"`
	Properties    []int32     `json:"properties"`
	OnHitElements []int32     `json:"on_hit_elements"`
}

type UserFieldsDamage struct {
	MaxHP    int32 `json:"max_hp"`
	MaxMP    int32 `json:"max_mp"`
	Strength int32 `json:"strength"`
	Magic    int32 `json:"defense"`
}

type UserOverridesDamage struct {
	MaxHP         *int32      `json:"max_hp,omitempty"`
	MaxMP         *int32      `json:"max_mp,omitempty"`
	Strength      *int32      `json:"strength,omitempty"`
	Magic         *int32      `json:"defense,omitempty"`
	StrengthPlus  *int32      `json:"strength_plus,omitempty"`
	MagicPlus     *int32      `json:"magic_plus,omitempty"`
	BreakDmgLimit *bool       `json:"break_dmg_limit,omitempty"`
	Alchemy       *bool       `json:"alchemy,omitempty"`
	MagicBooster  *bool       `json:"magic_booster,omitempty"`
	QuartetOf9    *bool       `json:"quartet_of_9,omitempty"`
	UserAtk       *UserAtkDmg `json:"user_atk,omitempty"`
	Properties    []int32     `json:"properties,omitempty"`
	OnHitElements []int32     `json:"on_hit_elements,omitempty"`
}

type UserAtkDmg struct {
	UserAtkDmgConst   int32  `json:"user_atk_dmg_const"`
	UserAtkDmgFormula string `json:"user_atk_dmg_formula"`
}

// ======== target ========

type TargetDamage struct {
	Monster     *MonsterLookupDynFull  `json:"monster,omitempty"`
	Char        *TargetCharDamage      `json:"char,omitempty"`
	Aeon        *TargetAeonDamage      `json:"aeon,omitempty"`
	Custom      *TargetCustomDamage    `json:"custom,omitempty"`
	Overrides   *TargetOverridesDamage `json:"overrides,omitempty"`
	CurrentHP   int32                  `json:"current_hp"`
	CurrentMP   int32                  `json:"current_mp"`
	CurrentTick int32                  `json:"current_tick"`
	CheerStacks int32                  `json:"cheer_stacks"`
	FocusStacks int32                  `json:"focus_stacks"`
	Statuses    []int32                `json:"statuses"`
}

type TargetCharDamage struct {
	CharID int32 `json:"char_id"`
	TargetFieldsDamage
	AutoAbilities []int32 `json:"auto_abilities"`
}

type TargetAeonDamage struct {
	AeonID int32 `json:"aeon_id"`
	TargetFieldsDamage
}

type TargetCustomDamage struct {
	TargetFieldsDamage
	DefensePlus      int32                 `json:"defense_plus"`
	MagDefPlus   int32                 	   `json:"mag_def_plus"`
	ElementalResists []ElementalResist 	   `json:"elemental_resists"`
	Properties       []int32               `json:"properties"`
}

type TargetFieldsDamage struct {
	MaxHP        int32 `json:"max_hp"`
	MaxMP        int32 `json:"max_mp"`
	Defense      int32 `json:"defense"`
	MagicDefense int32 `json:"magic_defense"`
	Agility      int32 `json:"agility"`
}

type TargetOverridesDamage struct {
	MaxHP            *int32                `json:"max_hp,omitempty"`
	MaxMP            *int32                `json:"max_mp,omitempty"`
	Defense          *int32                `json:"defense,omitempty"`
	MagicDefense     *int32                `json:"magic_defense,omitempty"`
	Agility          *int32                `json:"agility,omitempty"`
	DefensePlus      *int32                `json:"defense_plus,omitempty"`
	MagDefPlus   *int32                	   `json:"mag_def_plus,omitempty"`
	ElementalResists []ElementalResist 	   `json:"elemental_resists,omitempty"`
	Properties       []int32               `json:"properties,omitempty"`
}

// ======== other ========


type ElementalResist struct {
	Element  int32  `json:"element"`
	Affinity string `json:"affinity"`
}


type StatTable struct {
	HP           int32
	MP           int32
	Strength     int32
	Defense      int32
	Magic        int32
	MagicDefense int32
	Agility      int32
	Luck         int32
	Evasion      int32
	Accuracy     int32
}

type StatsOverride struct {
	HP           *int32 `json:"hp,omitempty"`
	MP           *int32 `json:"mp,omitempty"`
	Strength     *int32 `json:"strength,omitempty"`
	Defense      *int32 `json:"defense,omitempty"`
	Magic        *int32 `json:"magic,omitempty"`
	MagicDefense *int32 `json:"magic_defense,omitempty"`
	Agility      *int32 `json:"agility,omitempty"`
	Luck         *int32 `json:"luck,omitempty"`
	Evasion      *int32 `json:"evasion,omitempty"`
	Accuracy     *int32 `json:"accuracy,omitempty"`
}
