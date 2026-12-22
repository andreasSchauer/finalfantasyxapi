package combat

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

func GetCustomUser[T any](u T, populateFn func(T, *servicetypes.CombatUser)) servicetypes.CombatUser {
	combatUser := servicetypes.CombatUser{
		Name: "custom user",
	}

	populateFn(u, &combatUser)

	return combatUser
}

func populateCustomUserDamage(c servicetypes.UserCustomDamage, u *servicetypes.CombatUser) {
	applyUserFieldsDamage(u, c.UserFieldsDamage)

	u.StrengthPlus = c.StrengthPlus
	u.MagicPlus = c.MagicPlus
	u.BreakDmgLimit = c.BreakDmgLimit
	u.Alchemy = c.Alchemy
	u.MagicBooster = c.MagicBooster
	u.Weapon = &servicetypes.CombatUserWpn{
		WpnFormula:  c.WpnFormula,
		WpnDmgConst: c.WpnDmgConst,
	}

	onHitElements, _ := lookup.IDsToNames(c.OnHitElements, lookup.L.ElementsID)
	u.OnHitElements = onHitElements

	properties, _ := lookup.IDsToNames(c.Properties, lookup.L.PropertiesID)
	u.Properties = properties
}

func populateCustomUserCritChance(c servicetypes.UserCustomCritChance, u *servicetypes.CombatUser) {
	applyUserFieldsCritChance(u, c.UserFieldsCritChance)
}

func populateCustomUserHitChance(c servicetypes.UserCustomHitChance, u *servicetypes.CombatUser) {
	applyUserFieldsHitChance(u, c.UserFieldsHitChance)

	u.Distance = c.Distance
	u.Weapon = &servicetypes.CombatUserWpn{
		WpnRange: c.WpnRange,
	}
}

func populateCustomUserInflictChance(c servicetypes.UserCustomInflictChance, u *servicetypes.CombatUser) {
	u.OnHitStatuses = infStatusMapFromInput(c.OnHitStatuses)
}

func populateCustomUserCombatFull(c servicetypes.UserCustomCombatFull, u *servicetypes.CombatUser) {
	populateCustomUserDamage(servicetypes.UserCustomDamage{
		MaxHP:         c.MaxHP,
		MaxMP:         c.MaxMP,
		Strength:      c.Strength,
		Magic:         c.Magic,
		StrengthPlus:  c.StrengthPlus,
		MagicPlus:     c.MagicPlus,
		BreakDmgLimit: c.BreakDmgLimit,
		Alchemy:       c.Alchemy,
		MagicBooster:  c.MagicBooster,
		QuartetOf9:    c.QuartetOf9,
		WpnFormula:    c.WpnFormula,
		WpnDmgConst:   c.WpnDmgConst,
		OnHitElements: c.OnHitElements,
		Properties:    c.Properties,
	}, u)

	populateCustomUserCritChance(servicetypes.UserCustomCritChance{
		Luck: c.Luck,
	}, u)

	populateCustomUserHitChance(servicetypes.UserCustomHitChance{
		Luck:     c.Luck,
		Accuracy: c.Accuracy,
		WpnRange: c.WpnRange,
		Distance: c.Distance,
	}, u)

	populateCustomUserInflictChance(servicetypes.UserCustomInflictChance{
		OnHitStatuses: c.OnHitStatuses,
	}, u)
}
