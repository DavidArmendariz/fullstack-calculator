package calculator

import (
	"fmt"
	"math/big"
	"strings"
)

const (
	exactSignificantDigits   = 34
	inexactSignificantDigits = 15
	minPlainExponent         = -6
)

func formatValue(v value, opts Options) string {
	digits := exactSignificantDigits
	if v.inexact {
		digits = inexactSignificantDigits
	}
	limited := v.inexact
	if v.err != nil {
		bound, _ := v.err.Rat(nil)
		if !exceeds(v.rat, v.err) {
			v.rat = new(big.Rat)
		} else {
			digits = min(digits, max(1, floorLog10(v.rat)-floorLog10(bound)))
			limited = true
		}
	}
	if opts.DecimalPlaces == nil {
		return roundSignificant(v.rat, digits, opts.Rounding).trimmed().auto(digits)
	}
	places := *opts.DecimalPlaces
	if limited && v.rat.Sign() != 0 && digits-1-floorLog10(v.rat) < places {
		return roundSignificant(v.rat, digits, opts.Rounding).rescaled(places).plain()
	}
	return decimal{coef: roundToPlaces(v.rat, places, opts.Rounding), scale: places}.plain()
}

func (d decimal) trimmed() decimal {
	coef, scale := new(big.Int).Set(d.coef), d.scale
	if coef.Sign() == 0 {
		return decimal{coef: coef, scale: 0}
	}
	ten, remainder := big.NewInt(10), new(big.Int)
	for {
		quotient, _ := new(big.Int).QuoRem(coef, ten, remainder)
		if remainder.Sign() != 0 {
			return decimal{coef: coef, scale: scale}
		}
		coef, scale = quotient, scale-1
	}
}

func (d decimal) rescaled(scale int) decimal {
	coef := new(big.Int).Mul(d.coef, pow10(scale-d.scale))
	return decimal{coef: coef, scale: scale}
}

func (d decimal) auto(significantDigits int) string {
	if d.coef.Sign() == 0 {
		return "0"
	}
	exponent := digitCount(d.coef) - 1 - d.scale
	if exponent >= minPlainExponent && exponent < significantDigits {
		return d.plain()
	}
	return d.scientific(exponent)
}

func (d decimal) plain() string {
	digits := new(big.Int).Abs(d.coef).String()
	var s string
	switch {
	case d.scale <= 0:
		s = digits
		if d.coef.Sign() != 0 {
			s += strings.Repeat("0", -d.scale)
		}
	default:
		if len(digits) <= d.scale {
			digits = strings.Repeat("0", d.scale-len(digits)+1) + digits
		}
		split := len(digits) - d.scale
		s = digits[:split] + "." + digits[split:]
	}
	if d.coef.Sign() < 0 {
		s = "-" + s
	}
	return s
}

func (d decimal) scientific(exponent int) string {
	digits := new(big.Int).Abs(d.coef).String()
	mantissa := digits[:1]
	if len(digits) > 1 {
		mantissa += "." + digits[1:]
	}
	if d.coef.Sign() < 0 {
		mantissa = "-" + mantissa
	}
	return fmt.Sprintf("%sE%+d", mantissa, exponent)
}
