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
		OverrideUserDamage,
	))
}

func getUserCritChance(p servicetypes.UserCritChance, ignImmunities bool) (servicetypes.CombatUser, error) {
	return getCombatant(p, ignImmunities, newUserFns(
		getUserLookupCritChance,
		populateCustomUserCritChance,
		applyUserGlobalsCritChance,
		noStatuses,
		OverrideUserCritChance,
	))
}

func getUserHitChance(p servicetypes.UserHitChance, ignImmunities bool) (servicetypes.CombatUser, error) {
	return getCombatant(p, ignImmunities, newUserFns(
		getUserLookupHitChance,
		populateCustomUserHitChance,
		applyUserGlobalsHitChance,
		applyUserStatusesHitChance,
		OverrideUserHitChance,
	))
}

func getUserInflictChance(p servicetypes.UserInflictChance, ignImmunities bool) (servicetypes.CombatUser, error) {
	return getCombatant(p, ignImmunities, newUserFns(
		getUserLookupInflictChance,
		populateCustomUserInflictChance,
		noGlobals,
		noStatuses,
		OverrideUserInflictChance,
	))
}

func getUserCombatFull(p servicetypes.UserCombatFull, ignImmunities bool) (servicetypes.CombatUser, error) {
	return getCombatant(p, ignImmunities, newUserFns(
		getUserLookupCombatFull,
		populateCustomUserCombatFull,
		applyUserGlobalsCombatFull,
		applyUserStatusesCombatFull,
		OverrideUserCombatFull,
	))
}