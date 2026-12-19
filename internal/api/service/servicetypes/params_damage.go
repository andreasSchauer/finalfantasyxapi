package servicetypes

type DamageParams struct {
	Ability         AbilityDamage `json:"ability"`
	User            UserDamage    `json:"user"`
	Target          TargetDamage  `json:"target"`
	RmvDmgCap       bool          `json:"rmv_dmg_cap"`
	IgnRestrictions bool          `json:"ign_restrictions"`
	IgnImmunities   bool          `json:"ign_immunities"`
}

// ======== ability ========

type AbilityDamage struct {
	Lookup     *AbilityLookup          `json:"lookup,omitempty"`
	Custom     *AbilityCustomDamage    `json:"custom,omitempty"`
	Overrides  *AbilityOverridesDamage `json:"overrides,omitempty"`
	ODTimeLeft float64                 `json:"od_time_left"`
}

func (a AbilityDamage) GetLookup() *AbilityLookup {
	return a.Lookup
}

func (a AbilityDamage) GetCustom() *AbilityCustomDamage {
	return a.Custom
}

func (a AbilityDamage) GetOverrides() *AbilityOverridesDamage {
	return a.Overrides
}

type AbilityCustomDamage struct {
	UseWpnProps   bool         `json:"use_wpn_props"`
	AttackType    string       `json:"attack_type"`
	DamageType    string       `json:"damage_type"`
	HPDamage      *ClassDamage `json:"hp_damage,omitempty"`
	MPDamage      *ClassDamage `json:"mp_damage,omitempty"`
	CTBDamage     *ClassDamage `json:"ctb_damage,omitempty"`
	CanCrit       bool         `json:"can_crit"`
	IsPiercing    bool         `json:"is_piercing"`
	BreakDmgLimit *string      `json:"break_dmg_limit"`
	ElementID     *int32       `json:"element_id"`
	HitAmount     int32        `json:"hit_amount"`
	ODTimeMax     *float64     `json:"od_time_max,omitempty"`
}

type AbilityOverridesDamage struct {
	UseWpnProps   *bool        `json:"use_wpn_props,omitempty"`
	AttackType    *string      `json:"attack_type,omitempty"`
	DamageType    *string      `json:"damage_type,omitempty"`
	HPDamage      *ClassDamage `json:"hp_damage,omitempty"`
	MPDamage      *ClassDamage `json:"mp_damage,omitempty"`
	CTBDamage     *ClassDamage `json:"ctb_damage,omitempty"`
	CanCrit       *bool        `json:"can_crit,omitempty"`
	IsPiercing    *bool        `json:"is_piercing,omitempty"`
	BreakDmgLimit *string      `json:"break_dmg_limit,omitempty"`
	ElementID     *int32       `json:"element_id"`
	HitAmount     *int32       `json:"hit_amount,omitempty"`
	ODTimeMax     *float64     `json:"od_time_max,omitempty"`
}

type ClassDamage struct {
	DamageFormula  string `json:"damage_formula"`
	DamageConstant int32  `json:"damage_constant"`
}

// ======== user ========

type UserDamage struct {
	Lookup    *UserLookupDamage    `json:"lookup,omitempty"`
	Custom    *UserCustomDamage    `json:"custom,omitempty"`
	Overrides *UserOverridesDamage `json:"overrides,omitempty"`
	Statuses  *UserStatusesDamage  `json:"statuses"`
	UserGlobalsDamage
}

func (u UserDamage) GetLookup() *UserLookupDamage {
	return u.Lookup
}

func (u UserDamage) GetCustom() *UserCustomDamage {
	return u.Custom
}

func (u UserDamage) GetOverrides() *UserOverridesDamage {
	return u.Overrides
}

func (u UserDamage) GetStatuses() *UserStatusesDamage {
	return u.Statuses
}

func (u UserDamage) GetGlobalFields() UserGlobalsDamage {
	return u.UserGlobalsDamage
}

type UserLookupDamage struct {
	Monster *MonsterLookupDynFull `json:"monster,omitempty"`
	Char    *UserCharDamage       `json:"char,omitempty"`
	Aeon    *UserAeonDamage       `json:"aeon,omitempty"`
}

type UserGlobalsDamage struct {
	CurrentHP   int32 `json:"current_hp"`
	CurrentMP   int32 `json:"current_mp"`
	CheerStacks int32 `json:"cheer_stacks"`
	FocusStacks int32 `json:"focus_stacks"`
}

type UserStatusesDamage struct {
	Berserk     bool  `json:"berserk"`
	PowerBreak  bool  `json:"power_break"`
	MagicBreak  bool  `json:"magic_break"`
}

type UserCharDamage struct {
	CharLookupAA
	CharUserFieldsDamage
}

func (u UserCharDamage) GetLookup() CharLookupAA {
	return u.CharLookupAA
}

func (u UserCharDamage) GetFields() CharUserFieldsDamage {
	return u.CharUserFieldsDamage
}

type CharUserFieldsDamage struct {
	UserFieldsDamage
	UserFieldsDamageChar
}

type UserFieldsDamageChar struct {
	QuartetOf9 bool `json:"quartet_of_9"`
	ClstlWpn   bool `json:"clstl_wpn"`
	BombWpn    bool `json:"bomb_wpn"`
}

type UserAeonDamage struct {
	AeonLookup
	UserFieldsDamage
}

func (u UserAeonDamage) GetLookup() AeonLookup {
	return u.AeonLookup
}

func (u UserAeonDamage) GetFields() UserFieldsDamage {
	return u.UserFieldsDamage
}

type UserCustomDamage struct {
	UserFieldsDamage
	StrengthPlus  int32   `json:"strength_plus"`
	MagicPlus     int32   `json:"magic_plus"`
	BreakDmgLimit bool    `json:"break_dmg_limit"`
	Alchemy       bool    `json:"alchemy"`
	MagicBooster  bool    `json:"magic_booster"`
	QuartetOf9    bool    `json:"quartet_of_9"`
	WpnFormula    string  `json:"wpn_formula"`
	WpnDmgConst   int32   `json:"wpn_dmg_const"`
	OnHitElements []int32 `json:"on_hit_elements"`
	Properties    []int32 `json:"properties"`
}

type UserFieldsDamage struct {
	MaxHP    int32 `json:"max_hp"`
	MaxMP    int32 `json:"max_mp"`
	Strength int32 `json:"strength"`
	Magic    int32 `json:"defense"`
}

type UserOverridesDamage struct {
	MaxHP         *int32  `json:"max_hp,omitempty"`
	MaxMP         *int32  `json:"max_mp,omitempty"`
	Strength      *int32  `json:"strength,omitempty"`
	Magic         *int32  `json:"defense,omitempty"`
	StrengthPlus  *int32  `json:"strength_plus,omitempty"`
	MagicPlus     *int32  `json:"magic_plus,omitempty"`
	BreakDmgLimit *bool   `json:"break_dmg_limit,omitempty"`
	Alchemy       *bool   `json:"alchemy,omitempty"`
	MagicBooster  *bool   `json:"magic_booster,omitempty"`
	QuartetOf9    *bool   `json:"quartet_of_9,omitempty"`
	WpnFormula    *string `json:"wpn_formula,omitempty"`
	WpnDmgConst   *int32  `json:"wpn_dmg_const,omitempty"`
	OnHitElements []int32 `json:"on_hit_elements,omitempty"`
	Properties    []int32 `json:"properties,omitempty"`
}

// ======== target ========

type TargetDamage struct {
	Lookup    *TargetLookupDamage    `json:"lookup,omitempty"`
	Custom    *TargetCustomDamage    `json:"custom,omitempty"`
	Overrides *TargetOverridesDamage `json:"overrides,omitempty"`
	Statuses  *TargetStatusesDamage  `json:"statuses"`
	TargetGlobalsDamage
}

func (t TargetDamage) GetLookup() *TargetLookupDamage {
	return t.Lookup
}

func (t TargetDamage) GetCustom() *TargetCustomDamage {
	return t.Custom
}

func (t TargetDamage) GetOverrides() *TargetOverridesDamage {
	return t.Overrides
}

func (t TargetDamage) GetStatuses() *TargetStatusesDamage {
	return t.Statuses
}

func (t TargetDamage) GetGlobalFields() TargetGlobalsDamage {
	return t.TargetGlobalsDamage
}

type TargetLookupDamage struct {
	Monster *MonsterLookupDynFull `json:"monster,omitempty"`
	Char    *TargetCharDamage     `json:"char,omitempty"`
	Aeon    *TargetAeonDamage     `json:"aeon,omitempty"`
}

type TargetGlobalsDamage struct {
	CurrentHP   int32                 `json:"current_hp"`
	CurrentMP   int32                 `json:"current_mp"`
	CurrentTick *int32                `json:"current_tick"`
	CheerStacks int32                 `json:"cheer_stacks"`
	FocusStacks int32                 `json:"focus_stacks"`
}

type TargetCharDamage struct {
	CharLookupAA
	TargetFieldsDamage
}

func (t TargetCharDamage) GetLookup() CharLookupAA {
	return t.CharLookupAA
}

func (t TargetCharDamage) GetFields() TargetFieldsDamage {
	return t.TargetFieldsDamage
}

type TargetAeonDamage struct {
	AeonLookup
	TargetFieldsDamage
}

func (t TargetAeonDamage) GetLookup() AeonLookup {
	return t.AeonLookup
}

func (t TargetAeonDamage) GetFields() TargetFieldsDamage {
	return t.TargetFieldsDamage
}

type TargetCustomDamage struct {
	TargetFieldsDamage
	DefensePlus      int32       `json:"defense_plus"`
	MagDefPlus       int32       `json:"mag_def_plus"`
	ElementalResists ElemResists `json:"elemental_resists"`
	Properties       []int32     `json:"properties"`
}

type ElemResists struct {
	Fire      string
	Lightning string
	Water     string
	Ice       string
	Holy      string
}

type ElemResistsOV struct {
	Fire      *string
	Lightning *string
	Water     *string
	Ice       *string
	Holy      *string
}

type TargetFieldsDamage struct {
	MaxHP        int32 `json:"max_hp"`
	MaxMP        int32 `json:"max_mp"`
	Defense      int32 `json:"defense"`
	MagicDefense int32 `json:"magic_defense"`
	Agility      int32 `json:"agility"`
}

type TargetOverridesDamage struct {
	MaxHP            *int32         `json:"max_hp,omitempty"`
	MaxMP            *int32         `json:"max_mp,omitempty"`
	Defense          *int32         `json:"defense,omitempty"`
	MagicDefense     *int32         `json:"magic_defense,omitempty"`
	Agility          *int32         `json:"agility,omitempty"`
	DefensePlus      *int32         `json:"defense_plus,omitempty"`
	MagDefPlus       *int32         `json:"mag_def_plus,omitempty"`
	ElementalResists *ElemResistsOV `json:"elemental_resists,omitempty"`
	Properties       []int32        `json:"properties,omitempty"`
}

type TargetStatusesDamage struct {
	SlowHaste   *string `json:"slow_haste"`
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
	Boost       bool    `json:"boost"`
	Defend      bool    `json:"defend"`
	Shield      bool    `json:"shield"`
}

type ElementalResist struct {
	ElementID int32  `json:"element_id"`
	Affinity  string `json:"affinity"`
}

// ======== other ========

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
