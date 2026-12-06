package typehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/apilookups"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/apiresource"
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/endpoints/apitypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
)


func CalcAeonStatsBattles(aeon *apitypes.Aeon, battles int32) {
	i := battles/30 - 1

	if battles < 60 {
		i = 0
	}

	seedAeon, _ := lookup.GetResourceByID(aeon.ID, lookup.L.AeonsID)
	newBaseStats := seedAeon.BaseStats.XVals[i].BaseStats
	aeon.BaseStats = apilookups.E.Stats.ToResAmtType(newBaseStats, NewBaseStat)
}


func CalcAeonStatsYuna(aeon *apitypes.Aeon, yuna map[string]int32) {
	aVals, bVals := getAeonStatTables(aeon)
	yunaFloat := apiresource.ResAmtMapToFloat(yuna)
	yParameter := yParamCalc(yuna)

	for i := range aeon.BaseStats {
		baseStat := &aeon.BaseStats[i]
		yStat := yStatCalc(baseStat.GetName(), yParameter, aVals, bVals, yunaFloat)
		baseStat.Value = max(baseStat.Value, yStat)
	}
}

func getAeonStatTables(aeon *apitypes.Aeon) (map[string]float64, map[string]float64) {
	aeonLookup, _ := lookup.GetResourceByID(aeon.ID, lookup.L.AeonsID)

	aValsSlice := apilookups.E.Stats.ToResAmtType(aeonLookup.BaseStats.AVals, NewBaseStat)
	aValsInt := apiresource.GetResAmtTypeMap(aValsSlice)
	aVals := apiresource.ResAmtMapToFloat(aValsInt)

	bValsSlice := apilookups.E.Stats.ToResAmtType(aeonLookup.BaseStats.BVals, NewBaseStat)
	bValsInt := apiresource.GetResAmtTypeMap(bValsSlice)
	bVals := apiresource.ResAmtMapToFloat(bValsInt)

	return aVals, bVals
}

func yParamCalc(yuna map[string]int32) float64 {
	return float64(yuna["hp"]/100 + yuna["mp"]/10 + yuna["strength"] + yuna["defense"] + yuna["magic"] + yuna["magic defense"] + yuna["agility"] + yuna["evasion"] + yuna["accuracy"])
}

func yStatCalc(stat string, yParameter float64, aVals, bVals, yuna map[string]float64) int32 {
	var yFloat float64
	var yStat int32

	switch stat {
	case "hp":
		yFloat = aVals[stat]*yParameter + bVals[stat]*(yuna[stat]/100)
		yStat = int32(yFloat)
		return min(yStat, 99999)

	case "mp":
		yFloat = aVals[stat]*(yParameter/10) + bVals[stat]*(yuna[stat]/100)
		yStat = int32(yFloat)
		return min(yStat, 9999)

	case "luck":
		return int32(yuna[stat])

	default:
		yFloat := yParameter/aVals[stat] + bVals[stat]*(yuna[stat]/10)
		yStat = int32(yFloat)
		return min(yStat, 255)
	}
}
