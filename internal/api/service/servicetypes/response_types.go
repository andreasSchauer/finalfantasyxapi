package servicetypes

type Info struct {
	Name          	string     	`json:"name"`
	Version			*int32		`json:"version,omitempty"`
	Specification	*string		`json:"specification,omitempty"`
}

type CombatantInfo struct {
	Info
	Party	BattleParty	`json:"party"`
}

type RespInflictChance struct {
	StatusCondition string  `json:"name"`
	Chance          float64 `json:"chance"`
	Probability     int32   `json:"probability"`
}

type RespInflictedStatus struct {
	StatusCondition string `json:"name"`
	Probability     int32  `json:"probability"`
}

type RespStatusResist struct {
	StatusCondition string `json:"name"`
	Resistance      int32  `json:"resistance"`
}

type RespElementalResist struct {
	Element  string  `json:"element"`
	Affinity string `json:"affinity"`
}

type RespClassDamage struct {
	Condition      *string `json:"condition,omitempty"`
	DamageFormula  string  `json:"damage_formula"`
	DamageConstant int32   `json:"damage_constant"`
}

type RespAbilityDamageData struct {
	AttackType    	string           	`json:"attack_type"`
	DamageType    	string           	`json:"damage_type"`
	HPDamage      	*RespClassDamage 	`json:"hp_damage"`
	MPDamage      	*RespClassDamage 	`json:"mp_damage"`
	CTBDamage     	*RespClassDamage 	`json:"ctb_damage"`
	Critical        *string 			`json:"critical"`
	CriticalPlusVal *int32  			`json:"critical_plus_val,omitempty"`
	IsPiercing   	bool             	`json:"is_piercing"`
	BreakDmgLimit	*string             `json:"break_dmg_limit"`
	Element      	*string          	`json:"element"`
}