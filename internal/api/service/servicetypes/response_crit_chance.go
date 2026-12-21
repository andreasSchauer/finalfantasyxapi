package servicetypes


type CritChanceResponse struct {
	CritChance 		float64 				`json:"crit_chance"`
	Ability			RespAbilityCritChance	`json:"ability"`
	User			RespUserCritChance		`json:"user"`
	Target			RespTargetCritChance	`json:"target"`
}

type RespAbilityCritChance struct {
	Info
	Critical        string 		`json:"critical"`
	CriticalPlusVal int32  		`json:"critical_plus_val"`
}

type RespUserCritChance struct {
	CombatantInfo
	Luck 			int32 		`json:"luck"`
	LuckStacks      int32		`json:"luck_stacks"`
	CriticalPlusVal int32		`json:"critical_plus_val"`
}

type RespTargetCritChance struct {
	CombatantInfo
	Luck 			int32 		`json:"luck"`
	JinxStacks 		int32		`json:"jinx_stacks"`
}