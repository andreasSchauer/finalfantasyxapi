package servicetypes

type InflictChanceParams struct {
	Ability         AbilityInflictChance `json:"ability"`
	User            UserInflictChance    `json:"user"`
	Target          TargetInflictChance  `json:"target"`
	IgnRestrictions bool                 `json:"ign_restrictions"`
}

// ======== ability ========

type AbilityInflictChance struct {
	Lookup    *AbilityLookup                 `json:"lookup,omitempty"`
	Custom    *AbilityCustomInflictChance    `json:"custom,omitempty"`
	Overrides *AbilityOverridesInflictChance `json:"overrides,omitempty"`
}

func (a AbilityInflictChance) GetLookup() *AbilityLookup {
	return a.Lookup
}

func (a AbilityInflictChance) GetCustom() *AbilityCustomInflictChance {
	return a.Custom
}

func (a AbilityInflictChance) GetOverrides() *AbilityOverridesInflictChance {
	return a.Overrides
}

type AbilityCustomInflictChance struct {
	UseWpnProps       bool              `json:"use_wpn_props"`
	InflictedStatuses []InflictedStatus `json:"inflicted_statuses"`
}

type AbilityOverridesInflictChance struct {
	UseWpnProps       *bool             `json:"use_wpn_props,omitempty"`
	InflictedStatuses []InflictedStatus `json:"inflicted_statuses,omitempty"`
}

// ======== user ========

type UserInflictChance struct {
	Lookup    *UserLookupInflictChance    `json:"lookup,omitempty"`
	Custom    *UserCustomInflictChance    `json:"custom,omitempty"`
	Overrides *UserOverridesInflictChance `json:"overrides,omitempty"`
}

type UserLookupInflictChance struct {
	Monster *MonsterLookup         `json:"monster,omitempty"`
	Char    *UserCharInflictChance `json:"char,omitempty"`
	Aeon    *UserAeonInflictChance `json:"aeon,omitempty"`
}

type UserCharInflictChance struct {
	CharLookupAA
}

type UserAeonInflictChance struct {
	AeonLookup
}

type UserCustomInflictChance struct {
	OnHitStatuses []InflictedStatus `json:"on_hit_statuses"`
}

type UserOverridesInflictChance struct {
	OnHitStatuses []InflictedStatus `json:"on_hit_statuses,omitempty"`
}

// ======== target ========

type TargetInflictChance struct {
	Lookup    *TargetLookupInflictChance    `json:"lookup,omitempty"`
	Custom    *TargetCustomInflictChance    `json:"custom,omitempty"`
	Overrides *TargetOverridesInflictChance `json:"overrides,omitempty"`
	TargetGlobalsInflictChance
}

type TargetLookupInflictChance struct {
	Monster *MonsterLookup           `json:"monster,omitempty"`
	Char    *TargetCharInflictChance `json:"char,omitempty"`
	Aeon    *TargetAeonInflictChance `json:"aeon,omitempty"`
}

type TargetGlobalsInflictChance struct {
	Threaten bool `json:"threaten"`
}

type TargetCharInflictChance struct {
	CharLookupAA
}

type TargetAeonInflictChance struct {
	AeonLookup
}

type TargetCustomInflictChance struct {
	StatusResists []StatusResist `json:"status_resists"`
}

type TargetOverridesInflictChance struct {
	StatusResists []StatusResist `json:"status_resists,omitempty"`
}

type InflictedStatus struct {
	StatusConditionID int32 `json:"status_condition_id"`
	Probability       int32 `json:"probability"`
}

type StatusResist struct {
	StatusConditionID int32 `json:"status_condition_id"`
	Resistance        int32 `json:"resistance"`
}
