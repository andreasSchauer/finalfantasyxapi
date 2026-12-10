package servicehelpers

import (
	"slices"
	
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
	"github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"
)


func GetCombatUserFromAeonLookup(al servicetypes.AeonLookup) (servicetypes.CombatUser, []string) {
	aeon, _ := lookup.GetResourceByID(al.AeonID, lookup.L.AeonsID)
	autoAbilities := getAeonAutoAbilities(aeon)

	combatUser := servicetypes.CombatUser{
		Name: 		aeon.Name,
		Party: 		servicetypes.BattlePartyPlayer,
		Distance: 	1,
		Weapon: 	&servicetypes.CombatUserWpn{
			WpnRange: 		aeon.WpnRange,
			WpnDmgConst: 	16,
			WpnFormula: 	string(database.DamageFormulaStrVsDef),
		},
	}

	return combatUser, autoAbilities
}

func GetCombatTargetFromAeonLookup(al servicetypes.AeonLookup) (servicetypes.CombatTarget, []string) {
	aeon, _ := lookup.GetResourceByID(al.AeonID, lookup.L.AeonsID)
	autoAbilities := getAeonAutoAbilities(aeon)

	combatTarget := servicetypes.CombatTarget{
		Name: 		aeon.Name,
		Party: 		servicetypes.BattlePartyPlayer,
		Distance: 	1,
	}

	return combatTarget, autoAbilities
}

func getAeonAutoAbilities(aeon seedtypes.Aeon) []string {
	var autoAbilities []string

	for _, ae := range slices.Concat(aeon.Weapon, aeon.Armor) {
		autoAbilities = append(autoAbilities, ae.AutoAbility)
	}

	return autoAbilities
}

func GetCombatUserFromCharLookup[T any](cl T, assembleFn func(T) (seedtypes.Character, []string)) (servicetypes.CombatUser, []string) {
	char, autoAbilities := assembleFn(cl)
	
	combatUser := servicetypes.CombatUser{
		Name: 		char.Name,
		Party: 		servicetypes.BattlePartyPlayer,
		Distance: 	1,
		Weapon: 	&servicetypes.CombatUserWpn{
			WpnRange: 		char.WpnRange,
			WpnDmgConst: 	16,
			WpnFormula: 	string(database.DamageFormulaStrVsDef),
		},
	}

	return combatUser, autoAbilities
}

func GetCombatTargetFromCharLookup[T any](cl T, assembleFn func(T) (seedtypes.Character, []string)) (servicetypes.CombatTarget, []string) {
	char, autoAbilities := assembleFn(cl)
	
	combatTarget := servicetypes.CombatTarget{
		Name: 		char.Name,
		Party: 		servicetypes.BattlePartyPlayer,
		Distance: 	1,
	}

	return combatTarget, autoAbilities
}

func GetCharFromLookup(cl servicetypes.CharLookup) (seedtypes.Character, []string) {
	char, _ := lookup.GetResourceByID(cl.CharID, lookup.L.CharactersID)

	return char, nil
}

func GetCharFromLookupAutoAbilities(cl servicetypes.CharLookupAutoAbilities) (seedtypes.Character, []string) {
	char, _ := lookup.GetResourceByID(cl.CharID, lookup.L.CharactersID)
	var autoAbilities []string

	for _, id := range cl.AutoAbilities {
		autoAbility, _ := lookup.GetResourceByID(id, lookup.L.AutoAbilitiesID)
		autoAbilities = append(autoAbilities, autoAbility.Name)
	}

	return char, autoAbilities
}