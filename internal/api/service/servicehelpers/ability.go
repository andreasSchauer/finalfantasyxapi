// Package servicehelpers asjdasd
package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)


func GetAbilityCombatFull(a servicetypes.AbilityCombatFull) (servicetypes.CombatAbility, error) {
	combatAbility, err := getAbility(a, PopulateCustomAbilityCombatFull, OverrideAbilityCombatFull)
	if err != nil {
		return servicetypes.CombatAbility{}, err
	}

	combatAbility.OverdriveTimeLeft = &a.ODTimeLeft

	return combatAbility, nil
}

func GetAbilityDamage(a servicetypes.AbilityDamage) (servicetypes.CombatAbility, error) {
	combatAbility, err := getAbility(a, PopulateCustomAbilityDamage, OverrideAbilityDamage)
	if err != nil {
		return servicetypes.CombatAbility{}, err
	}

	combatAbility.OverdriveTimeLeft = &a.ODTimeLeft

	return combatAbility, nil
}

func GetAbilityCritChance(a servicetypes.AbilityCritChance) (servicetypes.CombatAbility, error) {
	return getAbility(a, PopulateCustomAbilityCritChance, OverrideAbilityCritChance)
}

func GetAbilityHitChance(a servicetypes.AbilityHitChance) (servicetypes.CombatAbility, error) {
	return getAbility(a, PopulateCustomAbilityHitChance, OverrideAbilityHitChance)
}

func GetAbilityInflictChance(a servicetypes.AbilityInflictChance) (servicetypes.CombatAbility, error) {
	return getAbility(a, PopulateCustomAbilityInflictChance, OverrideAbilityInflictChance)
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
		combatAbility = GetCustomAbility(*a.GetCustom(), customFn)
	}

	if a.GetOverrides() != nil {
		overrideFn(&combatAbility, a.GetOverrides())
	}

	return combatAbility, nil
}