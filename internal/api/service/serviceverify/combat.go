package serviceverify

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
	ts "github.com/andreasSchauer/finalfantasyxapi/internal/general/typestrings"
)

func vfAbilityLookup(v ParamsVerifyer, item servicetypes.AbilityLookup) (servicetypes.AbilityLookup, error) {
	var err error

	item.AbilityID, err = v.id(item.AbilityID, ts.PfnAbilityID)
	if err != nil {
		return servicetypes.AbilityLookup{}, err
	}

	item.Interaction, err = v.intPtr(item.Interaction, ts.PfnInteraction)
	if err != nil {
		return servicetypes.AbilityLookup{}, err
	}

	return item, nil
}

func vfMonsterLookup(v ParamsVerifyer, item servicetypes.MonsterLookup) (servicetypes.MonsterLookup, error) {
	var err error

	item.MonsterID, err = v.id(item.MonsterID, ts.PfnMonsterID)
	if err != nil {
		return servicetypes.MonsterLookup{}, err
	}

	item.AltState, err = v.intPtr(item.AltState, ts.PfnAltState)
	if err != nil {
		return servicetypes.MonsterLookup{}, err
	}

	return item, nil
}

func vfMonsterLookupDynStats(v ParamsVerifyer, item servicetypes.MonsterLookupDynStats) (servicetypes.MonsterLookupDynStats, error) {
	var err error

	item.MonsterLookup, err = vfMonsterLookup(v, item.MonsterLookup)
	if err != nil {
		return servicetypes.MonsterLookupDynStats{}, err
	}

	item.KimahriStats, err = v.objPtr(item.KimahriStats, ts.PfnKimahriStats, vfKimahriStats)
	if err != nil {
		return servicetypes.MonsterLookupDynStats{}, err
	}

	item.YunaStats, err = v.objPtr(item.YunaStats, ts.PfnYunaStats, vfYunaStats)
	if err != nil {
		return servicetypes.MonsterLookupDynStats{}, err
	}

	item.Battles, err = v.intPtr(item.Battles, ts.PfnBattles)
	if err != nil {
		return servicetypes.MonsterLookupDynStats{}, err
	}

	return item, nil
}

func vfMonsterLookupDynFull(v ParamsVerifyer, item servicetypes.MonsterLookupDynFull) (servicetypes.MonsterLookupDynFull, error) {
	var err error

	item.MonsterLookupDynStats, err = vfMonsterLookupDynStats(v, item.MonsterLookupDynStats)
	if err != nil {
		return servicetypes.MonsterLookupDynFull{}, err
	}

	item.OmnisElements, err = v.stringPtr(item.OmnisElements, ts.PfnOmnisElements)
	if err != nil {
		return servicetypes.MonsterLookupDynFull{}, err
	}

	return item, nil
}

func vfKimahriStats(v ParamsVerifyer, item servicetypes.KimahriStats) (servicetypes.KimahriStats, error) {
	var err error

	item.HP, err = v.int(item.HP, ts.PfnHP)
	if err != nil {
		return servicetypes.KimahriStats{}, err
	}

	item.Strength, err = v.int(item.Strength, ts.PfnStrength)
	if err != nil {
		return servicetypes.KimahriStats{}, err
	}

	item.Magic, err = v.int(item.Magic, ts.PfnMagic)
	if err != nil {
		return servicetypes.KimahriStats{}, err
	}

	item.Agility, err = v.int(item.Agility, ts.PfnAgility)
	if err != nil {
		return servicetypes.KimahriStats{}, err
	}

	return item, nil
}

func vfYunaStats(v ParamsVerifyer, item servicetypes.YunaStats) (servicetypes.YunaStats, error) {
	var err error

	item.HP, err = v.int(item.HP, ts.PfnHP)
	if err != nil {
		return servicetypes.YunaStats{}, err
	}

	item.MP, err = v.int(item.MP, ts.PfnMP)
	if err != nil {
		return servicetypes.YunaStats{}, err
	}

	item.Strength, err = v.int(item.Strength, ts.PfnStrength)
	if err != nil {
		return servicetypes.YunaStats{}, err
	}

	item.Defense, err = v.int(item.Defense, ts.PfnDefense)
	if err != nil {
		return servicetypes.YunaStats{}, err
	}

	item.Magic, err = v.int(item.Magic, ts.PfnMagic)
	if err != nil {
		return servicetypes.YunaStats{}, err
	}

	item.MagicDefense, err = v.int(item.MagicDefense, ts.PfnMagicDefense)
	if err != nil {
		return servicetypes.YunaStats{}, err
	}

	item.Agility, err = v.int(item.Agility, ts.PfnAgility)
	if err != nil {
		return servicetypes.YunaStats{}, err
	}

	item.Luck, err = v.int(item.Luck, ts.PfnLuck)
	if err != nil {
		return servicetypes.YunaStats{}, err
	}

	item.Evasion, err = v.int(item.Evasion, ts.PfnEvasion)
	if err != nil {
		return servicetypes.YunaStats{}, err
	}

	item.Accuracy, err = v.int(item.Accuracy, ts.PfnAccuracy)
	if err != nil {
		return servicetypes.YunaStats{}, err
	}

	return item, nil
}
