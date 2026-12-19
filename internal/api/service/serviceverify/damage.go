package serviceverify

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
)

func DamageParams(v ParamsVerifyer, params servicetypes.DamageParams) (servicetypes.DamageParams, error) {
	var err error

	params.Ability, err = v.obj(params.Ability, ts.PfnAbility, vfAbilityDamage)
	if err != nil {
		return servicetypes.DamageParams{}, err
	}

	params.User, err = v.obj(params.User, ts.PfnUser, vfUserDamage)
	if err != nil {
		return servicetypes.DamageParams{}, err
	}

	params.Target, err = v.obj(params.Target, ts.PfnTarget, vfTargetDamage)
	if err != nil {
		return servicetypes.DamageParams{}, err
	}

	params.RmvDmgCap, err = v.bool(params.RmvDmgCap, ts.PfnRmvDmgCap)
	if err != nil {
		return servicetypes.DamageParams{}, err
	}

	params.IgnRestrictions, err = v.bool(params.IgnRestrictions, ts.PfnIgnRestrictions)
	if err != nil {
		return servicetypes.DamageParams{}, err
	}

	params.IgnImmunities, err = v.bool(params.IgnImmunities, ts.PfnIgnImmunities)
	if err != nil {
		return servicetypes.DamageParams{}, err
	}

	return params, nil
}

func vfAbilityDamage(v ParamsVerifyer, item servicetypes.AbilityDamage) (servicetypes.AbilityDamage, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfAbilityLookup)
	if err != nil {
		return servicetypes.AbilityDamage{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfAbilityCustomDamage)
	if err != nil {
		return servicetypes.AbilityDamage{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfAbilityOverridesDamage)
	if err != nil {
		return servicetypes.AbilityDamage{}, err
	}

	item.ODTimeLeft, err = v.float(item.ODTimeLeft, ts.PfnODTimeLeft)
	if err != nil {
		return servicetypes.AbilityDamage{}, err
	}

	return item, nil
}

func vfAbilityCustomDamage(v ParamsVerifyer, item servicetypes.AbilityCustomDamage) (servicetypes.AbilityCustomDamage, error) {
	var err error

	item.UseWpnProps, err = v.bool(item.UseWpnProps, ts.PfnUseWpnProps)
	if err != nil {
		return servicetypes.AbilityCustomDamage{}, err
	}

	item.AttackType, err = v.enum(item.AttackType, ts.PfnAttackType)
	if err != nil {
		return servicetypes.AbilityCustomDamage{}, err
	}

	item.DamageType, err = v.enum(item.DamageType, ts.PfnDamageType)
	if err != nil {
		return servicetypes.AbilityCustomDamage{}, err
	}

	item.HPDamage, err = v.objPtr(item.HPDamage, ts.PfnHPDamage, vfClassDamage)
	if err != nil {
		return servicetypes.AbilityCustomDamage{}, err
	}

	item.MPDamage, err = v.objPtr(item.MPDamage, ts.PfnMPDamage, vfClassDamage)
	if err != nil {
		return servicetypes.AbilityCustomDamage{}, err
	}

	item.CTBDamage, err = v.objPtr(item.CTBDamage, ts.PfnCTBDamage, vfClassDamage)
	if err != nil {
		return servicetypes.AbilityCustomDamage{}, err
	}

	item.CanCrit, err = v.bool(item.CanCrit, ts.PfnCanCrit)
	if err != nil {
		return servicetypes.AbilityCustomDamage{}, err
	}

	item.IsPiercing, err = v.bool(item.IsPiercing, ts.PfnIsPiercing)
	if err != nil {
		return servicetypes.AbilityCustomDamage{}, err
	}

	item.BreakDmgLimit, err = v.enumPtr(item.BreakDmgLimit, ts.PfnBreakDmgLimit)
	if err != nil {
		return servicetypes.AbilityCustomDamage{}, err
	}

	item.ElementID, err = v.idPtr(item.ElementID, ts.PfnElementID)
	if err != nil {
		return servicetypes.AbilityCustomDamage{}, err
	}

	item.HitAmount, err = v.int(item.HitAmount, ts.PfnHitAmount)
	if err != nil {
		return servicetypes.AbilityCustomDamage{}, err
	}

	item.ODTimeMax, err = v.floatPtr(item.ODTimeMax, ts.PfnODTimeMax)
	if err != nil {
		return servicetypes.AbilityCustomDamage{}, err
	}

	return item, nil
}

func vfAbilityOverridesDamage(v ParamsVerifyer, item servicetypes.AbilityOverridesDamage) (servicetypes.AbilityOverridesDamage, error) {
	var err error

	item.UseWpnProps, err = v.boolPtr(item.UseWpnProps, ts.PfnUseWpnProps)
	if err != nil {
		return servicetypes.AbilityOverridesDamage{}, err
	}

	item.AttackType, err = v.enumPtr(item.AttackType, ts.PfnAttackType)
	if err != nil {
		return servicetypes.AbilityOverridesDamage{}, err
	}

	item.DamageType, err = v.enumPtr(item.DamageType, ts.PfnDamageType)
	if err != nil {
		return servicetypes.AbilityOverridesDamage{}, err
	}

	item.HPDamage, err = v.objPtr(item.HPDamage, ts.PfnHPDamage, vfClassDamage)
	if err != nil {
		return servicetypes.AbilityOverridesDamage{}, err
	}

	item.MPDamage, err = v.objPtr(item.MPDamage, ts.PfnMPDamage, vfClassDamage)
	if err != nil {
		return servicetypes.AbilityOverridesDamage{}, err
	}

	item.CTBDamage, err = v.objPtr(item.CTBDamage, ts.PfnCTBDamage, vfClassDamage)
	if err != nil {
		return servicetypes.AbilityOverridesDamage{}, err
	}

	item.CanCrit, err = v.boolPtr(item.CanCrit, ts.PfnCanCrit)
	if err != nil {
		return servicetypes.AbilityOverridesDamage{}, err
	}

	item.IsPiercing, err = v.boolPtr(item.IsPiercing, ts.PfnIsPiercing)
	if err != nil {
		return servicetypes.AbilityOverridesDamage{}, err
	}

	item.BreakDmgLimit, err = v.enumPtr(item.BreakDmgLimit, ts.PfnBreakDmgLimit)
	if err != nil {
		return servicetypes.AbilityOverridesDamage{}, err
	}

	item.ElementID, err = v.idPtr(item.ElementID, ts.PfnElementID)
	if err != nil {
		return servicetypes.AbilityOverridesDamage{}, err
	}

	item.HitAmount, err = v.intPtr(item.HitAmount, ts.PfnHitAmount)
	if err != nil {
		return servicetypes.AbilityOverridesDamage{}, err
	}

	item.ODTimeMax, err = v.floatPtr(item.ODTimeMax, ts.PfnODTimeMax)
	if err != nil {
		return servicetypes.AbilityOverridesDamage{}, err
	}

	return item, nil
}

func vfClassDamage(v ParamsVerifyer, item servicetypes.ClassDamage) (servicetypes.ClassDamage, error) {
	var err error

	item.DamageFormula, err = v.enum(item.DamageFormula, ts.PfnDamageFormula)
	if err != nil {
		return servicetypes.ClassDamage{}, err
	}

	item.DamageConstant, err = v.int(item.DamageConstant, ts.PfnDamageConstant)
	if err != nil {
		return servicetypes.ClassDamage{}, err
	}

	return item, nil
}

func vfUserDamage(v ParamsVerifyer, item servicetypes.UserDamage) (servicetypes.UserDamage, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfUserLookupDamage)
	if err != nil {
		return servicetypes.UserDamage{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfUserCustomDamage)
	if err != nil {
		return servicetypes.UserDamage{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfUserOverridesDamage)
	if err != nil {
		return servicetypes.UserDamage{}, err
	}

	item.Statuses, err = v.objPtr(item.Statuses, ts.PfnStatuses, vfUserStatusesDamage)
	if err != nil {
		return servicetypes.UserDamage{}, err
	}

	item.CurrentHP, err = v.int(item.CurrentHP, ts.PfnCurrentHP)
	if err != nil {
		return servicetypes.UserDamage{}, err
	}

	item.CurrentMP, err = v.int(item.CurrentMP, ts.PfnCurrentMP)
	if err != nil {
		return servicetypes.UserDamage{}, err
	}

	item.CheerStacks, err = v.int(item.CheerStacks, ts.PfnCheerStacks)
	if err != nil {
		return servicetypes.UserDamage{}, err
	}

	item.FocusStacks, err = v.int(item.FocusStacks, ts.PfnFocusStacks)
	if err != nil {
		return servicetypes.UserDamage{}, err
	}

	return item, nil
}

func vfUserStatusesDamage(v ParamsVerifyer, item servicetypes.UserStatusesDamage) (servicetypes.UserStatusesDamage, error) {
	var err error

	item.Berserk, err = v.bool(item.Berserk, ts.PfnBerserk)
	if err != nil {
		return servicetypes.UserStatusesDamage{}, err
	}

	item.PowerBreak, err = v.bool(item.PowerBreak, ts.PfnPowerBreak)
	if err != nil {
		return servicetypes.UserStatusesDamage{}, err
	}

	item.MagicBreak, err = v.bool(item.MagicBreak, ts.PfnMagicBreak)
	if err != nil {
		return servicetypes.UserStatusesDamage{}, err
	}

	return item, nil
}

func vfUserLookupDamage(v ParamsVerifyer, item servicetypes.UserLookupDamage) (servicetypes.UserLookupDamage, error) {
	var err error

	item.Monster, err = v.objPtr(item.Monster, ts.PfnMonster, vfMonsterLookupDynFull)
	if err != nil {
		return servicetypes.UserLookupDamage{}, err
	}

	item.Char, err = v.objPtr(item.Char, ts.PfnMonster, vfUserCharDamage)
	if err != nil {
		return servicetypes.UserLookupDamage{}, err
	}

	item.Aeon, err = v.objPtr(item.Aeon, ts.PfnAeon, vfUserAeonDamage)
	if err != nil {
		return servicetypes.UserLookupDamage{}, err
	}

	return item, nil
}

func vfUserCharDamage(v ParamsVerifyer, item servicetypes.UserCharDamage) (servicetypes.UserCharDamage, error) {
	var err error

	item.CharID, err = v.id(item.CharID, ts.PfnCharID)
	if err != nil {
		return servicetypes.UserCharDamage{}, err
	}

	item.UserFieldsDamage, err = vfUserFieldsDamage(v, item.UserFieldsDamage)
	if err != nil {
		return servicetypes.UserCharDamage{}, err
	}

	item.QuartetOf9, err = v.bool(item.QuartetOf9, ts.PfnQuartetOf9)
	if err != nil {
		return servicetypes.UserCharDamage{}, err
	}

	item.ClstlWpn, err = v.bool(item.ClstlWpn, ts.PfnClstlWpn)
	if err != nil {
		return servicetypes.UserCharDamage{}, err
	}

	item.BombWpn, err = v.bool(item.BombWpn, ts.PfnBombWpn)
	if err != nil {
		return servicetypes.UserCharDamage{}, err
	}

	item.AutoAbilities, err = v.idArray(item.AutoAbilities, ts.PfnAutoAbilities)
	if err != nil {
		return servicetypes.UserCharDamage{}, err
	}

	return item, nil
}

func vfUserAeonDamage(v ParamsVerifyer, item servicetypes.UserAeonDamage) (servicetypes.UserAeonDamage, error) {
	var err error

	item.AeonID, err = v.id(item.AeonID, ts.PfnAeonID)
	if err != nil {
		return servicetypes.UserAeonDamage{}, err
	}

	item.UserFieldsDamage, err = vfUserFieldsDamage(v, item.UserFieldsDamage)
	if err != nil {
		return servicetypes.UserAeonDamage{}, err
	}

	return item, nil
}

func vfUserCustomDamage(v ParamsVerifyer, item servicetypes.UserCustomDamage) (servicetypes.UserCustomDamage, error) {
	var err error

	item.UserFieldsDamage, err = vfUserFieldsDamage(v, item.UserFieldsDamage)
	if err != nil {
		return servicetypes.UserCustomDamage{}, err
	}

	item.StrengthPlus, err = v.int(item.StrengthPlus, ts.PfnStrengthPlus)
	if err != nil {
		return servicetypes.UserCustomDamage{}, err
	}

	item.MagicPlus, err = v.int(item.MagicPlus, ts.PfnMagicPlus)
	if err != nil {
		return servicetypes.UserCustomDamage{}, err
	}

	item.BreakDmgLimit, err = v.bool(item.BreakDmgLimit, ts.PfnBreakDmgLimit)
	if err != nil {
		return servicetypes.UserCustomDamage{}, err
	}

	item.Alchemy, err = v.bool(item.Alchemy, ts.PfnAlchemy)
	if err != nil {
		return servicetypes.UserCustomDamage{}, err
	}

	item.MagicBooster, err = v.bool(item.MagicBooster, ts.PfnMagicBooster)
	if err != nil {
		return servicetypes.UserCustomDamage{}, err
	}

	item.QuartetOf9, err = v.bool(item.QuartetOf9, ts.PfnQuartetOf9)
	if err != nil {
		return servicetypes.UserCustomDamage{}, err
	}

	item.WpnDmgConst, err = v.int(item.WpnDmgConst, ts.PfnWpnDmgConst)
	if err != nil {
		return servicetypes.UserCustomDamage{}, err
	}

	item.WpnFormula, err = v.enum(item.WpnFormula, ts.PfnWpnFormula)
	if err != nil {
		return servicetypes.UserCustomDamage{}, err
	}

	item.Properties, err = v.idArray(item.Properties, ts.PfnProperties)
	if err != nil {
		return servicetypes.UserCustomDamage{}, err
	}

	item.OnHitElements, err = v.idArray(item.OnHitElements, ts.PfnOnHitElements)
	if err != nil {
		return servicetypes.UserCustomDamage{}, err
	}

	return item, nil
}

func vfUserFieldsDamage(v ParamsVerifyer, item servicetypes.UserFieldsDamage) (servicetypes.UserFieldsDamage, error) {
	var err error

	item.MaxHP, err = v.int(item.MaxHP, ts.PfnMaxHP)
	if err != nil {
		return servicetypes.UserFieldsDamage{}, err
	}

	item.MaxMP, err = v.int(item.MaxMP, ts.PfnMaxMP)
	if err != nil {
		return servicetypes.UserFieldsDamage{}, err
	}

	item.Strength, err = v.int(item.Strength, ts.PfnStrength)
	if err != nil {
		return servicetypes.UserFieldsDamage{}, err
	}

	item.Magic, err = v.int(item.Magic, ts.PfnMagic)
	if err != nil {
		return servicetypes.UserFieldsDamage{}, err
	}

	return item, nil
}

func vfUserOverridesDamage(v ParamsVerifyer, item servicetypes.UserOverridesDamage) (servicetypes.UserOverridesDamage, error) {
	var err error

	item.MaxHP, err = v.intPtr(item.MaxHP, ts.PfnMaxHP)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	item.MaxMP, err = v.intPtr(item.MaxMP, ts.PfnMaxMP)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	item.Strength, err = v.intPtr(item.Strength, ts.PfnStrength)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	item.Magic, err = v.intPtr(item.Magic, ts.PfnMagic)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	item.StrengthPlus, err = v.intPtr(item.StrengthPlus, ts.PfnStrengthPlus)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	item.MagicPlus, err = v.intPtr(item.MagicPlus, ts.PfnMagicPlus)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	item.BreakDmgLimit, err = v.boolPtr(item.BreakDmgLimit, ts.PfnBreakDmgLimit)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	item.Alchemy, err = v.boolPtr(item.Alchemy, ts.PfnAlchemy)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	item.MagicBooster, err = v.boolPtr(item.MagicBooster, ts.PfnMagicBooster)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	item.QuartetOf9, err = v.boolPtr(item.QuartetOf9, ts.PfnQuartetOf9)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	item.WpnDmgConst, err = v.intPtr(item.WpnDmgConst, ts.PfnWpnDmgConst)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	item.WpnFormula, err = v.enumPtr(item.WpnFormula, ts.PfnWpnFormula)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	item.Properties, err = v.idArray(item.Properties, ts.PfnProperties)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	item.OnHitElements, err = v.idArray(item.OnHitElements, ts.PfnOnHitElements)
	if err != nil {
		return servicetypes.UserOverridesDamage{}, err
	}

	return item, nil
}

func vfTargetDamage(v ParamsVerifyer, item servicetypes.TargetDamage) (servicetypes.TargetDamage, error) {
	var err error

	item.Lookup, err = v.objPtr(item.Lookup, ts.PfnLookup, vfTargetLookupDamage)
	if err != nil {
		return servicetypes.TargetDamage{}, err
	}

	item.Custom, err = v.objPtr(item.Custom, ts.PfnCustom, vfTargetCustomDamage)
	if err != nil {
		return servicetypes.TargetDamage{}, err
	}

	item.Overrides, err = v.objPtr(item.Overrides, ts.PfnOverrides, vfTargetOverridesDamage)
	if err != nil {
		return servicetypes.TargetDamage{}, err
	}

	item.CurrentHP, err = v.int(item.CurrentHP, ts.PfnCurrentHP)
	if err != nil {
		return servicetypes.TargetDamage{}, err
	}

	item.CurrentMP, err = v.int(item.CurrentMP, ts.PfnCurrentMP)
	if err != nil {
		return servicetypes.TargetDamage{}, err
	}

	item.CurrentTick, err = v.intPtr(item.CurrentTick, ts.PfnCurrentTick)
	if err != nil {
		return servicetypes.TargetDamage{}, err
	}

	item.CheerStacks, err = v.int(item.CheerStacks, ts.PfnCheerStacks)
	if err != nil {
		return servicetypes.TargetDamage{}, err
	}

	item.FocusStacks, err = v.int(item.FocusStacks, ts.PfnFocusStacks)
	if err != nil {
		return servicetypes.TargetDamage{}, err
	}

	item.Statuses, err = v.objPtr(item.Statuses, ts.PfnStatuses, vfTargetStatusesDamage)
	if err != nil {
		return servicetypes.TargetDamage{}, err
	}

	return item, nil
}


func vfTargetLookupDamage(v ParamsVerifyer, item servicetypes.TargetLookupDamage) (servicetypes.TargetLookupDamage, error) {
	var err error

	item.Monster, err = v.objPtr(item.Monster, ts.PfnMonster, vfMonsterLookupDynFull)
	if err != nil {
		return servicetypes.TargetLookupDamage{}, err
	}

	item.Char, err = v.objPtr(item.Char, ts.PfnMonster, vfTargetCharDamage)
	if err != nil {
		return servicetypes.TargetLookupDamage{}, err
	}

	item.Aeon, err = v.objPtr(item.Aeon, ts.PfnAeon, vfTargetAeonDamage)
	if err != nil {
		return servicetypes.TargetLookupDamage{}, err
	}

	return item, nil
}

func vfTargetCharDamage(v ParamsVerifyer, item servicetypes.TargetCharDamage) (servicetypes.TargetCharDamage, error) {
	var err error

	item.CharID, err = v.id(item.CharID, ts.PfnCharID)
	if err != nil {
		return servicetypes.TargetCharDamage{}, err
	}

	item.TargetFieldsDamage, err = vfTargetFieldsDamage(v, item.TargetFieldsDamage)
	if err != nil {
		return servicetypes.TargetCharDamage{}, err
	}

	item.AutoAbilities, err = v.idArray(item.AutoAbilities, ts.PfnAutoAbilities)
	if err != nil {
		return servicetypes.TargetCharDamage{}, err
	}

	return item, nil
}

func vfTargetAeonDamage(v ParamsVerifyer, item servicetypes.TargetAeonDamage) (servicetypes.TargetAeonDamage, error) {
	var err error

	item.AeonID, err = v.id(item.AeonID, ts.PfnAeonID)
	if err != nil {
		return servicetypes.TargetAeonDamage{}, err
	}

	item.TargetFieldsDamage, err = vfTargetFieldsDamage(v, item.TargetFieldsDamage)
	if err != nil {
		return servicetypes.TargetAeonDamage{}, err
	}

	return item, nil
}

func vfTargetCustomDamage(v ParamsVerifyer, item servicetypes.TargetCustomDamage) (servicetypes.TargetCustomDamage, error) {
	var err error

	item.TargetFieldsDamage, err = vfTargetFieldsDamage(v, item.TargetFieldsDamage)
	if err != nil {
		return servicetypes.TargetCustomDamage{}, err
	}

	item.DefensePlus, err = v.int(item.DefensePlus, ts.PfnDefensePlus)
	if err != nil {
		return servicetypes.TargetCustomDamage{}, err
	}

	item.MagDefPlus, err = v.int(item.MagDefPlus, ts.PfnMagDefPlus)
	if err != nil {
		return servicetypes.TargetCustomDamage{}, err
	}

	item.ElementalResists, err = v.obj(item.ElementalResists, ts.PfnElementalResists, vfElemResists)
	if err != nil {
		return servicetypes.TargetCustomDamage{}, err
	}

	item.Properties, err = v.idArray(item.Properties, ts.PfnProperties)
	if err != nil {
		return servicetypes.TargetCustomDamage{}, err
	}

	return item, nil
}

func vfTargetFieldsDamage(v ParamsVerifyer, item servicetypes.TargetFieldsDamage) (servicetypes.TargetFieldsDamage, error) {
	var err error

	item.MaxHP, err = v.int(item.MaxHP, ts.PfnMaxHP)
	if err != nil {
		return servicetypes.TargetFieldsDamage{}, err
	}

	item.MaxMP, err = v.int(item.MaxMP, ts.PfnMaxMP)
	if err != nil {
		return servicetypes.TargetFieldsDamage{}, err
	}

	item.Defense, err = v.int(item.Defense, ts.PfnDefense)
	if err != nil {
		return servicetypes.TargetFieldsDamage{}, err
	}

	item.MagicDefense, err = v.int(item.MagicDefense, ts.PfnMagicDefense)
	if err != nil {
		return servicetypes.TargetFieldsDamage{}, err
	}

	item.Agility, err = v.int(item.Agility, ts.PfnAgility)
	if err != nil {
		return servicetypes.TargetFieldsDamage{}, err
	}

	return item, nil
}

func vfTargetOverridesDamage(v ParamsVerifyer, item servicetypes.TargetOverridesDamage) (servicetypes.TargetOverridesDamage, error) {
	var err error

	item.MaxHP, err = v.intPtr(item.MaxHP, ts.PfnMaxHP)
	if err != nil {
		return servicetypes.TargetOverridesDamage{}, err
	}

	item.MaxMP, err = v.intPtr(item.MaxMP, ts.PfnMaxMP)
	if err != nil {
		return servicetypes.TargetOverridesDamage{}, err
	}

	item.Defense, err = v.intPtr(item.Defense, ts.PfnDefense)
	if err != nil {
		return servicetypes.TargetOverridesDamage{}, err
	}

	item.MagicDefense, err = v.intPtr(item.MagicDefense, ts.PfnMagicDefense)
	if err != nil {
		return servicetypes.TargetOverridesDamage{}, err
	}

	item.Agility, err = v.intPtr(item.Agility, ts.PfnAgility)
	if err != nil {
		return servicetypes.TargetOverridesDamage{}, err
	}

	item.DefensePlus, err = v.intPtr(item.DefensePlus, ts.PfnDefensePlus)
	if err != nil {
		return servicetypes.TargetOverridesDamage{}, err
	}

	item.MagDefPlus, err = v.intPtr(item.MagDefPlus, ts.PfnMagDefPlus)
	if err != nil {
		return servicetypes.TargetOverridesDamage{}, err
	}

	item.ElementalResists, err = v.objPtr(item.ElementalResists, ts.PfnElementalResists, vfElemResistsOV)
	if err != nil {
		return servicetypes.TargetOverridesDamage{}, err
	}

	item.Properties, err = v.idArray(item.Properties, ts.PfnProperties)
	if err != nil {
		return servicetypes.TargetOverridesDamage{}, err
	}

	return item, nil
}

func vfTargetStatusesDamage(v ParamsVerifyer, item servicetypes.TargetStatusesDamage) (servicetypes.TargetStatusesDamage, error) {
	var err error

	item.SlowHaste, err = v.enumPtr(item.SlowHaste, ts.PfnSlowHaste)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}
	
	item.Threaten, err = v.bool(item.Threaten, ts.PfnThreaten)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}

	item.Zombie, err = v.bool(item.Zombie, ts.PfnZombie)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}

	item.ArmorBreak, err = v.bool(item.ArmorBreak, ts.PfnArmorBreak)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}

	item.MentalBreak, err = v.bool(item.MentalBreak, ts.PfnMentalBreak)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}

	item.NulBlaze, err = v.bool(item.NulBlaze, ts.PfnNulBlaze)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}

	item.NulShock, err = v.bool(item.NulShock, ts.PfnNulShock)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}

	item.NulTide, err = v.bool(item.NulTide, ts.PfnNulTide)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}

	item.NulFrost, err = v.bool(item.NulFrost, ts.PfnNulFrost)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}

	item.Protect, err = v.bool(item.Protect, ts.PfnProtect)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}

	item.Shell, err = v.bool(item.Shell, ts.PfnShell)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}

	item.Boost, err = v.bool(item.Boost, ts.PfnBoost)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}

	item.Defend, err = v.bool(item.Defend, ts.PfnDefend)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}

	item.Shield, err = v.bool(item.Shield, ts.PfnShield)
	if err != nil {
		return servicetypes.TargetStatusesDamage{}, err
	}

	return item, nil
}

func vfElemResists(v ParamsVerifyer, item servicetypes.ElemResists) (servicetypes.ElemResists, error) {
	var err error

	item.Fire, err = v.enum(item.Fire, ts.PfnFire)
	if err != nil {
		return servicetypes.ElemResists{}, err
	}

	item.Lightning, err = v.enum(item.Lightning, ts.PfnLightning)
	if err != nil {
		return servicetypes.ElemResists{}, err
	}

	item.Water, err = v.enum(item.Water, ts.PfnWater)
	if err != nil {
		return servicetypes.ElemResists{}, err
	}

	item.Ice, err = v.enum(item.Ice, ts.PfnIce)
	if err != nil {
		return servicetypes.ElemResists{}, err
	}

	item.Holy, err = v.enum(item.Holy, ts.PfnHoly)
	if err != nil {
		return servicetypes.ElemResists{}, err
	}


	return item, nil
}

func vfElemResistsOV(v ParamsVerifyer, item servicetypes.ElemResistsOV) (servicetypes.ElemResistsOV, error) {
	var err error

	item.Fire, err = v.enumPtr(item.Fire, ts.PfnFire)
	if err != nil {
		return servicetypes.ElemResistsOV{}, err
	}

	item.Lightning, err = v.enumPtr(item.Lightning, ts.PfnLightning)
	if err != nil {
		return servicetypes.ElemResistsOV{}, err
	}

	item.Water, err = v.enumPtr(item.Water, ts.PfnWater)
	if err != nil {
		return servicetypes.ElemResistsOV{}, err
	}

	item.Ice, err = v.enumPtr(item.Ice, ts.PfnIce)
	if err != nil {
		return servicetypes.ElemResistsOV{}, err
	}

	item.Holy, err = v.enumPtr(item.Holy, ts.PfnHoly)
	if err != nil {
		return servicetypes.ElemResistsOV{}, err
	}

	return item, nil
}