package calculator

import (
	"math/big"
	"strings"
	"testing"
)

func TestApproximationErrorIsTracked(t *testing.T) {
	tests := []struct {
		expr string
		opts Options
		want string
	}{
		{"sqrt(2)*sqrt(2)-2", Options{}, "0"},
		{"sqrt(2)^2-2", Options{}, "0"},
		{"sqrt(3)^2", Options{}, "3"},
		{"sqrt(2)*sqrt(2)", Options{}, "2"},
		{"sqrt(2)/3*3-sqrt(2)", Options{}, "0"},
		{"10^30*(sqrt(2)*sqrt(2)-2)", Options{}, "0"},
		{"sqrt(1+10^-60)-1", Options{}, "0"},
		{"sqrt(sqrt(2)-sqrt(2))", Options{}, "0"},
		{"(sqrt(2)-sqrt(2))^3", Options{}, "0"},
		{"(sqrt(2)-sqrt(2))^0.5", Options{}, "0"},
		{"2^(sqrt(2)-sqrt(2))", Options{}, "1"},
		{"1/(1+sqrt(2)-sqrt(2))", Options{}, "1"},
		{"sqrt(2)^-2", Options{}, "0.5"},
		{"2^0.5*2^0.5-2", Options{}, "0"},
		{"(2^0.5)^2-2", Options{}, "0"},
		{"(3^(1/3))^3-3", Options{}, "0"},
		{"10^0.5*10^0.5-10", Options{}, "0"},
		{"2^0.5-sqrt(2)", Options{}, "0"},
		{"sqrt(2)", Options{}, "1.414213562373095048801688724209698"},
		{"-sqrt(2)", Options{}, "-1.414213562373095048801688724209698"},
		{"sqrt(2)%50", Options{}, "0.707106781186547524400844362104849"},
		{"2^0.5", Options{}, "1.4142135623731"},
		{"sqrt(2*10^-80)", Options{}, "1.414213562373095048801688724209698E-40"},
		{"2^0.5", Options{DecimalPlaces: places(20)}, "1.41421356237310000000"},
		{"sqrt(2)*sqrt(2)-2", Options{DecimalPlaces: places(3)}, "0.000"},
		{"2^0.5*2^0.5-2", Options{DecimalPlaces: places(0)}, "0"},
		{"(sqrt(2)*10^20-141421356237309504880)*10^20", Options{DecimalPlaces: places(2)}, "16887242096980785696.72"},
		{"(sqrt(2)*10^20-141421356237309504880)*10^30", Options{DecimalPlaces: places(2)}, "168872420969807856967187537690.00"},
		{"(sqrt(2)*10^20-141421356237309504880)*10^30", Options{}, "1.6887242096980785696718753769E+29"},
		{"1.0000001^1000000.5", Options{}, "1.105170968"},
	}
	c := New(DefaultLimits)
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			got, err := c.Evaluate(tt.expr, tt.opts)
			if err != nil {
				t.Fatalf("Evaluate(%q) error: %v", tt.expr, err)
			}
			if got != tt.want {
				t.Errorf("Evaluate(%q) = %q, want %q", tt.expr, got, tt.want)
			}
		})
	}
}

func TestCancellationShowsOnlyReliableDigits(t *testing.T) {
	const truth = "0.1688724209698078569671875376948073176679737990732478462107038850387534327641572735"
	got, err := New(DefaultLimits).Evaluate("sqrt(2)*10^20-141421356237309504880", Options{})
	if err != nil {
		t.Fatal(err)
	}
	digits := strings.TrimLeft(strings.ReplaceAll(got, ".", ""), "0")
	if n := len(digits); n >= exactSignificantDigits || n < 20 {
		t.Fatalf("result %q shows %d significant digits", got, n)
	}
	shown, _ := new(big.Rat).SetString(got)
	want, _ := new(big.Rat).SetString(truth)
	diff := new(big.Rat).Sub(shown, want)
	ulp := ratPow10(-(len(got) - strings.Index(got, ".") - 1))
	if new(big.Rat).Abs(diff).Cmp(ulp) > 0 {
		t.Errorf("result %q differs from %s by more than one unit in the last place", got, truth)
	}
}

func TestImpreciseResults(t *testing.T) {
	tests := []struct {
		expr string
		pos  int
	}{
		{"1/(sqrt(2)^2-2)", 1},
		{"1/(2^0.5*2^0.5-2)", 1},
		{"(sqrt(2)*sqrt(2)-2)^-1", 19},
		{"(sqrt(2)*sqrt(2)-2)^0.5", 19},
		{"2^((sqrt(2)*sqrt(2)-2)*10^50)", 1},
	}
	c := New(DefaultLimits)
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			_, err := c.Evaluate(tt.expr, Options{})
			assertError(t, err, KindUndefined, tt.pos)
		})
	}
}
