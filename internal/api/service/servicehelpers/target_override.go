package servicehelpers

import (
	"maps"
	"slices"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

func overrideTargetCritChance(t *servicetypes.CombatTarget, ov *servicetypes.TargetOverridesCritChance) {
	if ov == nil {
		return
	}

	if ov.Luck != nil {
		t.Luck = *ov.Luck
	}
}

func overrideTargetHitChance(t *servicetypes.CombatTarget, ov *servicetypes.TargetOverridesHitChance) {
	if ov == nil {
		return
	}

	if ov.Distance != nil {
		t.Distance = *ov.Distance
	}
	if ov.Luck != nil {
		t.Luck = *ov.Luck
	}
	if ov.Evasion != nil {
		t.Evasion = *ov.Evasion
	}

	if ov.EvadeAndCounter != nil && !slices.Contains(t.Properties, "auto-evade") {
		t.Properties = append(t.Properties, "auto-evade")
	}
}

func overrideTargetInflictChance(t *servicetypes.CombatTarget, ov *servicetypes.TargetOverridesInflictChance) {
	if ov == nil {
		return
	}

	t.StatusResists = overrideStatusResists(t.StatusResists, ov.StatusResists)
}

func overrideTargetDamage(t *servicetypes.CombatTarget, ov *servicetypes.TargetOverridesDamage) {
	if ov == nil {
		return
	}

	if ov.MaxHP != nil {
		t.MaxHP = *ov.MaxHP
	}
	if ov.MaxMP != nil {
		t.MaxMP = *ov.MaxMP
	}
	if ov.Defense != nil {
		t.Defense = *ov.Defense
	}
	if ov.MagicDefense != nil {
		t.MagicDefense = *ov.MagicDefense
	}
	if ov.Agility != nil {
		t.Agility = *ov.Agility
	}
	if ov.DefensePlus != nil {
		t.DefensePlus = *ov.DefensePlus
	}
	if ov.MagDefPlus != nil {
		t.MagDefensePlus = *ov.MagDefPlus
	}
	t.ElementalResists = overrideElemResists(t.ElementalResists, ov.ElementalResists)

	if ov.Properties != nil {
		properties, _ := lookup.IDsToNames(ov.Properties, lookup.L.PropertiesID)
		t.Properties = properties
	}
}

func overrideTargetCombatFull(t *servicetypes.CombatTarget, ov *servicetypes.TargetOverridesCombatFull) {
	if ov == nil {
		return
	}

	overrideTargetDamage(t, &servicetypes.TargetOverridesDamage{
		MaxHP:            ov.MaxHP,
		MaxMP:            ov.MaxMP,
		Defense:          ov.Defense,
		MagicDefense:     ov.MagicDefense,
		Agility:          ov.Agility,
		DefensePlus:      ov.DefensePlus,
		MagDefPlus:       ov.MagDefPlus,
		ElementalResists: ov.ElementalResists,
		Properties:       ov.Properties,
	})

	overrideTargetCritChance(t, &servicetypes.TargetOverridesCritChance{
		Luck: ov.Luck,
	})

	overrideTargetHitChance(t, &servicetypes.TargetOverridesHitChance{
		Distance:        ov.Distance,
		EvadeAndCounter: ov.EvadeAndCounter,
		Luck:            ov.Luck,
		Evasion:         ov.Evasion,
	})

	overrideTargetInflictChance(t, &servicetypes.TargetOverridesInflictChance{
		StatusResists: ov.StatusResists,
	})
}

func overrideElemResists(er map[string]float64, ov *servicetypes.ElemResistsOV) map[string]float64 {
	if ov == nil {
		return er
	}

	if ov.Fire != nil {
		er["fire"] = affinityToFactor(*ov.Fire)
	}
	if ov.Lightning != nil {
		er["lightning"] = affinityToFactor(*ov.Lightning)
	}
	if ov.Water != nil {
		er["water"] = affinityToFactor(*ov.Water)
	}
	if ov.Ice != nil {
		er["ice"] = affinityToFactor(*ov.Ice)
	}
	if ov.Holy != nil {
		er["holy"] = affinityToFactor(*ov.Holy)
	}

	return er
}

func overrideStatusResists(sr map[string]int32, ov []servicetypes.StatusResist) map[string]int32 {
	if len(ov) == 0 {
		return sr
	}

	ovMap := statResMapFromInput(ov)

	merged := maps.Clone(sr)
	if merged == nil {
		merged = make(map[string]int32, len(ov))
	}

	for status, resist := range ovMap {
		if resist == 0 {
			delete(merged, status)
			continue
		}

		merged[status] = resist
	}

	if len(merged) == 0 {
		return nil
	}

	return merged
}
