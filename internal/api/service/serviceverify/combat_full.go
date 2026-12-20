package serviceverify

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
)

func CombatFullParams(v ParamsVerifyer, params servicetypes.CombatFullParams) (servicetypes.CombatFullParams, error) {
	var err error

	params.Ability, err = v.obj(params.Ability, ts.PfnAbility, vfAbilityCombatFull)
	if err != nil {
		return servicetypes.CombatFullParams{}, err
	}

	params.User, err = v.obj(params.User, ts.PfnUser, vfUserCombatFull)
	if err != nil {
		return servicetypes.CombatFullParams{}, err
	}

	params.Target, err = v.obj(params.Target, ts.PfnTarget, vfTargetCombatFull)
	if err != nil {
		return servicetypes.CombatFullParams{}, err
	}

	params.RmvDmgCap, err = v.bool(params.RmvDmgCap, ts.PfnRmvDmgCap)
	if err != nil {
		return servicetypes.CombatFullParams{}, err
	}

	params.IgnRestrictions, err = v.bool(params.IgnRestrictions, ts.PfnIgnRestrictions)
	if err != nil {
		return servicetypes.CombatFullParams{}, err
	}

	params.IgnImmunities, err = v.bool(params.IgnImmunities, ts.PfnIgnImmunities)
	if err != nil {
		return servicetypes.CombatFullParams{}, err
	}

	return params, nil
}

func vfAbilityCombatFull(v ParamsVerifyer, item servicetypes.AbilityCombatFull) (servicetypes.AbilityCombatFull, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfAbilityLookup)
	if err != nil {
		return servicetypes.AbilityCombatFull{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfAbilityCustomCombatFull)
	if err != nil {
		return servicetypes.AbilityCombatFull{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfAbilityOverridesCombatFull)
	if err != nil {
		return servicetypes.AbilityCombatFull{}, err
	}

	item.ODTimeLeft, err = v.float(item.ODTimeLeft, ts.PfnODTimeLeft)
	if err != nil {
		return servicetypes.AbilityCombatFull{}, err
	}

	return item, nil
}

func vfAbilityCustomCombatFull(v ParamsVerifyer, item servicetypes.AbilityCustomCombatFull) (servicetypes.AbilityCustomCombatFull, error) {
	var err error

	item.UseWpnProps, err = v.bool(item.UseWpnProps, ts.PfnUseWpnProps)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.Range, err = v.int(item.Range, ts.PfnRange)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.AccSource, err = v.enum(item.AccSource, ts.PfnAccSource)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.HitRate, err = v.int(item.HitRate, ts.PfnHitRate)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.AccModifier, err = v.float(item.AccModifier, ts.PfnAccModifier)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.AttackType, err = v.enum(item.AttackType, ts.PfnAttackType)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.DamageType, err = v.enum(item.DamageType, ts.PfnDamageType)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.HPDamage, err = v.objPtr(item.HPDamage, ts.PfnHPDamage, vfClassDamage)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.MPDamage, err = v.objPtr(item.MPDamage, ts.PfnMPDamage, vfClassDamage)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.CTBDamage, err = v.objPtr(item.CTBDamage, ts.PfnCTBDamage, vfClassDamage)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.Critical, err = v.enum(item.Critical, ts.PfnCritical)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.CriticalPlusVal, err = v.int(item.CriticalPlusVal, ts.PfnCriticalPlusVal)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.IsPiercing, err = v.bool(item.IsPiercing, ts.PfnIsPiercing)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.BreakDmgLimit, err = v.enumPtr(item.BreakDmgLimit, ts.PfnBreakDmgLimit)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.ElementID, err = v.idPtr(item.ElementID, ts.PfnElementID)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.Darkable, err = v.bool(item.Darkable, ts.PfnDarkable)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.Reflectable, err = v.bool(item.Reflectable, ts.PfnReflectable)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.HitAmount, err = v.int(item.HitAmount, ts.PfnHitAmount)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.ODTimeMax, err = v.floatPtr(item.ODTimeMax, ts.PfnODTimeMax)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	item.InflictedStatuses, err = v.array(item.InflictedStatuses, ts.PfnInflictedStatuses, vfInflictedStatus)
	if err != nil {
		return servicetypes.AbilityCustomCombatFull{}, err
	}

	return item, nil
}

func vfAbilityOverridesCombatFull(v ParamsVerifyer, item servicetypes.AbilityOverridesCombatFull) (servicetypes.AbilityOverridesCombatFull, error) {
	var err error

	item.UseWpnProps, err = v.boolPtr(item.UseWpnProps, ts.PfnUseWpnProps)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.Range, err = v.intPtr(item.Range, ts.PfnRange)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.AccSource, err = v.enumPtr(item.AccSource, ts.PfnAccSource)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.HitRate, err = v.intPtr(item.HitRate, ts.PfnHitRate)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.AccModifier, err = v.floatPtr(item.AccModifier, ts.PfnAccModifier)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.AttackType, err = v.enumPtr(item.AttackType, ts.PfnAttackType)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.DamageType, err = v.enumPtr(item.DamageType, ts.PfnDamageType)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.HPDamage, err = v.objPtr(item.HPDamage, ts.PfnHPDamage, vfClassDamage)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.MPDamage, err = v.objPtr(item.MPDamage, ts.PfnMPDamage, vfClassDamage)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.CTBDamage, err = v.objPtr(item.CTBDamage, ts.PfnCTBDamage, vfClassDamage)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.Critical, err = v.enumPtr(item.Critical, ts.PfnCritical)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.CriticalPlusVal, err = v.intPtr(item.CriticalPlusVal, ts.PfnCriticalPlusVal)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.IsPiercing, err = v.boolPtr(item.IsPiercing, ts.PfnIsPiercing)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.BreakDmgLimit, err = v.enumPtr(item.BreakDmgLimit, ts.PfnBreakDmgLimit)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.ElementID, err = v.idPtr(item.ElementID, ts.PfnElementID)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.Darkable, err = v.boolPtr(item.Darkable, ts.PfnDarkable)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.Reflectable, err = v.boolPtr(item.Reflectable, ts.PfnReflectable)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.HitAmount, err = v.intPtr(item.HitAmount, ts.PfnHitAmount)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.ODTimeMax, err = v.floatPtr(item.ODTimeMax, ts.PfnODTimeMax)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	item.InflictedStatuses, err = v.array(item.InflictedStatuses, ts.PfnInflictedStatuses, vfInflictedStatus)
	if err != nil {
		return servicetypes.AbilityOverridesCombatFull{}, err
	}

	return item, nil
}

func vfUserCombatFull(v ParamsVerifyer, item servicetypes.UserCombatFull) (servicetypes.UserCombatFull, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfUserLookupCombatFull)
	if err != nil {
		return servicetypes.UserCombatFull{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfUserCustomCombatFull)
	if err != nil {
		return servicetypes.UserCombatFull{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfUserOverridesCombatFull)
	if err != nil {
		return servicetypes.UserCombatFull{}, err
	}

	item.Statuses, err = v.objPtr(item.Statuses, ts.PfnStatuses, vfUserStatusesCombatFull)
	if err != nil {
		return servicetypes.UserCombatFull{}, err
	}

	item.CurrentHP, err = v.int(item.CurrentHP, ts.PfnCurrentHP)
	if err != nil {
		return servicetypes.UserCombatFull{}, err
	}

	item.CurrentMP, err = v.int(item.CurrentMP, ts.PfnCurrentMP)
	if err != nil {
		return servicetypes.UserCombatFull{}, err
	}

	item.CheerStacks, err = v.int(item.CheerStacks, ts.PfnCheerStacks)
	if err != nil {
		return servicetypes.UserCombatFull{}, err
	}

	item.FocusStacks, err = v.int(item.FocusStacks, ts.PfnFocusStacks)
	if err != nil {
		return servicetypes.UserCombatFull{}, err
	}

	item.AimStacks, err = v.int(item.AimStacks, ts.PfnAimStacks)
	if err != nil {
		return servicetypes.UserCombatFull{}, err
	}

	item.LuckStacks, err = v.int(item.LuckStacks, ts.PfnLuckStacks)
	if err != nil {
		return servicetypes.UserCombatFull{}, err
	}

	item.CriticalPlusVal, err = v.int(item.CriticalPlusVal, ts.PfnCriticalPlusVal)
	if err != nil {
		return servicetypes.UserCombatFull{}, err
	}

	return item, nil
}

func vfUserStatusesCombatFull(v ParamsVerifyer, item servicetypes.UserStatusesCombatFull) (servicetypes.UserStatusesCombatFull, error) {
	var err error

	item.Berserk, err = v.bool(item.Berserk, ts.PfnBerserk)
	if err != nil {
		return servicetypes.UserStatusesCombatFull{}, err
	}

	item.PowerBreak, err = v.bool(item.PowerBreak, ts.PfnPowerBreak)
	if err != nil {
		return servicetypes.UserStatusesCombatFull{}, err
	}

	item.MagicBreak, err = v.bool(item.MagicBreak, ts.PfnMagicBreak)
	if err != nil {
		return servicetypes.UserStatusesCombatFull{}, err
	}

	item.Darkness, err = v.bool(item.Darkness, ts.PfnDarkness)
	if err != nil {
		return servicetypes.UserStatusesCombatFull{}, err
	}

	return item, nil
}

func vfUserLookupCombatFull(v ParamsVerifyer, item servicetypes.UserLookupCombatFull) (servicetypes.UserLookupCombatFull, error) {
	var err error

	item.Monster, err = v.objPtr(item.Monster, ts.PfnMonster, vfMonsterLookupDynFull)
	if err != nil {
		return servicetypes.UserLookupCombatFull{}, err
	}

	item.Char, err = v.objPtr(item.Char, ts.PfnMonster, vfUserCharCombatFull)
	if err != nil {
		return servicetypes.UserLookupCombatFull{}, err
	}

	item.Aeon, err = v.objPtr(item.Aeon, ts.PfnAeon, vfUserAeonCombatFull)
	if err != nil {
		return servicetypes.UserLookupCombatFull{}, err
	}

	return item, nil
}

func vfUserCharCombatFull(v ParamsVerifyer, item servicetypes.UserCharCombatFull) (servicetypes.UserCharCombatFull, error) {
	var err error

	item.CharID, err = v.id(item.CharID, ts.PfnCharID)
	if err != nil {
		return servicetypes.UserCharCombatFull{}, err
	}

	item.UserFieldsCombatFull, err = vfUserFieldsCombatFull(v, item.UserFieldsCombatFull)
	if err != nil {
		return servicetypes.UserCharCombatFull{}, err
	}

	item.QuartetOf9, err = v.bool(item.QuartetOf9, ts.PfnQuartetOf9)
	if err != nil {
		return servicetypes.UserCharCombatFull{}, err
	}

	item.ClstlWpn, err = v.bool(item.ClstlWpn, ts.PfnClstlWpn)
	if err != nil {
		return servicetypes.UserCharCombatFull{}, err
	}

	item.BombWpn, err = v.bool(item.BombWpn, ts.PfnBombWpn)
	if err != nil {
		return servicetypes.UserCharCombatFull{}, err
	}

	item.AutoAbilities, err = v.idArray(item.AutoAbilities, ts.PfnAutoAbilities)
	if err != nil {
		return servicetypes.UserCharCombatFull{}, err
	}

	return item, nil
}

func vfUserAeonCombatFull(v ParamsVerifyer, item servicetypes.UserAeonCombatFull) (servicetypes.UserAeonCombatFull, error) {
	var err error

	item.AeonID, err = v.id(item.AeonID, ts.PfnAeonID)
	if err != nil {
		return servicetypes.UserAeonCombatFull{}, err
	}

	item.UserFieldsCombatFull, err = vfUserFieldsCombatFull(v, item.UserFieldsCombatFull)
	if err != nil {
		return servicetypes.UserAeonCombatFull{}, err
	}

	return item, nil
}

func vfUserCustomCombatFull(v ParamsVerifyer, item servicetypes.UserCustomCombatFull) (servicetypes.UserCustomCombatFull, error) {
	var err error

	item.UserFieldsCombatFull, err = vfUserFieldsCombatFull(v, item.UserFieldsCombatFull)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	item.StrengthPlus, err = v.int(item.StrengthPlus, ts.PfnStrengthPlus)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	item.MagicPlus, err = v.int(item.MagicPlus, ts.PfnMagicPlus)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	item.BreakDmgLimit, err = v.bool(item.BreakDmgLimit, ts.PfnBreakDmgLimit)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	item.Alchemy, err = v.bool(item.Alchemy, ts.PfnAlchemy)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	item.MagicBooster, err = v.bool(item.MagicBooster, ts.PfnMagicBooster)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	item.QuartetOf9, err = v.bool(item.QuartetOf9, ts.PfnQuartetOf9)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	item.WpnFormula, err = v.enum(item.WpnFormula, ts.PfnWpnFormula)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	item.WpnDmgConst, err = v.int(item.WpnDmgConst, ts.PfnWpnDmgConst)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	item.WpnRange, err = v.int(item.WpnRange, ts.PfnWpnRange)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	item.Distance, err = v.int(item.Distance, ts.PfnDistance)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	item.OnHitElements, err = v.idArray(item.OnHitElements, ts.PfnOnHitElements)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	item.Properties, err = v.idArray(item.Properties, ts.PfnProperties)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	item.OnHitStatuses, err = v.array(item.OnHitStatuses, ts.PfnOnHitStatuses, vfInflictedStatus)
	if err != nil {
		return servicetypes.UserCustomCombatFull{}, err
	}

	return item, nil
}

func vfUserFieldsCombatFull(v ParamsVerifyer, item servicetypes.UserFieldsCombatFull) (servicetypes.UserFieldsCombatFull, error) {
	var err error

	item.MaxHP, err = v.int(item.MaxHP, ts.PfnMaxHP)
	if err != nil {
		return servicetypes.UserFieldsCombatFull{}, err
	}

	item.MaxMP, err = v.int(item.MaxMP, ts.PfnMaxMP)
	if err != nil {
		return servicetypes.UserFieldsCombatFull{}, err
	}

	item.Strength, err = v.int(item.Strength, ts.PfnStrength)
	if err != nil {
		return servicetypes.UserFieldsCombatFull{}, err
	}

	item.Magic, err = v.int(item.Magic, ts.PfnMagic)
	if err != nil {
		return servicetypes.UserFieldsCombatFull{}, err
	}

	item.Luck, err = v.int(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.UserFieldsCombatFull{}, err
	}

	item.Accuracy, err = v.int(item.Accuracy, ts.PfnAccuracy)
	if err != nil {
		return servicetypes.UserFieldsCombatFull{}, err
	}

	return item, nil
}

func vfUserOverridesCombatFull(v ParamsVerifyer, item servicetypes.UserOverridesCombatFull) (servicetypes.UserOverridesCombatFull, error) {
	var err error

	item.MaxHP, err = v.intPtr(item.MaxHP, ts.PfnMaxHP)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.MaxMP, err = v.intPtr(item.MaxMP, ts.PfnMaxMP)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.Strength, err = v.intPtr(item.Strength, ts.PfnStrength)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.Magic, err = v.intPtr(item.Magic, ts.PfnMagic)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.Luck, err = v.intPtr(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.Accuracy, err = v.intPtr(item.Accuracy, ts.PfnAccuracy)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.StrengthPlus, err = v.intPtr(item.StrengthPlus, ts.PfnStrengthPlus)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.MagicPlus, err = v.intPtr(item.MagicPlus, ts.PfnMagicPlus)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.Distance, err = v.intPtr(item.Distance, ts.PfnDistance)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.BreakDmgLimit, err = v.boolPtr(item.BreakDmgLimit, ts.PfnBreakDmgLimit)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.Alchemy, err = v.boolPtr(item.Alchemy, ts.PfnAlchemy)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.MagicBooster, err = v.boolPtr(item.MagicBooster, ts.PfnMagicBooster)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.QuartetOf9, err = v.boolPtr(item.QuartetOf9, ts.PfnQuartetOf9)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.WpnDmgConst, err = v.intPtr(item.WpnDmgConst, ts.PfnWpnDmgConst)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.WpnFormula, err = v.enumPtr(item.WpnFormula, ts.PfnWpnFormula)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.WpnRange, err = v.intPtr(item.WpnRange, ts.PfnWpnRange)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.OnHitStatuses, err = v.array(item.OnHitStatuses, ts.PfnOnHitStatuses, vfInflictedStatus)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.OnHitElements, err = v.idArray(item.OnHitElements, ts.PfnOnHitElements)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	item.Properties, err = v.idArray(item.Properties, ts.PfnProperties)
	if err != nil {
		return servicetypes.UserOverridesCombatFull{}, err
	}

	return item, nil
}

func vfTargetCombatFull(v ParamsVerifyer, item servicetypes.TargetCombatFull) (servicetypes.TargetCombatFull, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfTargetLookupCombatFull)
	if err != nil {
		return servicetypes.TargetCombatFull{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfTargetCustomCombatFull)
	if err != nil {
		return servicetypes.TargetCombatFull{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfTargetOverridesCombatFull)
	if err != nil {
		return servicetypes.TargetCombatFull{}, err
	}

	item.CurrentHP, err = v.int(item.CurrentHP, ts.PfnCurrentHP)
	if err != nil {
		return servicetypes.TargetCombatFull{}, err
	}

	item.CurrentMP, err = v.int(item.CurrentMP, ts.PfnCurrentMP)
	if err != nil {
		return servicetypes.TargetCombatFull{}, err
	}

	item.CurrentTick, err = v.intPtr(item.CurrentTick, ts.PfnCurrentTick)
	if err != nil {
		return servicetypes.TargetCombatFull{}, err
	}

	item.CheerStacks, err = v.int(item.CheerStacks, ts.PfnCheerStacks)
	if err != nil {
		return servicetypes.TargetCombatFull{}, err
	}

	item.FocusStacks, err = v.int(item.FocusStacks, ts.PfnFocusStacks)
	if err != nil {
		return servicetypes.TargetCombatFull{}, err
	}

	item.ReflexStacks, err = v.int(item.ReflexStacks, ts.PfnReflexStacks)
	if err != nil {
		return servicetypes.TargetCombatFull{}, err
	}

	item.JinxStacks, err = v.int(item.JinxStacks, ts.PfnJinxStacks)
	if err != nil {
		return servicetypes.TargetCombatFull{}, err
	}

	item.Statuses, err = v.objPtr(item.Statuses, ts.PfnStatuses, vfTargetStatusesCombatFull)
	if err != nil {
		return servicetypes.TargetCombatFull{}, err
	}

	return item, nil
}


func vfTargetLookupCombatFull(v ParamsVerifyer, item servicetypes.TargetLookupCombatFull) (servicetypes.TargetLookupCombatFull, error) {
	var err error

	item.Monster, err = v.objPtr(item.Monster, ts.PfnMonster, vfMonsterLookupDynFull)
	if err != nil {
		return servicetypes.TargetLookupCombatFull{}, err
	}

	item.Char, err = v.objPtr(item.Char, ts.PfnMonster, vfTargetCharCombatFull)
	if err != nil {
		return servicetypes.TargetLookupCombatFull{}, err
	}

	item.Aeon, err = v.objPtr(item.Aeon, ts.PfnAeon, vfTargetAeonCombatFull)
	if err != nil {
		return servicetypes.TargetLookupCombatFull{}, err
	}

	return item, nil
}

func vfTargetCharCombatFull(v ParamsVerifyer, item servicetypes.TargetCharCombatFull) (servicetypes.TargetCharCombatFull, error) {
	var err error

	item.CharID, err = v.id(item.CharID, ts.PfnCharID)
	if err != nil {
		return servicetypes.TargetCharCombatFull{}, err
	}

	item.TargetFieldsCombatFull, err = vfTargetFieldsCombatFull(v, item.TargetFieldsCombatFull)
	if err != nil {
		return servicetypes.TargetCharCombatFull{}, err
	}

	item.AutoAbilities, err = v.idArray(item.AutoAbilities, ts.PfnAutoAbilities)
	if err != nil {
		return servicetypes.TargetCharCombatFull{}, err
	}

	return item, nil
}

func vfTargetAeonCombatFull(v ParamsVerifyer, item servicetypes.TargetAeonCombatFull) (servicetypes.TargetAeonCombatFull, error) {
	var err error

	item.AeonID, err = v.id(item.AeonID, ts.PfnAeonID)
	if err != nil {
		return servicetypes.TargetAeonCombatFull{}, err
	}

	item.TargetFieldsCombatFull, err = vfTargetFieldsCombatFull(v, item.TargetFieldsCombatFull)
	if err != nil {
		return servicetypes.TargetAeonCombatFull{}, err
	}

	return item, nil
}

func vfTargetCustomCombatFull(v ParamsVerifyer, item servicetypes.TargetCustomCombatFull) (servicetypes.TargetCustomCombatFull, error) {
	var err error

	item.TargetFieldsCombatFull, err = vfTargetFieldsCombatFull(v, item.TargetFieldsCombatFull)
	if err != nil {
		return servicetypes.TargetCustomCombatFull{}, err
	}

	item.DefensePlus, err = v.int(item.DefensePlus, ts.PfnDefensePlus)
	if err != nil {
		return servicetypes.TargetCustomCombatFull{}, err
	}

	item.MagDefPlus, err = v.int(item.MagDefPlus, ts.PfnMagDefPlus)
	if err != nil {
		return servicetypes.TargetCustomCombatFull{}, err
	}

	item.Distance, err = v.int(item.Distance, ts.PfnDistance)
	if err != nil {
		return servicetypes.TargetCustomCombatFull{}, err
	}

	item.EvadeAndCounter, err = v.bool(item.EvadeAndCounter, ts.PfnEvadeAndCounter)
	if err != nil {
		return servicetypes.TargetCustomCombatFull{}, err
	}

	item.StatusResists, err = v.array(item.StatusResists, ts.PfnStatusResists, vfStatusResist)
	if err != nil {
		return servicetypes.TargetCustomCombatFull{}, err
	}

	item.ElementalResists, err = v.obj(item.ElementalResists, ts.PfnElementalResists, vfElemResists)
	if err != nil {
		return servicetypes.TargetCustomCombatFull{}, err
	}

	item.Properties, err = v.idArray(item.Properties, ts.PfnProperties)
	if err != nil {
		return servicetypes.TargetCustomCombatFull{}, err
	}

	return item, nil
}

func vfTargetFieldsCombatFull(v ParamsVerifyer, item servicetypes.TargetFieldsCombatFull) (servicetypes.TargetFieldsCombatFull, error) {
	var err error

	item.MaxHP, err = v.int(item.MaxHP, ts.PfnMaxHP)
	if err != nil {
		return servicetypes.TargetFieldsCombatFull{}, err
	}

	item.MaxMP, err = v.int(item.MaxMP, ts.PfnMaxMP)
	if err != nil {
		return servicetypes.TargetFieldsCombatFull{}, err
	}

	item.Defense, err = v.int(item.Defense, ts.PfnDefense)
	if err != nil {
		return servicetypes.TargetFieldsCombatFull{}, err
	}

	item.MagicDefense, err = v.int(item.MagicDefense, ts.PfnMagicDefense)
	if err != nil {
		return servicetypes.TargetFieldsCombatFull{}, err
	}

	item.Agility, err = v.int(item.Agility, ts.PfnAgility)
	if err != nil {
		return servicetypes.TargetFieldsCombatFull{}, err
	}

	item.Luck, err = v.int(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.TargetFieldsCombatFull{}, err
	}

	item.Evasion, err = v.int(item.Evasion, ts.PfnEvasion)
	if err != nil {
		return servicetypes.TargetFieldsCombatFull{}, err
	}

	return item, nil
}

func vfTargetOverridesCombatFull(v ParamsVerifyer, item servicetypes.TargetOverridesCombatFull) (servicetypes.TargetOverridesCombatFull, error) {
	var err error

	item.MaxHP, err = v.intPtr(item.MaxHP, ts.PfnMaxHP)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	item.MaxMP, err = v.intPtr(item.MaxMP, ts.PfnMaxMP)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	item.Defense, err = v.intPtr(item.Defense, ts.PfnDefense)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	item.MagicDefense, err = v.intPtr(item.MagicDefense, ts.PfnMagicDefense)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	item.Agility, err = v.intPtr(item.Agility, ts.PfnAgility)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	item.Luck, err = v.intPtr(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	item.Evasion, err = v.intPtr(item.Evasion, ts.PfnEvasion)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	item.DefensePlus, err = v.intPtr(item.DefensePlus, ts.PfnDefensePlus)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	item.MagDefPlus, err = v.intPtr(item.MagDefPlus, ts.PfnMagDefPlus)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	item.Distance, err = v.intPtr(item.Distance, ts.PfnDistance)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	item.EvadeAndCounter, err = v.boolPtr(item.EvadeAndCounter, ts.PfnEvadeAndCounter)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	item.StatusResists, err = v.array(item.StatusResists, ts.PfnStatusResists, vfStatusResist)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	item.ElementalResists, err = v.objPtr(item.ElementalResists, ts.PfnElementalResists, vfElemResistsOV)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	item.Properties, err = v.idArray(item.Properties, ts.PfnProperties)
	if err != nil {
		return servicetypes.TargetOverridesCombatFull{}, err
	}

	return item, nil
}

func vfTargetStatusesCombatFull(v ParamsVerifyer, item servicetypes.TargetStatusesCombatFull) (servicetypes.TargetStatusesCombatFull, error) {
	var err error

	item.SlowHaste, err = v.enumPtr(item.SlowHaste, ts.PfnSlowHaste)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.AutoHaste, err = v.bool(item.AutoHaste, ts.PfnAutoHaste)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.Sleep, err = v.bool(item.Sleep, ts.PfnSleep)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.Threaten, err = v.bool(item.Threaten, ts.PfnThreaten)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.Zombie, err = v.bool(item.Zombie, ts.PfnZombie)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.ArmorBreak, err = v.bool(item.ArmorBreak, ts.PfnArmorBreak)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.MentalBreak, err = v.bool(item.MentalBreak, ts.PfnMentalBreak)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.NulBlaze, err = v.bool(item.NulBlaze, ts.PfnNulBlaze)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.NulShock, err = v.bool(item.NulShock, ts.PfnNulShock)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.NulTide, err = v.bool(item.NulTide, ts.PfnNulTide)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.NulFrost, err = v.bool(item.NulFrost, ts.PfnNulFrost)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.Protect, err = v.bool(item.Protect, ts.PfnProtect)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.Shell, err = v.bool(item.Shell, ts.PfnShell)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.Reflect, err = v.bool(item.Reflect, ts.PfnReflect)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.Boost, err = v.bool(item.Boost, ts.PfnBoost)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.Defend, err = v.bool(item.Defend, ts.PfnDefend)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	item.Shield, err = v.bool(item.Shield, ts.PfnShield)
	if err != nil {
		return servicetypes.TargetStatusesCombatFull{}, err
	}

	return item, nil
}