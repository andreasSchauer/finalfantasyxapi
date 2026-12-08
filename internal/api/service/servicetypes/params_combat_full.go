package servicetypes

type CombatFullParams struct {
	Ability 		AbilityCombatFull `json:"ability"`
}

type AbilityCombatFull struct {
	Lookup    	*AbilityLookup              `json:"lookup,omitempty"`
	Custom    	*AbilityCustomCombatFull    `json:"custom,omitempty"`
	Overrides 	*AbilityOverridesCombatFull `json:"overrides,omitempty"`
	ODTimeLeft 	float64                 	`json:"od_time_left"`
}

func (a AbilityCombatFull) GetLookup() *AbilityLookup {
	return a.Lookup
}

func (a AbilityCombatFull) GetCustom() *AbilityCustomCombatFull {
	return a.Custom
}

func (a AbilityCombatFull) GetOverrides() *AbilityOverridesCombatFull {
	return a.Overrides
}

type AbilityCustomCombatFull struct {
	UseWpnProps  		bool         		`json:"use_wpn_props"`
	Range       		int32   			`json:"range"`
	AccSource   		string  			`json:"acc_source"`
	HitRate     		int32   			`json:"hit_rate"`
	AccModifier 		float64 			`json:"acc_modifier"`
	AttackType    		string       		`json:"attack_type"`
	DamageType    		string       		`json:"damage_type"`
	HPDamage      		*ClassDamage 		`json:"hp_damage,omitempty"`
	MPDamage      		*ClassDamage 		`json:"mp_damage,omitempty"`
	CTBDamage     		*ClassDamage 		`json:"ctb_damage,omitempty"`
	Critical        	string 				`json:"critical"`
	CriticalPlusVal 	int32  				`json:"critical_plus_val"`
	IsPiercing    		bool         		`json:"is_piercing"`
	BreakDmgLimit 		*string      		`json:"break_dmg_limit"`
	ElementID     		*int32       		`json:"element_id"`
	Darkable    		bool    			`json:"darkable"`
	Reflectable 		bool    			`json:"reflectable"`
	HitAmount     		int32        		`json:"hit_amount"`
	ODTimeMax     		*float64     		`json:"od_time_max,omitempty"`
	InflictedStatuses 	[]InflictedStatus 	`json:"inflicted_statuses"`
}

type AbilityOverridesCombatFull struct {
	UseWpnProps   		*bool        		`json:"use_wpn_props,omitempty"`
	Range       		*int32   	 		`json:"range,omitempty"`
	AccSource   		*string  	 		`json:"acc_source,omitempty"`
	HitRate     		*int32   	 		`json:"hit_rate,omitempty"`
	AccModifier 		*float64 	 		`json:"acc_modifier,omitempty"`
	AttackType    		*string      		`json:"attack_type,omitempty"`
	DamageType    		*string      		`json:"damage_type,omitempty"`
	HPDamage      		*ClassDamage 		`json:"hp_damage,omitempty"`
	MPDamage      		*ClassDamage 		`json:"mp_damage,omitempty"`
	CTBDamage     		*ClassDamage 		`json:"ctb_damage,omitempty"`
	Critical        	*string 	 		`json:"critical,omitempty"`
	CriticalPlusVal 	*int32  	 		`json:"critical_plus_val,omitempty"`
	IsPiercing    		*bool        		`json:"is_piercing,omitempty"`
	BreakDmgLimit 		*string      		`json:"break_dmg_limit,omitempty"`
	ElementID     		*int32       		`json:"element_id"`
	Darkable    		*bool    	 		`json:"darkable,omitempty"`
	Reflectable 		*bool    	 		`json:"reflectable,omitempty"`
	HitAmount     		*int32       		`json:"hit_amount,omitempty"`
	ODTimeMax     		*float64     		`json:"od_time_max,omitempty"`
	InflictedStatuses 	[]InflictedStatus 	`json:"inflicted_statuses,omitempty"`
}