package calculator

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

const slowBudget = 500 * time.Millisecond

func fillTo(prefix, unit, suffix string, length int) string {
	var b strings.Builder
	b.WriteString(prefix)
	for b.Len()+len(unit)+len(suffix) <= length {
		b.WriteString(unit)
	}
	b.WriteString(suffix)
	return b.String()
}

func harmonicFractions(length int) string {
	var b strings.Builder
	for i := 1; ; i++ {
		term := fmt.Sprintf("1/(2^1000+%d)+", i)
		if b.Len()+len(term)+1 > length {
			break
		}
		b.WriteString(term)
	}
	b.WriteString("1")
	return b.String()
}

func TestExpressionsDesignedToBeSlow(t *testing.T) {
	max := DefaultLimits.MaxExpressionLength
	hundredNines := strings.Repeat("9", DefaultLimits.MaxNumberDigits)
	tests := []struct {
		name string
		expr string
		kind ErrorKind
	}{
		{"tower of powers", "9^9^9^9", KindOutOfRange},
		{"power of a huge power", "(2^10000)^10000", KindOutOfRange},
		{"huge base, largest exponent", hundredNines + "^10000", KindOutOfRange},
		{"tiny base, largest exponent", "(1+10^-4900)^10000", KindOutOfRange},
		{"repeated large products", fillTo("2^10000", "*2^10000", "", max), KindOutOfRange},
		{"repeated largest literals", fillTo(hundredNines, "*"+hundredNines, "", max), 0},
		{"growing denominators", harmonicFractions(max), KindOutOfRange},
		{"large coprime quotient", "(3^10000+1)/(7^5000+1)", 0},
		{"product of large coprime quotients", "(3^10000+1)/(7^5000+1)*(5^7000+1)/(11^4700+1)", KindOutOfRange},
		{"nested square roots of a large value", strings.Repeat("sqrt(", 30) + "3^10000" + strings.Repeat(")", 30), 0},
		{"square root of a large fraction", "sqrt((3^10000+1)/(7^5000+1))", 0},
		{"chained fractional powers", fillTo("2", "^0.5", "", 200), 0},
		{"sum of large powers of square roots", fillTo("sqrt(2)^98", "-sqrt(3)^98", "", max), 0},
		{"nested square roots of an imprecise power", strings.Repeat("sqrt(", 30) + "sqrt(3)^95" + strings.Repeat(")", 30), 0},
		{"imprecise base to the largest exponent", fillTo("(1+sqrt(2)-sqrt(2))^10000", "*(1+sqrt(3)-sqrt(3))^10000", "", max), 0},
		{"maximum depth of parentheses", strings.Repeat("(", 64) + "1" + strings.Repeat(")", 64), 0},
		{"too deep parentheses", strings.Repeat("(", 65) + "1" + strings.Repeat(")", 65), KindLimit},
		{"thousand unary minus", strings.Repeat("-", max-1) + "1", KindLimit},
		{"long sum", fillTo("1", "+1", "", max), 0},
		{"long chain of thirds", fillTo("1", "/3*7", "", max), 0},
		{"many percentages", fillTo("99", "%99", "", max), 0},
		{"over the length limit", strings.Repeat("1", max+1), KindLimit},
		{"wide literal", strings.Repeat("1", DefaultLimits.MaxNumberDigits+1), KindLimit},
		{"large result with many places", "3^10000", 0},
	}
	c := New(DefaultLimits)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if n := len(tt.expr); n > max+1 {
				t.Fatalf("test expression has %d characters", n)
			}
			start := time.Now()
			_, err := c.Evaluate(tt.expr, Options{DecimalPlaces: places(MaxDecimalPlaces)})
			elapsed := time.Since(start)
			if elapsed > slowBudget {
				t.Errorf("took %v, budget is %v", elapsed, slowBudget)
			}
			if tt.kind == 0 {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			var calcErr *Error
			if !errors.As(err, &calcErr) || calcErr.Kind != tt.kind {
				t.Fatalf("error = %v, want kind %s", err, tt.kind)
			}
		})
	}
}

func BenchmarkWorstCases(b *testing.B) {
	max := DefaultLimits.MaxExpressionLength
	cases := map[string]string{
		"growing denominators":   harmonicFractions(max),
		"large coprime quotient": "(3^10000+1)/(7^5000+1)*(5^7000+1)/(11^4700+1)",
		"nested square roots":    strings.Repeat("sqrt(", 30) + "3^10000" + strings.Repeat(")", 30),
		"imprecise powers":       fillTo("sqrt(2)^98", "-sqrt(3)^98", "", max),
	}
	c := New(DefaultLimits)
	for name, expr := range cases {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				_, _ = c.Evaluate(expr, Options{})
			}
		})
	}
}
