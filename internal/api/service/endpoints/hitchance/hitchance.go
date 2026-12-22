// Package hitchance fjifjfsefüodfij
package hitchance

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/combat"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func Handle(p servicetypes.HitChanceParams) (servicetypes.HitChanceResponse, error) {
	c, err := combat.InitHitChance(p)
	if err != nil {
		return servicetypes.HitChanceResponse{}, err
	}

	response := servicetypes.HitChanceResponse{
		Ability: 	combat.ConvertAbilityHitChance(c.Ability),
		User: 		combat.ConvertUserHitChance(c.User),
		Target: 	combat.ConvertTargetHitChance(c.Target),
	}

	return response, nil
}
