package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func getUserDamage(p servicetypes.UserDamage) (servicetypes.CombatUser, error) {
	var user servicetypes.CombatUser
	var err error
	
	if p.Lookup != nil {
		user, err = getUserLookupDamage(*p.Lookup)
		if err != nil {
			return servicetypes.CombatUser{}, err
		}
	}

	if p.Custom != nil {
		user = GetCustomUser(*p.Custom, populateCustomUserDamage)
	}
		
	/*
	- apply global fields, calc hpCritical, apply sos-statuses, and deal with status paradoxes)
	- if protect is false, but the user has sos-protect, what gets priority?

	if p.Overrides != nil {
		applyUserOverridesDamage
	}
	*/

	return user, nil
}
