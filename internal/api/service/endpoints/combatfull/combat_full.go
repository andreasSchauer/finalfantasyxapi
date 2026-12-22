// Package combatfull fjifjfsefüodfij
package combatfull

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/combat"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func Handle(p servicetypes.CombatFullParams) (servicetypes.CombatFullResponse, error) {
	c, err := combat.InitCombatFull(p)
	if err != nil {
		return servicetypes.CombatFullResponse{}, err
	}

	response := servicetypes.CombatFullResponse{
		Ability: 	combat.ConvertAbilityCombatFull(c.Ability),
		User: 		combat.ConvertUserCombatFull(c.User),
		Target: 	combat.ConvertTargetCombatFull(c.Target),
	}

	return response, nil
}
