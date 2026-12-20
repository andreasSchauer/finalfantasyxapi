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
		OverrideTargetDamage,
	))
}

func getTargetCritChance(p servicetypes.TargetCritChance, ignImmunities bool) (servicetypes.CombatTarget, error) {
	return getCombatant(p, ignImmunities, newTargetFns(
		getTargetLookupCritChance,
		populateCustomTargetCritChance,
		applyTargetGlobalsCritChance,
		noStatuses,
		OverrideTargetCritChance,
	))
}

func getTargetHitChance(p servicetypes.TargetHitChance, ignImmunities bool) (servicetypes.CombatTarget, error) {
	return getCombatant(p, ignImmunities, newTargetFns(
		getTargetLookupHitChance,
		populateCustomTargetHitChance,
		applyTargetGlobalsHitChance,
		applyTargetStatusesHitChance,
		OverrideTargetHitChance,
	))
}

func getTargetInflictChance(p servicetypes.TargetInflictChance, ignImmunities bool) (servicetypes.CombatTarget, error) {
	return getCombatant(p, ignImmunities, newTargetFns(
		getTargetLookupInflictChance,
		populateCustomTargetInflictChance,
		noGlobals,
		applyTargetStatusesInflictChance,
		OverrideTargetInflictChance,
	))
}

func getTargetCombatFull(p servicetypes.TargetCombatFull, ignImmunities bool) (servicetypes.CombatTarget, error) {
	return getCombatant(p, ignImmunities, newTargetFns(
		getTargetLookupCombatFull,
		populateCustomTargetCombatFull,
		applyTargetGlobalsCombatFull,
		applyTargetStatusesCombatFull,
		OverrideTargetCombatFull,
	))
}