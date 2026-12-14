package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)



func getTargetMon(m servicetypes.MonsterLookup) (servicetypes.CombatTarget, error) {
	target, autoAbilities, err := GetTargetMonLookup(m)
	if err != nil {
		return servicetypes.CombatTarget{}, err
	}

	buffs := getAutoAbilityBuffs(autoAbilities)
	applyTargetAutoAbilities(&target, buffs)

	return target, nil
}

func getTargetMonDynStats(m servicetypes.MonsterLookupDynStats) (servicetypes.CombatTarget, error) {
	target, autoAbilities, err := GetTargetMonLookupDynStats(m)
	if err != nil {
		return servicetypes.CombatTarget{}, err
	}

	buffs := getAutoAbilityBuffs(autoAbilities)
	applyTargetAutoAbilities(&target, buffs)

	return target, nil
}

func getTargetMonDynFull(m servicetypes.MonsterLookupDynFull) (servicetypes.CombatTarget, error) {
	target, autoAbilities, err := GetTargetMonLookupDynFull(m)
	if err != nil {
		return servicetypes.CombatTarget{}, err
	}

	buffs := getAutoAbilityBuffs(autoAbilities)
	applyTargetAutoAbilities(&target, buffs)

	return target, nil
}

func getTargetCharDamage(c servicetypes.TargetCharDamage) servicetypes.CombatTarget {
	target, autoAbilities := GetTargetCharLookupAA(c.CharLookupAA)
	applyTargetFieldsDamage(&target, c.TargetFieldsDamage)
	buffs := getAutoAbilityBuffs(autoAbilities)
	applyTargetAutoAbilities(&target, buffs)

	return target
}

func getTargetAeonDamage(a servicetypes.TargetAeonDamage) servicetypes.CombatTarget {
	target, autoAbilities := GetTargetAeonLookup(a.AeonLookup)
	applyTargetFieldsDamage(&target, a.TargetFieldsDamage)
	buffs := getAutoAbilityBuffs(autoAbilities)
	applyTargetAutoAbilities(&target, buffs)

	return target
}

func getTargetCharHitChance(c servicetypes.TargetCharHitChance) servicetypes.CombatTarget {
	target := GetTargetCharLookup(c.CharLookup)
	applyTargetFieldsHitChance(&target, c.TargetFieldsHitChance)

	return target
}

func getTargetAeonHitChance(a servicetypes.TargetAeonHitChance) servicetypes.CombatTarget {
	target, autoAbilities := GetTargetAeonLookup(a.AeonLookup)
	applyTargetFieldsHitChance(&target, a.TargetFieldsHitChance)
	buffs := getAutoAbilityBuffs(autoAbilities)
	applyTargetAutoAbilities(&target, buffs)

	return target
}

func getTargetCharCritChance(c servicetypes.TargetCharCritChance) servicetypes.CombatTarget {
	target := GetTargetCharLookup(c.CharLookup)
	applyTargetFieldsCritChance(&target, c.TargetFieldsCritChance)

	return target
}

func getTargetAeonCritChance(a servicetypes.TargetAeonCritChance) servicetypes.CombatTarget {
	target, autoAbilities := GetTargetAeonLookup(a.AeonLookup)
	applyTargetFieldsCritChance(&target, a.TargetFieldsCritChance)
	buffs := getAutoAbilityBuffs(autoAbilities)
	applyTargetAutoAbilities(&target, buffs)

	return target
}

func getTargetCharInflictChance(c servicetypes.TargetCharInflictChance) servicetypes.CombatTarget {
	target, autoAbilities := GetTargetCharLookupAA(c.CharLookupAA)
	buffs := getAutoAbilityBuffs(autoAbilities)
	applyTargetAutoAbilities(&target, buffs)

	return target
}

func getTargetAeonInflictChance(a servicetypes.TargetAeonInflictChance) servicetypes.CombatTarget {
	target, autoAbilities := GetTargetAeonLookup(a.AeonLookup)
	buffs := getAutoAbilityBuffs(autoAbilities)
	applyTargetAutoAbilities(&target, buffs)

	return target
}

func applyTargetFieldsDamage(target *servicetypes.CombatTarget, fields servicetypes.TargetFieldsDamage) {
	target.MaxHP = fields.MaxHP
	target.MaxMP = fields.MaxMP
	target.Defense = fields.Defense
	target.MagicDefense = fields.MagicDefense
	target.Agility = fields.Agility
}

func applyTargetFieldsHitChance(target *servicetypes.CombatTarget, fields servicetypes.TargetFieldsHitChance) {
	target.Luck = fields.Luck
	target.Evasion = fields.Evasion
}

func applyTargetFieldsCritChance(target *servicetypes.CombatTarget, fields servicetypes.TargetFieldsCritChance) {
	target.Luck = fields.Luck
}