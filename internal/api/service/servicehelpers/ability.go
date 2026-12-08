// Package servicehelpers asjdasd
package servicehelpers

import (
	"fmt"
	"net/http"
	"slices"

	ah "github.com/andreasSchauer/finalfantasyxapi/internal/api/apihelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/errs"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
	"github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"
)

func GetAbility[C, O any](a servicetypes.AbilityParams[C, O], populateFn func(C, *servicetypes.CombatAbility), overrideFn func(*servicetypes.CombatAbility, *O)) (servicetypes.CombatAbility, error) {
	var combatAbility servicetypes.CombatAbility
	var err error

	if a.GetLookup() != nil {
		combatAbility, err = GetCombatAbilityFromLookup(*a.GetLookup())
		if err != nil {
			return servicetypes.CombatAbility{}, err
		}
	}

	if a.GetCustom() != nil {
		combatAbility = GetCustomAbility(*a.GetCustom(), populateFn)
	}

	if a.GetOverrides() != nil {
		overrideFn(&combatAbility, a.GetOverrides())
	}

	return combatAbility, nil
}

func GetAbilityDamage(a servicetypes.AbilityDamage) (servicetypes.CombatAbility, error) {
	combatAbility, err := GetAbility(a, PopulateCustomAbilityDamage, OverrideAbilityDamage)
	if err != nil {
		return servicetypes.CombatAbility{}, err
	}

	combatAbility.OverdriveTimeLeft = &a.ODTimeLeft

	return combatAbility, nil
}

func GetCustomAbility[T any](ac T, populateFn func(T, *servicetypes.CombatAbility)) servicetypes.CombatAbility {
	combatAbility := servicetypes.CombatAbility{
		Name: "custom ability",
	}

	populateFn(ac, &combatAbility)

	return combatAbility
}

// a populateFn that takes an AbilityCustomFull struct and simply calls the other four populateFns
// need to assemble the ac structs during the call, because I won't embed in the Full struct
// or maybe I'll make four fields for each of the four endpoints? but that might be too convoluted

func PopulateCustomAbilityCritChance(ac servicetypes.AbilityCustomCritChance, a *servicetypes.CombatAbility) {
	if a.DamageData == nil {
		a.DamageData = &servicetypes.AbilityDamageData{}
	}

	a.DamageData.Critical = &ac.Critical
	a.DamageData.CriticalPlusVal = &ac.CriticalPlusVal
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

func PopulateCustomAbilityHitChance(ac servicetypes.AbilityCustomHitChance, a *servicetypes.CombatAbility) {
	a.UseWpnProps = ac.UseWpnProps
	a.Range = &ac.Range
	a.AccModifier = new(float32(ac.AccModifier))
	a.Darkable = ac.Darkable
	a.Reflectable = ac.Reflectable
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

func PopulateCustomAbilityInflictChance(ac servicetypes.AbilityCustomInflictChance, a *servicetypes.CombatAbility) {
	a.UseWpnProps = ac.UseWpnProps
	a.InflictedStatuses = ah.ConvertObjSlice(ac.InflictedStatuses, convertInflictedStatus)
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

func GetCombatAbilityFromLookup(al servicetypes.AbilityLookup) (servicetypes.CombatAbility, error) {
	ability, bi, err := QuickAssembleAbility(al)
	if err != nil {
		return servicetypes.CombatAbility{}, err
	}

	combatAbility := servicetypes.CombatAbility{
		Ability:           ability,
		UseWpnProps:       bi.UseWpnProps,
		Range:             bi.Range,
		AccSource: 		   bi.Accuracy.AccSource,
		HitRate:           bi.Accuracy.HitRate,
		AccModifier:       bi.Accuracy.AccModifier,
		DamageData:        getAbilityDamageDataLookup(bi.Damage),
		Darkable:          slices.Contains(bi.AffectedBy, "darkness"),
		Reflectable:       slices.Contains(bi.AffectedBy, "reflect"),
		HitAmount:         bi.HitAmount,
		InflictedStatuses: ah.ConvertObjSlice(bi.InflictedStatusConditions, convertInflictedStatusLookup),
	}

	if ability.Type == database.AbilityTypeOverdriveAbility {
		overdrive, _ := lookup.GetResource(ability.Name, lookup.L.Overdrives)

		if overdrive.CountdownInSec != nil {
			countdown := *overdrive.CountdownInSec
			combatAbility.OverdriveMaxTime = new(float64(countdown))
		}
	}

	return combatAbility, nil
}

func getAbilityDamageDataLookup(d *seedtypes.Damage) *servicetypes.AbilityDamageData {
	if d == nil {
		return nil
	}

	return &servicetypes.AbilityDamageData{
		AttackType:      d.AttackType,
		DamageType:      d.DamageType,
		HPDamage:        ah.ConvertObjPtr(d.HP, convertClassDamageLookup),
		MPDamage:        ah.ConvertObjPtr(d.MP, convertClassDamageLookup),
		CTBDamage:       ah.ConvertObjPtr(d.CTB, convertClassDamageLookup),
		Critical:        d.Critical,
		CriticalPlusVal: d.CriticalPlusVal,
		IsPiercing:      d.IsPiercing,
		BreakDmgLimit:   d.BreakDmgLimit,
		Element:         d.Element,
	}
}

func convertClassDamage(cd servicetypes.ClassDamage) servicetypes.RespClassDamage {
	return servicetypes.RespClassDamage{
		Condition:      new("custom"),
		DamageFormula:  cd.DamageFormula,
		DamageConstant: cd.DamageConstant,
	}
}

func convertClassDamageLookup(cd seedtypes.ClassDamage) servicetypes.RespClassDamage {
	return servicetypes.RespClassDamage{
		Condition:      cd.Condition,
		DamageFormula:  cd.DamageFormula,
		DamageConstant: cd.DamageConstant,
	}
}

func convertInflictedStatusLookup(is seedtypes.InflictedStatus) servicetypes.RespInflictedStatus {
	status, _ := lookup.GetResourceByID(is.StatusConditionID, lookup.L.StatusConditionsID)

	return servicetypes.RespInflictedStatus{
		StatusCondition: status.Name,
		Probability:     is.Probability,
	}
}

func convertInflictedStatus(is servicetypes.InflictedStatus) servicetypes.RespInflictedStatus {
	status, _ := lookup.GetResourceByID(is.StatusConditionID, lookup.L.StatusConditionsID)

	return servicetypes.RespInflictedStatus{
		StatusCondition: status.Name,
		Probability:     is.Probability,
	}
}

func QuickAssembleAbility(abilityLookup servicetypes.AbilityLookup) (seedtypes.Ability, seedtypes.BattleInteraction, error) {
	ability, _ := lookup.GetResourceByID(abilityLookup.AbilityID, lookup.L.AbilitiesID)
	abilityType := string(ability.Type)
	abilityString := h.NameToString(ability.Name, ability.Version, &abilityType)
	interactionsAmt := h.Len32(ability.BattleInteractions)

	if interactionsAmt == 0 {
		return seedtypes.Ability{}, seedtypes.BattleInteraction{}, errs.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("ability '%s' doesn't have any battle interactions", abilityString), nil)
	}

	if abilityLookup.Interaction == nil {
		if interactionsAmt > 1 {
			return seedtypes.Ability{}, seedtypes.BattleInteraction{}, errs.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("ability '%s' has multiple battle interactions. use '%s.%s.%s' to specify the interaction", abilityString, ts.PfnAbility, ts.PfnLookup, ts.PfnInteraction), nil)
		}
		return ability, ability.BattleInteractions[0], nil
	}

	interactionID := *abilityLookup.Interaction

	if interactionID > interactionsAmt || interactionID <= 0 {
		return seedtypes.Ability{}, seedtypes.BattleInteraction{}, errs.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("provided interaction id '%d' used for ability '%s' is out of range. max id: %d", interactionID, abilityString, interactionsAmt), nil)
	}

	wantedBI := ability.BattleInteractions[interactionID-1]

	return ability, wantedBI, nil
}
