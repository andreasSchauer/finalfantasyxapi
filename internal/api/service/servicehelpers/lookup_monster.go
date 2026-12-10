package servicehelpers

import (
	ah "github.com/andreasSchauer/finalfantasyxapi/internal/api/apihelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/apilookups"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/apiresource"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/apiconvert"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/apitypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/get"
	th "github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/typehelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/handlerinput"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)


func GetCombatUserFromMonLookup[T any](ml T, assembleFn func(T) (apitypes.Monster, error)) (servicetypes.CombatUser, []string, error) {
	mon, err := assembleFn(ml)
	if err != nil {
		return servicetypes.CombatUser{}, nil, err
	}

	monRaw, _ := lookup.GetResourceByID(mon.ID, lookup.L.MonstersID)

	combatUser := servicetypes.CombatUser{
		Name: 			mon.Name,
		Version: 		mon.Version,
		Specification: 	mon.Specification,
		Party: 			servicetypes.BattlePartyOpponent,
		Distance: 		mon.Distance,
		MaxHP: 			th.GetBaseStatVal("hp", mon.BaseStats),
		MaxMP: 			th.GetBaseStatVal("mp", mon.BaseStats),
		Strength: 		th.GetBaseStatVal("strength", mon.BaseStats),
		Magic: 			th.GetBaseStatVal("magic", mon.BaseStats),
		Luck: 			th.GetBaseStatVal("luck", mon.BaseStats),
		Accuracy: 		th.GetBaseStatVal("accuracy", mon.BaseStats),
		Properties: 	monRaw.Properties,
	}

	if MonHasAppliedStatus(mon) {
		combatUser.Statuses = append(combatUser.Statuses, mon.AppliedState.AppliedStatus.StatusCondition.Name)
	}

	return combatUser, monRaw.AutoAbilities, nil
}



func QuickAssembleMonLookup(ml servicetypes.MonsterLookup) (apitypes.Monster, error) {
	return QuickAssembleMon(ml.MonsterID, ml.AltState)
}

func QuickAssembleMon(monID int32, altStatePtr *int32) (apitypes.Monster, error) {
	monsterLookup, _ := lookup.GetResourceByID(monID, lookup.L.MonstersID)

	monster := apitypes.Monster{
		ID:               monsterLookup.ID,
		Name:             monsterLookup.Name,
		Version:          monsterLookup.Version,
		Specification:    monsterLookup.Specification,
		HasOverdrive:     monsterLookup.HasOverdrive,
		IsUnderwater:     monsterLookup.IsUnderwater,
		IsZombie:         monsterLookup.IsZombie,
		Distance:         monsterLookup.Distance,
		Properties:       handlerinput.NamesToNamedAPIResources(apilookups.E.Properties, monsterLookup.Properties),
		AutoAbilities:    handlerinput.NamesToNamedAPIResources(apilookups.E.AutoAbilities, monsterLookup.AutoAbilities),
		StealGil:         monsterLookup.StealGil,
		DoomCountdown:    monsterLookup.DoomCountdown,
		PoisonRate:       monsterLookup.PoisonRate,
		ThreatenChance:   monsterLookup.ThreatenChance,
		ZanmatoLevel:     monsterLookup.ZanmatoLevel,
		BaseStats:        apilookups.E.Stats.ToResAmtType(monsterLookup.BaseStats, th.NewBaseStat),
		ElemResists:      get.MonsterElemResists(monsterLookup.ElemResists),
		StatusImmunities: handlerinput.NamesToNamedAPIResources(apilookups.E.StatusConditions, monsterLookup.StatusImmunities),
		StatusResists:    apilookups.E.StatusConditions.ToResAmtType(monsterLookup.StatusResists, th.NewStatusResist),
		Abilities:        ah.ConvertObjSlice(monsterLookup.Abilities, apiconvert.MonsterAbility),
		AlteredStates:    get.MonsterAlteredStates(nil, monsterLookup),
	}

	err := get.ApplyAlteredStateFromJSON(&monster, altStatePtr)
	if err != nil {
		return apitypes.Monster{}, err
	}

	getMonsterAgilityParams(&monster, th.GetBaseStatVal("agility", monster.BaseStats))

	return monster, nil
}

func QuickAssembleMonDynStats(monLookup servicetypes.MonsterLookupDynStats) (apitypes.Monster, error) {
	mon, err := QuickAssembleMon(monLookup.MonsterID, monLookup.AltState)
	if err != nil {
		return apitypes.Monster{}, err
	}

	applyRonsoStats(&mon, monLookup.KimahriStats)
	applyPossessedAeonStats(&mon, monLookup.YunaStats, monLookup.Battles)

	return mon, nil
}

func QuickAssembleMonDynFull(monLookup servicetypes.MonsterLookupDynFull) (apitypes.Monster, error) {
	mon, err := QuickAssembleMonDynStats(monLookup.MonsterLookupDynStats)
	if err != nil {
		return apitypes.Monster{}, err
	}

	err = applyOmnisElements(&mon, monLookup.OmnisElements)
	if err != nil {
		return apitypes.Monster{}, err
	}

	return mon, err
}


func applyRonsoStats(mon *apitypes.Monster, kimahriStats *servicetypes.KimahriStats) {
	allowedStatIDs := []int32{1, 3, 5, 7}

	if kimahriStats != nil {
		th.ReplaceRonsoStats(mon, kimahriStats.ToStatCalcMap(), allowedStatIDs)
	}
}


func applyPossessedAeonStats(mon *apitypes.Monster, yunaStats *servicetypes.YunaStats, battles *int32) {
	allowedStatIDs := []int32{1, 3, 4, 5, 6, 7, 9, 10}

	aeonLookup, _ := lookup.GetResource(mon.Name, lookup.L.Aeons)
	aeon := &apitypes.Aeon{
		ID:        aeonLookup.ID,
		Name:      aeonLookup.Name,
		BaseStats: th.GetAeonBaseStats(aeonLookup),
	}

	if battles != nil {
		th.CalcAeonStatsBattles(aeon, *battles)
	}

	if yunaStats != nil {
		th.CalcAeonStatsYuna(aeon, yunaStats.ToStatCalcMap())
	}

	aeonStatMap := apiresource.GetResAmtTypeMap(aeon.BaseStats)
	mon.BaseStats = th.ReplaceBaseStats(mon.BaseStats, aeonStatMap, allowedStatIDs)
}


func applyOmnisElements(mon *apitypes.Monster, code *string) error {
	if code == nil {
		return nil
	}
	
	circleCounts, err := th.GetOmnisCircleCounts(*code)
	if err != nil {
		return err
	}

	return th.CalcOmnisElements(mon, circleCounts)
}


func getMonsterAgilityParams(mon *apitypes.Monster, agility int32) {
	agilityTier := GetTierByAgility(agility)
	th.CalcMonAgilityParams(mon, agilityTier)
}