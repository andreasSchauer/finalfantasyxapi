package servicetypes

type HitChanceResponse struct {
	HitChance float64              `json:"hit_chance"`
	Ability   RespAbilityHitChance `json:"ability"`
	User      RespUserHitChance    `json:"user"`
	Target    RespTargetHitChance  `json:"target"`
}

type RespAbilityHitChance struct {
	Info
	UseWpnProps bool     `json:"use_wpn_props"`
	Range       *int32   `json:"range"`
	AccSource   string   `json:"acc_source"`
	HitRate     *int32   `json:"hit_rate,omitempty"`
	AccModifier *float32 `json:"acc_modifier,omitempty"`
	Darkable    bool     `json:"darkable"`
	Reflectable bool     `json:"reflectable"`
}

type RespUserHitChance struct {
	CombatantInfo
	Distance   int32 `json:"distance"`
	WpnRange   int32 `json:"wpn_range"`
	Luck       int32 `json:"luck"`
	Accuracy   int32 `json:"accuracy"`
	AimStacks  int32 `json:"aim_stacks"`
	LuckStacks int32 `json:"luck_stacks"`
	Darkness   bool  `json:"darkness"`
}

type RespTargetHitChance struct {
	CombatantInfo
	Distance        int32 `json:"distance"`
	Luck            int32 `json:"luck"`
	Evasion         int32 `json:"evasion"`
	ReflexStacks    int32 `json:"reflex_stacks"`
	JinxStacks      int32 `json:"jinx_stacks"`
	Reflect         bool  `json:"reflect"`
	Sleep           bool  `json:"sleep"`
	EvadeAndCounter bool  `json:"evade_and_counter"`
}
