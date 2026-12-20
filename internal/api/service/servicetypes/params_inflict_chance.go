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

func (u UserInflictChance) GetLookup() *UserLookupInflictChance {
	return u.Lookup
}

func (u UserInflictChance) GetCustom() *UserCustomInflictChance {
	return u.Custom
}

func (u UserInflictChance) GetOverrides() *UserOverridesInflictChance {
	return u.Overrides
}

func (u UserInflictChance) GetStatuses() struct{} {
	return struct{}{}
}

func (u UserInflictChance) GetGlobalFields() struct{} {
	return struct{}{}
}

type UserLookupInflictChance struct {
	Monster *MonsterLookup         `json:"monster,omitempty"`
	Char    *UserCharInflictChance `json:"char,omitempty"`
	Aeon    *UserAeonInflictChance `json:"aeon,omitempty"`
}

type UserCharInflictChance struct {
	CharLookupAA
}

func (u UserCharInflictChance) GetLookup() CharLookupAA {
	return u.CharLookupAA
}

func (u UserCharInflictChance) GetFields() struct{} {
	return struct{}{}
}

type UserAeonInflictChance struct {
	AeonLookup
}

func (u UserAeonInflictChance) GetLookup() AeonLookup {
	return u.AeonLookup
}

func (u UserAeonInflictChance) GetFields() struct{} {
	return struct{}{}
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
	Statuses  *TargetStatusesInflictChance  `json:"statuses,omitempty"`
}

func (t TargetInflictChance) GetLookup() *TargetLookupInflictChance {
	return t.Lookup
}

func (t TargetInflictChance) GetCustom() *TargetCustomInflictChance {
	return t.Custom
}

func (t TargetInflictChance) GetOverrides() *TargetOverridesInflictChance {
	return t.Overrides
}

func (t TargetInflictChance) GetStatuses() *TargetStatusesInflictChance {
	return t.Statuses
}

func (t TargetInflictChance) GetGlobalFields() struct{} {
	return struct{}{}
}

type TargetLookupInflictChance struct {
	Monster *MonsterLookup           `json:"monster,omitempty"`
	Char    *TargetCharInflictChance `json:"char,omitempty"`
	Aeon    *TargetAeonInflictChance `json:"aeon,omitempty"`
}

type TargetStatusesInflictChance struct {
	Threaten  bool `json:"threaten"`
	AutoHaste bool `json:"auto_haste"`
}

type TargetCharInflictChance struct {
	CharLookupAA
}

func (t TargetCharInflictChance) GetLookup() CharLookupAA {
	return t.CharLookupAA
}

func (t TargetCharInflictChance) GetFields() struct{} {
	return struct{}{}
}

type TargetAeonInflictChance struct {
	AeonLookup
}

func (t TargetAeonInflictChance) GetLookup() AeonLookup {
	return t.AeonLookup
}

func (t TargetAeonInflictChance) GetFields() struct{} {
	return struct{}{}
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
