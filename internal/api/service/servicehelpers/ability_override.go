package servicehelpers

import (
	ah "github.com/andreasSchauer/finalfantasyxapi/internal/api/apihelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

func overrideAbilityCombatFull(a *servicetypes.CombatAbility, ov *servicetypes.AbilityOverridesCombatFull) {
	if ov == nil {
		return
	}

	overrideAbilityDamage(a, &servicetypes.AbilityOverridesDamage{
		UseWpnProps:   ov.UseWpnProps,
		AttackType:    ov.AttackType,
		DamageType:    ov.DamageType,
		HPDamage:      ov.HPDamage,
		MPDamage:      ov.MPDamage,
		CTBDamage:     ov.CTBDamage,
		IsPiercing:    ov.IsPiercing,
		BreakDmgLimit: ov.BreakDmgLimit,
		ElementID:     ov.ElementID,
		HitAmount:     ov.HitAmount,
		ODTimeMax:     ov.ODTimeMax,
	})

	overrideAbilityCritChance(a, &servicetypes.AbilityOverridesCritChance{
		Critical:        ov.Critical,
		CriticalPlusVal: ov.CriticalPlusVal,
	})

	overrideAbilityHitChance(a, &servicetypes.AbilityOverridesHitChance{
		Range:       ov.Range,
		AccSource:   ov.AccSource,
		HitRate:     ov.HitRate,
		AccModifier: ov.AccModifier,
		Darkable:    ov.Darkable,
		Reflectable: ov.Reflectable,
	})

	overrideAbilityInflictChance(a, &servicetypes.AbilityOverridesInflictChance{
		InflictedStatuses: ov.InflictedStatuses,
	})
}

func overrideAbilityCritChance(a *servicetypes.CombatAbility, ov *servicetypes.AbilityOverridesCritChance) {
	if ov == nil {
		return
	}

	createDamageData := func() *servicetypes.AbilityDamageData {
		if a.DamageData == nil {
			a.DamageData = &servicetypes.AbilityDamageData{}
		}
		return a.DamageData
	}

	if ov.Critical != nil {
		createDamageData().Critical = ov.Critical
	}
	if ov.CriticalPlusVal != nil {
		createDamageData().CriticalPlusVal = ov.CriticalPlusVal
	}
}

func overrideAbilityHitChance(a *servicetypes.CombatAbility, ov *servicetypes.AbilityOverridesHitChance) {
	if ov == nil {
		return
	}

	if ov.UseWpnProps != nil {
		a.UseWpnProps = *ov.UseWpnProps
	}
	if ov.Range != nil {
		a.Range = ov.Range
	}
	if ov.AccSource != nil {
		a.AccSource = *ov.AccSource
	}
	if ov.HitRate != nil {
		a.HitRate = ov.HitRate
	}
	if ov.AccModifier != nil {
		a.AccModifier = new(float32(*ov.AccModifier))
	}
	if ov.Darkable != nil {
		a.Darkable = *ov.Darkable
	}
	if ov.Reflectable != nil {
		a.Reflectable = *ov.Reflectable
	}
}

func overrideAbilityInflictChance(a *servicetypes.CombatAbility, ov *servicetypes.AbilityOverridesInflictChance) {
	if ov == nil {
		return
	}

	if ov.UseWpnProps != nil {
		a.UseWpnProps = *ov.UseWpnProps
	}

	if ov.InflictedStatuses != nil {
		a.InflictedStatuses = overrideInflictedStatuses(a.InflictedStatuses, ov.InflictedStatuses)
	}
}

func overrideAbilityDamage(a *servicetypes.CombatAbility, ov *servicetypes.AbilityOverridesDamage) {
	if ov == nil {
		return
	}

	createDamageData := func() *servicetypes.AbilityDamageData {
		if a.DamageData == nil {
			a.DamageData = &servicetypes.AbilityDamageData{}
		}
		return a.DamageData
	}

	if ov.UseWpnProps != nil {
		a.UseWpnProps = *ov.UseWpnProps
	}
	if ov.AttackType != nil {
		createDamageData().AttackType = *ov.AttackType
	}
	if ov.DamageType != nil {
		createDamageData().DamageType = *ov.DamageType
	}
	if ov.HPDamage != nil {
		createDamageData().HPDamage = ah.ConvertObjPtr(ov.HPDamage, convertClassDamage)
	}
	if ov.MPDamage != nil {
		createDamageData().MPDamage = ah.ConvertObjPtr(ov.MPDamage, convertClassDamage)
	}
	if ov.CTBDamage != nil {
		createDamageData().CTBDamage = ah.ConvertObjPtr(ov.CTBDamage, convertClassDamage)
	}
	if ov.CanCrit != nil && *ov.CanCrit {
		createDamageData().Critical = new(string(database.CriticalTypeCrit))
	}
	if ov.IsPiercing != nil {
		createDamageData().IsPiercing = *ov.IsPiercing
	}
	if ov.BreakDmgLimit != nil {
		createDamageData().BreakDmgLimit = ov.BreakDmgLimit
	}
	if ov.HitAmount != nil {
		a.HitAmount = *ov.HitAmount
	}
	if ov.ODTimeMax != nil {
		a.OverdriveMaxTime = ov.ODTimeMax
	}

	if ov.ElementID != nil {
		element, _ := lookup.GetResourceByID(*ov.ElementID, lookup.L.ElementsID)
		createDamageData().Element = &element.Name
	}
}

func overrideInflictedStatuses(statuses map[string]int32, ov []servicetypes.InflictedStatus) map[string]int32 {
	for _, is := range ov {
		sc, _ := lookup.GetResourceByID(is.StatusConditionID, lookup.L.StatusConditionsID)

		if is.Probability == 0 {
			delete(statuses, sc.Name)
			continue
		}

		statuses[sc.Name] = is.Probability
	}

	return statuses
}
