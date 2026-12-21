// Package servicehelpers asjdasd
package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func getAbilityCombatFull(a servicetypes.AbilityCombatFull) (servicetypes.CombatAbility, error) {
	combatAbility, err := getAbility(a, populateCustomAbilityCombatFull, overrideAbilityCombatFull)
	if err != nil {
		return servicetypes.CombatAbility{}, err
	}

	combatAbility.OverdriveTimeLeft = &a.ODTimeLeft

	return combatAbility, nil
}

func getAbilityDamage(a servicetypes.AbilityDamage) (servicetypes.CombatAbility, error) {
	combatAbility, err := getAbility(a, populateCustomAbilityDamage, overrideAbilityDamage)
	if err != nil {
		return servicetypes.CombatAbility{}, err
	}

	combatAbility.OverdriveTimeLeft = &a.ODTimeLeft

	return combatAbility, nil
}

func getAbilityCritChance(a servicetypes.AbilityCritChance) (servicetypes.CombatAbility, error) {
	return getAbility(a, populateCustomAbilityCritChance, overrideAbilityCritChance)
}

func getAbilityHitChance(a servicetypes.AbilityHitChance) (servicetypes.CombatAbility, error) {
	return getAbility(a, populateCustomAbilityHitChance, overrideAbilityHitChance)
}

func getAbilityInflictChance(a servicetypes.AbilityInflictChance) (servicetypes.CombatAbility, error) {
	return getAbility(a, populateCustomAbilityInflictChance, overrideAbilityInflictChance)
}

func getAbility[C, O any](a servicetypes.CombatPieceParams[servicetypes.AbilityLookup, C, O], customFn func(C, *servicetypes.CombatAbility), overrideFn func(*servicetypes.CombatAbility, *O)) (servicetypes.CombatAbility, error) {
	var combatAbility servicetypes.CombatAbility
	var err error

	if a.GetLookup() != nil {
		combatAbility, err = GetCombatAbilityFromLookup(*a.GetLookup())
		if err != nil {
			return servicetypes.CombatAbility{}, err
		}
	}

	if a.GetCustom() != nil {
		combatAbility = getCustomAbility(*a.GetCustom(), customFn)
	}

	if a.GetOverrides() != nil {
		overrideFn(&combatAbility, a.GetOverrides())
	}

	return combatAbility, nil
}
