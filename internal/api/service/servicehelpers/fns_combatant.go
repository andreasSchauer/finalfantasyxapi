package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

type combatantFns[CO any, L, C, O, G, S any] struct {
	lookupFn		func(L) (CO, error)
	customFn		func(C, *CO)
	globalsFn		func(*CO, G)
	statusFn		func(*CO, S) error
	overridesFn		func(*CO, *O)
	customInitFn	func(C, func(C, *CO)) CO
	sosFn			func(*CO)
	immunityFn 		func(*CO, bool) error

}

func getCombatant[CO any, L, C, O, G, S any, P servicetypes.CombatantParams[L, C, O, G, S]](p P, ignImmunities bool, fns combatantFns[CO, L, C, O, G, S]) (CO, error) {
	var combatant CO
	var zero CO
	var err error
	
	if p.GetLookup() != nil {
		combatant, err = fns.lookupFn(*p.GetLookup())
		if err != nil {
			return zero, err
		}
	}

	if p.GetCustom() != nil {
		combatant = fns.customInitFn(*p.GetCustom(), fns.customFn)
	}

	fns.sosFn(&combatant)
	fns.globalsFn(&combatant, p.GetGlobalFields())
	
	err = fns.statusFn(&combatant, p.GetStatuses())
	if err != nil {
		return zero, err
	}
	
	err = fns.immunityFn(&combatant, ignImmunities)
	if err != nil {
		return zero, err
	}
	
	if p.GetOverrides() != nil {
		fns.overridesFn(&combatant, p.GetOverrides())
	}

	return combatant, nil
}


func newUserFns[L, C, O, G, S any](lookupFn func(L) (servicetypes.CombatUser, error), customFn func(C, *servicetypes.CombatUser), globalsFn func(*servicetypes.CombatUser, G), statusFn func(*servicetypes.CombatUser, S) error, overridesFn func(*servicetypes.CombatUser, *O)) combatantFns[servicetypes.CombatUser, L, C, O, G, S] {
	return combatantFns[servicetypes.CombatUser, L, C, O, G, S]{
		lookupFn:    	lookupFn,
		customFn:    	customFn,
		globalsFn:   	globalsFn,
		statusFn:    	statusFn,
		overridesFn: 	overridesFn,
		customInitFn: 	GetCustomUser,
		sosFn: 			applyUserSosStatuses,
		immunityFn: 	checkUserStatusImmunities,
	}
}

func newTargetFns[L, C, O, G, S any](lookupFn func(L) (servicetypes.CombatTarget, error), customFn func(C, *servicetypes.CombatTarget), globalsFn func(*servicetypes.CombatTarget, G), statusFn func(*servicetypes.CombatTarget, S) error, overridesFn func(*servicetypes.CombatTarget, *O)) combatantFns[servicetypes.CombatTarget, L, C, O, G, S] {
	return combatantFns[servicetypes.CombatTarget, L, C, O, G, S]{
		lookupFn:    	lookupFn,
		customFn:    	customFn,
		globalsFn:   	globalsFn,
		statusFn:    	statusFn,
		overridesFn: 	overridesFn,
		customInitFn: 	GetCustomTarget,
		sosFn: 			applyTargetSosStatuses,
		immunityFn: 	checkTargetStatusImmunities,
	}
}

func noGlobals[U any](*U, struct{}) {}

func noStatuses[U any](*U, struct{}) error {
	return nil
}