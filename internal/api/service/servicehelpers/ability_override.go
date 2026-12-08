package servicehelpers

import (
	ah "github.com/andreasSchauer/finalfantasyxapi/internal/api/apihelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

func OverrideAbilityCombatFull(a *servicetypes.CombatAbility, ac *servicetypes.AbilityOverridesCombatFull) {
	OverrideAbilityDamage(a, &servicetypes.AbilityOverridesDamage{
		UseWpnProps: 	ac.UseWpnProps,
		AttackType: 	ac.AttackType,
		DamageType: 	ac.DamageType,
		HPDamage: 		ac.HPDamage,
		MPDamage: 		ac.MPDamage,
		CTBDamage: 		ac.CTBDamage,
		IsPiercing: 	ac.IsPiercing,
		BreakDmgLimit: 	ac.BreakDmgLimit,
		ElementID: 		ac.ElementID,
		HitAmount: 		ac.HitAmount,
		ODTimeMax: 		ac.ODTimeMax,
	})

	OverrideAbilityCritChance(a, &servicetypes.AbilityOverridesCritChance{
		Critical: 		 ac.Critical,
		CriticalPlusVal: ac.CriticalPlusVal,
	})

	OverrideAbilityHitChance(a, &servicetypes.AbilityOverridesHitChance{
		Range: 			ac.Range,
		AccSource: 		ac.AccSource,
		HitRate: 		ac.HitRate,
		AccModifier: 	ac.AccModifier,
		Darkable: 		ac.Darkable,
		Reflectable: 	ac.Reflectable,
	})

	OverrideAbilityInflictChance(a, &servicetypes.AbilityOverridesInflictChance{
		InflictedStatuses: ac.InflictedStatuses,
	})
}


func OverrideAbilityCritChance(a *servicetypes.CombatAbility, ov *servicetypes.AbilityOverridesCritChance) {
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


func OverrideAbilityHitChance(a *servicetypes.CombatAbility, ov *servicetypes.AbilityOverridesHitChance) {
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

func OverrideAbilityInflictChance(a *servicetypes.CombatAbility, ov *servicetypes.AbilityOverridesInflictChance) {
	if ov == nil {
		return
	}

	if ov.UseWpnProps != nil {
		a.UseWpnProps = *ov.UseWpnProps
	}

	if ov.InflictedStatuses != nil {
		a.InflictedStatuses = overrideInflictedStatuses(ov.InflictedStatuses, a.InflictedStatuses)
	}
}

func overrideInflictedStatuses(ov []servicetypes.InflictedStatus, a []servicetypes.RespInflictedStatus) []servicetypes.RespInflictedStatus {
	isMap := make(map[string]int32)

	for _, is := range a {
		isMap[is.StatusCondition] = is.Probability
	}

	for _, is := range ov {
		sc, _ := lookup.GetResourceByID(is.StatusConditionID, lookup.L.StatusConditionsID)
		isMap[sc.Name] = is.Probability
	}

	var inflictedStatuses []servicetypes.RespInflictedStatus

	for name, prob := range isMap {
		if prob > 0 {
			is := servicetypes.RespInflictedStatus{
				StatusCondition: name,
				Probability: prob,
			}
			inflictedStatuses = append(inflictedStatuses, is)
		}
	}

	return inflictedStatuses
}


func OverrideAbilityDamage(a *servicetypes.CombatAbility, ov *servicetypes.AbilityOverridesDamage) {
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

	if ov.ElementID != nil {
		element, _ := lookup.GetResourceByID(*ov.ElementID, lookup.L.ElementsID)
		createDamageData().Element = &element.Name
	}

	if ov.HitAmount != nil {
		a.HitAmount = *ov.HitAmount
	}

	if ov.ODTimeMax != nil {
		a.OverdriveMaxTime = ov.ODTimeMax
	}
}