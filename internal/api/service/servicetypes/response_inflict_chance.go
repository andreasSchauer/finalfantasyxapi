package servicetypes


type InflictChanceResponse struct {
	InflictChances	[]InflictChance				`json:"inflict_chances"`
	Ability			RespAbilityInflictChance	`json:"ability"`
	User			RespUserInflictChance		`json:"user"`
	Target			RespTargetInflictChance	`json:"target"`
}

type InflictChance struct {
	StatusCondition   string 	`json:"name"`
	Chance			  float64	`json:"chance"`
	Probability       int32  	`json:"probability"`
}

type RespAbilityInflictChance struct {
	Name 				string 				`json:"name"`
	InflictedStatuses	[]InflictedStatus	`json:"inflicted_statuses"`
}

type RespUserInflictChance struct {
	Name 				string 				`json:"name"`
	Party   			BattleParty 		`json:"party"`
	OnHitStatuses		[]InflictedStatus	`json:"on_hit_statuses"`
}

type RespTargetInflictChance struct {
	Name 				string 				`json:"name"`
	Party   			BattleParty 		`json:"party"`
	StatusResists		[]StatusResist		`json:"status_resists"`
}

type InflictedStatus struct {
	StatusCondition   string 	`json:"name"`
	Probability       int32  	`json:"probability"`
}

type StatusResist struct {
	StatusCondition   string 	`json:"name"`
	Resistance        int32  	`json:"resistance"`
}