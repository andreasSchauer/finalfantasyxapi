package combat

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

func populateCustomTargetCombatFull(c servicetypes.TargetCustomCombatFull, t *servicetypes.CombatTarget) {
	populateCustomTargetDamage(servicetypes.TargetCustomDamage{
		MaxHP:            c.MaxHP,
		MaxMP:            c.MaxMP,
		Defense:          c.Defense,
		MagicDefense:     c.MagicDefense,
		Agility:          c.Agility,
		DefensePlus:      c.DefensePlus,
		MagDefPlus:       c.MagDefPlus,
		ElementalResists: c.ElementalResists,
		Properties:       c.Properties,
	}, t)

	populateCustomTargetCritChance(servicetypes.TargetCustomCritChance{
		Luck: c.Luck,
	}, t)

	populateCustomTargetHitChance(servicetypes.TargetCustomHitChance{
		Luck:            c.Luck,
		Evasion:         c.Evasion,
		Distance:        c.Distance,
		EvadeAndCounter: c.EvadeAndCounter,
	}, t)

	populateCustomTargetInflictChance(servicetypes.TargetCustomInflictChance{
		StatusResists: c.StatusResists,
	}, t)
}
