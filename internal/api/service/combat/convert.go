package combat

import (
	"slices"

	ah "github.com/andreasSchauer/finalfantasyxapi/internal/api/apihelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/apiresource"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/apitypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
	"github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"
)

func getAbilityDamageDataLookup(d *seedtypes.Damage) *servicetypes.AbilityDamageData {
	if d == nil {
		return nil
	}

	return &servicetypes.AbilityDamageData{
		AttackType:      d.AttackType,
		DamageType:      d.DamageType,
		HPDamage:        ah.ConvertObjPtr(d.HP, convertClassDamageLookup),
		MPDamage:        ah.ConvertObjPtr(d.MP, convertClassDamageLookup),
		CTBDamage:       ah.ConvertObjPtr(d.CTB, convertClassDamageLookup),
		Critical:        d.Critical,
		CriticalPlusVal: d.CriticalPlusVal,
		IsPiercing:      d.IsPiercing,
		BreakDmgLimit:   d.BreakDmgLimit,
		Element:         d.Element,
	}
}

func convertDamageData(d servicetypes.AbilityDamageData) servicetypes.RespAbilityDamageData {
	return servicetypes.RespAbilityDamageData(d)
}

func convertClassDamage(cd servicetypes.ClassDamage) servicetypes.RespClassDamage {
	return servicetypes.RespClassDamage{
		DamageFormula:  cd.DamageFormula,
		DamageConstant: cd.DamageConstant,
	}
}

func convertClassDamageLookup(cd seedtypes.ClassDamage) servicetypes.RespClassDamage {
	return servicetypes.RespClassDamage{
		Condition:      cd.Condition,
		DamageFormula:  cd.DamageFormula,
		DamageConstant: cd.DamageConstant,
	}
}

func inflictedStatusMap(s []seedtypes.InflictedStatus) map[string]int32 {
	statuses := make(map[string]int32, len(s))

	for _, is := range s {
		statuses[is.StatusCondition] = is.Probability
	}

	return statuses
}

func inflictedStatusSlice(m map[string]int32) []servicetypes.RespInflictedStatus {
	var s []servicetypes.RespInflictedStatus

	for status, prob := range m {
		is := servicetypes.RespInflictedStatus{
			StatusCondition: status,
			Probability:     prob,
		}

		s = append(s, is)
	}

	slices.SortStableFunc(s, func(a, b servicetypes.RespInflictedStatus) int {
		aLookup, _ := lookup.GetResource(a.StatusCondition, lookup.L.StatusConditions)
		bLookup, _ := lookup.GetResource(b.StatusCondition, lookup.L.StatusConditions)

		return h.SortOnID(aLookup, bLookup)
	})

	return s
}

func infStatusMapFromInput(s []servicetypes.InflictedStatus) map[string]int32 {
	statuses := make(map[string]int32, len(s))

	for _, is := range s {
		sc, _ := lookup.GetResourceByID(is.StatusConditionID, lookup.L.StatusConditionsID)
		statuses[sc.Name] = is.Probability
	}

	return statuses
}

func statusResistMap(s []apitypes.StatusResist, immunities []apiresource.Named) map[string]int32 {
	resists := make(map[string]int32, len(s))

	for _, is := range s {
		resists[is.StatusCondition.Name] = is.Resistance
	}

	for _, sc := range immunities {
		resists[sc.Name] = 254
	}

	return resists
}

func statusResistSlice(m map[string]int32) []servicetypes.RespStatusResist {
	var s []servicetypes.RespStatusResist

	for status, res := range m {
		sr := servicetypes.RespStatusResist{
			StatusCondition: status,
			Resistance:      res,
		}

		s = append(s, sr)
	}

	slices.SortStableFunc(s, func(a, b servicetypes.RespStatusResist) int {
		aLookup, _ := lookup.GetResource(a.StatusCondition, lookup.L.StatusConditions)
		bLookup, _ := lookup.GetResource(b.StatusCondition, lookup.L.StatusConditions)

		return h.SortOnID(aLookup, bLookup)
	})

	return s
}

func statResMapFromInput(s []servicetypes.StatusResist) map[string]int32 {
	resists := make(map[string]int32, len(s))

	for _, sr := range s {
		sc, _ := lookup.GetResourceByID(sr.StatusConditionID, lookup.L.StatusConditionsID)
		resists[sc.Name] = sr.Resistance
	}

	return resists
}

func elemResistMap(er servicetypes.ElemResists) map[string]float64 {
	return map[string]float64{
		"fire":      affinityToFactor(er.Fire),
		"lightning": affinityToFactor(er.Lightning),
		"water":     affinityToFactor(er.Water),
		"ice":       affinityToFactor(er.Ice),
		"holy":      affinityToFactor(er.Holy),
	}
}

func elemResistSliceToMap(s []apitypes.ElementalResist) map[string]float64 {
	resists := make(map[string]float64, len(s))

	for _, er := range s {
		resists[er.Element.Name] = affinityToFactor(er.Affinity)
	}

	return resists
}

func elemResistSlice(m map[string]float64) []servicetypes.RespElementalResist {
	var s []servicetypes.RespElementalResist

	for element, res := range m {
		er := servicetypes.RespElementalResist{
			Element:  element,
			Affinity: factorToAffinity(res),
		}

		s = append(s, er)
	}

	slices.SortStableFunc(s, func(a, b servicetypes.RespElementalResist) int {
		aLookup, _ := lookup.GetResource(a.Element, lookup.L.Elements)
		bLookup, _ := lookup.GetResource(b.Element, lookup.L.Elements)

		return h.SortOnID(aLookup, bLookup)
	})

	return s
}

func affinityToFactor(affinity string) float64 {
	switch affinity {
	case string(database.ElementalAffinityWeak):
		return 1.5
	case string(database.ElementalAffinityNeutral):
		return 1
	case string(database.ElementalAffinityHalved):
		return 0.5
	case string(database.ElementalAffinityImmune):
		return 0
	case string(database.ElementalAffinityAbsorb):
		return -1
	case string(database.ElementalAffinityVaries):
		return -2
	default:
		return 0
	}
}

func factorToAffinity(factor float64) string {
	switch factor {
	case 1.5:
		return string(database.ElementalAffinityWeak)
	case 1:
		return string(database.ElementalAffinityNeutral)
	case 0.5:
		return string(database.ElementalAffinityHalved)
	case 0:
		return string(database.ElementalAffinityImmune)
	case -1:
		return string(database.ElementalAffinityAbsorb)
	default:
		return ""
	}
}
