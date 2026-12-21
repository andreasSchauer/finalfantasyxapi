package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func getUserDamage(p servicetypes.UserDamage, ignImmunities bool) (servicetypes.CombatUser, error) {
	return getCombatant(p, ignImmunities, newUserFns(
		getUserLookupDamage,
		populateCustomUserDamage,
		applyUserGlobalsDamage,
		applyUserStatusesDamage,
		overrideUserDamage,
	))
}

func getUserCritChance(p servicetypes.UserCritChance, ignImmunities bool) (servicetypes.CombatUser, error) {
	return getCombatant(p, ignImmunities, newUserFns(
		getUserLookupCritChance,
		populateCustomUserCritChance,
		applyUserGlobalsCritChance,
		noStatuses,
		overrideUserCritChance,
	))
}

func getUserHitChance(p servicetypes.UserHitChance, ignImmunities bool) (servicetypes.CombatUser, error) {
	return getCombatant(p, ignImmunities, newUserFns(
		getUserLookupHitChance,
		populateCustomUserHitChance,
		applyUserGlobalsHitChance,
		applyUserStatusesHitChance,
		overrideUserHitChance,
	))
}

func getUserInflictChance(p servicetypes.UserInflictChance, ignImmunities bool) (servicetypes.CombatUser, error) {
	return getCombatant(p, ignImmunities, newUserFns(
		getUserLookupInflictChance,
		populateCustomUserInflictChance,
		noGlobals,
		noStatuses,
		overrideUserInflictChance,
	))
}

func getUserCombatFull(p servicetypes.UserCombatFull, ignImmunities bool) (servicetypes.CombatUser, error) {
	return getCombatant(p, ignImmunities, newUserFns(
		getUserLookupCombatFull,
		populateCustomUserCombatFull,
		applyUserGlobalsCombatFull,
		applyUserStatusesCombatFull,
		overrideUserCombatFull,
	))
}
