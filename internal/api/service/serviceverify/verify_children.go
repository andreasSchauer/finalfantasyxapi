package serviceverify

import (
	"net/http"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/errs"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
)

func (v ParamsVerifyer) getObjChildVerifyer(fieldName ts.FieldName) (ParamsVerifyer, error) {
	childUserVals, ok := v.userValues[fieldName].(map[ts.FieldName]any)
	if !ok {
		return ParamsVerifyer{}, errs.NewHTTPError(http.StatusInternalServerError, "couldn't find value map", nil)
	}

	cv := NewParamsVerifyer(v.paramsRules[fieldName].Children, childUserVals)

	return cv, nil
}

func (v ParamsVerifyer) getArrChildVerifyer(rawItem any, fieldName ts.FieldName) (ParamsVerifyer, error) {
	childUserVals, ok := rawItem.(map[ts.FieldName]any)
	if !ok {
		return ParamsVerifyer{}, errs.NewHTTPError(http.StatusInternalServerError, "couldn't find value map", nil)
	}

	cv := NewParamsVerifyer(v.paramsRules[fieldName].Children, childUserVals)

	return cv, nil
}
