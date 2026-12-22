package combat


type CombatPieceParams[L, C, O any] interface {
	GetLookup() *L
	GetCustom() *C
	GetOverrides() *O
}

type CombatantParams[L, C, O, G, S any] interface {
	CombatPieceParams[L, C, O]
	GetGlobalFields() G
	GetStatuses() S
}

type PlayerLookup[L, F any] interface {
	GetLookup() L
	GetFields() F
}

type PlayerType interface {
	GetName() string
	GetWpnRange() int32
}
