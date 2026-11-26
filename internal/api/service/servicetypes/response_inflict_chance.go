package servicetypes


type InflictChanceResponse struct {
	InflictChances	[]InflictChance				`json:"inflict_chances"`
	Ability			CombatAbilityInflictChance	`json:"ability"`
	User			CombatUserInflictChance		`json:"user"`
	Target			CombatTargetInflictChance	`json:"target"`
}

type InflictChance struct {
	StatusCondition   string 	`json:"name"`
	Chance			  float64	`json:"chance"`
	Probability       int32  	`json:"probability"`
}

type CombatAbilityInflictChance struct {
	Name 				string 				`json:"name"`
	InflictedStatuses	[]InflictedStatus	`json:"inflicted_statuses"`
}

type CombatUserInflictChance struct {
	Name 				string 				`json:"name"`
	Party   			BattleParty 		`json:"party"`
	InflictedStatuses	[]InflictedStatus	`json:"inflicted_statuses"`
}

type CombatTargetInflictChance struct {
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