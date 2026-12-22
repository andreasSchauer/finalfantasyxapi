package combat

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/apitypes"
	th "github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/typehelpers"
	sh "github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicehelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
	"github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"
)

func getMonsterCombatant[C, L any](ml L, fns monLookupFns[C, L]) (C, error) {
	var zero C

	combatant, autoAbilities, err := lookupMonsterCombatant(ml, fns.lookupFn, fns.initFn)
	if err != nil {
		return zero, err
	}

	buffs := getAutoAbilityBuffs(autoAbilities)
	fns.autoAbilityFn(&combatant, buffs)

	return combatant, nil
}

func lookupMonsterCombatant[C, L any](ml L, lookupFn func(L) (apitypes.Monster, error), initFn func(apitypes.Monster, seedtypes.Monster) C) (C, []string, error) {
	var zero C

	mon, err := lookupFn(ml)
	if err != nil {
		return zero, nil, err
	}

	monRaw, _ := lookup.GetResourceByID(mon.ID, lookup.L.MonstersID)
	combatant := initFn(mon, monRaw)

	return combatant, monRaw.AutoAbilities, nil
}

func userMonInit(mon apitypes.Monster, monRaw seedtypes.Monster) servicetypes.CombatUser {
	user := servicetypes.CombatUser{
		Name:          mon.Name,
		Version:       mon.Version,
		Specification: mon.Specification,
		Party:         servicetypes.BattlePartyOpponent,
		Distance:      mon.Distance,
		MaxHP:         th.GetBaseStatVal("hp", mon.BaseStats),
		MaxMP:         th.GetBaseStatVal("mp", mon.BaseStats),
		Strength:      th.GetBaseStatVal("strength", mon.BaseStats),
		Magic:         th.GetBaseStatVal("magic", mon.BaseStats),
		Luck:          th.GetBaseStatVal("luck", mon.BaseStats),
		Accuracy:      th.GetBaseStatVal("accuracy", mon.BaseStats),
		Properties:    monRaw.Properties,
	}

	initUserMonStatuses(&user, mon)

	return user
}

func targetMonInit(mon apitypes.Monster, monRaw seedtypes.Monster) servicetypes.CombatTarget {
	target := servicetypes.CombatTarget{
		Name:             mon.Name,
		Version:          mon.Version,
		Specification:    mon.Specification,
		Party:            servicetypes.BattlePartyOpponent,
		Distance:         mon.Distance,
		MaxHP:            th.GetBaseStatVal("hp", mon.BaseStats),
		MaxMP:            th.GetBaseStatVal("mp", mon.BaseStats),
		Defense:          th.GetBaseStatVal("defense", mon.BaseStats),
		Agility:          th.GetBaseStatVal("agility", mon.BaseStats),
		MagicDefense:     th.GetBaseStatVal("magic defense", mon.BaseStats),
		Luck:             th.GetBaseStatVal("luck", mon.BaseStats),
		Evasion:          th.GetBaseStatVal("evasion", mon.BaseStats),
		StatusResists:    statusResistMap(mon.StatusResists, mon.StatusImmunities),
		ElementalResists: elemResistSliceToMap(mon.ElemResists),
		Properties:       monRaw.Properties,
	}

	initTargetMonStatuses(&target, mon)

	return target
}

func initUserMonStatuses(user *servicetypes.CombatUser, mon apitypes.Monster) {
	statusHaste := string(database.HasteStatusHaste)

	if !sh.MonHasAppliedStatus(mon) {
		return
	}

	status := mon.AppliedState.AppliedStatus.StatusCondition.Name

	if status == statusHaste {
		user.HasteStatus = &statusHaste
		return
	}

	user.Statuses = append(user.Statuses, status)
}

func initTargetMonStatuses(target *servicetypes.CombatTarget, mon apitypes.Monster) {
	statusHaste := string(database.HasteStatusHaste)

	if !sh.MonHasAppliedStatus(mon) {
		return
	}

	status := mon.AppliedState.AppliedStatus.StatusCondition.Name

	if status == statusHaste {
		target.HasteStatus = &statusHaste
		return
	}

	target.Statuses = append(target.Statuses, status)
}