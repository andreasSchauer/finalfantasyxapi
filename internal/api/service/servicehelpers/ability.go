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

func GetAbilityCombatFull(a servicetypes.AbilityCombatFull) (servicetypes.CombatAbility, error) {
	combatAbility, err := GetAbility(a, PopulateCustomAbilityCombatFull, OverrideAbilityCombatFull)
	if err != nil {
		return servicetypes.CombatAbility{}, err
	}

	combatAbility.OverdriveTimeLeft = &a.ODTimeLeft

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

func GetCustomAbility[T any](ac T, populateFn func(T, *servicetypes.CombatAbility)) servicetypes.CombatAbility {
	combatAbility := servicetypes.CombatAbility{
		Name: "custom ability",
	}

	populateFn(ac, &combatAbility)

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
