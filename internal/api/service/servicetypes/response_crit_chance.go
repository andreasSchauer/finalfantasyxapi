package servicetypes


type CritChanceResponse struct {
	CritChance 		float64 				`json:"crit_chance"`
	Ability			RespAbilityCritChance	`json:"ability"`
	User			RespUserCritChance		`json:"user"`
	Target			RespTargetCritChance	`json:"target"`
}

type RespAbilityCritChance struct {
	Name 			string 		`json:"name"`
	Critical        string 		`json:"critical"`
	CriticalPlusVal int32  		`json:"critical_plus_val"`
}

type RespUserCritChance struct {
	Name 			string 		`json:"name"`
	Party   		BattleParty `json:"party"`
	Luck 			int32 		`json:"luck"`
	CriticalPlusVal int32		`json:"critical_plus_val"`
	LuckStacks      int32		`json:"luck_stacks"`
}

type RespTargetCritChance struct {
	Name 			string 		`json:"name"`
	Party   		BattleParty `json:"party"`
	Luck 			int32 		`json:"luck"`
	JinxStacks 		int32		`json:"jinx_stacks"`
}