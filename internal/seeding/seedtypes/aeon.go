package seedtypes

import (
	"fmt"

	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
)

type Aeon struct {
	ID int32 `json:"id"`
	PlayerUnit
	UnlockCondition     string          `json:"unlock_condition"`
	LocationArea        LocationArea    `json:"location_area"`
	AreaID              *int32          `json:"area_id"`
	Category            *string         `json:"category"`
	IsOptional          bool            `json:"is_optional"`
	BattlesToRegenerate int32           `json:"num_battles_to_regenerate"`
	WpnRange            int32           `json:"wpn_range"`
	Weapon              []AeonEquipment `json:"weapon"`
	Armor               []AeonEquipment `json:"armor"`
	BaseStats           AeonStat
}

func (a Aeon) ToHashFields() []any {
	return []any{
		fmt.Sprintf("%T", a),
		a.PlayerUnit.ID,
		a.UnlockCondition,
		h.DerefOrNil(a.AreaID),
		a.IsOptional,
		a.BattlesToRegenerate,
		a.WpnRange,
	}
}

func (a Aeon) ToKeyFields() []any {
	return []any{
		a.Name,
	}
}

func (a Aeon) GetID() int32 {
	return a.ID
}

func (a Aeon) String() string {
	return fmt.Sprintf("aeon %s", a.Name)
}

func (a Aeon) GetResParamsNamed() ResParamsNamed {
	return ResParamsNamed{
		ID:   a.ID,
		Name: a.Name,
	}
}

func (a Aeon) GetName() string {
	return a.Name
}

func (a Aeon) GetWpnRange() int32 {
	return a.WpnRange
}