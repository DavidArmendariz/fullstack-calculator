package calculator

type Limits struct {
	MaxExpressionLength int
	MaxDepth            int
	MaxNumberDigits     int
	MaxExponent         int64
	MaxBits             int
}

var DefaultLimits = Limits{
	MaxExpressionLength: 1000,
	MaxDepth:            64,
	MaxNumberDigits:     100,
	MaxExponent:         10000,
	MaxBits:             16384,
}
