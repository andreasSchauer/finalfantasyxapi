package servicetypes

type ServiceParams interface {
	AlBhedParams |
		TurnOrderParams |
		DropChanceParams |
		CritChanceParams |
		HitChanceParams |
		InflictChanceParams |
		DamageParams
}

type ServiceResponse interface {
	AlBhedResponse |
		TurnOrderResponse |
		DropChanceResponse |
		CritChanceResponse |
		HitChanceResponse |
		InflictChanceResponse |
		DamageResponse
}

type SampleParams[P ServiceParams] struct {
	Description string `json:"description"`
	Params      P      `json:"params"`
}

type NonDuplicable interface {
	GetDuplicateKey() string
}

func safeDuplicateKey[T NonDuplicable](objPtr *T) string {
	if objPtr == nil {
		return "null"
	}

	obj := *objPtr
	return obj.GetDuplicateKey()
}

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
