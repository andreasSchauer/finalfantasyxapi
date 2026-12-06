package get

import (
	"net/http"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/apilookups"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/apitypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/errs"
	th "github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/typehelpers"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
)

func applyOmnisElements(r *http.Request, mon *apitypes.Monster, queryName ts.QueryParamName) error {
	circleCounts, err := parseOmnisQuery(r, queryName)
	if errs.QueryIsEmpty(err) {
		return nil
	}
	if err != nil {
		return err
	}

	return th.CalcOmnisElements(mon, circleCounts)
}


// verifies the input and counts the amounts of circles pointing to each element
func parseOmnisQuery(r *http.Request, queryName ts.QueryParamName) (map[string]int, error) {
	queryParam := apilookups.Q.Monsters[queryName]
	code, err := queryParam.CheckEmpty(r)
	if err != nil {
		return nil, err
	}

	return th.GetOmnisCircleCounts(code)
}