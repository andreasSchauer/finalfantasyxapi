package servicetypes

type InflictChanceResponse struct {
	InflictChances []InflictChance          `json:"inflict_chances"`
	Ability        RespAbilityInflictChance `json:"ability"`
	User           RespUserInflictChance    `json:"user"`
	Target         RespTargetInflictChance  `json:"target"`
}

type InflictChance struct {
	StatusCondition string  `json:"name"`
	Chance          float64 `json:"chance"`
	Probability     int32   `json:"probability"`
}

type RespAbilityInflictChance struct {
	Name              string                `json:"name"`
	InflictedStatuses []RespInflictedStatus `json:"inflicted_statuses"`
}

type RespUserInflictChance struct {
	Name          string                `json:"name"`
	Party         BattleParty           `json:"party"`
	OnHitStatuses []RespInflictedStatus `json:"on_hit_statuses"`
}

type RespTargetInflictChance struct {
	Name          string             `json:"name"`
	Party         BattleParty        `json:"party"`
	StatusResists []RespStatusResist `json:"status_resists"`
}

type RespInflictedStatus struct {
	StatusCondition string `json:"name"`
	Probability     int32  `json:"probability"`
}

type RespStatusResist struct {
	StatusCondition string `json:"name"`
	Resistance      int32  `json:"resistance"`
}
