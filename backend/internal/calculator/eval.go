package calculator

import (
	"fmt"
	"math"
	"math/big"
)

type value struct {
	rat     *big.Rat
	inexact bool
}

type evaluator struct {
	limits Limits
}

var (
	ratOne     = big.NewRat(1, 1)
	ratHundred = big.NewRat(100, 1)
)

func (e *evaluator) eval(node Node) (value, error) {
	switch n := node.(type) {
	case *Number:
		return value{rat: n.Value}, nil
	case *Negate:
		v, err := e.eval(n.Operand)
		if err != nil {
			return value{}, err
		}
		return value{rat: new(big.Rat).Neg(v.rat), inexact: v.inexact}, nil
	case *Sqrt:
		v, err := e.eval(n.Arg)
		if err != nil {
			return value{}, err
		}
		return e.sqrt(v, n.Position)
	case *Binary:
		return e.binary(n)
	default:
		panic(fmt.Sprintf("calculator: unknown node type %T", node))
	}
}

func (e *evaluator) binary(n *Binary) (value, error) {
	left, err := e.eval(n.Left)
	if err != nil {
		return value{}, err
	}
	right, err := e.eval(n.Right)
	if err != nil {
		return value{}, err
	}
	inexact := left.inexact || right.inexact
	a, b := left.rat, right.rat
	result := new(big.Rat)
	switch n.Op {
	case OpAdd:
		result.Add(a, b)
	case OpSub:
		result.Sub(a, b)
	case OpMul:
		result.Mul(a, b)
	case OpDiv:
		if b.Sign() == 0 {
			return value{}, newError(KindDivisionByZero, n.Position, "division by zero")
		}
		result.Quo(a, b)
	case OpPercent:
		result.Mul(a, b)
		result.Quo(result, ratHundred)
	case OpPow:
		return e.pow(left, right, n.Position)
	default:
		panic(fmt.Sprintf("calculator: unknown operator %c", n.Op))
	}
	return e.checked(value{rat: result, inexact: inexact}, n.Position)
}

func (e *evaluator) checked(v value, pos int) (value, error) {
	if v.rat.Num().BitLen() > e.limits.MaxBits || v.rat.Denom().BitLen() > e.limits.MaxBits {
		return value{}, newError(KindOutOfRange, pos, "intermediate result is too large")
	}
	return v, nil
}

func (e *evaluator) pow(base, exponent value, pos int) (value, error) {
	inexact := base.inexact || exponent.inexact
	b, x := base.rat, exponent.rat

	if b.Sign() == 0 {
		switch x.Sign() {
		case 0:
			return value{}, newError(KindUndefined, pos, "0^0 is undefined")
		case -1:
			return value{}, newError(KindDivisionByZero, pos, "division by zero: 0 raised to a negative power")
		default:
			return value{rat: new(big.Rat), inexact: inexact}, nil
		}
	}

	if !x.IsInt() {
		return e.fractionalPow(b, x, pos)
	}

	if b.Cmp(ratOne) == 0 {
		return value{rat: new(big.Rat).Set(ratOne), inexact: inexact}, nil
	}
	if b.Cmp(new(big.Rat).Neg(ratOne)) == 0 {
		result := new(big.Rat).Set(ratOne)
		if x.Num().Bit(0) == 1 {
			result.Neg(result)
		}
		return value{rat: result, inexact: inexact}, nil
	}

	xi := x.Num()
	if xi.CmpAbs(big.NewInt(e.limits.MaxExponent)) > 0 {
		return value{}, newError(KindOutOfRange, pos, "exponent is larger than %d in absolute value", e.limits.MaxExponent)
	}
	n := abs64(xi.Int64())
	maxBits := int64(e.limits.MaxBits)
	if int64(b.Num().BitLen()-1)*n > maxBits || int64(b.Denom().BitLen()-1)*n > maxBits {
		return value{}, newError(KindOutOfRange, pos, "result of the power is too large")
	}

	nb := big.NewInt(n)
	num := new(big.Int).Exp(b.Num(), nb, nil)
	den := new(big.Int).Exp(b.Denom(), nb, nil)
	if xi.Sign() < 0 {
		num, den = den, num
	}
	if den.Sign() < 0 {
		num.Neg(num)
		den.Neg(den)
	}
	return e.checked(value{rat: new(big.Rat).SetFrac(num, den), inexact: inexact}, pos)
}

func (e *evaluator) fractionalPow(b, x *big.Rat, pos int) (value, error) {
	if b.Sign() < 0 {
		return value{}, newError(KindUndefined, pos, "a negative number raised to a fractional power is undefined")
	}
	bf, _ := b.Float64()
	xf, _ := x.Float64()
	if math.IsInf(bf, 0) || bf == 0 {
		return value{}, newError(KindOutOfRange, pos, "base is outside the range of a fractional power")
	}
	result := math.Pow(bf, xf)
	if math.IsInf(result, 0) || math.IsNaN(result) || result == 0 {
		return value{}, newError(KindOutOfRange, pos, "result of the power is outside the supported range")
	}
	return e.checked(value{rat: new(big.Rat).SetFloat64(result), inexact: true}, pos)
}

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
