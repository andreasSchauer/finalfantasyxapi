// Package inflictchance fjifjfsefüodfij
package inflictchance

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/combat"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func Handle(p servicetypes.InflictChanceParams) (servicetypes.InflictChanceResponse, error) {
	c, err := combat.InitInflictChance(p)
	if err != nil {
		return servicetypes.InflictChanceResponse{}, err
	}

	response := servicetypes.InflictChanceResponse{
		Ability: 	combat.ConvertAbilityInflictChance(c.Ability),
		User: 		combat.ConvertUserInflictChance(c.User),
		Target: 	combat.ConvertTargetInflictChance(c.Target),
	}

	return response, nil
}
