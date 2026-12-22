package servicetypes

type CombatFullResponse struct {
	// lots of fields missing
	Ability RespAbilityCombatFull `json:"ability"`
	User    RespUserCombatFull    `json:"user"`
	Target  RespTargetCombatFull  `json:"target"`
}

type RespAbilityCombatFull struct {
	Info
	UseWpnProps    	  	bool                    `json:"use_wpn_props"`
	Range				*int32					`json:"range"`
	AccSource   		string   				`json:"acc_source"`
	HitRate				*int32					`json:"hit_rate,omitempty"`
	AccModifier			*float32				`json:"acc_modifier,omitempty"`
	DamageData        	*RespAbilityDamageData 	`json:"damage_data"`
	Darkable			bool					`json:"darkable"`
	Reflectable			bool					`json:"reflectable"`
	HitAmount         	int32                  	`json:"hit_amount"`
	OverdriveMaxTime  	*float64               	`json:"overdrive_max_time,omitempty"`
	OverdriveTimeLeft 	*float64               	`json:"overdrive_time_left,omitempty"`
	InflictedStatuses 	[]RespInflictedStatus 	`json:"inflicted_statuses"`
}

type RespUserCombatFull struct {
	CombatantInfo
	Distance        	int32 					`json:"distance"`
	MaxHP         		int32       			`json:"max_hp"`
	MaxMP         		int32       			`json:"max_mp"`
	CurrentHP     		int32       			`json:"current_hp"`
	CurrentMP     		int32       			`json:"current_mp"`
	Strength      		int32       			`json:"strength"`
	Magic         		int32       			`json:"magic"`
	Luck				int32					`json:"luck"`
	Accuracy			int32					`json:"accuracy"`
	StrengthPlus  		int32       			`json:"strength_plus"`
	MagicPlus     		int32       			`json:"magic_plus"`
	CheerStacks   		int32       			`json:"cheer_stacks"`
	FocusStacks   		int32       			`json:"focus_stacks"`
	AimStacks			int32					`json:"aim_stacks"`
	LuckStacks			int32					`json:"luck_stacks"`
	BreakDmgLimit 		bool        			`json:"break_dmg_limit"`
	Alchemy       		bool        			`json:"alchemy"`
	MagicBooster  		bool        			`json:"magic_booster"`
	QuartetOf9    		bool        			`json:"quartet_of_9"`
	CriticalPlusVal 	int32					`json:"critical_plus_val"`
	OnHitStatuses 		[]RespInflictedStatus 	`json:"on_hit_statuses"`
	OnHitElements 		[]string    			`json:"on_hit_elements"`
	Properties    		[]string    			`json:"properties"`
	Statuses      		[]string    			`json:"statuses"`
}

type RespTargetCombatFull struct {
	CombatantInfo
	Distance        	int32 					`json:"distance"`
	MaxHP            	int32                 	`json:"max_hp"`
	MaxMP            	int32                 	`json:"max_mp"`
	CurrentHP        	int32                 	`json:"current_hp"`
	CurrentMP        	int32                 	`json:"current_mp"`
	CurrentTick      	*int32                 	`json:"current_tick"`
	Defense          	int32                 	`json:"defense"`
	MagicDefense     	int32                 	`json:"magic_defense"`
	Agility          	int32                 	`json:"agility"`
	Luck				int32					`json:"luck"`
	Evasion				int32					`json:"evasion"`
	DefensePlus      	int32                 	`json:"defense_plus"`
	MagDefensePlus   	int32                 	`json:"mag_defense_plus"`
	CheerStacks      	int32                 	`json:"cheer_stacks"`
	FocusStacks      	int32                 	`json:"focus_stacks"`
	ReflexStacks		int32					`json:"reflex_stacks"`
	JinxStacks			int32					`json:"jinx_stacks"`
	StatusResists 		[]RespStatusResist 		`json:"status_resists"`
	ElementalResists 	[]RespElementalResist 	`json:"elemental_resists"`
	Properties       	[]string              	`json:"properties"`
	Statuses         	[]string              	`json:"statuses"`
}