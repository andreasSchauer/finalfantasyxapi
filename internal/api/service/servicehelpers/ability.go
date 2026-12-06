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

func GetCustomAbilityCritChance(ac servicetypes.AbilityCustomCritChance) servicetypes.CombatAbility {
	return servicetypes.CombatAbility{
		Name: "custom ability",
		DamageData: &servicetypes.AbilityDamageData{
			Critical:        &ac.Critical,
			CriticalPlusVal: &ac.CriticalPlusVal,
		},
	}
}

func GetCustomAbilityHitChance(ac servicetypes.AbilityCustomHitChance) servicetypes.CombatAbility {
	return servicetypes.CombatAbility{
		Name:        "custom ability",
		UseWpnProps: ac.UseWpnProps,
		Range:       &ac.Range,
		AccModifier: new(float32(ac.AccModifier)),
		Darkable:    ac.Darkable,
		Reflectable: ac.Reflectable,
	}
}

func GetCustomAbilityInflictChance(ac servicetypes.AbilityCustomInflictChance) servicetypes.CombatAbility {
	return servicetypes.CombatAbility{
		Name:				"custom ability",
		UseWpnProps: 		ac.UseWpnProps,
		InflictedStatuses:  ah.ConvertObjSlice(ac.InflictedStatuses, convertInflictedStatus),
	}
}

func GetCustomAbilityDamage(ac servicetypes.AbilityCustomDamage) servicetypes.CombatAbility {
	combatAbility := servicetypes.CombatAbility{
		Name:		 		"custom ability",
		UseWpnProps: 		ac.UseWpnProps,
		HitAmount: 	 		ac.HitAmount,
		OverdriveMaxTime:   ac.ODTimeMax,
		DamageData:  		&servicetypes.AbilityDamageData{
			AttackType: 	ac.AttackType,
			DamageType: 	ac.DamageType,
			HPDamage:   	ah.ConvertObjPtr(ac.HPDamage, convertClassDamage),
			MPDamage:   	ah.ConvertObjPtr(ac.MPDamage, convertClassDamage),
			CTBDamage:  	ah.ConvertObjPtr(ac.CTBDamage, convertClassDamage),
			IsPiercing: 	ac.IsPiercing,
			BreakDmgLimit: 	ac.BreakDmgLimit,
		},
	}

	if ac.CanCrit {
		combatAbility.DamageData.Critical = new(string(database.CriticalTypeCrit))
	}

	if ac.ElementID != nil {
		element, _ := lookup.GetResourceByID(*ac.ElementID, lookup.L.ElementsID)
		combatAbility.DamageData.Element = &element.Name
	}

	return combatAbility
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
