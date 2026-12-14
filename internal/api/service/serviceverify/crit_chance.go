package serviceverify

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
)

func CritChanceParams(v ParamsVerifyer, params servicetypes.CritChanceParams) (servicetypes.CritChanceParams, error) {
	var err error

	params.Ability, err = v.obj(params.Ability, ts.PfnAbility, vfAbilityCritChance)
	if err != nil {
		return servicetypes.CritChanceParams{}, err
	}

	params.User, err = v.obj(params.User, ts.PfnUser, vfUserCritChance)
	if err != nil {
		return servicetypes.CritChanceParams{}, err
	}

	params.Target, err = v.obj(params.Target, ts.PfnTarget, vfTargetCritChance)
	if err != nil {
		return servicetypes.CritChanceParams{}, err
	}
	
	params.IgnRestrictions, err = v.bool(params.IgnRestrictions, ts.PfnIgnRestrictions)
	if err != nil {
		return servicetypes.CritChanceParams{}, err
	}

	return params, nil
}

func vfAbilityCritChance(v ParamsVerifyer, item servicetypes.AbilityCritChance) (servicetypes.AbilityCritChance, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfAbilityLookup)
	if err != nil {
		return servicetypes.AbilityCritChance{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfAbilityCustomCritChance)
	if err != nil {
		return servicetypes.AbilityCritChance{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfAbilityOverridesCritChance)
	if err != nil {
		return servicetypes.AbilityCritChance{}, err
	}

	return item, nil
}

func vfAbilityCustomCritChance(v ParamsVerifyer, item servicetypes.AbilityCustomCritChance) (servicetypes.AbilityCustomCritChance, error) {
	var err error

	item.Critical, err = v.enum(item.Critical, ts.PfnCritical)
	if err != nil {
		return servicetypes.AbilityCustomCritChance{}, err
	}

	item.CriticalPlusVal, err = v.int(item.CriticalPlusVal, ts.PfnCriticalPlusVal)
	if err != nil {
		return servicetypes.AbilityCustomCritChance{}, err
	}

	return item, nil
}

func vfAbilityOverridesCritChance(v ParamsVerifyer, item servicetypes.AbilityOverridesCritChance) (servicetypes.AbilityOverridesCritChance, error) {
	var err error

	item.Critical, err = v.enumPtr(item.Critical, ts.PfnCritical)
	if err != nil {
		return servicetypes.AbilityOverridesCritChance{}, err
	}

	item.CriticalPlusVal, err = v.intPtr(item.CriticalPlusVal, ts.PfnCriticalPlusVal)
	if err != nil {
		return servicetypes.AbilityOverridesCritChance{}, err
	}

	return item, nil
}

func vfUserCritChance(v ParamsVerifyer, item servicetypes.UserCritChance) (servicetypes.UserCritChance, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfUserLookupCritChance)
	if err != nil {
		return servicetypes.UserCritChance{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfUserCustomCritChance)
	if err != nil {
		return servicetypes.UserCritChance{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfUserOverridesCritChance)
	if err != nil {
		return servicetypes.UserCritChance{}, err
	}

	item.CriticalPlusVal, err = v.int(item.CriticalPlusVal, ts.PfnCriticalPlusVal)
	if err != nil {
		return servicetypes.UserCritChance{}, err
	}

	item.LuckStacks, err = v.int(item.LuckStacks, ts.PfnLuckStacks)
	if err != nil {
		return servicetypes.UserCritChance{}, err
	}

	return item, nil
}


func vfUserLookupCritChance(v ParamsVerifyer, item servicetypes.UserLookupCritChance) (servicetypes.UserLookupCritChance, error) {
	var err error

	item.Monster, err = v.objPtr(item.Monster, ts.PfnMonster, vfMonsterLookup)
	if err != nil {
		return servicetypes.UserLookupCritChance{}, err
	}

	item.Char, err = v.objPtr(item.Char, ts.PfnMonster, vfUserCharCritChance)
	if err != nil {
		return servicetypes.UserLookupCritChance{}, err
	}

	item.Aeon, err = v.objPtr(item.Aeon, ts.PfnAeon, vfUserAeonCritChance)
	if err != nil {
		return servicetypes.UserLookupCritChance{}, err
	}

	return item, nil
}

func vfUserCharCritChance(v ParamsVerifyer, item servicetypes.UserCharCritChance) (servicetypes.UserCharCritChance, error) {
	var err error

	item.CharID, err = v.id(item.CharID, ts.PfnCharID)
	if err != nil {
		return servicetypes.UserCharCritChance{}, err
	}

	item.Luck, err = v.int(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.UserCharCritChance{}, err
	}

	return item, nil
}

func vfUserAeonCritChance(v ParamsVerifyer, item servicetypes.UserAeonCritChance) (servicetypes.UserAeonCritChance, error) {
	var err error

	item.AeonID, err = v.id(item.AeonID, ts.PfnAeonID)
	if err != nil {
		return servicetypes.UserAeonCritChance{}, err
	}

	item.Luck, err = v.int(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.UserAeonCritChance{}, err
	}

	return item, nil
}

func vfUserCustomCritChance(v ParamsVerifyer, item servicetypes.UserCustomCritChance) (servicetypes.UserCustomCritChance, error) {
	var err error

	item.Luck, err = v.int(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.UserCustomCritChance{}, err
	}

	return item, nil
}

func vfUserOverridesCritChance(v ParamsVerifyer, item servicetypes.UserOverridesCritChance) (servicetypes.UserOverridesCritChance, error) {
	var err error

	item.Luck, err = v.intPtr(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.UserOverridesCritChance{}, err
	}

	return item, nil
}

func vfTargetCritChance(v ParamsVerifyer, item servicetypes.TargetCritChance) (servicetypes.TargetCritChance, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfTargetLookupCritChance)
	if err != nil {
		return servicetypes.TargetCritChance{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfTargetCustomCritChance)
	if err != nil {
		return servicetypes.TargetCritChance{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfTargetOverridesCritChance)
	if err != nil {
		return servicetypes.TargetCritChance{}, err
	}

	item.JinxStacks, err = v.int(item.JinxStacks, ts.PfnJinxStacks)
	if err != nil {
		return servicetypes.TargetCritChance{}, err
	}

	return item, nil
}

func vfTargetLookupCritChance(v ParamsVerifyer, item servicetypes.TargetLookupCritChance) (servicetypes.TargetLookupCritChance, error) {
	var err error

	item.Monster, err = v.objPtr(item.Monster, ts.PfnMonster, vfMonsterLookup)
	if err != nil {
		return servicetypes.TargetLookupCritChance{}, err
	}

	item.Char, err = v.objPtr(item.Char, ts.PfnMonster, vfTargetCharCritChance)
	if err != nil {
		return servicetypes.TargetLookupCritChance{}, err
	}

	item.Aeon, err = v.objPtr(item.Aeon, ts.PfnAeon, vfTargetAeonCritChance)
	if err != nil {
		return servicetypes.TargetLookupCritChance{}, err
	}

	return item, nil
}

func vfTargetCharCritChance(v ParamsVerifyer, item servicetypes.TargetCharCritChance) (servicetypes.TargetCharCritChance, error) {
	var err error

	item.CharID, err = v.id(item.CharID, ts.PfnCharID)
	if err != nil {
		return servicetypes.TargetCharCritChance{}, err
	}

	item.TargetFieldsCritChance, err = vfTargetFieldsCritChance(v, item.TargetFieldsCritChance)
	if err != nil {
		return servicetypes.TargetCharCritChance{}, err
	}

	return item, nil
}

func vfTargetAeonCritChance(v ParamsVerifyer, item servicetypes.TargetAeonCritChance) (servicetypes.TargetAeonCritChance, error) {
	var err error

	item.AeonID, err = v.id(item.AeonID, ts.PfnAeonID)
	if err != nil {
		return servicetypes.TargetAeonCritChance{}, err
	}

	item.TargetFieldsCritChance, err = vfTargetFieldsCritChance(v, item.TargetFieldsCritChance)
	if err != nil {
		return servicetypes.TargetAeonCritChance{}, err
	}

	return item, nil
}

func vfTargetCustomCritChance(v ParamsVerifyer, item servicetypes.TargetCustomCritChance) (servicetypes.TargetCustomCritChance, error) {
	var err error

	item.TargetFieldsCritChance, err = vfTargetFieldsCritChance(v, item.TargetFieldsCritChance)
	if err != nil {
		return servicetypes.TargetCustomCritChance{}, err
	}

	return item, nil
}

func vfTargetFieldsCritChance(v ParamsVerifyer, item servicetypes.TargetFieldsCritChance) (servicetypes.TargetFieldsCritChance, error) {
	var err error

	item.Luck, err = v.int(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.TargetFieldsCritChance{}, err
	}

	return item, nil
}

func vfTargetOverridesCritChance(v ParamsVerifyer, item servicetypes.TargetOverridesCritChance) (servicetypes.TargetOverridesCritChance, error) {
	var err error

	item.Luck, err = v.intPtr(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.TargetOverridesCritChance{}, err
	}

	return item, nil
}
