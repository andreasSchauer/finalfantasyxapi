package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
)

func applyCharUserFieldsDamage(user *servicetypes.CombatUser, fields servicetypes.CharUserFieldsDamage) {
	applyUserFieldsDamage(user, fields.UserFieldsDamage)
	applyUserFieldsDamageChar(user, fields.UserFieldsDamageChar)
}

func applyUserFieldsDamage(user *servicetypes.CombatUser, fields servicetypes.UserFieldsDamage) {
	user.MaxHP = fields.MaxHP
	user.MaxMP = fields.MaxMP
	user.Strength = fields.Strength
	user.Magic = fields.Magic
}

func applyUserFieldsDamageChar(user *servicetypes.CombatUser, fields servicetypes.UserFieldsDamageChar) {
	user.QuartetOf9 = fields.QuartetOf9

	if fields.ClstlWpn {
		user.Weapon.WpnFormula = getCelestialFormula(user.Name)
	}

	if fields.BombWpn {
		user.Weapon.WpnDmgConst = 18
	}
}

func getCelestialFormula(charName string) string {
	switch charName {
	case "yuna", "lulu":
		return string(database.DamageFormulaClstlMpHigh)
	case "auron":
		return string(database.DamageFormulaClstlHpLow)
	default:
		return string(database.DamageFormulaClstlHpHigh)
	}
}

func applyUserFieldsHitChance(user *servicetypes.CombatUser, fields servicetypes.UserFieldsHitChance) {
	user.Luck = fields.Luck
	user.Accuracy = fields.Accuracy
}

func applyUserFieldsCritChance(user *servicetypes.CombatUser, fields servicetypes.UserFieldsCritChance) {
	user.Luck = fields.Luck
}

func applyTargetFieldsDamage(target *servicetypes.CombatTarget, fields servicetypes.TargetFieldsDamage) {
	target.MaxHP = fields.MaxHP
	target.MaxMP = fields.MaxMP
	target.Defense = fields.Defense
	target.MagicDefense = fields.MagicDefense
	target.Agility = fields.Agility
}

func applyTargetFieldsHitChance(target *servicetypes.CombatTarget, fields servicetypes.TargetFieldsHitChance) {
	target.Luck = fields.Luck
	target.Evasion = fields.Evasion
}

func applyTargetFieldsCritChance(target *servicetypes.CombatTarget, fields servicetypes.TargetFieldsCritChance) {
	target.Luck = fields.Luck
}