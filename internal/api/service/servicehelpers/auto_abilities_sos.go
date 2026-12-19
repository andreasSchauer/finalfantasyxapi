package servicehelpers

import (
	"slices"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
)

func isHPCritical(maxHP, currentHP int32) bool {
	if maxHP == 0 {
		return false
	}

	threshold := maxHP / 2
	return currentHP <= threshold
}

func applyUserSosStatuses(user *servicetypes.CombatUser) {
	if !isHPCritical(user.MaxHP, user.CurrentHP) || len(user.SosStatuses) == 0 {
		return
	}

	statusHaste := string(database.HasteStatusHaste)

	for _, status := range user.SosStatuses {
		if status == statusHaste {
			user.HasteStatus = &statusHaste
			user.StatusResists["slow"] = 255
			continue
		}

		if !slices.Contains(user.Statuses, status) {
			user.Statuses = append(user.Statuses, status)
		}
	}
}

func applyTargetSosStatuses(target *servicetypes.CombatTarget) {
	if !isHPCritical(target.MaxHP, target.CurrentHP) || len(target.SosStatuses) == 0 {
		return
	}

	statusHaste := string(database.HasteStatusHaste)

	for _, status := range target.SosStatuses {
		if status == statusHaste {
			target.HasteStatus = &statusHaste
			target.StatusResists["slow"] = 255
			continue
		}

		if !slices.Contains(target.Statuses, status) {
			target.Statuses = append(target.Statuses, status)
		}
	}
}