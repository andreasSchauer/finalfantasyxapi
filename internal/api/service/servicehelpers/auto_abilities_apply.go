package servicehelpers

import (
	"slices"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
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

func applyUserAutoAbilitiesPlayer(user *servicetypes.CombatUser, buffs AutoAbilityBuffs) {
	user.StrengthPlus = buffs.StrengthPlus
	user.MagicPlus = buffs.MagicPlus
	user.BreakDmgLimit = buffs.BreakDmgLimit
	user.Alchemy = buffs.Alchemy
	user.MagicBooster = buffs.MagicBooster
	user.OnHitElements = buffs.OnHitElements
	user.OnHitStatuses = buffs.OnHitStatuses
	user.Properties = buffs.Properties
	user.Statuses = buffs.Statuses
	user.SosStatuses = buffs.SosStatuses
}

func applyUserAutoAbilitiesMon(user *servicetypes.CombatUser, buffs AutoAbilityBuffs) {
	for _, status := range buffs.Statuses {
		if !slices.Contains(user.Statuses, status) {
			user.Statuses = append(user.Statuses, status)
		}
	}
}

func applyTargetAutoAbilitiesPlayer(user *servicetypes.CombatTarget, buffs AutoAbilityBuffs) {
	user.DefensePlus = buffs.DefensePlus
	user.MagDefensePlus = buffs.MagDefensePlus
	user.ElementalResists = buffs.ElemResists
	user.StatusResists = buffs.StatusResists
	user.Properties = buffs.Properties
	user.Statuses = buffs.Statuses
	user.SosStatuses = buffs.SosStatuses
}

func applyTargetAutoAbilitiesMon(user *servicetypes.CombatTarget, buffs AutoAbilityBuffs) {
	for _, status := range buffs.Statuses {
		if !slices.Contains(user.Statuses, status) {
			user.Statuses = append(user.Statuses, status)
		}
	}
}

func hasteSlowInStatuses(status string, statuses []string) bool {
	statusHaste := string(database.HasteStatusHaste)
	statusSlow := string(database.HasteStatusSlow)

	hasHaste := status == statusHaste || slices.Contains(statuses, statusHaste)
	hasSlow := status == statusSlow || slices.Contains(statuses, statusSlow)

	return hasHaste && hasSlow
}