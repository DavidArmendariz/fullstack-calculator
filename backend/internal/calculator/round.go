package calculator

import (
	"math"
	"math/big"
)

type RoundingMode int

const (
	HalfEven RoundingMode = iota
	HalfUp
)

func ParseRoundingMode(s string) (RoundingMode, bool) {
	switch s {
	case "half-even":
		return HalfEven, true
	case "half-up":
		return HalfUp, true
	default:
		return HalfEven, false
	}
}

func (m RoundingMode) String() string {
	switch m {
	case HalfEven:
		return "half-even"
	case HalfUp:
		return "half-up"
	default:
		return "unknown"
	}
}

func (m RoundingMode) valid() bool {
	return m == HalfEven || m == HalfUp
}

type decimal struct {
	coef  *big.Int
	scale int
}

func roundToPlaces(r *big.Rat, places int, mode RoundingMode) *big.Int {
	scaled := new(big.Rat).Mul(r, ratPow10(places))
	num := new(big.Int).Abs(scaled.Num())
	den := scaled.Denom()
	quotient, remainder := new(big.Int).QuoRem(num, den, new(big.Int))
	switch remainder.Lsh(remainder, 1).Cmp(den) {
	case 1:
		quotient.Add(quotient, big.NewInt(1))
	case 0:
		if mode == HalfUp || quotient.Bit(0) == 1 {
			quotient.Add(quotient, big.NewInt(1))
		}
	}
	if scaled.Sign() < 0 {
		quotient.Neg(quotient)
	}
	return quotient
}

func roundSignificant(r *big.Rat, digits int, mode RoundingMode) decimal {
	if r.Sign() == 0 {
		return decimal{coef: new(big.Int), scale: 0}
	}
	places := digits - 1 - floorLog10(r)
	coef := roundToPlaces(r, places, mode)
	if digitCount(coef) > digits {
		coef.Quo(coef, big.NewInt(10))
		places--
	}
	return decimal{coef: coef, scale: places}
}

func floorLog10(r *big.Rat) int {
	a := new(big.Rat).Abs(r)
	e := int(math.Floor(float64(a.Num().BitLen()-a.Denom().BitLen()) * math.Log10(2)))
	for a.Cmp(ratPow10(e)) < 0 {
		e--
	}
	for a.Cmp(ratPow10(e+1)) >= 0 {
		e++
	}
	return e
}

func digitCount(n *big.Int) int {
	return len(new(big.Int).Abs(n).String())
}
