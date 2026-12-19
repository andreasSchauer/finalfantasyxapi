package serviceverify

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
)


func InflictChanceParams(v ParamsVerifyer, params servicetypes.InflictChanceParams) (servicetypes.InflictChanceParams, error) {
	var err error

	params.Ability, err = v.obj(params.Ability, ts.PfnAbility, vfAbilityInflictChance)
	if err != nil {
		return servicetypes.InflictChanceParams{}, err
	}

	params.User, err = v.obj(params.User, ts.PfnUser, vfUserInflictChance)
	if err != nil {
		return servicetypes.InflictChanceParams{}, err
	}

	params.Target, err = v.obj(params.Target, ts.PfnTarget, vfTargetInflictChance)
	if err != nil {
		return servicetypes.InflictChanceParams{}, err
	}

	params.IgnRestrictions, err = v.bool(params.IgnRestrictions, ts.PfnIgnRestrictions)
	if err != nil {
		return servicetypes.InflictChanceParams{}, err
	}

	return params, nil
}

func vfAbilityInflictChance(v ParamsVerifyer, item servicetypes.AbilityInflictChance) (servicetypes.AbilityInflictChance, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfAbilityLookup)
	if err != nil {
		return servicetypes.AbilityInflictChance{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfAbilityCustomInflictChance)
	if err != nil {
		return servicetypes.AbilityInflictChance{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfAbilityOverridesInflictChance)
	if err != nil {
		return servicetypes.AbilityInflictChance{}, err
	}

	return item, nil
}

func vfAbilityCustomInflictChance(v ParamsVerifyer, item servicetypes.AbilityCustomInflictChance) (servicetypes.AbilityCustomInflictChance, error) {
	var err error

	item.InflictedStatuses, err = v.array(item.InflictedStatuses, ts.PfnInflictedStatuses, vfInflictedStatus)
	if err != nil {
		return servicetypes.AbilityCustomInflictChance{}, err
	}

	return item, nil
}

func vfAbilityOverridesInflictChance(v ParamsVerifyer, item servicetypes.AbilityOverridesInflictChance) (servicetypes.AbilityOverridesInflictChance, error) {
	var err error

	item.InflictedStatuses, err = v.array(item.InflictedStatuses, ts.PfnInflictedStatuses, vfInflictedStatus)
	if err != nil {
		return servicetypes.AbilityOverridesInflictChance{}, err
	}

	return item, nil
}

func vfUserInflictChance(v ParamsVerifyer, item servicetypes.UserInflictChance) (servicetypes.UserInflictChance, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfUserLookupInflictChance)
	if err != nil {
		return servicetypes.UserInflictChance{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfUserCustomInflictChance)
	if err != nil {
		return servicetypes.UserInflictChance{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfUserOverridesInflictChance)
	if err != nil {
		return servicetypes.UserInflictChance{}, err
	}

	return item, nil
}

func vfUserLookupInflictChance(v ParamsVerifyer, item servicetypes.UserLookupInflictChance) (servicetypes.UserLookupInflictChance, error) {
	var err error

	item.Monster, err = v.objPtr(item.Monster, ts.PfnMonster, vfMonsterLookup)
	if err != nil {
		return servicetypes.UserLookupInflictChance{}, err
	}

	item.Char, err = v.objPtr(item.Char, ts.PfnMonster, vfUserCharInflictChance)
	if err != nil {
		return servicetypes.UserLookupInflictChance{}, err
	}

	item.Aeon, err = v.objPtr(item.Aeon, ts.PfnAeon, vfUserAeonInflictChance)
	if err != nil {
		return servicetypes.UserLookupInflictChance{}, err
	}

	return item, nil
}

func vfUserCharInflictChance(v ParamsVerifyer, item servicetypes.UserCharInflictChance) (servicetypes.UserCharInflictChance, error) {
	var err error

	item.CharID, err = v.id(item.CharID, ts.PfnCharID)
	if err != nil {
		return servicetypes.UserCharInflictChance{}, err
	}

	item.AutoAbilities, err = v.idArray(item.AutoAbilities, ts.PfnAutoAbilities)
	if err != nil {
		return servicetypes.UserCharInflictChance{}, err
	}

	return item, nil
}

func vfUserAeonInflictChance(v ParamsVerifyer, item servicetypes.UserAeonInflictChance) (servicetypes.UserAeonInflictChance, error) {
	var err error

	item.AeonID, err = v.id(item.AeonID, ts.PfnAeonID)
	if err != nil {
		return servicetypes.UserAeonInflictChance{}, err
	}

	return item, nil
}

func vfUserCustomInflictChance(v ParamsVerifyer, item servicetypes.UserCustomInflictChance) (servicetypes.UserCustomInflictChance, error) {
	var err error

	item.OnHitStatuses, err = v.array(item.OnHitStatuses, ts.PfnOnHitStatuses, vfInflictedStatus)
	if err != nil {
		return servicetypes.UserCustomInflictChance{}, err
	}

	return item, nil
}

func vfUserOverridesInflictChance(v ParamsVerifyer, item servicetypes.UserOverridesInflictChance) (servicetypes.UserOverridesInflictChance, error) {
	var err error

	item.OnHitStatuses, err = v.array(item.OnHitStatuses, ts.PfnOnHitStatuses, vfInflictedStatus)
	if err != nil {
		return servicetypes.UserOverridesInflictChance{}, err
	}

	return item, nil
}

func vfTargetInflictChance(v ParamsVerifyer, item servicetypes.TargetInflictChance) (servicetypes.TargetInflictChance, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfTargetLookupInflictChance)
	if err != nil {
		return servicetypes.TargetInflictChance{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfTargetCustomInflictChance)
	if err != nil {
		return servicetypes.TargetInflictChance{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfTargetOverridesInflictChance)
	if err != nil {
		return servicetypes.TargetInflictChance{}, err
	}

	item.Statuses, err = v.objPtr(item.Statuses, ts.PfnStatuses, vfTargetStatusesInflictChance)
	if err != nil {
		return servicetypes.TargetInflictChance{}, err
	}
	
	return item, nil
}


func vfTargetStatusesInflictChance(v ParamsVerifyer, item servicetypes.TargetStatusesInflictChance) (servicetypes.TargetStatusesInflictChance, error) {
	var err error

	item.Threaten, err = v.bool(item.Threaten, ts.PfnThreaten)
	if err != nil {
		return servicetypes.TargetStatusesInflictChance{}, err
	}

	item.AutoHaste, err = v.bool(item.AutoHaste, ts.PfnAutoHaste)
	if err != nil {
		return servicetypes.TargetStatusesInflictChance{}, err
	}

	return item, nil
}


func vfTargetLookupInflictChance(v ParamsVerifyer, item servicetypes.TargetLookupInflictChance) (servicetypes.TargetLookupInflictChance, error) {
	var err error

	item.Monster, err = v.objPtr(item.Monster, ts.PfnMonster, vfMonsterLookup)
	if err != nil {
		return servicetypes.TargetLookupInflictChance{}, err
	}

	item.Char, err = v.objPtr(item.Char, ts.PfnMonster, vfTargetCharInflictChance)
	if err != nil {
		return servicetypes.TargetLookupInflictChance{}, err
	}

	item.Aeon, err = v.objPtr(item.Aeon, ts.PfnAeon, vfTargetAeonInflictChance)
	if err != nil {
		return servicetypes.TargetLookupInflictChance{}, err
	}

	return item, nil
}

func vfTargetCharInflictChance(v ParamsVerifyer, item servicetypes.TargetCharInflictChance) (servicetypes.TargetCharInflictChance, error) {
	var err error

	item.CharID, err = v.id(item.CharID, ts.PfnCharID)
	if err != nil {
		return servicetypes.TargetCharInflictChance{}, err
	}

	item.AutoAbilities, err = v.idArray(item.AutoAbilities, ts.PfnAutoAbilities)
	if err != nil {
		return servicetypes.TargetCharInflictChance{}, err
	}

	return item, nil
}

func vfTargetAeonInflictChance(v ParamsVerifyer, item servicetypes.TargetAeonInflictChance) (servicetypes.TargetAeonInflictChance, error) {
	var err error

	item.AeonID, err = v.id(item.AeonID, ts.PfnAeonID)
	if err != nil {
		return servicetypes.TargetAeonInflictChance{}, err
	}

	return item, nil
}

func vfTargetCustomInflictChance(v ParamsVerifyer, item servicetypes.TargetCustomInflictChance) (servicetypes.TargetCustomInflictChance, error) {
	var err error

	item.StatusResists, err = v.array(item.StatusResists, ts.PfnStatusResists, vfStatusResist)
	if err != nil {
		return servicetypes.TargetCustomInflictChance{}, err
	}

	return item, nil
}


func vfTargetOverridesInflictChance(v ParamsVerifyer, item servicetypes.TargetOverridesInflictChance) (servicetypes.TargetOverridesInflictChance, error) {
	var err error

	item.StatusResists, err = v.array(item.StatusResists, ts.PfnStatusResists, vfStatusResist)
	if err != nil {
		return servicetypes.TargetOverridesInflictChance{}, err
	}

	return item, nil
}

func vfInflictedStatus(v ParamsVerifyer, item servicetypes.InflictedStatus) (servicetypes.InflictedStatus, error) {
	var err error

	item.StatusConditionID, err = v.id(item.StatusConditionID, ts.PfnStatusConditionID)
	if err != nil {
		return servicetypes.InflictedStatus{}, err
	}

	item.Probability, err = v.id(item.Probability, ts.PfnProbability)
	if err != nil {
		return servicetypes.InflictedStatus{}, err
	}

	return item, nil
}

func vfStatusResist(v ParamsVerifyer, item servicetypes.StatusResist) (servicetypes.StatusResist, error) {
	var err error

	item.StatusConditionID, err = v.id(item.StatusConditionID, ts.PfnStatusConditionID)
	if err != nil {
		return servicetypes.StatusResist{}, err
	}

	item.Resistance, err = v.id(item.Resistance, ts.PfnResistance)
	if err != nil {
		return servicetypes.StatusResist{}, err
	}

	return item, nil
}