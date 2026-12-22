package combat

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/apitypes"
	sh "github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicehelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"
)

type monLookupFns[C, L any] struct {
	lookupFn      func(L) (apitypes.Monster, error)
	initFn        func(apitypes.Monster, seedtypes.Monster) C
	autoAbilityFn func(*C, AutoAbilityBuffs)
}

type playerLookupFns[C, L, F any, P PlayerType] struct {
	lookupFn      func(L) (P, []string)
	initFn        func(P) C
	fieldsFn      func(*C, F)
	autoAbilityFn func(*C, AutoAbilityBuffs)
}

func newUserMonFns[L any](lookupFn func(L) (apitypes.Monster, error)) monLookupFns[servicetypes.CombatUser, L] {
	return monLookupFns[servicetypes.CombatUser, L]{
		lookupFn:      lookupFn,
		initFn:        userMonInit,
		autoAbilityFn: applyUserAutoAbilities,
	}
}

func newTargetMonFns[L any](lookupFn func(L) (apitypes.Monster, error)) monLookupFns[servicetypes.CombatTarget, L] {
	return monLookupFns[servicetypes.CombatTarget, L]{
		lookupFn:      lookupFn,
		initFn:        targetMonInit,
		autoAbilityFn: applyTargetAutoAbilities,
	}
}

func newUserPlayerFns[L, F any, P PlayerType](lookupFn func(L) (P, []string), fieldsFn func(*servicetypes.CombatUser, F)) playerLookupFns[servicetypes.CombatUser, L, F, P] {
	return playerLookupFns[servicetypes.CombatUser, L, F, P]{
		lookupFn:      lookupFn,
		initFn:        userPlayerInit,
		fieldsFn:      fieldsFn,
		autoAbilityFn: applyUserAutoAbilities,
	}
}

func newTargetPlayerFns[L, F any, P PlayerType](lookupFn func(L) (P, []string), fieldsFn func(*servicetypes.CombatTarget, F)) playerLookupFns[servicetypes.CombatTarget, L, F, P] {
	return playerLookupFns[servicetypes.CombatTarget, L, F, P]{
		lookupFn:      lookupFn,
		initFn:        targetPlayerInit,
		fieldsFn:      fieldsFn,
		autoAbilityFn: applyTargetAutoAbilities,
	}
}

func userMonLookup(l servicetypes.MonsterLookup) (servicetypes.CombatUser, error) {
	return getMonsterCombatant(l, newUserMonFns(sh.QuickAssembleMonLookup))
}

func targetMonLookup(l servicetypes.MonsterLookup) (servicetypes.CombatTarget, error) {
	return getMonsterCombatant(l, newTargetMonFns(sh.QuickAssembleMonLookup))
}

func userMonDynStats(l servicetypes.MonsterLookupDynStats) (servicetypes.CombatUser, error) {
	return getMonsterCombatant(l, newUserMonFns(sh.QuickAssembleMonDynStats))
}

func targetMonDynStats(l servicetypes.MonsterLookupDynStats) (servicetypes.CombatTarget, error) {
	return getMonsterCombatant(l, newTargetMonFns(sh.QuickAssembleMonDynStats))
}

func userMonDynFull(l servicetypes.MonsterLookupDynFull) (servicetypes.CombatUser, error) {
	return getMonsterCombatant(l, newUserMonFns(sh.QuickAssembleMonDynFull))
}

func targetMonDynFull(l servicetypes.MonsterLookupDynFull) (servicetypes.CombatTarget, error) {
	return getMonsterCombatant(l, newTargetMonFns(sh.QuickAssembleMonDynFull))
}

func userCharLookup[PL PlayerLookup[servicetypes.CharLookup, F], F any](l PL, fieldsFn func(*servicetypes.CombatUser, F)) servicetypes.CombatUser {
	return getPlayerCombatant(l, newUserPlayerFns(getCharFromLookup, fieldsFn))
}

func targetCharLookup[PL PlayerLookup[servicetypes.CharLookup, F], F any](l PL, fieldsFn func(*servicetypes.CombatTarget, F)) servicetypes.CombatTarget {
	return getPlayerCombatant(l, newTargetPlayerFns(getCharFromLookup, fieldsFn))
}

func userCharLookupAA[PL PlayerLookup[servicetypes.CharLookupAA, F], F any](l PL, fieldsFn func(*servicetypes.CombatUser, F)) servicetypes.CombatUser {
	return getPlayerCombatant(l, newUserPlayerFns(getCharFromLookupAA, fieldsFn))
}

func targetCharLookupAA[PL PlayerLookup[servicetypes.CharLookupAA, F], F any](l PL, fieldsFn func(*servicetypes.CombatTarget, F)) servicetypes.CombatTarget {
	return getPlayerCombatant(l, newTargetPlayerFns(getCharFromLookupAA, fieldsFn))
}

func userAeonLookup[PL PlayerLookup[servicetypes.AeonLookup, F], F any](l PL, fieldsFn func(*servicetypes.CombatUser, F)) servicetypes.CombatUser {
	return getPlayerCombatant(l, newUserPlayerFns(getAeonFromLookup, fieldsFn))
}

func targetAeonLookup[PL PlayerLookup[servicetypes.AeonLookup, F], F any](l PL, fieldsFn func(*servicetypes.CombatTarget, F)) servicetypes.CombatTarget {
	return getPlayerCombatant(l, newTargetPlayerFns(getAeonFromLookup, fieldsFn))
}
