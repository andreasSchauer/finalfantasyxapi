package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
	"github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"
)


func GetTierByAgility(agility int32) seedtypes.AgilityTier {
	tiers := getAllAgilityTiers()
	var agilityTier seedtypes.AgilityTier

	for _, tier := range tiers {
		if agility >= tier.MinAgility && agility <= tier.MaxAgility {
			agilityTier = tier
			break
		}
	}

	return agilityTier
}

func getAllAgilityTiers() []seedtypes.AgilityTier {
	tiers := make([]seedtypes.AgilityTier, len(lookup.L.AgilityTiersID))

	for _, tier := range lookup.L.AgilityTiersID {
		tiers = append(tiers, tier)
	}

	return tiers
}