package calculator

import (
	"fmt"
	"math"
	"math/big"
)

type value struct {
	rat     *big.Rat
	inexact bool
	err     *big.Float
}

type evaluator struct {
	limits Limits
}

var (
	ratOne     = big.NewRat(1, 1)
	ratHundred = big.NewRat(100, 1)
)

func imprecise(pos int) *Error {
	return newError(KindUndefined, pos, "result is too imprecise to compute")
}

func (e *evaluator) eval(node Node) (value, error) {
	switch n := node.(type) {
	case *Number:
		return value{rat: n.Value}, nil
	case *Negate:
		v, err := e.eval(n.Operand)
		if err != nil {
			return value{}, err
		}
		return value{rat: new(big.Rat).Neg(v.rat), inexact: v.inexact, err: v.err}, nil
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
	var bound *big.Float
	switch n.Op {
	case OpAdd:
		result.Add(a, b)
		bound = addBound(left.err, right.err)
	case OpSub:
		result.Sub(a, b)
		bound = addBound(left.err, right.err)
	case OpMul:
		result.Mul(a, b)
		bound = mulBound(left, right)
	case OpDiv:
		if b.Sign() == 0 {
			return value{}, newError(KindDivisionByZero, n.Position, "division by zero")
		}
		if right.err != nil && !exceeds(b, right.err) {
			return value{}, imprecise(n.Position)
		}
		result.Quo(a, b)
		bound = divBound(left, right)
	case OpPercent:
		result.Mul(a, b)
		result.Quo(result, ratHundred)
		if bound = mulBound(left, right); bound != nil {
			bound.Quo(bound, up().SetInt64(100))
		}
	case OpPow:
		return e.pow(left, right, n.Position)
	default:
		panic(fmt.Sprintf("calculator: unknown operator %c", n.Op))
	}
	return e.checked(value{rat: result, inexact: inexact, err: bound}, n.Position)
}

func (e *evaluator) checked(v value, pos int) (value, error) {
	if v.rat.Num().BitLen() > e.limits.MaxBits || v.rat.Denom().BitLen() > e.limits.MaxBits {
		return value{}, newError(KindOutOfRange, pos, "intermediate result is too large")
	}
	if v.err != nil && v.err.IsInf() {
		return value{}, imprecise(pos)
	}
	v.err = nonZero(v.err)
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
		}
		bound, ok := zeroPowBound(base.err, x, exponent.err)
		if !ok {
			return value{}, imprecise(pos)
		}
		return e.checked(value{rat: new(big.Rat), inexact: inexact, err: bound}, pos)
	}

	if !x.IsInt() {
		return e.fractionalPow(base, exponent, pos)
	}

	result, err := e.intPow(b, x, pos)
	if err != nil {
		return value{}, err
	}
	n := new(big.Int).Abs(x.Num())
	bound := intPowBound(b, base.err, n)
	if bound != nil && x.Sign() < 0 {
		p := new(big.Rat).Inv(result)
		if !exceeds(p, bound) {
			return value{}, imprecise(pos)
		}
		bound = divBound(value{rat: ratOne}, value{rat: p, err: bound})
	}
	if exponent.err != nil {
		rel, ok := perturbation(b, new(big.Rat), base.err, exponent.err)
		if !ok {
			return value{}, imprecise(pos)
		}
		bound = addBound(bound, rel.Mul(rel, addBound(absUp(result), bound)))
	}
	return e.checked(value{rat: result, inexact: inexact, err: bound}, pos)
}

func (e *evaluator) intPow(b, x *big.Rat, pos int) (*big.Rat, error) {
	if b.Cmp(ratOne) == 0 {
		return new(big.Rat).Set(ratOne), nil
	}
	if b.Cmp(new(big.Rat).Neg(ratOne)) == 0 {
		result := new(big.Rat).Set(ratOne)
		if x.Num().Bit(0) == 1 {
			result.Neg(result)
		}
		return result, nil
	}

	xi := x.Num()
	if xi.CmpAbs(big.NewInt(e.limits.MaxExponent)) > 0 {
		return nil, newError(KindOutOfRange, pos, "exponent is larger than %d in absolute value", e.limits.MaxExponent)
	}
	n := abs64(xi.Int64())
	maxBits := int64(e.limits.MaxBits)
	if int64(b.Num().BitLen()-1)*n > maxBits || int64(b.Denom().BitLen()-1)*n > maxBits {
		return nil, newError(KindOutOfRange, pos, "result of the power is too large")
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
	result := new(big.Rat).SetFrac(num, den)
	if _, err := e.checked(value{rat: result}, pos); err != nil {
		return nil, err
	}
	return result, nil
}

func (e *evaluator) fractionalPow(base, exponent value, pos int) (value, error) {
	b, x := base.rat, exponent.rat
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
	br, xr := new(big.Rat).SetFloat64(bf), new(big.Rat).SetFloat64(xf)
	eb := addBound(base.err, absDiff(b, br))
	ey := addBound(exponent.err, absDiff(x, xr))
	rel, ok := perturbation(br, xr, eb, ey)
	if !ok {
		return value{}, imprecise(pos)
	}
	rel.Add(rel, floatPowRel)
	rv := new(big.Rat).SetFloat64(result)
	return e.checked(value{rat: rv, inexact: true, err: rel.Mul(rel, absUp(rv))}, pos)
}

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
