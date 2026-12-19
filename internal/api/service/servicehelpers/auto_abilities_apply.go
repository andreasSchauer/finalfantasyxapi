package servicehelpers

import (
	"slices"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func applyUserAutoAbilities(user *servicetypes.CombatUser, buffs AutoAbilityBuffs) {
	switch user.Party {
	case servicetypes.BattlePartyOpponent :
		applyUserAutoAbilitiesMon(user, buffs)
		return
	case servicetypes.BattlePartyPlayer:
		applyUserAutoAbilitiesPlayer(user, buffs)
		return
	default:
		return
	}
}

func applyTargetAutoAbilities(target *servicetypes.CombatTarget, buffs AutoAbilityBuffs) {
	switch target.Party {
	case servicetypes.BattlePartyOpponent:
		applyTargetAutoAbilitiesMon(target, buffs)
		return
	case servicetypes.BattlePartyPlayer:
		applyTargetAutoAbilitiesPlayer(target, buffs)
		return
	default:
		return
	}
}

func applyUserAutoAbilitiesMon(user *servicetypes.CombatUser, buffs AutoAbilityBuffs) {
	user.HasteStatus = buffs.HasteStatus
	
	for _, status := range buffs.Statuses {
		if !slices.Contains(user.Statuses, status) {
			user.Statuses = append(user.Statuses, status)
		}
	}
}

func applyTargetAutoAbilitiesMon(target *servicetypes.CombatTarget, buffs AutoAbilityBuffs) {
	for _, status := range buffs.Statuses {
		if !slices.Contains(target.Statuses, status) {
			target.Statuses = append(target.Statuses, status)
		}
	}
}

func applyUserAutoAbilitiesPlayer(user *servicetypes.CombatUser, buffs AutoAbilityBuffs) {
	user.StrengthPlus = buffs.StrengthPlus
	user.MagicPlus = buffs.MagicPlus
	user.BreakDmgLimit = buffs.BreakDmgLimit
	user.Alchemy = buffs.Alchemy
	user.MagicBooster = buffs.MagicBooster
	user.StatusResists = buffs.StatusResists
	user.OnHitElements = buffs.OnHitElements
	user.OnHitStatuses = buffs.OnHitStatuses
	user.Properties = buffs.Properties
	user.HasteStatus = buffs.HasteStatus
	user.Statuses = buffs.Statuses
	user.SosStatuses = buffs.SosStatuses
}

func applyTargetAutoAbilitiesPlayer(target *servicetypes.CombatTarget, buffs AutoAbilityBuffs) {
	target.DefensePlus = buffs.DefensePlus
	target.MagDefensePlus = buffs.MagDefensePlus
	target.ElementalResists = buffs.ElemResists
	target.StatusResists = buffs.StatusResists
	target.Properties = buffs.Properties
	target.HasteStatus = buffs.HasteStatus
	target.Statuses = buffs.Statuses
	target.SosStatuses = buffs.SosStatuses
}