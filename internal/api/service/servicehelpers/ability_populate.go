package servicehelpers

import (
	ah "github.com/andreasSchauer/finalfantasyxapi/internal/api/apihelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

func PopulateCustomAbilityCombatFull(ac servicetypes.AbilityCustomCombatFull, a *servicetypes.CombatAbility) {
	PopulateCustomAbilityDamage(servicetypes.AbilityCustomDamage{
		UseWpnProps:   ac.UseWpnProps,
		AttackType:    ac.AttackType,
		DamageType:    ac.DamageType,
		HPDamage:      ac.HPDamage,
		MPDamage:      ac.MPDamage,
		CTBDamage:     ac.CTBDamage,
		IsPiercing:    ac.IsPiercing,
		BreakDmgLimit: ac.BreakDmgLimit,
		ElementID:     ac.ElementID,
		HitAmount:     ac.HitAmount,
		ODTimeMax:     ac.ODTimeMax,
	}, a)

	PopulateCustomAbilityCritChance(servicetypes.AbilityCustomCritChance{
		Critical:        ac.Critical,
		CriticalPlusVal: ac.CriticalPlusVal,
	}, a)

	PopulateCustomAbilityHitChance(servicetypes.AbilityCustomHitChance{
		Range:       ac.Range,
		AccSource:   ac.AccSource,
		HitRate:     ac.HitRate,
		AccModifier: ac.AccModifier,
		Darkable:    ac.Darkable,
		Reflectable: ac.Reflectable,
	}, a)

	PopulateCustomAbilityInflictChance(servicetypes.AbilityCustomInflictChance{
		InflictedStatuses: ac.InflictedStatuses,
	}, a)
}

func PopulateCustomAbilityCritChance(ac servicetypes.AbilityCustomCritChance, a *servicetypes.CombatAbility) {
	if a.DamageData == nil {
		a.DamageData = &servicetypes.AbilityDamageData{}
	}

	a.DamageData.Critical = &ac.Critical
	a.DamageData.CriticalPlusVal = &ac.CriticalPlusVal
}

func PopulateCustomAbilityHitChance(ac servicetypes.AbilityCustomHitChance, a *servicetypes.CombatAbility) {
	a.UseWpnProps = ac.UseWpnProps
	a.Range = &ac.Range
	a.AccModifier = new(float32(ac.AccModifier))
	a.Darkable = ac.Darkable
	a.Reflectable = ac.Reflectable
}

func PopulateCustomAbilityInflictChance(ac servicetypes.AbilityCustomInflictChance, a *servicetypes.CombatAbility) {
	a.UseWpnProps = ac.UseWpnProps
	a.InflictedStatuses = inflictedStatusMapOv(ac.InflictedStatuses)
}

func PopulateCustomAbilityDamage(ac servicetypes.AbilityCustomDamage, a *servicetypes.CombatAbility) {
	a.UseWpnProps = ac.UseWpnProps
	a.HitAmount = ac.HitAmount
	a.OverdriveMaxTime = ac.ODTimeMax

	if a.DamageData == nil {
		a.DamageData = &servicetypes.AbilityDamageData{}
	}

	a.DamageData.AttackType = ac.AttackType
	a.DamageData.DamageType = ac.DamageType
	a.DamageData.HPDamage = ah.ConvertObjPtr(ac.HPDamage, convertClassDamage)
	a.DamageData.MPDamage = ah.ConvertObjPtr(ac.MPDamage, convertClassDamage)
	a.DamageData.CTBDamage = ah.ConvertObjPtr(ac.CTBDamage, convertClassDamage)
	a.DamageData.IsPiercing = ac.IsPiercing
	a.DamageData.BreakDmgLimit = ac.BreakDmgLimit

	if ac.CanCrit {
		a.DamageData.Critical = new(string(database.CriticalTypeCrit))
	}

	if ac.ElementID != nil {
		element, _ := lookup.GetResourceByID(*ac.ElementID, lookup.L.ElementsID)
		a.DamageData.Element = &element.Name
	}
}
