package servicetypes

/*
- these structs are used by the combat endpoints to pile their parameter data into
- they format the input into a unified structure
- each endpoint has their own population functions
- if all of them are used together, they can fill up the entire struct
- once assembled, these structs are used for all calculations
- after that, they are converted into their endpoint's respective response type


- auto-abilities need to be converted into these fields
- important ones are:
	- piercing 										=> properties
	- evade & counter 								=> properties
	- alchemy										=> User Alchemy
	- magic booster									=> User MagicBooster
	- break damage limit 							=> User BreakDmgLimit
	- elemental strikes 							=> User OnHitElements
	- status strikes 								=> User OnHitStatuses
	- stat + x% (except hp/mp) 						=> User StrengthPlus + MagicPlus | Target DefensePlus + MagDefensePlus
	- elemental protection 							=> Target ElementalResists
	- status protection (including "-" and ribbon) 	=> Target StatusResists
	- sos status 									=> User/Target Statuses (if in hp critical)
	- auto-status (including auto-nulall) 			=> User/Target Statuses


override slices (status resists, inflicted statuses, elemental resists):
- they override per item
- for example in status resists:
	- add resistance = 0 to remove an existing status resist
	- add a resistance > 0 to change an existing status resist or add a non-existing one
- same goes for the other two
- need to disallow "varies" as elemental affinity
- an id-slice like properties simply replaces the old slice


*/

type CombatAbility struct {
	Name              string
	IsItem            bool
	BasedOnUserAtk    bool
	Range             int32
	HitChance         *int32
	AccModifier       *float64
	DamageData        *AbilityDamageData
	Darkable          bool
	Reflectable       bool
	HitAmount         int32
	OverdriveMaxTime  *float64
	OverdriveTimeLeft *float64
	InflictedStatuses []RespInflictedStatus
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
	BreakDmgLimit   string
	Element         *string
}

type CombatUser struct {
	Name            string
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
	Attack          *CombatUserAttack
	Properties      []string
	OnHitStatuses   []RespInflictedStatus
	OnHitElements   []string
	Statuses        []string
}

type CombatUserAttack struct {
	Range          int32
	DamageConstant int32
	DamageFormula  string
	HitChance      *int32
	AccModifier    *float64
}

type CombatTarget struct {
	Name             string
	Party            BattleParty
	Distance         int32
	MaxHP            int32
	MaxMP            int32
	CurrentHP        int32
	CurrentMP        int32
	CurrentTick      int32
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
	Properties       []string
	StatusResists    []RespStatusResist
	ElementalResists []RespElementalResist
	Statuses         []string
}