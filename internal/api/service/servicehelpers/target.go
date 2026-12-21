package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func getTargetDamage(p servicetypes.TargetDamage, ignImmunities bool) (servicetypes.CombatTarget, error) {
	return getCombatant(p, ignImmunities, newTargetFns(
		getTargetLookupDamage,
		populateCustomTargetDamage,
		applyTargetGlobalsDamage,
		applyTargetStatusesDamage,
		overrideTargetDamage,
	))
}

func getTargetCritChance(p servicetypes.TargetCritChance, ignImmunities bool) (servicetypes.CombatTarget, error) {
	return getCombatant(p, ignImmunities, newTargetFns(
		getTargetLookupCritChance,
		populateCustomTargetCritChance,
		applyTargetGlobalsCritChance,
		noStatuses,
		overrideTargetCritChance,
	))
}

func getTargetHitChance(p servicetypes.TargetHitChance, ignImmunities bool) (servicetypes.CombatTarget, error) {
	return getCombatant(p, ignImmunities, newTargetFns(
		getTargetLookupHitChance,
		populateCustomTargetHitChance,
		applyTargetGlobalsHitChance,
		applyTargetStatusesHitChance,
		overrideTargetHitChance,
	))
}

func getTargetInflictChance(p servicetypes.TargetInflictChance, ignImmunities bool) (servicetypes.CombatTarget, error) {
	return getCombatant(p, ignImmunities, newTargetFns(
		getTargetLookupInflictChance,
		populateCustomTargetInflictChance,
		noGlobals,
		applyTargetStatusesInflictChance,
		overrideTargetInflictChance,
	))
}

func getTargetCombatFull(p servicetypes.TargetCombatFull, ignImmunities bool) (servicetypes.CombatTarget, error) {
	return getCombatant(p, ignImmunities, newTargetFns(
		getTargetLookupCombatFull,
		populateCustomTargetCombatFull,
		applyTargetGlobalsCombatFull,
		applyTargetStatusesCombatFull,
		overrideTargetCombatFull,
	))
}
