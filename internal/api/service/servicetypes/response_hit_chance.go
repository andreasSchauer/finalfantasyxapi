package servicetypes


type HitChanceResponse struct {
	HitChance 		float64 				`json:"hit_chance"`
	Ability			RespAbilityHitChance	`json:"ability"`
	User			RespUserHitChance		`json:"user"`
	Target			RespTargetHitChance		`json:"target"`
}

type RespAbilityHitChance struct {
	Name 			string 		`json:"name"`
	Range			int32		`json:"range"`
	HitChance		*int32		`json:"hit_chance,omitempty"`
	AccModifier		*float64	`json:"acc_modifier,omitempty"`
	Darkable		bool		`json:"darkable"`
	Reflectable		bool		`json:"reflectable"`
}

type RespUserHitChance struct {
	Name 			string 		`json:"name"`
	Party   		BattleParty `json:"party"`
	Luck			int32		`json:"luck"`
	Accuracy		int32		`json:"accuracy"`
	AimStacks		int32		`json:"aim_stacks"`
	LuckStacks		int32		`json:"luck_stacks"`
	Darkness		bool		`json:"darkness"`
}

type RespTargetHitChance struct {
	Name 			string 		`json:"name"`
	Party   		BattleParty `json:"party"`
	Luck			int32		`json:"luck"`
	Evasion			int32		`json:"evasion"`
	ReflexStacks	int32		`json:"reflex_stacks"`
	JinxStacks		int32		`json:"jinx_stacks"`
	Reflect			bool		`json:"reflect"`
	Sleep			bool		`json:"sleep"`
	EvadeAndCounter	bool		`json:"evade_and_counter"`
}