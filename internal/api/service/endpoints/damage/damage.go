// Package damage fjifjfsefüodfij
package damage

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/combat"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func Handle(p servicetypes.DamageParams) (servicetypes.DamageResponse, error) {
	c, err := combat.InitDamage(p)
	if err != nil {
		return servicetypes.DamageResponse{}, err
	}

	response := servicetypes.DamageResponse{
		Ability: 	combat.ConvertAbilityDamage(c.Ability),
		User: 		combat.ConvertUserDamage(c.User),
		Target: 	combat.ConvertTargetDamage(c.Target),
	}

	return response, nil
}
