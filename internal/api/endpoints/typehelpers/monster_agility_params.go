package typehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/apilookups"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/apiresource"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/apitypes"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/handlerinput"

	"github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"
)


func CalcMonAgilityParams(mon *apitypes.Monster, agilityTier seedtypes.AgilityTier) {
	tickspeed := agilityTier.TickSpeed

	if appliedStateHaste(mon) {
		tickspeed /= 2
	}

	agilityParams := apitypes.AgilityParams{
		AgilityTier: handlerinput.IDToUnnamedAPIResource(apilookups.E.AgilityTiers, agilityTier.ID),
		TickSpeed:   tickspeed,
		MinICV:      agilityTier.MonsterMinICV,
		MaxICV:      agilityTier.MonsterMaxICV,
	}

	fs := handlerinput.NameToNamedAPIResource(apilookups.E.AutoAbilities, "first strike", nil)
	if apiresource.ResourcesContain(mon.AutoAbilities, fs) {
		agilityParams.MinICV, agilityParams.MaxICV = GetEqualICVs(-1)
	}

	mon.AgilityParameters = &agilityParams
}

func appliedStateHaste(mon *apitypes.Monster) bool {
	if mon.AppliedState == nil {
		return false
	}

	if mon.AppliedState.AppliedStatus == nil {
		return false
	}

	return mon.AppliedState.AppliedStatus.StatusCondition.NameIs("haste", nil)
}