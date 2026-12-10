package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
	"github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"
)

/*

- auto-abilities need to be converted into these fields
- important ones are:
	- piercing 										=> properties
	- evade & counter 								=> properties
	- alchemy										=> User Alchemy
	- magic booster									=> User MagicBooster
	- break damage limit 							=> User BreakDmgLimit
	- elemental strikes 							=> User OnHitElements
	- status strikes 								=> User OnHitStatuses
	- stat + x% (except hp/mp) 						=> User StrengthPlus + MagicPlus | Target DefensePlus + MagDefensePlus
	- elemental protection 							=> Target ElementalResists
	- status protection (including "-" and ribbon) 	=> Target StatusResists
	- sos status 									=> User/Target Statuses (if in hp critical)
	- auto-status (including auto-nulall) 			=> User/Target Statuses

*/

type AutoAbilityBuffs struct {
	StrengthPlus		int32
	DefensePlus      	int32
	MagicPlus			int32
	MagDefensePlus   	int32
	BreakDmgLimit   	bool
	Alchemy         	bool
	MagicBooster    	bool
	OnHitElements   	[]string
	ElementalResists 	servicetypes.ElemResists
	OnHitStatuses   	[]servicetypes.RespInflictedStatus
	StatusResists    	[]servicetypes.RespStatusResist
	Properties      	[]string
	Statuses        	[]string
}


func getAutoAbilityBuffs(autoAbilities []string, hpCritical bool) AutoAbilityBuffs {
	var fields AutoAbilityBuffs
	aaMaps := aaMapsInit()

	for _, name := range autoAbilities {
		aa, _ := lookup.GetResource(name, lookup.L.AutoAbilities)
		
		fields.namedAbilities(aa)
		fields.addedProp(aa)
		fields.onHitElement(aa)
		fields.addedStatuses(aa, aaMaps, hpCritical)
		aaMaps.addedElemResist(aa)
		aaMaps.onHitStatus(aa)
		aaMaps.addedStatusResists(aa)
		aaMaps.statPlus(aa)
	}

	fields.mapToElemResists(aaMaps)
	fields.mapToOnHitStatuses(aaMaps)
	fields.mapToStatusResists(aaMaps)
	fields.mapToStatPlus(aaMaps)

	return fields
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

func (buffs *AutoAbilityBuffs) addedStatuses(aa seedtypes.AutoAbility, aaMaps *aaMaps, hpCritical bool) {
	conditionAlways := string(database.AaActivationConditionAlways)
	conditionHpCritical := string(database.AaActivationConditionHpCritical)

	for _, status := range aa.AddedStatuses {
		if aa.ActivationCondition == conditionAlways ||
		(aa.ActivationCondition == conditionHpCritical && hpCritical) {
			buffs.Statuses = append(buffs.Statuses, status)
		}
	}
}


func (buffs *AutoAbilityBuffs) mapToElemResists(aaMaps *aaMaps) {
	buffs.ElementalResists = servicetypes.ElemResists{
		Fire: 		aaMaps.elemResists["fire"],
		Lightning: 	aaMaps.elemResists["lightning"],
		Water: 		aaMaps.elemResists["water"],
		Ice: 		aaMaps.elemResists["ice"],
		Holy: 		aaMaps.elemResists["holy"],
	}
}

func (buffs *AutoAbilityBuffs) mapToOnHitStatuses(aaMaps *aaMaps) {
	for status, probability := range aaMaps.onHitStatuses {
		ohs := servicetypes.RespInflictedStatus{
			StatusCondition: status,
			Probability: 	 probability,
		}

		buffs.OnHitStatuses = append(buffs.OnHitStatuses, ohs)
	}
}

func (buffs *AutoAbilityBuffs) mapToStatusResists(aaMaps *aaMaps) {
	for status, resistance := range aaMaps.statusResists {
		sr := servicetypes.RespStatusResist{
			StatusCondition: status,
			Resistance: 	 resistance,
		}

		buffs.StatusResists = append(buffs.StatusResists, sr)
	}
}

func (buffs *AutoAbilityBuffs) mapToStatPlus(aaMaps *aaMaps) {
	buffs.StrengthPlus = aaMaps.statusPlus["strength"]
	buffs.DefensePlus = aaMaps.statusPlus["defense"]
	buffs.MagicPlus = aaMaps.statusPlus["magic"]
	buffs.MagDefensePlus = aaMaps.statusPlus["magic defense"]
}

func (aaMaps *aaMaps) addedElemResist(aa seedtypes.AutoAbility) {
	if aa.AddedElemResist == nil {
		return
	}

	currentAffinity := aaMaps.elemResists[aa.AddedElemResist.Element]
	newAffinity := affinityToFactor(aa.AddedElemResist.Affinity)

	if newAffinity < currentAffinity {
		aaMaps.elemResists[aa.AddedElemResist.Element] = newAffinity
	}
}

func affinityToFactor(affinity string) float64 {
	switch affinity {
		case string(database.ElementalAffinityWeak): 	return 1.5
		case string(database.ElementalAffinityNeutral): return 1
		case string(database.ElementalAffinityHalved): 	return 0.5
		case string(database.ElementalAffinityImmune): 	return 0
		case string(database.ElementalAffinityAbsorb): 	return -1
		default:										return 0
	}
}


type aaMaps struct {
	elemResists		map[string]float64
	onHitStatuses 	map[string]int32 
	statusResists	map[string]int32
	statusPlus		map[string]int32
}

func aaMapsInit() *aaMaps {
	return &aaMaps{
		elemResists: map[string]float64{
			"fire": 		1,
			"lightning": 	1,
			"water": 		1,
			"ice": 			1,
			"holy": 		1,
		},
		onHitStatuses: make(map[string]int32),
		statusResists: make(map[string]int32),
		statusPlus: make(map[string]int32),
	}
}

func (aaMaps *aaMaps) onHitStatus(aa seedtypes.AutoAbility) {
	if aa.OnHitStatus == nil {
		return
	}
	aaMaps.onHitStatuses[aa.OnHitStatus.StatusCondition] += aa.OnHitStatus.Probability
}

func (aaMaps *aaMaps) addedStatusResists(aa seedtypes.AutoAbility) {
	for _, sr := range aa.AddedStatusResists {
		if sr.Resistance > aaMaps.statusResists[sr.StatusCondition] {
			aaMaps.statusResists[sr.StatusCondition] = sr.Resistance
		}
	}
}

func (aaMaps *aaMaps) statPlus(aa seedtypes.AutoAbility) {
	if aa.Category != string(database.AutoAbilityCategoryStatX) || len(aa.ModifierChanges) != 1 {
		return
	}
	
	stat, val := modChangeToStatPlus(aa.ModifierChanges[0])
	
	if stat != "" {
		aaMaps.statusPlus[stat] = val
	}
}

func modChangeToStatPlus(mc seedtypes.ModifierChange) (string, int32) {
	switch mc.ModifierName {
		case "physical-damage-dealt": 	return "strength", int32(mc.Value)
		case "physical-damage-taken": 	return "defense", int32(mc.Value) * -1
		case "magical-damage-dealt": 	return "magic", int32(mc.Value)
		case "magical-damage-taken": 	return "magic defense", int32(mc.Value) * -1
		default: 						return "", 0
	}
}