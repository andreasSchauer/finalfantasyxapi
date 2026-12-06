package get

import (
	"net/http"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/apilookups"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/apitypes"
	th "github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/typehelpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/errs"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)

func applyAeonStats(r *http.Request, aeon *apitypes.Aeon, allowedStatIDs []int32) error {
	err := applyAeonStatsBattles(r, aeon, ts.QpnBattles)
	if err != nil {
		return err
	}

	err = applyYunaStats(r, aeon, ts.QpnYunaStats, allowedStatIDs)
	if err != nil {
		return err
	}

	return nil
}

func applyAeonStatsBattles(r *http.Request, aeon *apitypes.Aeon, queryName ts.QueryParamName) error {
	queryParam := apilookups.Q.Aeons[queryName]
	battles, err := queryParam.ParseInt(r)
	if errs.QueryIsEmpty(err) {
		return nil
	}
	if err != nil {
		return err
	}

	th.CalcAeonStatsBattles(aeon, int32(battles))

	return nil
}


func applyYunaStats(r *http.Request, aeon *apitypes.Aeon, queryName ts.QueryParamName, allowedStatIDs []int32) error {
	queryParam := apilookups.Q.Aeons[queryName]

	yuna := lookup.L.Characters["yuna"]
	yunaBS := apilookups.E.Stats.ToResAmtType(yuna.BaseStats, th.NewBaseStat)

	yunaStatCalcMap, err := getStatCalcMap(r, queryParam, yunaBS, allowedStatIDs)
	if errs.QueryIsEmpty(err) {
		return nil
	}
	if err != nil {
		return err
	}

	yunaStatCalcMap["hp"] = min(yunaStatCalcMap["hp"], 9999)
	yunaStatCalcMap["mp"] = min(yunaStatCalcMap["mp"], 999)

	th.CalcAeonStatsYuna(aeon, yunaStatCalcMap)

	return nil
}