package typestrings

import (
	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
)

type FieldName string

const (
	PfnAbility           FieldName = "ability"
	PfnAbilityID         FieldName = "ability_id"
	PfnAeon         	 FieldName = "aeon"
	PfnAeonID         	 FieldName = "aeon_id"
	PfnAgility           FieldName = "agility"
	PfnAltState          FieldName = "alt_state"
	PfnAmt               FieldName = "amt"
	PfnAttackType        FieldName = "attack_type"
	PfnAutoAbilities     FieldName = "auto_abilities"
	PfnBattles           FieldName = "battles"
	PfnBattleStart       FieldName = "battle_start"
	PfnCharID            FieldName = "char_id"
	PfnChar              FieldName = "char"
	PfnCritical          FieldName = "critical"
	PfnCriticalPlusVal   FieldName = "critical_plus_val"
	PfnCustom            FieldName = "custom"
	PfnDecimals          FieldName = "decimals"
	PfnDirection         FieldName = "direction"
	PfnEquipType         FieldName = "equip_type"
	PfnFirstStrike       FieldName = "first_strike"
	PfnFormationID       FieldName = "formation_id"
	PfnIgnFirstTurn      FieldName = "ign_first_turn"
	PfnIgnImmunities     FieldName = "ign_immunities"
	PfnInteraction       FieldName = "interaction"
	PfnJinxStacks        FieldName = "jinx_stacks"
	PfnLookup            FieldName = "lookup"
	PfnLuck              FieldName = "luck"
	PfnLuckStacks        FieldName = "luck_stacks"
	PfnMinEmptySlots     FieldName = "min_empty_slots"
	PfnMons              FieldName = "mons"
	PfnMonsterID         FieldName = "monster_id"
	PfnMonster           FieldName = "monster"
	PfnName              FieldName = "name"
	PfnOptionalAbilities FieldName = "optional_abilities"
	PfnOverrides         FieldName = "overrides"
	PfnParty             FieldName = "party"
	PfnPartyMembers      FieldName = "party_members"
	PfnRemainingTicks    FieldName = "remaining_ticks"
	PfnRNG               FieldName = "rng"
	PfnStatus            FieldName = "status"
	PfnStrength          FieldName = "strength"
	PfnTarget            FieldName = "target"
	PfnText              FieldName = "text"
	PfnTotalSlots        FieldName = "total_slots"
	PfnTurnsAmt          FieldName = "turns_amt"
	PfnUnitID            FieldName = "unit_id"
	PfnUser              FieldName = "user"
)

func FormatPfnSlice(pfns []FieldName) string {
	if pfns == nil {
		return ""
	}

	strings := []string{}

	for _, qpn := range pfns {
		strings = append(strings, string(qpn))
	}

	return h.FormatStringSlice(strings)
}

func PfnPtr(fieldName FieldName) *FieldName {
	return new(fieldName)
}
