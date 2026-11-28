package servicetypes

type DamageResponse struct {
	// lots of fields missing
	Ability RespAbilityDamage `json:"ability"`
	User    RespUserDamage    `json:"user"`
	Target  RespTargetDamage  `json:"target"`
}

type RespAbilityDamage struct {
	Name              string                 `json:"name"`
	BasedOnUserAtk    bool                   `json:"based_on_user_atk"`
	DamageData        *RespAbilityDamageData `json:"damage_data"`
	HitAmount         int32                  `json:"hit_amount"`
	OverdriveMaxTime  *float64               `json:"overdrive_max_time,omitempty"`
	OverdriveTimeLeft *float64               `json:"overdrive_time_left,omitempty"`
}

type RespAbilityDamageData struct {
	AttackType    string           `json:"attack_type"`
	DamageType    string           `json:"damage_type"`
	HPDamage      *RespClassDamage `json:"hp_damage"`
	MPDamage      *RespClassDamage `json:"mp_damage"`
	CTBDamage     *RespClassDamage `json:"ctb_damage"`
	CanCrit       bool             `json:"can_crit"`
	IsPiercing    bool             `json:"is_piercing"`
	BreakDmgLimit bool             `json:"break_dmg_limit"`
	Element       *string          `json:"element"`
}

type RespClassDamage struct {
	Condition      *string `json:"condition,omitempty"`
	DamageFormula  string  `json:"damage_formula"`
	DamageConstant int32   `json:"damage_constant"`
}

type RespUserDamage struct {
	Name          string      `json:"name"`
	Party         BattleParty `json:"party"`
	MaxHP         int32       `json:"max_hp"`
	MaxMP         int32       `json:"max_mp"`
	CurrentHP     int32       `json:"current_hp"`
	CurrentMP     int32       `json:"current_mp"`
	Strength      int32       `json:"strength"`
	Magic         int32       `json:"magic"`
	StrengthPlus  int32       `json:"strength_plus"`
	MagicPlus     int32       `json:"magic_plus"`
	CheerStacks   int32       `json:"cheer_stacks"`
	FocusStacks   int32       `json:"focus_stacks"`
	BreakDmgLimit bool        `json:"break_dmg_limit"`
	Alchemy       bool        `json:"alchemy"`
	MagicBooster  bool        `json:"magic_booster"`
	QuartetOf9    bool        `json:"quartet_of_9"`
	OnHitElements []string    `json:"on_hit_elements"`
	Properties    []string    `json:"properties"`
	Statuses      []string    `json:"statuses"`
}

type RespTargetDamage struct {
	Name             string                `json:"name"`
	Party            BattleParty           `json:"party"`
	MaxHP            int32                 `json:"max_hp"`
	MaxMP            int32                 `json:"max_mp"`
	CurrentHP        int32                 `json:"current_hp"`
	CurrentMP        int32                 `json:"current_mp"`
	CurrentTick      int32                 `json:"current_tick"`
	Defense          int32                 `json:"defense"`
	MagicDefense     int32                 `json:"magic_defense"`
	Agility          int32                 `json:"agility"`
	DefensePlus      int32                 `json:"defense_plus"`
	MagDefensePlus   int32                 `json:"mag_defense_plus"`
	CheerStacks      int32                 `json:"cheer_stacks"`
	FocusStacks      int32                 `json:"focus_stacks"`
	ElementalResists []RespElementalResist `json:"elemental_resists"`
	Properties       []string              `json:"properties"`
	Statuses         []string              `json:"statuses"`
}

type RespElementalResist struct {
	Element  string  `json:"element"`
	Affinity string `json:"affinity"`
}
