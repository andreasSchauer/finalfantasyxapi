package servicehelpers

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
		WpnFormula: c.WpnFormula,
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