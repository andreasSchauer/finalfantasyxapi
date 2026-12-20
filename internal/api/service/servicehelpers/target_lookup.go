package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func getTargetLookupDamage(l servicetypes.TargetLookupDamage) (servicetypes.CombatTarget, error) {
	switch {
	case l.Monster != nil:
		return targetMonDynFull(*l.Monster)
	case l.Char != nil:
		return targetCharLookupAA(*l.Char, applyTargetFieldsDamage), nil
	case l.Aeon != nil:
		return targetAeonLookup(*l.Aeon, applyTargetFieldsDamage), nil
	default:
		return servicetypes.CombatTarget{}, nil
	}
}

func getTargetLookupCritChance(l servicetypes.TargetLookupCritChance) (servicetypes.CombatTarget, error) {
	switch {
	case l.Monster != nil:
		return targetMonLookup(*l.Monster)
	case l.Char != nil:
		return targetCharLookup(*l.Char, applyTargetFieldsCritChance), nil
	case l.Aeon != nil:
		return targetAeonLookup(*l.Aeon, applyTargetFieldsCritChance), nil
	default:
		return servicetypes.CombatTarget{}, nil
	}
}

func getTargetLookupHitChance(l servicetypes.TargetLookupHitChance) (servicetypes.CombatTarget, error) {
	switch {
	case l.Monster != nil:
		return targetMonDynStats(*l.Monster)
	case l.Char != nil:
		return targetCharLookup(*l.Char, applyTargetFieldsHitChance), nil
	case l.Aeon != nil:
		return targetAeonLookup(*l.Aeon, applyTargetFieldsHitChance), nil
	default:
		return servicetypes.CombatTarget{}, nil
	}
}

func getTargetLookupInflictChance(l servicetypes.TargetLookupInflictChance) (servicetypes.CombatTarget, error) {
	switch {
	case l.Monster != nil:
		return targetMonLookup(*l.Monster)
	case l.Char != nil:
		return targetCharLookupAA(*l.Char, noFields[servicetypes.CombatTarget]), nil
	case l.Aeon != nil:
		return targetAeonLookup(*l.Aeon, noFields[servicetypes.CombatTarget]), nil
	default:
		return servicetypes.CombatTarget{}, nil
	}
}

func getTargetLookupCombatFull(l servicetypes.TargetLookupCombatFull) (servicetypes.CombatTarget, error) {
	switch {
	case l.Monster != nil:
		return targetMonDynFull(*l.Monster)
	case l.Char != nil:
		return targetCharLookupAA(*l.Char, applyTargetFieldsCombatFull), nil
	case l.Aeon != nil:
		return targetAeonLookup(*l.Aeon, applyTargetFieldsCombatFull), nil
	default:
		return servicetypes.CombatTarget{}, nil
	}
}