package quota

type Limits struct {
	MaxHoistMoves int
	MaxWagonMoves int
	MaxCueLights  int
}

func DefaultLimits() Limits {
	return Limits{MaxHoistMoves: 32, MaxWagonMoves: 16, MaxCueLights: 8}
}
