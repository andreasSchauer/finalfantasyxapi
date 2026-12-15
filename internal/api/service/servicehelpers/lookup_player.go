package servicehelpers

import (
	"slices"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
	"github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"
)

func getPlayerCombatant[C, L, F any, P servicetypes.PlayerType](pl servicetypes.PlayerLookup[L, F], fns playerLookupFns[C, L, F, P]) C {
	combatant, autoAbilities := lookupPlayerCombatant(pl.GetLookup(), fns.lookupFn, fns.initFn)

	if fns.fieldsFn != nil {
		fns.fieldsFn(&combatant, pl.GetFields())
	}

	if len(autoAbilities) > 0 {
		buffs := getAutoAbilityBuffs(autoAbilities)
		fns.autoAbilityFn(&combatant, buffs)
	}

	return combatant
}

func noFields[C any](*C, struct{}) {}

func lookupPlayerCombatant[C, L any, P servicetypes.PlayerType](pl L, lookupFn func(L) (P, []string), initFn func(P) C) (C, []string) {
	player, autoAbilities := lookupFn(pl)
	combatant := initFn(player)

	return combatant, autoAbilities
}

func getCharFromLookup(cl servicetypes.CharLookup) (seedtypes.Character, []string) {
	char, _ := lookup.GetResourceByID(cl.CharID, lookup.L.CharactersID)

	return char, nil
}

func getCharFromLookupAA(cl servicetypes.CharLookupAA) (seedtypes.Character, []string) {
	char, _ := lookup.GetResourceByID(cl.CharID, lookup.L.CharactersID)
	var autoAbilities []string

	for _, id := range cl.AutoAbilities {
		autoAbility, _ := lookup.GetResourceByID(id, lookup.L.AutoAbilitiesID)
		autoAbilities = append(autoAbilities, autoAbility.Name)
	}

	return char, autoAbilities
}

func getAeonFromLookup(al servicetypes.AeonLookup) (seedtypes.Aeon, []string) {
	aeon, _ := lookup.GetResourceByID(al.AeonID, lookup.L.AeonsID)
	autoAbilities := getAeonAutoAbilities(aeon)

	return aeon, autoAbilities
}

func getAeonAutoAbilities(aeon seedtypes.Aeon) []string {
	var autoAbilities []string

	for _, ae := range slices.Concat(aeon.Weapon, aeon.Armor) {
		autoAbilities = append(autoAbilities, ae.AutoAbility)
	}

	return autoAbilities
}

func userPlayerInit[P servicetypes.PlayerType](u P) servicetypes.CombatUser {
	return servicetypes.CombatUser{
		Name:     u.GetName(),
		Party:    servicetypes.BattlePartyPlayer,
		Distance: 1,
		Weapon:   getStdUserWpn(u.GetWpnRange()),
	}
}

func targetPlayerInit[P servicetypes.PlayerType](t P) servicetypes.CombatTarget {
	return servicetypes.CombatTarget{
		Name:     t.GetName(),
		Party:    servicetypes.BattlePartyPlayer,
		Distance: 1,
	}
}

func getStdUserWpn(wpnRange int32) *servicetypes.CombatUserWpn {
	return &servicetypes.CombatUserWpn{
		WpnRange:    wpnRange,
		WpnDmgConst: 16,
		WpnFormula:  string(database.DamageFormulaStrVsDef),
	}
}
