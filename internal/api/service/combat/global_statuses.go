package combat

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/errs"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
)

func applyUserStatusesDamage(u *servicetypes.CombatUser, statuses *servicetypes.UserStatusesDamage) error {
	if statuses.Berserk {
		applyUserStatus(u, "darkness")
	}

	if statuses.PowerBreak {
		applyUserStatus(u, "power break")
	}

	if statuses.MagicBreak {
		applyUserStatus(u, "magic break")
	}

	return nil
}

func applyUserStatusesHitChance(u *servicetypes.CombatUser, statuses *servicetypes.UserStatusesHitChance) error {
	if statuses.Darkness {
		applyUserStatus(u, "darkness")
	}

	return nil
}

func applyUserStatusesCombatFull(u *servicetypes.CombatUser, statuses *servicetypes.UserStatusesCombatFull) error {
	err := applyUserStatusesDamage(u, &servicetypes.UserStatusesDamage{
		Berserk:    statuses.Berserk,
		PowerBreak: statuses.PowerBreak,
		MagicBreak: statuses.MagicBreak,
	})
	if err != nil {
		return err
	}

	err = applyUserStatusesHitChance(u, &servicetypes.UserStatusesHitChance{
		Darkness: statuses.Darkness,
	})
	if err != nil {
		return err
	}

	return nil
}

func applyTargetStatusesDamage(t *servicetypes.CombatTarget, statuses *servicetypes.TargetStatusesDamage) error {
	if statuses.SlowHaste != nil {
		if t.HasteStatus != nil && *statuses.SlowHaste != *t.HasteStatus {
			return errs.NewHTTPError(http.StatusBadRequest, "target can't have haste and slow at the same time", nil)
		}
		t.HasteStatus = statuses.SlowHaste
	}

	if statuses.Threaten {
		applyThreatenTarget(t)
	}

	if statuses.Zombie {
		applyTargetStatus(t, "zombie")
	}

	if statuses.ArmorBreak {
		applyTargetStatus(t, "armor break")
	}

	if statuses.MentalBreak {
		applyTargetStatus(t, "mental break")
	}

	if statuses.NulBlaze {
		applyTargetStatus(t, "nulblaze")
	}

	if statuses.NulShock {
		applyTargetStatus(t, "nulshock")
	}

	if statuses.NulTide {
		applyTargetStatus(t, "nultide")
	}

	if statuses.NulFrost {
		applyTargetStatus(t, "nulfrost")
	}

	if statuses.Protect {
		applyTargetStatus(t, "protect")
	}

	if statuses.Shell {
		applyTargetStatus(t, "shell")
	}

	if statuses.Boost {
		applyTargetStatus(t, "boost")
	}

	if statuses.Defend {
		applyTargetStatus(t, "defend")
	}

	if statuses.Shield {
		applyTargetStatus(t, "shield")
	}

	return nil
}

func applyTargetStatusesHitChance(t *servicetypes.CombatTarget, statuses *servicetypes.TargetStatusesHitChance) error {
	if statuses.Reflect {
		applyTargetStatus(t, "reflect")
	}

	if statuses.Sleep {
		applyTargetStatus(t, "sleep")
	}

	return nil
}

func applyTargetStatusesInflictChance(t *servicetypes.CombatTarget, statuses *servicetypes.TargetStatusesInflictChance) error {
	if statuses.Threaten {
		applyThreatenTarget(t)
	}

	if statuses.AutoHaste {
		statusHaste := string(database.HasteStatusHaste)
		t.HasteStatus = &statusHaste
		t.StatusResists[statusHaste] = 255
	}

	return nil
}

func applyTargetStatusesCombatFull(t *servicetypes.CombatTarget, statuses *servicetypes.TargetStatusesCombatFull) error {
	err := applyTargetStatusesDamage(t, &servicetypes.TargetStatusesDamage{
		SlowHaste:   statuses.SlowHaste,
		Threaten:    statuses.Threaten,
		Zombie:      statuses.Zombie,
		ArmorBreak:  statuses.ArmorBreak,
		MentalBreak: statuses.MentalBreak,
		NulBlaze:    statuses.NulBlaze,
		NulShock:    statuses.NulShock,
		NulTide:     statuses.NulTide,
		NulFrost:    statuses.NulFrost,
		Protect:     statuses.Protect,
		Shell:       statuses.Shell,
		Boost:       statuses.Boost,
		Defend:      statuses.Defend,
		Shield:      statuses.Shield,
	})
	if err != nil {
		return err
	}

	err = applyTargetStatusesHitChance(t, &servicetypes.TargetStatusesHitChance{
		Reflect: statuses.Reflect,
		Sleep:   statuses.Sleep,
	})
	if err != nil {
		return err
	}

	err = applyTargetStatusesInflictChance(t, &servicetypes.TargetStatusesInflictChance{
		Threaten:  statuses.Threaten,
		AutoHaste: statuses.AutoHaste,
	})
	if err != nil {
		return err
	}

	return nil
}

func applyThreatenTarget(t *servicetypes.CombatTarget) {
	applyTargetStatus(t, "threaten")
	t.StatusResists["haste"] = 255
	t.StatusResists["slow"] = 255
	t.StatusResists["threaten"] = 255

	delayproof := "delayproof"
	if !slices.Contains(t.Properties, delayproof) {
		t.Properties = append(t.Properties, delayproof)
	}
}

func applyUserStatus(u *servicetypes.CombatUser, status string) {
	if !slices.Contains(u.Statuses, status) {
		u.Statuses = append(u.Statuses, status)
	}
}

func applyTargetStatus(t *servicetypes.CombatTarget, status string) {
	if !slices.Contains(t.Statuses, status) {
		t.Statuses = append(t.Statuses, status)
	}
}

func checkUserStatusImmunities(u *servicetypes.CombatUser, ignImmunities bool) error {
	if ignImmunities {
		return nil
	}

	if u.HasteStatus != nil && u.StatusResists[*u.HasteStatus] >= 254 {
		err := checkUserImmunity(u.StatusResists, *u.HasteStatus)
		if err != nil {
			return err
		}
	}

	slices.Sort(u.Statuses)

	for _, status := range u.Statuses {
		err := checkUserImmunity(u.StatusResists, status)
		if err != nil {
			return err
		}
	}

	return nil
}

func checkTargetStatusImmunities(t *servicetypes.CombatTarget, ignImmunities bool) error {
	if ignImmunities {
		return nil
	}

	if t.HasteStatus != nil && t.StatusResists[*t.HasteStatus] >= 254 {
		err := checkUserImmunity(t.StatusResists, *t.HasteStatus)
		if err != nil {
			return err
		}
	}

	slices.Sort(t.Statuses)

	for _, status := range t.Statuses {
		err := checkTargetImmunity(t.StatusResists, status)
		if err != nil {
			return err
		}
	}

	return nil
}

func checkUserImmunity(sr map[string]int32, status string) error {
	if sr[status] >= 254 {
		return errs.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("user is immune to %s", status), nil)
	}
	return nil
}

func checkTargetImmunity(sr map[string]int32, status string) error {
	if sr[status] >= 254 {
		return errs.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("target is immune to %s", status), nil)
	}
	return nil
}
