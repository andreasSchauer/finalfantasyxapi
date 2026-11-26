package servicetypes


type HitChanceResponse struct {
	HitChance 		float64 				`json:"hit_chance"`
	Ability			CombatAbilityHitChance	`json:"ability"`
	User			CombatUserHitChance		`json:"user"`
	Target			CombatTargetHitChance	`json:"target"`
}

type CombatAbilityHitChance struct {
	Name 			string 		`json:"name"`
	Range			int32		`json:"range"`
	HitChance		*int32		`json:"hit_chance,omitempty"`
	AccModifier		*float64	`json:"acc_modifier,omitempty"`
}

type CombatUserHitChance struct {
	Name 			string 		`json:"name"`
	Party   		BattleParty `json:"party"`
	Accuracy		int32		`json:"accuracy"`
	Luck			int32		`json:"luck"`
	AimStacks		int32		`json:"aim_stacks"`
	LuckStacks		int32		`json:"luck_stacks"`
	Darkness		bool		`json:"darkness"`
}

type CombatTargetHitChance struct {
	Name 			string 		`json:"name"`
	Party   		BattleParty `json:"party"`
	Evasion			int32		`json:"evasion"`
	Luck			int32		`json:"luck"`
	ReflexStacks	int32		`json:"reflex_stacks"`
	JinxStacks		int32		`json:"jinx_stacks"`
	Reflect			bool		`json:"reflect"`
	Sleep			bool		`json:"sleep"`
	EvadeAndCounter	bool		`json:"evade_and_counter"`
}