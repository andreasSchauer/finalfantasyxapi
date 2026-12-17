package servicehelpers

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/errs"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
	"github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"
)

func GetCombatAbilityFromLookup(al servicetypes.AbilityLookup) (servicetypes.CombatAbility, error) {
	ability, bi, err := QuickAssembleAbility(al)
	if err != nil {
		return servicetypes.CombatAbility{}, err
	}

	combatAbility := servicetypes.CombatAbility{
		Ability:           ability,
		UseWpnProps:       bi.UseWpnProps,
		Range:             bi.Range,
		AccSource:         bi.Accuracy.AccSource,
		HitRate:           bi.Accuracy.HitRate,
		AccModifier:       bi.Accuracy.AccModifier,
		DamageData:        getAbilityDamageDataLookup(bi.Damage),
		Darkable:          slices.Contains(bi.AffectedBy, "darkness"),
		Reflectable:       slices.Contains(bi.AffectedBy, "reflect"),
		HitAmount:         bi.HitAmount,
		InflictedStatuses: inflictedStatusMap(bi.InflictedStatusConditions),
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
