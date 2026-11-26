package servicetypes

type DamageResponse struct {
	// lots of fields missing
	Ability		CombatAbilityDamage		`json:"ability"`
	User		CombatUserDamage		`json:"user"`
	Target		CombatTargetDamage		`json:"target"`
}


type CombatAbilityDamage struct {
	Name 				string 						`json:"name"`
	BasedOnUserAtk		bool						`json:"based_on_user_atk"`
	DamageData			*CombatAbilityDamageData	`json:"damage_data"`
	HitAmount			int32						`json:"hit_amount"`
	OverdriveMaxTime	*float64					`json:"overdrive_max_time,omitempty"`
	OverdriveTimeLeft	*float64					`json:"overdrive_time_left,omitempty"`
}

type CombatAbilityDamageData struct {
	AttackType			string				`json:"attack_type"`
	DamageType			string				`json:"damage_type"`
	HPDamage			*ClassDamage		`json:"hp_damage"`
	MPDamage			*ClassDamage		`json:"mp_damage"`
	CTBDamage			*ClassDamage		`json:"ctb_damage"`
	CanCrit				bool				`json:"can_crit"`
	IsPiercing			bool				`json:"is_piercing"`
	BreakDmgLimit		bool				`json:"break_dmg_limit"`
	Element				*string				`json:"element"`
}

type ClassDamage struct {
	Condition			*string				`json:"condition,omitempty"`
	DamageFormula		string				`json:"damage_formula"`
	DamageConstant		int32				`json:"damage_constant"`
}

type CombatUserDamage struct {
	Name 				string 				`json:"name"`
	Party   			BattleParty 		`json:"party"`
	MaxHP				int32				`json:"max_hp"`
	MaxMP				int32				`json:"max_mp"`
	CurrentHP			int32				`json:"current_hp"`
	CurrentMP			int32				`json:"current_mp"`
	Strength			int32				`json:"strength"`
	Magic				int32				`json:"defense"`
	StrengthPlus		int32				`json:"strength_plus"`
	MagicPlus			int32				`json:"magic_plus"`
	CheerStacks			int32				`json:"cheer_stacks"`
	FocusStacks			int32				`json:"focus_stacks"`
	BreakDmgLimit		bool				`json:"break_dmg_limit"`
	QuartetOf9			bool				`json:"quartet_of_9"`
	ElementalStrikes	[]string			`json:"elemental_strikes"`
	Berserk				bool				`json:"berserk"`
	PowerBreak			bool				`json:"power_break"`
	MagicBreak			bool				`json:"magic_break"`
}

type CombatTargetDamage struct {
	Name 				string 				`json:"name"`
	Party   			BattleParty 		`json:"party"`
	MaxHP				int32				`json:"max_hp"`
	MaxMP				int32				`json:"max_mp"`
	CurrentHP			int32				`json:"current_hp"`
	CurrentMP			int32				`json:"current_mp"`
	Defense				int32				`json:"defense"`
	MagicDefense		int32				`json:"magic_defense"`
	DefensePlus			int32				`json:"defense_plus"`
	MagDefensePlus		int32				`json:"mag_defense_plus"`
	CheerStacks			int32				`json:"cheer_stacks"`
	FocusStacks			int32				`json:"focus_stacks"`
	ElementalResists	[]ElementalResist	`json:"elemental_resists"`
	Properties			[]string			`json:"properties"`
	Statuses			[]string			`json:"statuses"`
}

type ElementalResist struct {
	Element		string	`json:"element"`
	Affinity	string	`json:"affinity"`
}