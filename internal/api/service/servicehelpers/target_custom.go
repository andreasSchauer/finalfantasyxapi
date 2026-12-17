package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

func GetCustomTarget[T any](u T, populateFn func(T, *servicetypes.CombatTarget)) servicetypes.CombatTarget {
	combatTarget := servicetypes.CombatTarget{
		Name: "custom target",
	}

	populateFn(u, &combatTarget)

	return combatTarget
}

func populateCustomTargetDamage(c servicetypes.TargetCustomDamage, t *servicetypes.CombatTarget) {
	applyTargetFieldsDamage(t, c.TargetFieldsDamage)

	t.DefensePlus = c.DefensePlus
	t.MagDefensePlus = c.MagDefPlus
	t.ElementalResists = elemResistMap(c.ElementalResists)
	
	properties, _ := lookup.IDsToNames(c.Properties, lookup.L.PropertiesID)
	t.Properties = properties
}

func populateCustomTargetCritChance(c servicetypes.TargetCustomCritChance, t *servicetypes.CombatTarget) {
	applyTargetFieldsCritChance(t, c.TargetFieldsCritChance)
}

func populateCustomTargetHitChance(c servicetypes.TargetCustomHitChance, t *servicetypes.CombatTarget) {
	applyTargetFieldsHitChance(t, c.TargetFieldsHitChance)

	t.Distance = c.Distance

	if c.EvadeAndCounter {
		t.Properties = append(t.Properties, "auto-evade")
	}
}

func populateCustomTargetInflictChance(c servicetypes.TargetCustomInflictChance, t *servicetypes.CombatTarget) {
	t.StatusResists = statResMapFromInput(c.StatusResists)
}