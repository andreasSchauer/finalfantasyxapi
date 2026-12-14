package servicehelpers

import (
	"slices"

	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	"github.com/andreasSchauer/finalfantasyxapi/internal/database"
	"github.com/andreasSchauer/finalfantasyxapi/internal/lookup"
	"github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"
)

func GetUserAeonLookup(al servicetypes.AeonLookup) (servicetypes.CombatUser, []string) {
	aeon, _ := lookup.GetResourceByID(al.AeonID, lookup.L.AeonsID)
	autoAbilities := getAeonAutoAbilities(aeon)

	user := servicetypes.CombatUser{
		Name:     aeon.Name,
		Party:    servicetypes.BattlePartyPlayer,
		Distance: 1,
		Weapon:   getStdUserWpn(aeon.WpnRange),
	}

	return user, autoAbilities
}

func GetTargetAeonLookup(al servicetypes.AeonLookup) (servicetypes.CombatTarget, []string) {
	aeon, _ := lookup.GetResourceByID(al.AeonID, lookup.L.AeonsID)
	autoAbilities := getAeonAutoAbilities(aeon)

	target := servicetypes.CombatTarget{
		Name:     aeon.Name,
		Party:    servicetypes.BattlePartyPlayer,
		Distance: 1,
	}

	return target, autoAbilities
}

func getAeonAutoAbilities(aeon seedtypes.Aeon) []string {
	var autoAbilities []string

	for _, ae := range slices.Concat(aeon.Weapon, aeon.Armor) {
		autoAbilities = append(autoAbilities, ae.AutoAbility)
	}

	return autoAbilities
}

func GetUserCharLookup(cl servicetypes.CharLookup) servicetypes.CombatUser {
	char, _ := lookup.GetResourceByID(cl.CharID, lookup.L.CharactersID)
	return userCharInit(char)
}

func GetUserCharLookupAA(cl servicetypes.CharLookupAA) (servicetypes.CombatUser, []string) {
	char, autoAbilities := GetCharFromLookupAA(cl)
	user := userCharInit(char)

	return user, autoAbilities
}

func GetTargetCharLookup(cl servicetypes.CharLookup) servicetypes.CombatTarget {
	char, _ := lookup.GetResourceByID(cl.CharID, lookup.L.CharactersID)
	return targetCharInit(char)
}

func GetTargetCharLookupAA(cl servicetypes.CharLookupAA) (servicetypes.CombatTarget, []string) {
	char, autoAbilities := GetCharFromLookupAA(cl)
	target := targetCharInit(char)

	return target, autoAbilities
}

func GetCharFromLookupAA(cl servicetypes.CharLookupAA) (seedtypes.Character, []string) {
	char, _ := lookup.GetResourceByID(cl.CharID, lookup.L.CharactersID)
	var autoAbilities []string

	for _, id := range cl.AutoAbilities {
		autoAbility, _ := lookup.GetResourceByID(id, lookup.L.AutoAbilitiesID)
		autoAbilities = append(autoAbilities, autoAbility.Name)
	}

	return char, autoAbilities
}

func userCharInit(char seedtypes.Character) servicetypes.CombatUser {
	return servicetypes.CombatUser{
		Name:     char.Name,
		Party:    servicetypes.BattlePartyPlayer,
		Distance: 1,
		Weapon:   getStdUserWpn(char.WpnRange),
	}
}

func targetCharInit(char seedtypes.Character) servicetypes.CombatTarget {
	return servicetypes.CombatTarget{
		Name:     char.Name,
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