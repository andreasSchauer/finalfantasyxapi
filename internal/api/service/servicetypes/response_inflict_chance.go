package servicetypes

type InflictChanceResponse struct {
	InflictChances []RespInflictChance      `json:"inflict_chances"`
	Ability        RespAbilityInflictChance `json:"ability"`
	User           RespUserInflictChance    `json:"user"`
	Target         RespTargetInflictChance  `json:"target"`
}

type RespAbilityInflictChance struct {
	Info
	UseWpnProps 	  bool    				`json:"use_wpn_props"`
	InflictedStatuses []RespInflictedStatus `json:"inflicted_statuses"`
}

type RespUserInflictChance struct {
	CombatantInfo
	OnHitStatuses []RespInflictedStatus `json:"on_hit_statuses"`
}

type RespTargetInflictChance struct {
	CombatantInfo
	StatusResists 	[]RespStatusResist `json:"status_resists"`
}
