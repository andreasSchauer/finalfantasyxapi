package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

func overrideUserCritChance(u *servicetypes.CombatUser, ov *servicetypes.UserOverridesCritChance) {
	if ov == nil {
		return
	}

	if ov.Luck != nil {
		u.Luck = *ov.Luck
	}
}

func overrideUserHitChance(u *servicetypes.CombatUser, ov *servicetypes.UserOverridesHitChance) {
	if ov == nil {
		return
	}

	createUserWpn := func() *servicetypes.CombatUserWpn {
		if u.Weapon == nil {
			u.Weapon = &servicetypes.CombatUserWpn{}
		}
		return u.Weapon
	}

	if ov.WpnRange != nil {
		createUserWpn().WpnRange = *ov.WpnRange
	}
	if ov.Distance != nil {
		u.Distance = *ov.Distance
	}
	if ov.Luck != nil {
		u.Luck = *ov.Luck
	}
	if ov.Accuracy != nil {
		u.Accuracy = *ov.Accuracy
	}
}

func overrideUserInflictChance(u *servicetypes.CombatUser, ov *servicetypes.UserOverridesInflictChance) {
	if ov == nil {
		return
	}

	overrideInflictedStatuses(u.OnHitStatuses, ov.OnHitStatuses)
}

func overrideUserDamage(u *servicetypes.CombatUser, ov *servicetypes.UserOverridesDamage) {
	if ov == nil {
		return
	}

	createUserWpn := func() *servicetypes.CombatUserWpn {
		if u.Weapon == nil {
			u.Weapon = &servicetypes.CombatUserWpn{}
		}
		return u.Weapon
	}

	if ov.MaxHP != nil {
		u.MaxHP = *ov.MaxHP
	}
	if ov.MaxMP != nil {
		u.MaxMP = *ov.MaxMP
	}
	if ov.Strength != nil {
		u.Strength = *ov.Strength
	}
	if ov.Magic != nil {
		u.Magic = *ov.Magic
	}
	if ov.StrengthPlus != nil {
		u.StrengthPlus = *ov.StrengthPlus
	}
	if ov.MagicPlus != nil {
		u.MagicPlus = *ov.MagicPlus
	}
	if ov.BreakDmgLimit != nil {
		u.BreakDmgLimit = *ov.BreakDmgLimit
	}
	if ov.Alchemy != nil {
		u.Alchemy = *ov.Alchemy
	}
	if ov.MagicBooster != nil {
		u.MagicBooster = *ov.MagicBooster
	}
	if ov.QuartetOf9 != nil {
		u.QuartetOf9 = *ov.QuartetOf9
	}
	if ov.WpnFormula != nil {
		createUserWpn().WpnFormula = *ov.WpnFormula
	}
	if ov.WpnDmgConst != nil {
		createUserWpn().WpnDmgConst = *ov.WpnDmgConst
	}

	if ov.OnHitElements != nil {
		onHitElements, _ := lookup.IDsToNames(ov.OnHitElements, lookup.L.ElementsID)
		u.OnHitElements = onHitElements
	}

	if ov.Properties != nil {
		properties, _ := lookup.IDsToNames(ov.Properties, lookup.L.PropertiesID)
		u.Properties = properties
	}
}

func overrideUserCombatFull(u *servicetypes.CombatUser, ov *servicetypes.UserOverridesCombatFull) {
	if ov == nil {
		return
	}

	overrideUserDamage(u, &servicetypes.UserOverridesDamage{
		MaxHP:         ov.MaxHP,
		MaxMP:         ov.MaxMP,
		Strength:      ov.Strength,
		Magic:         ov.Magic,
		StrengthPlus:  ov.StrengthPlus,
		MagicPlus:     ov.MagicPlus,
		BreakDmgLimit: ov.BreakDmgLimit,
		Alchemy:       ov.Alchemy,
		MagicBooster:  ov.MagicBooster,
		QuartetOf9:    ov.QuartetOf9,
		WpnFormula:    ov.WpnFormula,
		WpnDmgConst:   ov.WpnDmgConst,
		OnHitElements: ov.OnHitElements,
		Properties:    ov.Properties,
	})

	overrideUserCritChance(u, &servicetypes.UserOverridesCritChance{
		Luck: ov.Luck,
	})

	overrideUserHitChance(u, &servicetypes.UserOverridesHitChance{
		WpnRange: ov.WpnRange,
		Distance: ov.Distance,
		Luck:     ov.Luck,
		Accuracy: ov.Accuracy,
	})

	overrideUserInflictChance(u, &servicetypes.UserOverridesInflictChance{
		OnHitStatuses: ov.OnHitStatuses,
	})
}
