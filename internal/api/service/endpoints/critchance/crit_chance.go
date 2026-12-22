// Package critchance fjifjfsefüodfij
package critchance

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/combat"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func Handle(p servicetypes.CritChanceParams) (servicetypes.CritChanceResponse, error) {
	c, err := combat.InitCritChance(p)
	if err != nil {
		return servicetypes.CritChanceResponse{}, err
	}

	response := servicetypes.CritChanceResponse{
		Ability: 	combat.ConvertAbilityCritChance(c.Ability),
		User: 		combat.ConvertUserCritChance(c.User),
		Target: 	combat.ConvertTargetCritChance(c.Target),
	}

	return response, nil
}
