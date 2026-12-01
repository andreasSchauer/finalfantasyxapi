package servicetypes

type InflictChanceParams struct {
	Ability 		AbilityInflictChance `json:"ability"`
	User    		UserInflictChance    `json:"user"`
	Target  		TargetInflictChance  `json:"target"`
	IgnRestrictions bool          		 `json:"ign_restrictions"`
}

// ======== ability ========

type AbilityInflictChance struct {
	Lookup    *AbilityLookup                 `json:"lookup,omitempty"`
	Custom    *AbilityCustomInflictChance    `json:"custom,omitempty"`
	Overrides *AbilityOverridesInflictChance `json:"overrides,omitempty"`
}

type AbilityCustomInflictChance struct {
	BasedOnUserAtk 	  bool 				`json:"based_on_user_atk"`
	InflictedStatuses []InflictedStatus `json:"inflicted_statuses"`
}

type AbilityOverridesInflictChance struct {
	BasedOnUserAtk 	  *bool 			`json:"based_on_user_atk,omitempty"`
	InflictedStatuses []InflictedStatus `json:"inflicted_statuses,omitempty"`
}

// ======== user ========

type UserInflictChance struct {
	Monster   *MonsterLookup              `json:"monster,omitempty"`
	Char      *UserCharInflictChance      `json:"char,omitempty"`
	Aeon      *UserAeonInflictChance      `json:"aeon,omitempty"`
	Custom    *UserCustomInflictChance    `json:"custom,omitempty"`
	Overrides *UserOverridesInflictChance `json:"overrides,omitempty"`
}

type UserCharInflictChance struct {
	CharID        int32   `json:"char_id"`
	AutoAbilities []int32 `json:"auto_abilities"`
}

type UserAeonInflictChance struct {
	AeonID int32 `json:"aeon_id"`
}

type UserCustomInflictChance struct {
	OnHitStatuses []InflictedStatus `json:"on_hit_statuses"`
}

type UserOverridesInflictChance struct {
	OnHitStatuses []InflictedStatus `json:"on_hit_statuses,omitempty"`
}

// ======== target ========

type TargetInflictChance struct {
	Monster   *MonsterLookup                `json:"monster,omitempty"`
	Char      *TargetCharInflictChance      `json:"char,omitempty"`
	Aeon      *TargetAeonInflictChance      `json:"aeon,omitempty"`
	Custom    *TargetCustomInflictChance    `json:"custom,omitempty"`
	Overrides *TargetOverridesInflictChance `json:"overrides,omitempty"`
	Threaten  bool							`json:"threaten"` 
}

type TargetCharInflictChance struct {
	CharID        int32   `json:"char_id"`
	AutoAbilities []int32 `json:"auto_abilities"`
}

type TargetAeonInflictChance struct {
	AeonID int32 `json:"aeon_id"`
}

type TargetCustomInflictChance struct {
	StatusResists []StatusResist `json:"status_resists"`
}

type TargetOverridesInflictChance struct {
	StatusResists []StatusResist `json:"status_resists,omitempty"`
}

type InflictedStatus struct {
	StatusConditionID 	int32  `json:"status_condition_id"`
	Probability     	int32  `json:"probability"`
}

type StatusResist struct {
	StatusConditionID 	int32  `json:"status_condition_id"`
	Resistance      	int32  `json:"resistance"`
}
