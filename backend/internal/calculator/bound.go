package calculator

import (
	"math"
	"math/big"
)

const boundPrec = 64

var (
	floatPowRel = new(big.Float).SetMantExp(big.NewFloat(1), -50)
	boundSlack  = 0x1p-40
)

func up() *big.Float {
	return new(big.Float).SetPrec(boundPrec).SetMode(big.AwayFromZero)
}

func down() *big.Float {
	return new(big.Float).SetPrec(boundPrec).SetMode(big.ToZero)
}

func absUp(r *big.Rat) *big.Float {
	f := up().SetRat(r)
	return f.Abs(f)
}

func absDown(r *big.Rat) *big.Float {
	f := down().SetRat(r)
	return f.Abs(f)
}

func nonZero(f *big.Float) *big.Float {
	if f == nil || f.Sign() == 0 {
		return nil
	}
	return f
}

func exceeds(r *big.Rat, bound *big.Float) bool {
	b, _ := bound.Rat(nil)
	return b != nil && new(big.Rat).Abs(r).Cmp(b) > 0
}

func absDiff(a, b *big.Rat) *big.Float {
	return nonZero(absUp(new(big.Rat).Sub(a, b)))
}

func sqrtUp(f *big.Float) *big.Float {
	s := up().Sqrt(f)
	return s.Mul(s, up().SetFloat64(1+0x1p-60))
}

func sqrtDown(f *big.Float) *big.Float {
	s := down().Sqrt(f)
	return s.Mul(s, down().SetFloat64(1-0x1p-60))
}

func addBound(a, b *big.Float) *big.Float {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return up().Add(a, b)
}

func mulBound(a, b value) *big.Float {
	if a.err == nil && b.err == nil {
		return nil
	}
	sum := up()
	if b.err != nil {
		sum.Add(sum, up().Mul(absUp(a.rat), b.err))
	}
	if a.err != nil {
		sum.Add(sum, up().Mul(absUp(b.rat), a.err))
	}
	if a.err != nil && b.err != nil {
		sum.Add(sum, up().Mul(a.err, b.err))
	}
	return nonZero(sum)
}

func divBound(a, b value) *big.Float {
	num := up()
	if b.err != nil {
		num.Add(num, up().Mul(absUp(a.rat), b.err))
	}
	if a.err != nil {
		num.Add(num, up().Mul(absUp(b.rat), a.err))
	}
	if num.Sign() == 0 {
		return nil
	}
	divisor := absDown(b.rat)
	gap := down().Set(divisor)
	if b.err != nil {
		gap.Sub(gap, b.err)
	}
	if gap.Sign() <= 0 {
		return new(big.Float).SetInf(false)
	}
	return num.Quo(num, down().Mul(divisor, gap))
}

func powUp(f *big.Float, n *big.Int) *big.Float {
	result, square := up().SetInt64(1), up().Set(f)
	for i := 0; i < n.BitLen(); i++ {
		if n.Bit(i) == 1 {
			result.Mul(result, square)
		}
		if result.IsInf() {
			return result
		}
		square.Mul(square, square)
	}
	return result
}

func intPowBound(a *big.Rat, ea *big.Float, n *big.Int) *big.Float {
	if ea == nil || n.Sign() == 0 {
		return nil
	}
	base := up().Add(absUp(a), ea)
	bound := powUp(base, new(big.Int).Sub(n, big.NewInt(1)))
	bound.Mul(bound, ea)
	return bound.Mul(bound, up().SetInt(n))
}

func log2(f *big.Float) float64 {
	mant := new(big.Float)
	exp := f.MantExp(mant)
	m, _ := mant.Float64()
	return float64(exp) + math.Log2(m)
}

func absLn(r *big.Rat) float64 {
	return math.Abs(log2(absUp(r)))*math.Ln2*(1+boundSlack) + boundSlack
}

func powBound(f *big.Float, y *big.Rat) *big.Float {
	yf, _ := y.Float64()
	l := log2(f) * yf
	l += math.Abs(l)*boundSlack + boundSlack
	if l > 1e9 {
		return new(big.Float).SetInf(false)
	}
	i := math.Max(math.Floor(l), -1e9)
	mant := up().SetFloat64(math.Exp2(l-i) * (1 + boundSlack))
	return up().SetMantExp(mant, int(i))
}

func perturbation(base, exponent *big.Rat, eb, ey *big.Float) (*big.Float, bool) {
	u := up()
	if eb != nil {
		if !exceeds(base, up().Add(eb, eb)) {
			return nil, false
		}
		q := up().Quo(eb, absDown(base))
		u.Add(q, q)
	}
	t := up().Mul(absUp(exponent), u)
	if ey != nil {
		l := up().SetFloat64(absLn(base))
		t.Add(t, up().Mul(ey, l.Add(l, u)))
	}
	if t.IsInf() || t.Cmp(big.NewFloat(1)) > 0 {
		return nil, false
	}
	return t.Add(t, t), true
}

func zeroPowBound(eb *big.Float, x *big.Rat, ey *big.Float) (*big.Float, bool) {
	y := new(big.Rat).Set(x)
	if ey != nil {
		shift, _ := ey.Rat(nil)
		if eb != nil && eb.Cmp(big.NewFloat(1)) >= 0 {
			y.Add(y, shift)
		} else {
			y.Sub(y, shift)
		}
	}
	if y.Sign() <= 0 {
		return nil, false
	}
	if eb == nil {
		return nil, true
	}
	return powBound(eb, y), true
}
