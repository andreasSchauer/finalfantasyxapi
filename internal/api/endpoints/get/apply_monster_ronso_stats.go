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

func applyRonsoStats(r *http.Request, mon *apitypes.Monster, queryName ts.QueryParamName) error {
	allowedStatIDs := []int32{1, 3, 5, 7}
	queryParam := apilookups.Q.Monsters[queryName]

	kimahri, _ := lookup.L.Characters["kimahri"]
	kimahriBS := apilookups.E.Stats.ToResAmtType(kimahri.BaseStats, th.NewBaseStat)

	kimahriStatCalcMap, err := getStatCalcMap(r, queryParam, kimahriBS, allowedStatIDs)
	if errs.QueryIsEmpty(err) {
		return nil
	}
	if err != nil {
		return err
	}

	th.ReplaceRonsoStats(mon, kimahriStatCalcMap, allowedStatIDs)

	return nil
}
