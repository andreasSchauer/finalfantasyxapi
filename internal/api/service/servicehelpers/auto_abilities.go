package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
	"github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"
)


type AutoAbilityBuffs struct {
	StrengthPlus		int32					// char
	DefensePlus      	int32					// char
	MagicPlus			int32					// char
	MagDefensePlus   	int32					// char
	BreakDmgLimit   	bool					// char/aeon
	Alchemy         	bool					// char
	MagicBooster    	bool					// char
	OnHitElements   	[]string				// char
	OnHitStatuses 		map[string]int32		// char
	ElemResists			map[string]float64		// char/aeon
	StatusResists		map[string]int32		// char/aeon
	Properties      	[]string				// char
	Statuses        	[]string				// char/monster
	SosStatuses        	[]string				// char
}

func buffsInit() AutoAbilityBuffs {
	return AutoAbilityBuffs{
		ElemResists: map[string]float64{
			"fire": 		1,
			"lightning": 	1,
			"water": 		1,
			"ice": 			1,
			"holy": 		1,
		},
		OnHitStatuses: make(map[string]int32),
		StatusResists: make(map[string]int32),
	}
}


// after the user/target is received via lookup, this function gets called. custom users/targets don't call it
func getAutoAbilityBuffs(autoAbilities []string) AutoAbilityBuffs {
	buffs := buffsInit()

	if len(autoAbilities) == 0 {
		return buffs
	}

	for _, name := range autoAbilities {
		aa, _ := lookup.GetResource(name, lookup.L.AutoAbilities)
		
		buffs.namedAbilities(aa)
		buffs.addedProp(aa)
		buffs.onHitElement(aa)
		buffs.addedStatuses(aa)
		buffs.addedElemResist(aa)
		buffs.onHitStatus(aa)
		buffs.addedStatusResists(aa)
		buffs.statPlus(aa)
	}

	return buffs
}

func (buffs *AutoAbilityBuffs) namedAbilities(aa seedtypes.AutoAbility) {
	if aa.Name == "magic booster" {
		buffs.MagicBooster = true
	}

	if aa.Name == "alchemy" {
		buffs.Alchemy = true
	}

	if aa.Name == "break damage limit" {
		buffs.BreakDmgLimit = true
	}
}

func (buffs *AutoAbilityBuffs) addedProp(aa seedtypes.AutoAbility) {
	if aa.AddedProperty == nil {
		return
	}
	buffs.Properties = append(buffs.Properties, *aa.AddedProperty)
}

func (buffs *AutoAbilityBuffs) onHitElement(aa seedtypes.AutoAbility) {
	if aa.OnHitElement == nil {
		return
	}
	buffs.OnHitElements = append(buffs.OnHitElements, *aa.OnHitElement)
}

func (buffs *AutoAbilityBuffs) addedStatuses(aa seedtypes.AutoAbility) {
	conditionAlways := string(database.AaActivationConditionAlways)
	conditionHpCritical := string(database.AaActivationConditionHpCritical)

	for _, status := range aa.AddedStatuses {
		if aa.ActivationCondition == conditionAlways {
			buffs.Statuses = append(buffs.Statuses, status)
		}

		if aa.ActivationCondition == conditionHpCritical {
			buffs.SosStatuses = append(buffs.SosStatuses, status)
		}
	}
}


func (buffs *AutoAbilityBuffs) addedElemResist(aa seedtypes.AutoAbility) {
	if aa.AddedElemResist == nil {
		return
	}

	currentAffinity := buffs.ElemResists[aa.AddedElemResist.Element]
	newAffinity := affinityToFactor(aa.AddedElemResist.Affinity)

	if newAffinity < currentAffinity {
		buffs.ElemResists[aa.AddedElemResist.Element] = newAffinity
	}
}

func (buffs *AutoAbilityBuffs) onHitStatus(aa seedtypes.AutoAbility) {
	if aa.OnHitStatus == nil {
		return
	}
	buffs.OnHitStatuses[aa.OnHitStatus.StatusCondition] += aa.OnHitStatus.Probability
}

func (buffs *AutoAbilityBuffs) addedStatusResists(aa seedtypes.AutoAbility) {
	for _, sr := range aa.AddedStatusResists {
		if sr.Resistance > buffs.StatusResists[sr.StatusCondition] {
			buffs.StatusResists[sr.StatusCondition] = sr.Resistance
		}
	}
}

func (buffs *AutoAbilityBuffs) statPlus(aa seedtypes.AutoAbility) {
	if aa.Category != string(database.AutoAbilityCategoryStatX) || len(aa.ModifierChanges) != 1 {
		return
	}
	
	buffs.extractStatPlus(aa.ModifierChanges[0])
}

func (buffs *AutoAbilityBuffs) extractStatPlus(mc seedtypes.ModifierChange) {
	switch mc.ModifierName {
		case "physical-damage-dealt":
			buffs.StrengthPlus += int32(mc.Value)

		case "physical-damage-taken":
			buffs.DefensePlus += int32(mc.Value) * -1

		case "magical-damage-dealt":
			buffs.MagicPlus += int32(mc.Value)

		case "magical-damage-taken":
			buffs.MagDefensePlus += int32(mc.Value) * -1

		default:
			return
	}
}



func ToElemResists(resistMap map[string]float64) servicetypes.ElemResists {
	return servicetypes.ElemResists{
		Fire: 		resistMap["fire"],
		Lightning: 	resistMap["lightning"],
		Water: 		resistMap["water"],
		Ice: 		resistMap["ice"],
		Holy: 		resistMap["holy"],
	}
}

func OnHitStatusSlice(statusMap map[string]int32) []servicetypes.RespInflictedStatus {
	var statuses []servicetypes.RespInflictedStatus
	
	for status, probability := range statusMap {
		ohs := servicetypes.RespInflictedStatus{
			StatusCondition: status,
			Probability: 	 probability,
		}

		statuses = append(statuses, ohs)
	}

	return statuses
}

func StatusResistSlice(resistMap map[string]int32) []servicetypes.RespStatusResist {
	var statusResists []servicetypes.RespStatusResist
	
	for status, resistance := range resistMap {
		sr := servicetypes.RespStatusResist{
			StatusCondition: status,
			Resistance: 	 resistance,
		}

		statusResists = append(statusResists, sr)
	}

	return statusResists
}