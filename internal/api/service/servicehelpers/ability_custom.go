package servicehelpers

import (
	ah "github.com/andreasSchauer/finalfantasyxapi/internal/api/apihelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

func getCustomAbility[T any](a T, populateFn func(T, *servicetypes.CombatAbility)) servicetypes.CombatAbility {
	combatAbility := servicetypes.CombatAbility{
		Name: "custom ability",
	}

	populateFn(a, &combatAbility)

	return combatAbility
}

func populateCustomAbilityCombatFull(c servicetypes.AbilityCustomCombatFull, a *servicetypes.CombatAbility) {
	populateCustomAbilityDamage(servicetypes.AbilityCustomDamage{
		UseWpnProps:   c.UseWpnProps,
		AttackType:    c.AttackType,
		DamageType:    c.DamageType,
		HPDamage:      c.HPDamage,
		MPDamage:      c.MPDamage,
		CTBDamage:     c.CTBDamage,
		IsPiercing:    c.IsPiercing,
		BreakDmgLimit: c.BreakDmgLimit,
		ElementID:     c.ElementID,
		HitAmount:     c.HitAmount,
		ODTimeMax:     c.ODTimeMax,
	}, a)

	populateCustomAbilityCritChance(servicetypes.AbilityCustomCritChance{
		Critical:        c.Critical,
		CriticalPlusVal: c.CriticalPlusVal,
	}, a)

	populateCustomAbilityHitChance(servicetypes.AbilityCustomHitChance{
		Range:       c.Range,
		AccSource:   c.AccSource,
		HitRate:     c.HitRate,
		AccModifier: c.AccModifier,
		Darkable:    c.Darkable,
		Reflectable: c.Reflectable,
	}, a)

	populateCustomAbilityInflictChance(servicetypes.AbilityCustomInflictChance{
		InflictedStatuses: c.InflictedStatuses,
	}, a)
}

func populateCustomAbilityCritChance(ac servicetypes.AbilityCustomCritChance, a *servicetypes.CombatAbility) {
	if a.DamageData == nil {
		a.DamageData = &servicetypes.AbilityDamageData{}
	}

	a.DamageData.Critical = &ac.Critical
	a.DamageData.CriticalPlusVal = &ac.CriticalPlusVal
}

func populateCustomAbilityHitChance(ac servicetypes.AbilityCustomHitChance, a *servicetypes.CombatAbility) {
	a.UseWpnProps = ac.UseWpnProps
	a.Range = &ac.Range
	a.AccModifier = new(float32(ac.AccModifier))
	a.Darkable = ac.Darkable
	a.Reflectable = ac.Reflectable
}

func populateCustomAbilityInflictChance(ac servicetypes.AbilityCustomInflictChance, a *servicetypes.CombatAbility) {
	a.UseWpnProps = ac.UseWpnProps
	a.InflictedStatuses = infStatusMapFromInput(ac.InflictedStatuses)
}

func populateCustomAbilityDamage(ac servicetypes.AbilityCustomDamage, a *servicetypes.CombatAbility) {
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
