package calculator

import (
	"math"
	"math/big"
)

const sqrtSignificantDigits = 50

func (e *evaluator) sqrt(v value, pos int) (value, error) {
	switch v.rat.Sign() {
	case -1:
		return value{}, newError(KindUndefined, pos, "square root of a negative number is undefined")
	case 0:
		var bound *big.Float
		if v.err != nil {
			bound = sqrtUp(v.err)
		}
		return value{rat: new(big.Rat), inexact: v.inexact, err: bound}, nil
	}

	num, den := v.rat.Num(), v.rat.Denom()
	if rootNum, ok := exactSqrt(num); ok {
		if rootDen, ok := exactSqrt(den); ok {
			return e.checked(value{rat: new(big.Rat).SetFrac(rootNum, rootDen), inexact: v.inexact, err: sqrtBound(v, nil)}, pos)
		}
	}

	log10Estimate := int(float64(num.BitLen()-den.BitLen()) * math.Log10(2))
	k := (2*sqrtSignificantDigits - log10Estimate) / 2
	scaled := new(big.Rat).Mul(v.rat, ratPow10(2*k))
	floor := new(big.Int).Quo(scaled.Num(), scaled.Denom())
	root := new(big.Int).Sqrt(floor)
	unit := ratPow10(-k)
	result := new(big.Rat).Mul(new(big.Rat).SetInt(root), unit)
	own := up().SetRat(unit)
	return e.checked(value{rat: result, inexact: v.inexact, err: sqrtBound(v, own.Add(own, own))}, pos)
}

func sqrtBound(v value, own *big.Float) *big.Float {
	if v.err == nil {
		return own
	}
	if exceeds(v.rat, v.err) {
		return addBound(own, up().Quo(v.err, sqrtDown(absDown(v.rat))))
	}
	return addBound(own, sqrtUp(v.err))
}

func exactSqrt(n *big.Int) (*big.Int, bool) {
	root := new(big.Int).Sqrt(n)
	return root, new(big.Int).Mul(root, root).Cmp(n) == 0
}

func pow10(n int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

func ratPow10(n int) *big.Rat {
	if n >= 0 {
		return new(big.Rat).SetInt(pow10(n))
	}
	return new(big.Rat).SetFrac(big.NewInt(1), pow10(-n))
}
