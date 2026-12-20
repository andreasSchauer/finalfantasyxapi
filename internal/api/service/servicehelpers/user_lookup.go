package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func getUserLookupDamage(l servicetypes.UserLookupDamage) (servicetypes.CombatUser, error) {
	switch {
	case l.Monster != nil:
		return userMonDynFull(*l.Monster)
	case l.Char != nil:
		return userCharLookupAA(*l.Char, applyCharUserFieldsDamage), nil
	case l.Aeon != nil:
		return userAeonLookup(*l.Aeon, applyUserFieldsDamage), nil
	default:
		return servicetypes.CombatUser{}, nil
	}
}

func getUserLookupCritChance(l servicetypes.UserLookupCritChance) (servicetypes.CombatUser, error) {
	switch {
	case l.Monster != nil:
		return userMonLookup(*l.Monster)
	case l.Char != nil:
		return userCharLookup(*l.Char, applyUserFieldsCritChance), nil
	case l.Aeon != nil:
		return userAeonLookup(*l.Aeon, applyUserFieldsCritChance), nil
	default:
		return servicetypes.CombatUser{}, nil
	}
}

func getUserLookupHitChance(l servicetypes.UserLookupHitChance) (servicetypes.CombatUser, error) {
	switch {
	case l.Monster != nil:
		return userMonDynStats(*l.Monster)
	case l.Char != nil:
		return userCharLookup(*l.Char, applyUserFieldsHitChance), nil
	case l.Aeon != nil:
		return userAeonLookup(*l.Aeon, applyUserFieldsHitChance), nil
	default:
		return servicetypes.CombatUser{}, nil
	}
}

func getUserLookupInflictChance(l servicetypes.UserLookupInflictChance) (servicetypes.CombatUser, error) {
	switch {
	case l.Monster != nil:
		return userMonLookup(*l.Monster)
	case l.Char != nil:
		return userCharLookupAA(*l.Char, noFields[servicetypes.CombatUser]), nil
	case l.Aeon != nil:
		return userAeonLookup(*l.Aeon, noFields[servicetypes.CombatUser]), nil
	default:
		return servicetypes.CombatUser{}, nil
	}
}

func getUserLookupCombatFull(l servicetypes.UserLookupCombatFull) (servicetypes.CombatUser, error) {
	switch {
	case l.Monster != nil:
		return userMonDynFull(*l.Monster)
	case l.Char != nil:
		return userCharLookupAA(*l.Char, applyCharUserFieldsCombatFull), nil
	case l.Aeon != nil:
		return userAeonLookup(*l.Aeon, applyUserFieldsCombatFull), nil
	default:
		return servicetypes.CombatUser{}, nil
	}
}