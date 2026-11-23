package turnorder

import (
	"fmt"
	"net/http"
	
	th "github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/typehelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/errs"
	sh "github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicehelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
)

func getOpponentParty(params *servicetypes.TurnOrderParams, maps *participantMaps) ([]servicetypes.Participant, error) {
	monParty := []servicetypes.Participant{}

	for i, mon := range params.Mons {
		isDupe := maps.duplicates[mon.GetDuplicateKey()]
		if isDupe {
			return nil, errs.NewHTTPError(http.StatusBadRequest, errs.FieldErrorMsg(ts.PfnMons, fmt.Sprintf("duplicate monster found at index %d. exact duplicate monsters are not allowed", i)), nil)
		}

		participant, err := getMonParticipant(params, mon)
		if err != nil {
			return nil, err
		}

		monParty = append(monParty, participant)
		maps.duplicates[mon.GetDuplicateKey()] = true
		maps.namesTotal[participant.GetKey()]++
	}

	return monParty, nil
}

func getMonParticipant(params *servicetypes.TurnOrderParams, mon servicetypes.TurnOrderMon) (servicetypes.Participant, error) {
	var participant servicetypes.Participant

	if mon.Custom != nil {
		participant = servicetypes.Participant{
			Name:        mon.Custom.Name,
			Agility:     mon.Custom.Agility,
			FirstStrike: mon.Custom.FirstStrike,
			Status:      mon.Custom.Status,
			Party:       servicetypes.BattlePartyOpponent,
		}
		participant.AgilityVals = getAglValsMon(participant, params, nil)
	}

	if mon.Lookup != nil {
		var err error

		participant, err = fetchTurnOrderMonster(params, *mon.Lookup, mon.Overrides)
		if err != nil {
			return servicetypes.Participant{}, err
		}
	}

	if mon.Overrides != nil {
		participant = applyParticipantOverrides(params, participant, mon.Overrides)
	}

	return participant, nil
}

func fetchTurnOrderMonster(params *servicetypes.TurnOrderParams, mon servicetypes.TurnOrderMonLookup, overrides *servicetypes.TurnOrderMonOverrides) (servicetypes.Participant, error) {
	var err error
	var statusPtr *string

	monster, firstTurnAglTier := assembleMonTurnOrder(mon.MonsterID, mon.AltState)

	participant := servicetypes.Participant{
		Name:        h.NameToString(monster.Name, monster.Version, nil),
		Agility:     getTurnOrderMonAgility(mon.MonsterID, monster),
		FirstStrike: sh.MonsterHasFirstStrike(monster),
		AltState:    mon.AltState,
		Party: 		 servicetypes.BattlePartyOpponent,
	}
	
	if overrides != nil {
		statusPtr = overrides.Status
	}
	
	participant.Status, err = fetchMonsterHasteStatus(monster, statusPtr, params.IgnImmunities)
	if err != nil {
		return servicetypes.Participant{}, err
	}
	participant.AgilityVals = getAglValsMon(participant, params, firstTurnAglTier)

	if isSpectralKeeperInStoryFight(mon.MonsterID, params.FormationID) {
		participant.MinICV, participant.MaxICV = th.GetEqualICVs(21)
	}

	return participant, nil
}

func isSpectralKeeperInStoryFight(monID int32, formationPtr *int32) bool {
	const idSpectralKeeper int32 = 193
	const idFormationSpectral int32 = 253
	return formationPtr != nil && *formationPtr == idFormationSpectral && monID == idSpectralKeeper
}

func applyParticipantOverrides(params *servicetypes.TurnOrderParams, participant servicetypes.Participant, o *servicetypes.TurnOrderMonOverrides) servicetypes.Participant {
	if o == nil {
		return participant
	}
	
	if o.Agility != nil {
		participant.Agility = *o.Agility
		participant.AgilityVals = getAglValsMon(participant, params, nil)
	}

	if o.FirstStrike != nil {
		participant.FirstStrike = *o.FirstStrike
	}

	if o.Status != nil {
		participant.Status = sh.OverrideNonePtr(o.Status)
	}

	return participant
}