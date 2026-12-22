package combat

import (
	"slices"

	ah "github.com/andreasSchauer/finalfantasyxapi/internal/api/apihelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func ConvertAbilityCombatFull(c servicetypes.CombatAbility) servicetypes.RespAbilityCombatFull {
	return servicetypes.RespAbilityCombatFull{
		Info:              newInfo(c.Name, c.Version, c.Specification),
		UseWpnProps:       c.UseWpnProps,
		Range:             c.Range,
		AccSource:         c.AccSource,
		HitRate:           c.HitRate,
		AccModifier:       c.AccModifier,
		DamageData:        ah.ConvertObjPtr(c.DamageData, convertDamageData),
		Darkable:          c.Darkable,
		Reflectable:       c.Reflectable,
		HitAmount:         c.HitAmount,
		OverdriveMaxTime:  c.OverdriveMaxTime,
		OverdriveTimeLeft: c.OverdriveTimeLeft,
		InflictedStatuses: inflictedStatusSlice(c.InflictedStatuses),
	}
}

func ConvertAbilityDamage(c servicetypes.CombatAbility) servicetypes.RespAbilityDamage {
	return servicetypes.RespAbilityDamage{
		Info:              newInfo(c.Name, c.Version, c.Specification),
		UseWpnProps:       c.UseWpnProps,
		DamageData:        ah.ConvertObjPtr(c.DamageData, convertDamageData),
		HitAmount:         c.HitAmount,
		OverdriveMaxTime:  c.OverdriveMaxTime,
		OverdriveTimeLeft: c.OverdriveTimeLeft,
	}
}

func ConvertAbilityCritChance(c servicetypes.CombatAbility) servicetypes.RespAbilityCritChance {
	resp := servicetypes.RespAbilityCritChance{
		Info: newInfo(c.Name, c.Version, c.Specification),
	}

	if c.DamageData != nil {
		resp.Critical = c.DamageData.Critical
		resp.CriticalPlusVal = c.DamageData.CriticalPlusVal
	}

	return resp
}

func ConvertAbilityHitChance(c servicetypes.CombatAbility) servicetypes.RespAbilityHitChance {
	return servicetypes.RespAbilityHitChance{
		Info:        newInfo(c.Name, c.Version, c.Specification),
		UseWpnProps: c.UseWpnProps,
		Range:       c.Range,
		AccSource:   c.AccSource,
		HitRate:     c.HitRate,
		AccModifier: c.AccModifier,
		Darkable:    c.Darkable,
		Reflectable: c.Reflectable,
	}
}

func ConvertAbilityInflictChance(c servicetypes.CombatAbility) servicetypes.RespAbilityInflictChance {
	return servicetypes.RespAbilityInflictChance{
		Info:              newInfo(c.Name, c.Version, c.Specification),
		UseWpnProps:       c.UseWpnProps,
		InflictedStatuses: inflictedStatusSlice(c.InflictedStatuses),
	}
}

func ConvertUserCombatFull(c servicetypes.CombatUser) servicetypes.RespUserCombatFull {
	return servicetypes.RespUserCombatFull{
		CombatantInfo:   newCombatantInfo(c.Name, c.Version, c.Specification, c.Party),
		Distance:        c.Distance,
		MaxHP:           c.MaxHP,
		MaxMP:           c.MaxMP,
		CurrentHP:       c.CurrentHP,
		CurrentMP:       c.CurrentMP,
		Strength:        c.Strength,
		Magic:           c.Magic,
		Luck:            c.Luck,
		Accuracy:        c.Accuracy,
		StrengthPlus:    c.StrengthPlus,
		MagicPlus:       c.MagicPlus,
		CheerStacks:     c.CheerStacks,
		FocusStacks:     c.FocusStacks,
		AimStacks:       c.AimStacks,
		LuckStacks:      c.LuckStacks,
		BreakDmgLimit:   c.BreakDmgLimit,
		Alchemy:         c.Alchemy,
		MagicBooster:    c.MagicBooster,
		QuartetOf9:      c.QuartetOf9,
		CriticalPlusVal: c.CriticalPlusVal,
		OnHitStatuses:   inflictedStatusSlice(c.OnHitStatuses),
		OnHitElements:   c.OnHitElements,
		Properties:      c.Properties,
		Statuses:        c.Statuses,
	}
}

func ConvertUserDamage(c servicetypes.CombatUser) servicetypes.RespUserDamage {
	return servicetypes.RespUserDamage{
		CombatantInfo: newCombatantInfo(c.Name, c.Version, c.Specification, c.Party),
		MaxHP:         c.MaxHP,
		MaxMP:         c.MaxMP,
		CurrentHP:     c.CurrentHP,
		CurrentMP:     c.CurrentMP,
		Strength:      c.Strength,
		Magic:         c.Magic,
		StrengthPlus:  c.StrengthPlus,
		MagicPlus:     c.MagicPlus,
		CheerStacks:   c.CheerStacks,
		FocusStacks:   c.FocusStacks,
		BreakDmgLimit: c.BreakDmgLimit,
		Alchemy:       c.Alchemy,
		MagicBooster:  c.MagicBooster,
		QuartetOf9:    c.QuartetOf9,
		OnHitElements: c.OnHitElements,
		Properties:    c.Properties,
		Statuses:      c.Statuses,
	}
}

func ConvertUserCritChance(c servicetypes.CombatUser) servicetypes.RespUserCritChance {
	return servicetypes.RespUserCritChance{
		CombatantInfo:   newCombatantInfo(c.Name, c.Version, c.Specification, c.Party),
		Luck:            c.Luck,
		LuckStacks:      c.LuckStacks,
		CriticalPlusVal: c.CriticalPlusVal,
	}
}

func ConvertUserHitChance(c servicetypes.CombatUser) servicetypes.RespUserHitChance {
	resp := servicetypes.RespUserHitChance{
		CombatantInfo: newCombatantInfo(c.Name, c.Version, c.Specification, c.Party),
		Distance:      c.Distance,
		Luck:          c.Luck,
		Accuracy:      c.Accuracy,
		AimStacks:     c.AimStacks,
		LuckStacks:    c.LuckStacks,
		Darkness:      slices.Contains(c.Statuses, "darkness"),
	}

	if c.Weapon != nil {
		resp.WpnRange = c.Weapon.WpnRange
	}

	return resp
}

func ConvertUserInflictChance(c servicetypes.CombatUser) servicetypes.RespUserInflictChance {
	return servicetypes.RespUserInflictChance{
		CombatantInfo: newCombatantInfo(c.Name, c.Version, c.Specification, c.Party),
		OnHitStatuses: inflictedStatusSlice(c.OnHitStatuses),
	}
}

func ConvertTargetCombatFull(c servicetypes.CombatTarget) servicetypes.RespTargetCombatFull {
	return servicetypes.RespTargetCombatFull{
		CombatantInfo:    newCombatantInfo(c.Name, c.Version, c.Specification, c.Party),
		Distance:         c.Distance,
		MaxHP:            c.MaxHP,
		MaxMP:            c.MaxMP,
		CurrentHP:        c.CurrentHP,
		CurrentMP:        c.CurrentMP,
		CurrentTick:      c.CurrentTick,
		Defense:          c.Defense,
		MagicDefense:     c.MagicDefense,
		Agility:          c.Agility,
		Luck:             c.Luck,
		Evasion:          c.Evasion,
		DefensePlus:      c.DefensePlus,
		MagDefensePlus:   c.MagDefensePlus,
		CheerStacks:      c.CheerStacks,
		FocusStacks:      c.FocusStacks,
		ReflexStacks:     c.ReflexStacks,
		JinxStacks:       c.JinxStacks,
		StatusResists:    statusResistSlice(c.StatusResists),
		ElementalResists: elemResistSlice(c.ElementalResists),
		Properties:       c.Properties,
		Statuses:         c.Statuses,
	}
}

func ConvertTargetDamage(c servicetypes.CombatTarget) servicetypes.RespTargetDamage {
	return servicetypes.RespTargetDamage{
		CombatantInfo:    newCombatantInfo(c.Name, c.Version, c.Specification, c.Party),
		MaxHP:            c.MaxHP,
		MaxMP:            c.MaxMP,
		CurrentHP:        c.CurrentHP,
		CurrentMP:        c.CurrentMP,
		CurrentTick:      c.CurrentTick,
		Defense:          c.Defense,
		MagicDefense:     c.MagicDefense,
		Agility:          c.Agility,
		DefensePlus:      c.DefensePlus,
		MagDefensePlus:   c.MagDefensePlus,
		CheerStacks:      c.CheerStacks,
		FocusStacks:      c.FocusStacks,
		ElementalResists: elemResistSlice(c.ElementalResists),
		Properties:       c.Properties,
		Statuses:         c.Statuses,
	}
}

func ConvertTargetCritChance(c servicetypes.CombatTarget) servicetypes.RespTargetCritChance {
	return servicetypes.RespTargetCritChance{
		CombatantInfo: newCombatantInfo(c.Name, c.Version, c.Specification, c.Party),
		Luck:          c.Luck,
		JinxStacks:    c.JinxStacks,
	}
}

func ConvertTargetHitChance(c servicetypes.CombatTarget) servicetypes.RespTargetHitChance {
	return servicetypes.RespTargetHitChance{
		CombatantInfo:   newCombatantInfo(c.Name, c.Version, c.Specification, c.Party),
		Distance:        c.Distance,
		Luck:            c.Luck,
		Evasion:         c.Evasion,
		ReflexStacks:    c.ReflexStacks,
		JinxStacks:      c.JinxStacks,
		Reflect:         slices.Contains(c.Statuses, "reflect"),
		Sleep:           slices.Contains(c.Statuses, "sleep"),
		EvadeAndCounter: slices.Contains(c.Properties, "auto-evade"),
	}
}

func ConvertTargetInflictChance(c servicetypes.CombatTarget) servicetypes.RespTargetInflictChance {
	return servicetypes.RespTargetInflictChance{
		CombatantInfo: newCombatantInfo(c.Name, c.Version, c.Specification, c.Party),
		StatusResists: statusResistSlice(c.StatusResists),
	}
}

func newInfo(name string, version *int32, spec *string) servicetypes.Info {
	return servicetypes.Info{
		Name:          name,
		Version:       version,
		Specification: spec,
	}
}

func newCombatantInfo(name string, version *int32, spec *string, party servicetypes.BattleParty) servicetypes.CombatantInfo {
	return servicetypes.CombatantInfo{
		Info:  newInfo(name, version, spec),
		Party: party,
	}
}
