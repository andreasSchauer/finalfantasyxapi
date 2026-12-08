package servicehelpers

import (
	ah "github.com/andreasSchauer/finalfantasyxapi/internal/api/apihelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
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

func convertClassDamage(cd servicetypes.ClassDamage) servicetypes.RespClassDamage {
	return servicetypes.RespClassDamage{
		Condition:      new("custom"),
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

func convertInflictedStatusLookup(is seedtypes.InflictedStatus) servicetypes.RespInflictedStatus {
	status, _ := lookup.GetResourceByID(is.StatusConditionID, lookup.L.StatusConditionsID)

	return servicetypes.RespInflictedStatus{
		StatusCondition: status.Name,
		Probability:     is.Probability,
	}
}

func convertInflictedStatus(is servicetypes.InflictedStatus) servicetypes.RespInflictedStatus {
	status, _ := lookup.GetResourceByID(is.StatusConditionID, lookup.L.StatusConditionsID)

	return servicetypes.RespInflictedStatus{
		StatusCondition: status.Name,
		Probability:     is.Probability,
	}
}