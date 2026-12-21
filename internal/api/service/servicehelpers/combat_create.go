package servicehelpers

import "github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"

func CombatInitCombatFull(p servicetypes.CombatFullParams) (servicetypes.Combat, error) {
	ability, err := getAbilityCombatFull(p.Ability)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	user, err := getUserCombatFull(p.User, p.IgnImmunities)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	target, err := getTargetCombatFull(p.Target, p.IgnImmunities)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	combat := servicetypes.Combat{
		Ability: ability,
		User:    user,
		Target:  target,
	}

	return combat, nil
}

func CombatInitDamage(p servicetypes.DamageParams) (servicetypes.Combat, error) {
	ability, err := getAbilityDamage(p.Ability)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	user, err := getUserDamage(p.User, p.IgnImmunities)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	target, err := getTargetDamage(p.Target, p.IgnImmunities)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	combat := servicetypes.Combat{
		Ability: ability,
		User:    user,
		Target:  target,
	}

	return combat, nil
}

func CombatInitCritChance(p servicetypes.CritChanceParams) (servicetypes.Combat, error) {
	ability, err := getAbilityCritChance(p.Ability)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	user, err := getUserCritChance(p.User, false)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	target, err := getTargetCritChance(p.Target, false)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	combat := servicetypes.Combat{
		Ability: ability,
		User:    user,
		Target:  target,
	}

	return combat, nil
}

func CombatInitHitChance(p servicetypes.HitChanceParams) (servicetypes.Combat, error) {
	ability, err := getAbilityHitChance(p.Ability)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	user, err := getUserHitChance(p.User, p.IgnImmunities)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	target, err := getTargetHitChance(p.Target, p.IgnImmunities)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	combat := servicetypes.Combat{
		Ability: ability,
		User:    user,
		Target:  target,
	}

	return combat, nil
}

func CombatInitInflictChance(p servicetypes.InflictChanceParams) (servicetypes.Combat, error) {
	ability, err := getAbilityInflictChance(p.Ability)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	user, err := getUserInflictChance(p.User, false)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	target, err := getTargetInflictChance(p.Target, false)
	if err != nil {
		return servicetypes.Combat{}, err
	}

	combat := servicetypes.Combat{
		Ability: ability,
		User:    user,
		Target:  target,
	}

	return combat, nil
}
