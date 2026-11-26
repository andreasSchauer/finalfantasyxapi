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

	return params, nil
}

func vfAbilityCritChance(v ParamsVerifyer, item servicetypes.AbilityCritChance, _ ts.FieldName) (servicetypes.AbilityCritChance, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfAbilityLookupCritChance)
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

func vfAbilityLookupCritChance(v ParamsVerifyer, item servicetypes.AbilityLookupCritChance, _ ts.FieldName) (servicetypes.AbilityLookupCritChance, error) {
	var err error

	item.AbilityID, err = v.id(item.AbilityID, ts.PfnAbilityID)
	if err != nil {
		return servicetypes.AbilityLookupCritChance{}, err
	}

	item.Interaction, err = v.intPtr(item.Interaction, ts.PfnInteraction)
	if err != nil {
		return servicetypes.AbilityLookupCritChance{}, err
	}

	return item, nil
}

func vfAbilityCustomCritChance(v ParamsVerifyer, item servicetypes.AbilityCustomCritChance, _ ts.FieldName) (servicetypes.AbilityCustomCritChance, error) {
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

func vfAbilityOverridesCritChance(v ParamsVerifyer, item servicetypes.AbilityOverridesCritChance, _ ts.FieldName) (servicetypes.AbilityOverridesCritChance, error) {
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

func vfUserCritChance(v ParamsVerifyer, item servicetypes.UserCritChance, _ ts.FieldName) (servicetypes.UserCritChance, error) {
	var err error

	item.Monster, err = v.objPtr(item.Monster, ts.PfnMonster, vfUserMonsterCritChance)
	if err != nil {
		return servicetypes.UserCritChance{}, err
	}

	item.Char, err = v.objPtr(item.Char, ts.PfnMonster, vfUserCharCritChance)
	if err != nil {
		return servicetypes.UserCritChance{}, err
	}

	item.Aeon, err = v.objPtr(item.Aeon, ts.PfnAeon, vfUserAeonCritChance)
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

func vfUserMonsterCritChance(v ParamsVerifyer, item servicetypes.UserMonsterCritChance, _ ts.FieldName) (servicetypes.UserMonsterCritChance, error) {
	var err error

	item.MonsterID, err = v.id(item.MonsterID, ts.PfnMonsterID)
	if err != nil {
		return servicetypes.UserMonsterCritChance{}, err
	}

	return item, nil
}

func vfUserCharCritChance(v ParamsVerifyer, item servicetypes.UserCharCritChance, _ ts.FieldName) (servicetypes.UserCharCritChance, error) {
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

func vfUserAeonCritChance(v ParamsVerifyer, item servicetypes.UserAeonCritChance, _ ts.FieldName) (servicetypes.UserAeonCritChance, error) {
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

func vfUserCustomCritChance(v ParamsVerifyer, item servicetypes.UserCustomCritChance, _ ts.FieldName) (servicetypes.UserCustomCritChance, error) {
	var err error

	item.Luck, err = v.int(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.UserCustomCritChance{}, err
	}

	return item, nil
}

func vfUserOverridesCritChance(v ParamsVerifyer, item servicetypes.UserOverridesCritChance, _ ts.FieldName) (servicetypes.UserOverridesCritChance, error) {
	var err error

	item.Luck, err = v.intPtr(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.UserOverridesCritChance{}, err
	}

	return item, nil
}

func vfTargetCritChance(v ParamsVerifyer, item servicetypes.TargetCritChance, _ ts.FieldName) (servicetypes.TargetCritChance, error) {
	var err error

	item.Monster, err = v.objPtr(item.Monster, ts.PfnMonster, vfTargetMonsterCritChance)
	if err != nil {
		return servicetypes.TargetCritChance{}, err
	}

	item.Char, err = v.objPtr(item.Char, ts.PfnChar, vfTargetCharCritChance)
	if err != nil {
		return servicetypes.TargetCritChance{}, err
	}

	item.Aeon, err = v.objPtr(item.Aeon, ts.PfnAeon, vfTargetAeonCritChance)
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

func vfTargetMonsterCritChance(v ParamsVerifyer, item servicetypes.TargetMonsterCritChance, _ ts.FieldName) (servicetypes.TargetMonsterCritChance, error) {
	var err error

	item.MonsterID, err = v.id(item.MonsterID, ts.PfnMonsterID)
	if err != nil {
		return servicetypes.TargetMonsterCritChance{}, err
	}

	return item, nil
}

func vfTargetCharCritChance(v ParamsVerifyer, item servicetypes.TargetCharCritChance, _ ts.FieldName) (servicetypes.TargetCharCritChance, error) {
	var err error

	item.CharID, err = v.id(item.CharID, ts.PfnCharID)
	if err != nil {
		return servicetypes.TargetCharCritChance{}, err
	}

	return item, nil
}

func vfTargetAeonCritChance(v ParamsVerifyer, item servicetypes.TargetAeonCritChance, _ ts.FieldName) (servicetypes.TargetAeonCritChance, error) {
	var err error

	item.AeonID, err = v.id(item.AeonID, ts.PfnAeonID)
	if err != nil {
		return servicetypes.TargetAeonCritChance{}, err
	}

	return item, nil
}

func vfTargetCustomCritChance(v ParamsVerifyer, item servicetypes.TargetCustomCritChance, _ ts.FieldName) (servicetypes.TargetCustomCritChance, error) {
	var err error

	item.Luck, err = v.int(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.TargetCustomCritChance{}, err
	}

	return item, nil
}

func vfTargetOverridesCritChance(v ParamsVerifyer, item servicetypes.TargetOverridesCritChance, _ ts.FieldName) (servicetypes.TargetOverridesCritChance, error) {
	var err error

	item.Luck, err = v.intPtr(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.TargetOverridesCritChance{}, err
	}

	return item, nil
}
