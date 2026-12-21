package servicetypes

import "github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"

type Combat struct {
	Ability	CombatAbility
	User	CombatUser
	Target	CombatTarget
}

type CombatAbility struct {
	seedtypes.Ability
	UseWpnProps       bool
	Range             *int32
	AccSource		  string
	HitRate           *int32
	AccModifier       *float32
	DamageData        *AbilityDamageData
	Darkable          bool
	Reflectable       bool
	HitAmount         int32
	OverdriveMaxTime  *float64
	OverdriveTimeLeft *float64
	InflictedStatuses map[string]int32
}

type AbilityDamageData struct {
	AttackType      string
	DamageType      string
	HPDamage        *RespClassDamage
	MPDamage        *RespClassDamage
	CTBDamage       *RespClassDamage
	Critical        *string
	CriticalPlusVal *int32
	IsPiercing      bool
	BreakDmgLimit   *string
	Element         *string
}

type CombatUser struct {
	Name            string
	Version			*int32
	Specification	*string
	Party           BattleParty
	Distance        int32
	MaxHP           int32
	MaxMP           int32
	CurrentHP       int32
	CurrentMP       int32
	Strength        int32
	Magic           int32
	Luck            int32
	Accuracy        int32
	CheerStacks     int32
	FocusStacks     int32
	AimStacks       int32
	LuckStacks      int32
	StrengthPlus    int32
	MagicPlus       int32
	BreakDmgLimit   bool
	Alchemy         bool
	MagicBooster    bool
	QuartetOf9      bool
	CriticalPlusVal int32
	Weapon          *CombatUserWpn
	StatusResists   map[string]int32
	OnHitStatuses   map[string]int32
	OnHitElements   []string
	Properties      []string
	HasteStatus		*string
	Statuses        []string
	SosStatuses     []string
}

type CombatUserWpn struct {
	WpnRange    int32
	WpnDmgConst int32
	WpnFormula  string
}

type CombatTarget struct {
	Name             string
	Version			 *int32
	Specification	 *string
	Party            BattleParty
	Distance         int32
	MaxHP            int32
	MaxMP            int32
	CurrentHP        int32
	CurrentMP        int32
	CurrentTick      *int32
	Defense          int32
	MagicDefense     int32
	Agility          int32
	Luck             int32
	Evasion          int32
	CheerStacks      int32
	FocusStacks      int32
	ReflexStacks     int32
	JinxStacks       int32
	DefensePlus      int32
	MagDefensePlus   int32
	StatusResists    map[string]int32
	ElementalResists map[string]float64
	Properties       []string
	HasteStatus		 *string
	Statuses         []string
	SosStatuses      []string
}