package serviceverify

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
)

func HitChanceParams(v ParamsVerifyer, params servicetypes.HitChanceParams) (servicetypes.HitChanceParams, error) {
	var err error

	params.Ability, err = v.obj(params.Ability, ts.PfnAbility, vfAbilityHitChance)
	if err != nil {
		return servicetypes.HitChanceParams{}, err
	}

	params.User, err = v.obj(params.User, ts.PfnUser, vfUserHitChance)
	if err != nil {
		return servicetypes.HitChanceParams{}, err
	}

	params.Target, err = v.obj(params.Target, ts.PfnTarget, vfTargetHitChance)
	if err != nil {
		return servicetypes.HitChanceParams{}, err
	}

	params.IgnRestrictions, err = v.bool(params.IgnRestrictions, ts.PfnIgnRestrictions)
	if err != nil {
		return servicetypes.HitChanceParams{}, err
	}

	params.IgnImmunities, err = v.bool(params.IgnImmunities, ts.PfnIgnImmunities)
	if err != nil {
		return servicetypes.HitChanceParams{}, err
	}

	return params, nil
}

func vfAbilityHitChance(v ParamsVerifyer, item servicetypes.AbilityHitChance) (servicetypes.AbilityHitChance, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfAbilityLookup)
	if err != nil {
		return servicetypes.AbilityHitChance{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfAbilityCustomHitChance)
	if err != nil {
		return servicetypes.AbilityHitChance{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfAbilityOverridesHitChance)
	if err != nil {
		return servicetypes.AbilityHitChance{}, err
	}

	return item, nil
}

func vfAbilityCustomHitChance(v ParamsVerifyer, item servicetypes.AbilityCustomHitChance) (servicetypes.AbilityCustomHitChance, error) {
	var err error

	item.UseWpnProps, err = v.bool(item.UseWpnProps, ts.PfnUseWpnProps)
	if err != nil {
		return servicetypes.AbilityCustomHitChance{}, err
	}

	item.Range, err = v.int(item.Range, ts.PfnRange)
	if err != nil {
		return servicetypes.AbilityCustomHitChance{}, err
	}

	item.AccSource, err = v.enum(item.AccSource, ts.PfnAccSource)
	if err != nil {
		return servicetypes.AbilityCustomHitChance{}, err
	}

	item.HitRate, err = v.int(item.HitRate, ts.PfnHitRate)
	if err != nil {
		return servicetypes.AbilityCustomHitChance{}, err
	}

	item.AccModifier, err = v.float(item.AccModifier, ts.PfnAccModifier)
	if err != nil {
		return servicetypes.AbilityCustomHitChance{}, err
	}

	item.Darkable, err = v.bool(item.Darkable, ts.PfnDarkable)
	if err != nil {
		return servicetypes.AbilityCustomHitChance{}, err
	}

	item.Reflectable, err = v.bool(item.Reflectable, ts.PfnReflectable)
	if err != nil {
		return servicetypes.AbilityCustomHitChance{}, err
	}

	return item, nil
}

func vfAbilityOverridesHitChance(v ParamsVerifyer, item servicetypes.AbilityOverridesHitChance) (servicetypes.AbilityOverridesHitChance, error) {
	var err error

	item.UseWpnProps, err = v.boolPtr(item.UseWpnProps, ts.PfnUseWpnProps)
	if err != nil {
		return servicetypes.AbilityOverridesHitChance{}, err
	}

	item.Range, err = v.intPtr(item.Range, ts.PfnRange)
	if err != nil {
		return servicetypes.AbilityOverridesHitChance{}, err
	}

	item.AccSource, err = v.enumPtr(item.AccSource, ts.PfnAccSource)
	if err != nil {
		return servicetypes.AbilityOverridesHitChance{}, err
	}

	item.HitRate, err = v.intPtr(item.HitRate, ts.PfnHitRate)
	if err != nil {
		return servicetypes.AbilityOverridesHitChance{}, err
	}

	item.AccModifier, err = v.floatPtr(item.AccModifier, ts.PfnAccModifier)
	if err != nil {
		return servicetypes.AbilityOverridesHitChance{}, err
	}

	item.Darkable, err = v.boolPtr(item.Darkable, ts.PfnDarkable)
	if err != nil {
		return servicetypes.AbilityOverridesHitChance{}, err
	}

	item.Reflectable, err = v.boolPtr(item.Reflectable, ts.PfnReflectable)
	if err != nil {
		return servicetypes.AbilityOverridesHitChance{}, err
	}

	return item, nil
}

func vfUserHitChance(v ParamsVerifyer, item servicetypes.UserHitChance) (servicetypes.UserHitChance, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfUserLookupHitChance)
	if err != nil {
		return servicetypes.UserHitChance{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfUserCustomHitChance)
	if err != nil {
		return servicetypes.UserHitChance{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfUserOverridesHitChance)
	if err != nil {
		return servicetypes.UserHitChance{}, err
	}

	item.Statuses, err = v.objPtr(item.Statuses, ts.PfnStatuses, vfUserStatusesHitChance)
	if err != nil {
		return servicetypes.UserHitChance{}, err
	}

	item.AimStacks, err = v.int(item.AimStacks, ts.PfnAimStacks)
	if err != nil {
		return servicetypes.UserHitChance{}, err
	}

	item.LuckStacks, err = v.int(item.LuckStacks, ts.PfnLuckStacks)
	if err != nil {
		return servicetypes.UserHitChance{}, err
	}
	
	return item, nil
}

func vfUserStatusesHitChance(v ParamsVerifyer, item servicetypes.UserStatusesHitChance) (servicetypes.UserStatusesHitChance, error) {
	var err error

	item.Darkness, err = v.bool(item.Darkness, ts.PfnDarkness)
	if err != nil {
		return servicetypes.UserStatusesHitChance{}, err
	}
	
	return item, nil
}

func vfUserLookupHitChance(v ParamsVerifyer, item servicetypes.UserLookupHitChance) (servicetypes.UserLookupHitChance, error) {
	var err error

	item.Monster, err = v.objPtr(item.Monster, ts.PfnMonster, vfMonsterLookupDynStats)
	if err != nil {
		return servicetypes.UserLookupHitChance{}, err
	}

	item.Char, err = v.objPtr(item.Char, ts.PfnMonster, vfUserCharHitChance)
	if err != nil {
		return servicetypes.UserLookupHitChance{}, err
	}

	item.Aeon, err = v.objPtr(item.Aeon, ts.PfnAeon, vfUserAeonHitChance)
	if err != nil {
		return servicetypes.UserLookupHitChance{}, err
	}

	return item, nil
}

func vfUserCharHitChance(v ParamsVerifyer, item servicetypes.UserCharHitChance) (servicetypes.UserCharHitChance, error) {
	var err error

	item.CharID, err = v.id(item.CharID, ts.PfnCharID)
	if err != nil {
		return servicetypes.UserCharHitChance{}, err
	}

	item.UserFieldsHitChance, err = vfUserFieldsHitChance(v, item.UserFieldsHitChance)
	if err != nil {
		return servicetypes.UserCharHitChance{}, err
	}

	return item, nil
}

func vfUserAeonHitChance(v ParamsVerifyer, item servicetypes.UserAeonHitChance) (servicetypes.UserAeonHitChance, error) {
	var err error

	item.AeonID, err = v.id(item.AeonID, ts.PfnAeonID)
	if err != nil {
		return servicetypes.UserAeonHitChance{}, err
	}

	item.UserFieldsHitChance, err = vfUserFieldsHitChance(v, item.UserFieldsHitChance)
	if err != nil {
		return servicetypes.UserAeonHitChance{}, err
	}

	return item, nil
}

func vfUserCustomHitChance(v ParamsVerifyer, item servicetypes.UserCustomHitChance) (servicetypes.UserCustomHitChance, error) {
	var err error

	item.WpnRange, err = v.int(item.WpnRange, ts.PfnWpnRange)
	if err != nil {
		return servicetypes.UserCustomHitChance{}, err
	}

	item.Distance, err = v.int(item.Distance, ts.PfnDistance)
	if err != nil {
		return servicetypes.UserCustomHitChance{}, err
	}

	item.UserFieldsHitChance, err = vfUserFieldsHitChance(v, item.UserFieldsHitChance)
	if err != nil {
		return servicetypes.UserCustomHitChance{}, err
	}

	return item, nil
}

func vfUserFieldsHitChance(v ParamsVerifyer, item servicetypes.UserFieldsHitChance) (servicetypes.UserFieldsHitChance, error) {
	var err error

	item.Luck, err = v.int(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.UserFieldsHitChance{}, err
	}

	item.Accuracy, err = v.int(item.Accuracy, ts.PfnAccuracy)
	if err != nil {
		return servicetypes.UserFieldsHitChance{}, err
	}

	return item, nil
}

func vfUserOverridesHitChance(v ParamsVerifyer, item servicetypes.UserOverridesHitChance) (servicetypes.UserOverridesHitChance, error) {
	var err error

	item.WpnRange, err = v.intPtr(item.WpnRange, ts.PfnWpnRange)
	if err != nil {
		return servicetypes.UserOverridesHitChance{}, err
	}

	item.Distance, err = v.intPtr(item.Distance, ts.PfnDistance)
	if err != nil {
		return servicetypes.UserOverridesHitChance{}, err
	}

	item.Luck, err = v.intPtr(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.UserOverridesHitChance{}, err
	}

	item.Accuracy, err = v.intPtr(item.Accuracy, ts.PfnAccuracy)
	if err != nil {
		return servicetypes.UserOverridesHitChance{}, err
	}

	return item, nil
}

func vfTargetHitChance(v ParamsVerifyer, item servicetypes.TargetHitChance) (servicetypes.TargetHitChance, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfTargetLookupHitChance)
	if err != nil {
		return servicetypes.TargetHitChance{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfTargetCustomHitChance)
	if err != nil {
		return servicetypes.TargetHitChance{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfTargetOverridesHitChance)
	if err != nil {
		return servicetypes.TargetHitChance{}, err
	}

	item.Statuses, err = v.objPtr(item.Statuses, ts.PfnStatuses, vfTargetStatusesHitChance)
	if err != nil {
		return servicetypes.TargetHitChance{}, err
	}

	item.ReflexStacks, err = v.int(item.ReflexStacks, ts.PfnReflexStacks)
	if err != nil {
		return servicetypes.TargetHitChance{}, err
	}

	item.JinxStacks, err = v.int(item.JinxStacks, ts.PfnJinxStacks)
	if err != nil {
		return servicetypes.TargetHitChance{}, err
	}
	
	return item, nil
}


func vfTargetStatusesHitChance(v ParamsVerifyer, item servicetypes.TargetStatusesHitChance) (servicetypes.TargetStatusesHitChance, error) {
	var err error

	item.Reflect, err = v.bool(item.Reflect, ts.PfnReflect)
	if err != nil {
		return servicetypes.TargetStatusesHitChance{}, err
	}

	item.Sleep, err = v.bool(item.Sleep, ts.PfnSleep)
	if err != nil {
		return servicetypes.TargetStatusesHitChance{}, err
	}
	
	return item, nil
}

func vfTargetLookupHitChance(v ParamsVerifyer, item servicetypes.TargetLookupHitChance) (servicetypes.TargetLookupHitChance, error) {
	var err error

	item.Monster, err = v.objPtr(item.Monster, ts.PfnMonster, vfMonsterLookupDynStats)
	if err != nil {
		return servicetypes.TargetLookupHitChance{}, err
	}

	item.Char, err = v.objPtr(item.Char, ts.PfnMonster, vfTargetCharHitChance)
	if err != nil {
		return servicetypes.TargetLookupHitChance{}, err
	}

	item.Aeon, err = v.objPtr(item.Aeon, ts.PfnAeon, vfTargetAeonHitChance)
	if err != nil {
		return servicetypes.TargetLookupHitChance{}, err
	}

	return item, nil
}

func vfTargetCharHitChance(v ParamsVerifyer, item servicetypes.TargetCharHitChance) (servicetypes.TargetCharHitChance, error) {
	var err error

	item.CharID, err = v.id(item.CharID, ts.PfnCharID)
	if err != nil {
		return servicetypes.TargetCharHitChance{}, err
	}

	item.TargetFieldsHitChance, err = vfTargetFieldsHitChance(v, item.TargetFieldsHitChance)
	if err != nil {
		return servicetypes.TargetCharHitChance{}, err
	}

	return item, nil
}

func vfTargetAeonHitChance(v ParamsVerifyer, item servicetypes.TargetAeonHitChance) (servicetypes.TargetAeonHitChance, error) {
	var err error

	item.AeonID, err = v.id(item.AeonID, ts.PfnAeonID)
	if err != nil {
		return servicetypes.TargetAeonHitChance{}, err
	}

	item.TargetFieldsHitChance, err = vfTargetFieldsHitChance(v, item.TargetFieldsHitChance)
	if err != nil {
		return servicetypes.TargetAeonHitChance{}, err
	}

	return item, nil
}

func vfTargetCustomHitChance(v ParamsVerifyer, item servicetypes.TargetCustomHitChance) (servicetypes.TargetCustomHitChance, error) {
	var err error

	item.Distance, err = v.int(item.Distance, ts.PfnDistance)
	if err != nil {
		return servicetypes.TargetCustomHitChance{}, err
	}

	item.EvadeAndCounter, err = v.bool(item.EvadeAndCounter, ts.PfnEvadeAndCounter)
	if err != nil {
		return servicetypes.TargetCustomHitChance{}, err
	}

	item.TargetFieldsHitChance, err = vfTargetFieldsHitChance(v, item.TargetFieldsHitChance)
	if err != nil {
		return servicetypes.TargetCustomHitChance{}, err
	}

	return item, nil
}

func vfTargetFieldsHitChance(v ParamsVerifyer, item servicetypes.TargetFieldsHitChance) (servicetypes.TargetFieldsHitChance, error) {
	var err error

	item.Luck, err = v.int(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.TargetFieldsHitChance{}, err
	}

	item.Evasion, err = v.int(item.Evasion, ts.PfnEvasion)
	if err != nil {
		return servicetypes.TargetFieldsHitChance{}, err
	}

	return item, nil
}

func vfTargetOverridesHitChance(v ParamsVerifyer, item servicetypes.TargetOverridesHitChance) (servicetypes.TargetOverridesHitChance, error) {
	var err error

	item.Distance, err = v.intPtr(item.Distance, ts.PfnDistance)
	if err != nil {
		return servicetypes.TargetOverridesHitChance{}, err
	}

	item.EvadeAndCounter, err = v.boolPtr(item.EvadeAndCounter, ts.PfnEvadeAndCounter)
	if err != nil {
		return servicetypes.TargetOverridesHitChance{}, err
	}

	item.Luck, err = v.intPtr(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.TargetOverridesHitChance{}, err
	}

	item.Evasion, err = v.intPtr(item.Evasion, ts.PfnEvasion)
	if err != nil {
		return servicetypes.TargetOverridesHitChance{}, err
	}

	return item, nil
}
