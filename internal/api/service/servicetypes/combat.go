package servicetypes

import "github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"

/*

- these structs are used by the combat endpoints to pile their parameter data into
- they format the input into a unified structure
- each endpoint has their own population functions
- if all of them are used together, they can fill up the entire struct
- once assembled, these structs are used for all calculations
- after that, they are converted into their endpoint's respective response type

- ability inflicted statuses, user onhitstatuses, target elemresists and statusresists need to be maps
- they will be converted later into these response types, but slices are just unhandy for these operations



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

// looked up monsters, chars, aeons populate as many fields as possible

type CombatUser struct {
	Name            string      		  // 'custom' for custom builds
	Version			*int32				  // only monsters
	Specification	*string				  // only monsters
	Party           BattleParty 		  // is this so important?
	Distance        int32       		  // HC
	MaxHP           int32       		  // D
	MaxMP           int32       		  // D
	CurrentHP       int32       		  // D
	CurrentMP       int32       		  // D
	Strength        int32       		  // D
	Magic           int32       		  // D
	Luck            int32       		  // CC, HC
	Accuracy        int32       		  // HC
	CheerStacks     int32       		  // D
	FocusStacks     int32       		  // D
	AimStacks       int32       		  // HC
	LuckStacks      int32       		  // CC, HC
	StrengthPlus    int32       		  // D
	MagicPlus       int32       		  // D
	BreakDmgLimit   bool        		  // D
	Alchemy         bool        		  // D
	MagicBooster    bool        		  // D
	QuartetOf9      bool        		  // D
	CriticalPlusVal int32       		  // CC
	Weapon          *CombatUserWpn
	StatusResists   map[string]int32	  // used internally
	OnHitStatuses   map[string]int32	  // IC
	OnHitElements   []string              // D
	Properties      []string              // auto-fill
	HasteStatus		*string
	Statuses        []string              // auto-fill
	SosStatuses     []string              // auto-fill
}

type CombatUserWpn struct {
	WpnRange    int32  // HC
	WpnDmgConst int32  // D
	WpnFormula  string // D
}

// looked up monsters, chars, aeons populate as many fields as possible

type CombatTarget struct {
	Name             string                // 'custom' for custom builds
	Version			 *int32				   // only monsters
	Specification	 *string			   // only monsters
	Party            BattleParty           // is this so important?
	Distance         int32                 // HC
	MaxHP            int32                 // D
	MaxMP            int32                 // D
	CurrentHP        int32                 // D
	CurrentMP        int32                 // D
	CurrentTick      *int32                // D
	Defense          int32                 // D
	MagicDefense     int32                 // D
	Agility          int32                 // D
	Luck             int32                 // CC, HC
	Evasion          int32                 // HC
	CheerStacks      int32                 // D
	FocusStacks      int32                 // D
	ReflexStacks     int32                 // HC
	JinxStacks       int32                 // CC, HC
	DefensePlus      int32                 // D
	MagDefensePlus   int32                 // D
	StatusResists    map[string]int32      // IC
	ElementalResists map[string]float64    // D
	Properties       []string              // auto-fill
	HasteStatus		 *string
	Statuses         []string              // auto-fill
	SosStatuses      []string              // auto-fill
}