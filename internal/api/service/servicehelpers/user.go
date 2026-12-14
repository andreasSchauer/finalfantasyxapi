package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
)

// all lookup functions have different signatures
// idea is: do the lookup func, have the auto abilities ready, do the auto ability apply once
// however, I first must apply the individual globals as well, so I'm getting ahead of myself here

// func GetUserFromLookup[T any](lookupFn(T) ())



func getUserMon(m servicetypes.MonsterLookup) (servicetypes.CombatUser, error) {
	user, autoAbilities, err := GetUserMonLookup(m)
	if err != nil {
		return servicetypes.CombatUser{}, err
	}

	buffs := getAutoAbilityBuffs(autoAbilities)
	applyUserAutoAbilities(&user, buffs)

	return user, nil
}

func getUserMonDynStats(m servicetypes.MonsterLookupDynStats) (servicetypes.CombatUser, error) {
	user, autoAbilities, err := GetUserMonLookupDynStats(m)
	if err != nil {
		return servicetypes.CombatUser{}, err
	}

	buffs := getAutoAbilityBuffs(autoAbilities)
	applyUserAutoAbilities(&user, buffs)

	return user, nil
}

func getUserMonDynFull(m servicetypes.MonsterLookupDynFull) (servicetypes.CombatUser, error) {
	user, autoAbilities, err := GetUserMonLookupDynFull(m)
	if err != nil {
		return servicetypes.CombatUser{}, err
	}

	buffs := getAutoAbilityBuffs(autoAbilities)
	applyUserAutoAbilities(&user, buffs)

	return user, nil
}

func getUserCharDamage(c servicetypes.UserCharDamage) servicetypes.CombatUser {
	user, autoAbilities := GetUserCharLookupAA(c.CharLookupAA)
	applyUserFieldsDamage(&user, c.UserFieldsDamage)
	applyUserFieldsDamageChar(&user, c.UserFieldsDamageChar)
	buffs := getAutoAbilityBuffs(autoAbilities)
	applyUserAutoAbilities(&user, buffs)

	return user
}

func getUserAeonDamage(a servicetypes.UserAeonDamage) servicetypes.CombatUser {
	user, autoAbilities := GetUserAeonLookup(a.AeonLookup)
	applyUserFieldsDamage(&user, a.UserFieldsDamage)
	buffs := getAutoAbilityBuffs(autoAbilities)
	applyUserAutoAbilities(&user, buffs)

	return user
}

func getUserCharHitChance(c servicetypes.UserCharHitChance) servicetypes.CombatUser {
	user := GetUserCharLookup(c.CharLookup)
	applyUserFieldsHitChance(&user, c.UserFieldsHitChance)

	return user
}

func getUserAeonHitChance(a servicetypes.UserAeonHitChance) servicetypes.CombatUser {
	user, autoAbilities := GetUserAeonLookup(a.AeonLookup)
	applyUserFieldsHitChance(&user, a.UserFieldsHitChance)
	buffs := getAutoAbilityBuffs(autoAbilities)
	applyUserAutoAbilities(&user, buffs)

	return user
}

func getUserCharCritChance(c servicetypes.UserCharCritChance) servicetypes.CombatUser {
	user := GetUserCharLookup(c.CharLookup)
	applyUserFieldsCritChance(&user, c.UserFieldsCritChance)

	return user
}

func getUserAeonCritChance(a servicetypes.UserAeonCritChance) servicetypes.CombatUser {
	user, autoAbilities := GetUserAeonLookup(a.AeonLookup)
	applyUserFieldsCritChance(&user, a.UserFieldsCritChance)
	buffs := getAutoAbilityBuffs(autoAbilities)
	applyUserAutoAbilities(&user, buffs)

	return user
}

func getUserCharInflictChance(c servicetypes.UserCharInflictChance) servicetypes.CombatUser {
	user, autoAbilities := GetUserCharLookupAA(c.CharLookupAA)
	buffs := getAutoAbilityBuffs(autoAbilities)
	applyUserAutoAbilities(&user, buffs)

	return user
}

func getUserAeonInflictChance(a servicetypes.UserAeonInflictChance) servicetypes.CombatUser {
	user, autoAbilities := GetUserAeonLookup(a.AeonLookup)
	buffs := getAutoAbilityBuffs(autoAbilities)
	applyUserAutoAbilities(&user, buffs)

	return user
}

func applyUserFieldsDamage(user *servicetypes.CombatUser, fields servicetypes.UserFieldsDamage) {
	user.MaxHP = fields.MaxHP
	user.MaxMP = fields.MaxMP
	user.Strength = fields.Strength
	user.Magic = fields.Magic
}

func applyUserFieldsDamageChar(user *servicetypes.CombatUser, fields servicetypes.UserFieldsDamageChar) {
	user.QuartetOf9 = fields.QuartetOf9

	if fields.ClstlWpn {
		user.Weapon.WpnFormula = getCelestialFormula(user.Name)
	}

	if fields.BombWpn {
		user.Weapon.WpnDmgConst = 18
	}
}

func getCelestialFormula(charName string) string {
	switch charName {
	case "yuna", "lulu":
		return string(database.DamageFormulaClstlMpHigh)
	case "auron":
		return string(database.DamageFormulaClstlHpLow)
	default:
		return string(database.DamageFormulaClstlHpHigh)
	}
}

func applyUserFieldsHitChance(user *servicetypes.CombatUser, fields servicetypes.UserFieldsHitChance) {
	user.Luck = fields.Luck
	user.Accuracy = fields.Accuracy
}

func applyUserFieldsCritChance(user *servicetypes.CombatUser, fields servicetypes.UserFieldsCritChance) {
	user.Luck = fields.Luck
}
